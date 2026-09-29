package impl

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/flow/crontab"
	"github.com/infraboard/shipdeck/server/flow/job"
	"github.com/infraboard/shipdeck/server/flow/pipeline"
	"github.com/infraboard/shipdeck/server/flow/secret"
	"github.com/infraboard/shipdeck/server/flow/task"
	"github.com/infraboard/shipdeck/server/flow/template"
	"github.com/infraboard/shipdeck/server/flow/trigger"
	"github.com/infraboard/shipdeck/server/mcenter/namespace"

	"github.com/infraboard/mcube/v2/ioc/config/datasource"
)

func (i *CrontabServiceImpl) executeAndFinalize(ctx context.Context, s *crontab.Schedule, rec *crontab.CronRecord) {
	err := i.executeTarget(ctx, s, rec)
	updates := map[string]any{}
	if err != nil {
		updates["status"] = crontab.RECORD_STATUS_FAILED
		updates["message"] = err.Error()
		if rec.TaskId != "" {
			updates["task_id"] = rec.TaskId
		}
		if rec.PipelineTaskId != "" {
			updates["pipeline_task_id"] = rec.PipelineTaskId
		}
	} else {
		updates["status"] = crontab.RECORD_STATUS_SUCCESS
		if rec.Message != "" {
			updates["message"] = rec.Message
		}
		if rec.TaskId != "" {
			updates["task_id"] = rec.TaskId
		}
		if rec.PipelineTaskId != "" {
			updates["pipeline_task_id"] = rec.PipelineTaskId
		}
	}
	// 仅当仍为 received 时回写，避免覆盖 reaper 结果
	res := datasource.DBFromCtx(ctx).Model(&crontab.CronRecord{}).
		Where("id = ? AND status = ?", rec.ID, crontab.RECORD_STATUS_RECEIVED).
		Updates(updates)
	if res.Error != nil {
		i.log.Error().Err(res.Error).Str("record_id", rec.ID).Msg("save cron record failed")
	}
}

func (i *CrontabServiceImpl) executeTarget(ctx context.Context, s *crontab.Schedule, rec *crontab.CronRecord) error {
	parsed, err := crontab.ParseTarget(s.TargetType, s.Target)
	if err != nil {
		return err
	}
	switch t := parsed.(type) {
	case *crontab.JobTarget:
		return i.executeJobTarget(ctx, s, rec, t)
	case *crontab.PipelineTemplateTarget:
		return i.executePipelineTemplateTarget(ctx, s, rec, t)
	case *crontab.TriggerPolicyTarget:
		return i.executeTriggerPolicyTarget(ctx, s, rec, t)
	default:
		return fmt.Errorf("unsupported target type: %s", s.TargetType)
	}
}

func (i *CrontabServiceImpl) executeJobTarget(ctx context.Context, s *crontab.Schedule, rec *crontab.CronRecord, tgt *crontab.JobTarget) error {
	ns := strings.TrimSpace(tgt.Namespace)
	if ns == "" {
		ns = strings.TrimSpace(s.Namespace)
	}
	if ns == "" {
		ns = namespace.DEFAULT_NS_NAME
	}

	idOrName := strings.TrimSpace(tgt.JobId)
	if idOrName == "" {
		idOrName = strings.TrimSpace(tgt.JobName)
	}
	j, err := job.GetService().DescribeJob(ctx, job.NewDescribeJobRequest(idOrName).SetNamespace(ns))
	if err != nil {
		return err
	}

	taskIns, err := buildTaskFromJob(j, s, tgt)
	if err != nil {
		return err
	}

	// Secret 轮转：mint token 并强制注入（Task.Id 已由 NewTaskSpec 预生成）
	if err := injectSecretRotationIfNeeded(ctx, s, rec, j, taskIns, tgt); err != nil {
		return err
	}

	out, err := task.GetService().RunTask(ctx, taskIns)
	if err != nil {
		// 调度失败：立刻吊销，避免悬挂 token 挡住下一轮
		if tokID := strings.TrimSpace(taskIns.Label["rotation_token_id"]); tokID != "" {
			_ = secret.GetService().RevokeRotationTokenByTask(ctx, taskIns.Id)
			now := time.Now().UTC()
			_ = datasource.DBFromCtx(ctx).Model(&secret.RotationToken{}).
				Where("id = ? AND consumed_at IS NULL AND revoked_at IS NULL", tokID).
				Updates(map[string]any{"revoked_at": now})
		}
		return err
	}
	rec.TaskId = out.Id
	return nil
}

func injectSecretRotationIfNeeded(ctx context.Context, s *crontab.Schedule, rec *crontab.CronRecord, j *job.Job, taskIns *task.Task, tgt *crontab.JobTarget) error {
	if s == nil || s.Labels == nil || taskIns == nil {
		return nil
	}
	if strings.TrimSpace(s.Labels[secret.LabelPurpose]) != secret.PurposeRotation {
		return nil
	}
	secretID := strings.TrimSpace(s.Labels[secret.LabelSecretID])
	if secretID == "" {
		return fmt.Errorf("rotation schedule missing secret_id label")
	}

	sec, err := secret.GetService().GetSecret(ctx, secret.NewGetSecretRequest(secretID))
	if err != nil {
		return fmt.Errorf("rotation secret: %w", err)
	}
	// GetSecret 脱敏版仍含策略字段
	if sec.RotationPolicy.Mode != secret.ROTATION_AUTOMATIC {
		return fmt.Errorf("secret 未启用 automatic 轮转")
	}
	if strings.TrimSpace(sec.RotationPolicy.ScheduleId) != strings.TrimSpace(s.ID) {
		return fmt.Errorf("secret 绑定的 schedule 与当前不一致")
	}
	if strings.TrimSpace(sec.RotationPolicy.JobId) != strings.TrimSpace(j.Id) &&
		strings.TrimSpace(sec.RotationPolicy.JobId) != strings.TrimSpace(j.Name) {
		return fmt.Errorf("secret 绑定的 job 与当前不一致")
	}

	timeout := tgt.TimeoutSecond
	if timeout <= 0 && taskIns.TimeoutSecond > 0 {
		timeout = taskIns.TimeoutSecond
	}
	taskID := strings.TrimSpace(taskIns.Id)
	mint, err := secret.GetService().MintRotationToken(ctx, &secret.MintRotationTokenRequest{
		SecretId:            secretID,
		ScheduleId:          s.ID,
		CronRecordId:        rec.ID,
		TaskId:              taskID,
		TimeoutSecond:       timeout,
		DeleteOldCredential: sec.RotationPolicy.DeleteOldCredential,
	})
	if err != nil {
		return err
	}

	if taskIns.InputParams == nil {
		taskIns.InputParams = map[string]string{}
	}
	for k, v := range mint.Inject {
		taskIns.InputParams[k] = v // 强制覆盖
	}
	if taskID != "" {
		taskIns.InputParams[secret.ParamTaskID] = taskID
	}
	if taskIns.Label == nil {
		taskIns.Label = map[string]string{}
	}
	taskIns.Label[secret.LabelSecretID] = secretID
	taskIns.Label[secret.LabelPurpose] = secret.PurposeRotation
	taskIns.Label["rotation_token_id"] = mint.TokenId
	return nil
}

func (i *CrontabServiceImpl) executePipelineTemplateTarget(ctx context.Context, s *crontab.Schedule, rec *crontab.CronRecord, tgt *crontab.PipelineTemplateTarget) error {
	ns := strings.TrimSpace(s.Namespace)
	if ns == "" {
		ns = namespace.DEFAULT_NS_NAME
	}
	tpl, err := template.GetService().DescribeTemplate(ctx, &template.DescribeTemplateRequest{
		Id:        strings.TrimSpace(tgt.TemplateId),
		Namespace: ns,
	})
	if err != nil {
		return err
	}
	overlay := map[string]any{}
	for k, v := range tgt.Params {
		overlay[k] = v
	}
	agentLabel := map[string]string{}
	for k, v := range tgt.AgentLabel {
		agentLabel[k] = v
	}
	if env := strings.TrimSpace(tgt.EnvName); env != "" {
		agentLabel["env_name"] = env
	}
	runReq, err := template.ExpandToRunPipelineRequest(ctx, tpl, &template.ExpandOptions{
		ParamOverlay: overlay,
		Namespace:    ns,
		Description:  fmt.Sprintf("cron: %s", s.Name),
		AgentLabel:   agentLabel,
		LabelOverlay: map[string]string{
			"source":             "cron_schedule",
			"cron_schedule_id":   s.ID,
			"cron_schedule_name": s.Name,
			"cron_record_id":     rec.ID,
		},
	})
	if err != nil {
		return err
	}
	prio := s.RecordStoragePriority
	if prio == 0 {
		prio = 1
	}
	runReq.StoragePriority = prio
	runReq.TriggerSource = pipeline.TRIGGER_SOURCE_CRON
	runReq.TriggerRefId = s.ID
	pt, err := pipeline.GetService().RunPipeline(ctx, runReq)
	if err != nil {
		return pipeline.AnnotateBusyConflict(err)
	}
	rec.PipelineTaskId = pt.Id
	rec.Message = pipeline.AdmissionWaitingDispatchMessage(pt)
	return nil
}

func (i *CrontabServiceImpl) executeTriggerPolicyTarget(ctx context.Context, s *crontab.Schedule, rec *crontab.CronRecord, tgt *crontab.TriggerPolicyTarget) error {
	ns := strings.TrimSpace(s.Namespace)
	if ns == "" {
		ns = namespace.DEFAULT_NS_NAME
	}
	out, err := trigger.GetService().FirePolicy(ctx, &trigger.FirePolicyRequest{
		PolicyId:    strings.TrimSpace(tgt.PolicyId),
		Namespace:   ns,
		TriggerUser: rec.TriggerUser,
		TriggerType: trigger.TRIGGER_TYPE_CRON,
		EventParams: tgt.EventParams,
		ServiceId:   strings.TrimSpace(tgt.ServiceId),
		EnvName:     tgt.EnvName,
		ExtraLabels: map[string]string{
			"source":             "cron_schedule",
			"cron_schedule_id":   s.ID,
			"cron_schedule_name": s.Name,
			"cron_record_id":     rec.ID,
		},
	})
	if err != nil {
		return err
	}
	if out != nil {
		rec.PipelineTaskId = out.PipelineTaskId
		// 准入 waiting 时 TriggerRecord.Message 含「等待资源组」；须回写 CronRecord（§7.6）
		if msg := strings.TrimSpace(out.Message); msg != "" {
			rec.Message = msg
		}
	}
	return nil
}

func buildTaskFromJob(j *job.Job, s *crontab.Schedule, tgt *crontab.JobTarget) (*task.Task, error) {
	envName := strings.TrimSpace(tgt.EnvName)
	agentLabel := map[string]string{}
	for k, v := range tgt.AgentLabel {
		agentLabel[k] = v
	}
	if envName == "" {
		envName = strings.TrimSpace(agentLabel["env_name"])
	}
	if envName == "" {
		return nil, fmt.Errorf("env_name is required")
	}
	agentLabel["env_name"] = envName

	// Task 归属调度空间（系统级资源同步即 system）；Agent 选池见 environment_namespace
	ns := strings.TrimSpace(s.Namespace)
	if ns == "" {
		ns = strings.TrimSpace(tgt.Namespace)
	}
	if ns == "" {
		ns = j.Namespace
	}
	desc := strings.TrimSpace(tgt.Description)
	if desc == "" {
		desc = fmt.Sprintf("cron: %s", s.Name)
	}

	// Agent 所在空间：显式 label > 调度空间；系统调度未标时回落 default（平台 Agent 常在此）
	agentNS := ""
	if s.Labels != nil {
		agentNS = strings.TrimSpace(s.Labels["environment_namespace"])
	}
	if agentNS == "" {
		agentNS = strings.TrimSpace(s.Namespace)
	}
	if agentNS == "" || agentNS == namespace.SYSTEM_NS_CODE {
		agentNS = namespace.DEFAULT_NS_NAME
	}

	taskIns, err := job.BuildTaskFromJob(j, &job.BuildTaskOptions{
		NodeName:      j.Name,
		Namespace:     ns,
		Description:   desc,
		InputParams:   tgt.InputParams,
		RunnerValues:  tgt.RunnerValues,
		AgentLabel:    agentLabel,
		TimeoutSecond: tgt.TimeoutSecond,
		Label: map[string]string{
			"source":                "cron_schedule",
			"cron_schedule_id":      s.ID,
			"cron_schedule_name":    s.Name,
			"environment_namespace": agentNS,
		},
	})
	if err != nil {
		return nil, err
	}
	prio := s.RecordStoragePriority
	if prio == 0 {
		prio = 1
	}
	taskIns.StoragePriority = prio
	return taskIns, nil
}
