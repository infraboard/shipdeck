package impl

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/flow/agent"
	"github.com/infraboard/shipdeck/server/flow/job"
	"github.com/infraboard/shipdeck/server/flow/pipeline"
	"github.com/infraboard/shipdeck/server/flow/secret"
	"github.com/infraboard/shipdeck/server/flow/storagegrade"
	"github.com/infraboard/shipdeck/server/flow/task"
	"github.com/infraboard/shipdeck/server/mcenter/namespace"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/types"
	"gorm.io/gorm"
)

// orphanReclaimGrace 孤儿回收宽限：`log_upload_done_at` 之后必须再等这么久才判定"结果帧不会来了" ✓。
// Agent 时序是「日志结束 → 结果帧」✓，且 F0 的结果回写重试可能跨若干秒 ✓ ⇒ 宽限必须大于重试总时长 ✓。
// 30s 远大于正常回写（毫秒级 ✓）与重试窗口 ✓，又远小于排队/人工排障时长 ✓（见 ReclaimOrphanRunningTasks）。
const orphanReclaimGrace = 30 * time.Second

// orphanReclaimCutoff 孤儿回收的时间阈值（纯函数 ✓，可单测 ✓）：`log_upload_done_at` 早于该时刻才可判死 ✓。
func orphanReclaimCutoff(now time.Time) time.Time {
	return now.Add(-orphanReclaimGrace)
}

// orphanIsReclaimable 单条"可判死"判定（纯函数 ✓，可单测 ✓）——
// **这是规则的唯一定义** ✓：SQL 里的比较只是索引友好的预筛 ✓，循环里再用它把一道关 ✓。
// `log_upload_done_at` 为空 ⇒ 与孤儿无关 ✗；未过宽限 ⇒ 结果帧可能仍在路上 ✗。
func orphanIsReclaimable(logDoneAt *time.Time, now time.Time) bool {
	if logDoneAt == nil {
		return false
	}
	return !logDoneAt.After(orphanReclaimCutoff(now))
}

// RunTask implements task.Service.
func (i *TaskServiceImpl) RunTask(ctx context.Context, in *task.Task) (*task.Task, error) {
	// 验证任务配置，强制要求 Agent 模式
	if err := in.Validate(); err != nil {
		return nil, err
	}
	in.Namespace = strings.TrimSpace(in.Namespace)
	if in.Namespace == "" {
		in.Namespace = namespace.DEFAULT_NS_NAME
	}
	in.StoragePriority = int16(storagegrade.Normalize(storagegrade.StoragePriority(in.StoragePriority)))
	in.InitEmbeddedFields()
	in.AttachTaskLog(ctx)
	in.InjectCallbackTokenIntoInput()

	existed, err := i.taskRowExists(ctx, in.Id)
	if err != nil {
		return nil, err
	}
	casClaimed := false
	if existed {
		claimed, err := i.ClaimScheduling(ctx, in.Id)
		if err != nil {
			return nil, err
		}
		if claimed {
			casClaimed = true
		} else {
			cur, derr := i.DescribeTask(ctx, task.NewDescribeTaskRequest(in.Id))
			if derr != nil {
				return nil, derr
			}
			if cur.Status.OccupiesSlot() {
				return nil, exception.NewConflict("task %s already occupying a slot", in.Id)
			}
			return nil, exception.NewConflict("task %s claim scheduling failed, status=%s", in.Id, cur.Status)
		}
	}
	in.MarkScheduling()
	in.LogInfo("步骤进入调度，正在选择 Agent…")

	// 展开 ${secret.value} / ${secret.metadata.xxx}；落库前会还原模板，避免明文入库
	if err := i.expandSecretInputParams(ctx, in); err != nil {
		if casClaimed {
			_ = i.RevertSchedulingToQueued(ctx, in.Id)
		}
		return nil, err
	}

	i.log.Debug().
		Str("task_id", in.Id).
		Any("agent_lable", in.AgentLable).
		Str("scheduled_agent_before", in.GetScheduledAgentId()).
		Msg("RunTask: 准备调度Agent并发送任务")

	// 先尝试调度Agent并发送任务
	taskIns, err := agent.GetService().RunTask(ctx, in)
	if err != nil {
		if reason, ok := capacityWaitReason(err); ok {
			if in.FailIfBusy {
				if casClaimed {
					_ = i.RevertSchedulingToQueued(ctx, in.Id)
				}
				i.log.Error().
					Str("task_id", in.Id).
					Err(err).
					Msg("RunTask: 槽满且 fail_if_busy")
				return nil, err
			}
			if parkErr := i.parkCapacityWait(ctx, in, reason); parkErr != nil {
				if casClaimed {
					_ = i.RevertSchedulingToQueued(ctx, in.Id)
				}
				return nil, parkErr
			}
			restoreSecretInputParamsTemplate(in)
			in.ClearInputParamsSealed()
			if err := i.persistRunTask(ctx, in); err != nil {
				i.log.Error().Str("task_id", in.Id).Err(err).Msg("RunTask: 排队落库失败")
				return nil, err
			}
			return in, nil
		}
		if casClaimed {
			_ = i.RevertSchedulingToQueued(ctx, in.Id)
		}
		i.log.Error().
			Str("task_id", in.Id).
			Err(err).
			Msg("RunTask: Agent调度或发送失败")
		return nil, err
	}

	taskIns.InitEmbeddedFields()
	restoreSecretInputParamsTemplate(taskIns)
	taskIns.ClearInputParamsSealed()
	i.clearCapacityWaitRow(ctx, taskIns)
	// 流水线预创建的任务已存在，须 Save；独立任务则 Create。
	if err := i.persistRunTask(ctx, taskIns); err != nil {
		if !taskIns.Status.OccupiesSlot() {
			i.releaseOccupancy(ctx, taskIns, taskIns.Status, task.STATUS_QUEUED)
			if casClaimed {
				_ = i.RevertSchedulingToQueued(ctx, in.Id)
			}
		}
		i.log.Error().
			Str("task_id", in.Id).
			Err(err).
			Msg("RunTask: 保存任务失败")
		return nil, err
	}
	return taskIns, nil
}

func (i *TaskServiceImpl) expandSecretInputParams(ctx context.Context, in *task.Task) error {
	if in == nil {
		return nil
	}
	in.InitEmbeddedFields()
	if !secret.ParamsContainSecretRef(in.InputParams) {
		return nil
	}
	// 首次展开时保留含引用的模板，便于重跑与脱敏落库
	if !secret.ParamsContainSecretRef(in.InputParamsTemplate) {
		tmpl := make(map[string]string, len(in.InputParams))
		for k, v := range in.InputParams {
			tmpl[k] = v
		}
		in.InputParamsTemplate = tmpl
	}
	resourceID := ""
	resourceName := strings.TrimSpace(in.RefJobName)
	var aliases []string
	if resourceName != "" {
		if j, err := job.GetService().DescribeJob(ctx, job.NewDescribeJobRequest(resourceName).SetNamespace(in.Namespace)); err == nil && j != nil {
			resourceID = strings.TrimSpace(j.Id)
			if n := strings.TrimSpace(j.Name); n != "" {
				resourceName = n
			}
			if dn := strings.TrimSpace(j.DisplayName); dn != "" && !strings.EqualFold(dn, resourceName) {
				aliases = append(aliases, dn)
			}
		}
	}
	expanded, err := secret.ExpandParamMap(ctx, &secret.ExpandParamMapRequest{
		Namespace:           in.Namespace,
		ResourceKind:        secret.RESOURCE_JOB,
		ResourceId:          resourceID,
		ResourceName:        resourceName,
		ResourceNameAliases: aliases,
		Params:              in.InputParams,
		// 资产同步 / 定时资源同步会同时注入 delivery（devops_api_token）与 ops（cloud_account）Secret
		AllowCrossDomain: allowTaskSecretCrossDomain(in),
	})
	if err != nil {
		return err
	}
	in.InputParams = expanded
	return nil
}

func allowTaskSecretCrossDomain(in *task.Task) bool {
	if in == nil || in.Label == nil {
		return false
	}
	switch strings.TrimSpace(in.Label["source"]) {
	case "asset_sync", "cron_schedule":
		return true
	default:
		return false
	}
}

// restoreSecretInputParamsTemplate 仅把仍含 Secret 引用的键还原为模板，避免明文入库。
// 不可整体用 InputParamsTemplate 覆盖：occupancy 排队落库后若抹掉已解析的 ${image}/
// ${push.image_digest}，WakeQueued 在未重新 Inject 时会把字面量下发给 Agent。
func restoreSecretInputParamsTemplate(in *task.Task) {
	if in == nil {
		return
	}
	in.InitEmbeddedFields()
	if len(in.InputParamsTemplate) == 0 {
		return
	}
	if in.InputParams == nil {
		in.InputParams = map[string]string{}
	}
	for k, tmpl := range in.InputParamsTemplate {
		if secret.ContainsSecretRef(tmpl) {
			in.InputParams[k] = tmpl
		}
	}
}

func (i *TaskServiceImpl) persistRunTask(ctx context.Context, taskIns *task.Task) error {
	db := datasource.DBFromCtx(ctx)
	var count int64
	if err := db.Model(&task.Task{}).Where("id = ?", taskIns.Id).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		mergeLoadedStatusExtras(ctx, taskIns)
		return persistTaskUpdateMergingExtras(ctx, taskIns.Id, &task.TaskUpdate{
			TaskStatus: &taskIns.TaskStatus,
			Params:     taskIns.InputParams,
			RunnerSpec: taskIns.RunnerSpec,
		})
	}
	return db.Create(taskIns).Error
}

// ReRunTask 重新运行任务
// Clone=false: 重新运行原任务（重置状态后再次执行）
// Clone=true:  克隆为新任务运行（保留原任务记录，仅限独立任务）
func (i *TaskServiceImpl) ReRunTask(ctx context.Context, in *task.ReRunTaskRequest) (*task.Task, error) {
	// 1. 查询原任务
	oldTask, err := i.DescribeTask(ctx, task.NewDescribeTaskRequest(in.TaskId))
	if err != nil {
		return nil, err
	}

	var targetTask *task.Task
	if in.Clone {
		// 有 Pipeline 的任务不支持 Clone 模式，会破坏 Pipeline 流程
		if oldTask.PipelineTaskId != "" {
			return nil, exception.NewBadRequest("Pipeline 任务不支持 Clone 模式，请使用 ReRun 模式")
		}
		// 克隆为新任务
		targetTask = oldTask.Clone()
	} else {
		oldStatus := oldTask.Status
		oldTask.ResetForRerun()
		oldTask.MarkQueued()
		targetTask = oldTask
		if err := datasource.DBFromCtx(ctx).Save(targetTask).Error; err != nil {
			return nil, err
		}
		i.releaseOccupancy(ctx, targetTask, oldStatus, task.STATUS_QUEUED)
		i.log.Debug().
			Str("task_id", targetTask.Id).
			Str("reset_status", string(targetTask.Status)).
			Str("reset_scheduled_agent", targetTask.GetScheduledAgentId()).
			Msg("ReRunTask: 任务状态已重置")
	}

	// 2. 如果任务属于 Pipeline，注入 Pipeline 累积的输出参数
	// ReRun 场景需要重新从数据库查询最新的 Pipeline OutputParams
	if targetTask.PipelineTaskId != "" {
		if err := i.injectPipelineOutputParams(ctx, targetTask); err != nil {
			i.log.Warn().Msgf("注入 Pipeline 输出参数失败: %s", err)
			// 注入失败不影响任务运行，继续执行
		}
	}

	// 3. 先运行任务获得 scheduledAgent 并标记调度
	i.log.Debug().
		Str("task_id", targetTask.Id).
		Str("task_name", targetTask.Name).
		Any("agent_lable", targetTask.AgentLable).
		Msg("ReRunTask: 准备运行任务以调度Agent")

	resp, err := i.RunTask(ctx, targetTask)
	if err != nil {
		i.log.Error().
			Str("task_id", targetTask.Id).
			Err(err).
			Msg("ReRunTask: RunTask失败")
		return nil, err
	}

	i.log.Debug().
		Str("task_id", resp.Id).
		Str("scheduled_agent_after_run", resp.GetScheduledAgentId()).
		Str("status", string(resp.Status)).
		Bool("is_scheduled", resp.IsScheduled()).
		Str("scheduled_agent", resp.GetScheduledAgentId()).
		Msg("ReRunTask: RunTask完成，已获得scheduledAgent并标记调度")
	return resp, nil
}

// 任务状态更新
func (i *TaskServiceImpl) UpdateTaskStatus(ctx context.Context, in *task.UpdateTaskStatusRequest) error {
	// 查询任务
	ins, err := i.DescribeTask(ctx, task.NewDescribeTaskRequest(in.TaskId))
	if err != nil {
		return err
	}
	prevStatus := ins.Status
	occupancyReleased := false
	if ins.Status.IsComplete() {
		i.log.Warn().
			Str("task_id", ins.Id).
			Str("status", string(ins.Status)).
			Str("reported", string(in.Status)).
			Msg(agent.CodeAgentStaleResult)
		ins.AppendDispatchHop(task.DispatchHop{
			Hop:     agent.HopCancel,
			Code:    agent.CodeAgentStaleResult,
			AgentID: ins.GetScheduledAgentId(),
		})
		if err := persistStatusExtras(ctx, ins.Id, ins.StatusExtras); err != nil {
			i.log.Warn().Str("task_id", ins.Id).Err(err).Msg("迟到 Result 足迹落库失败")
		}
		if ins.GetScheduledAgentId() != "" && in.Status.IsComplete() {
			i.abortStaleExecutor(ctx, ins.GetScheduledAgentId(), ins.Id)
		}
		return nil
	}
	if ins.IsCancelRequested() && in.Status != task.STATUS_CANCELED {
		switch in.Status {
		case task.STATUS_SUCCESS, task.STATUS_FAILED, task.STATUS_SKIP,
			task.STATUS_WAITING, task.STATUS_PENDING_AUDIT:
			msg := strings.TrimSpace(in.Message)
			in.Canceledf("%s", "任务已取消")
			if msg != "" {
				in.Message = "任务已取消: " + msg
			}
		}
	}
	i.log.Info().Msgf("开始更新 Task [%s]%s 状态到: %s", ins.Name, ins.Id, in.Status)

	// 轮转相关日志脱敏（token / secret_value）
	in.Message = secret.RedactRotationSecrets(in.Message)

	isExitRetry := in.ExitCode == task.ExitRetry ||
		strings.TrimSpace(in.StatusExtras["completion"]) == "retry"
	// continue 策略忽略 max_retry；exit 2 仍按插件显式重试
	wantRetry := in.Status == task.STATUS_FAILED &&
		task.FailCodeAllowsAutoRetry(in.FailCode()) &&
		(isExitRetry || (!ins.ShouldContinueOnFailure() && ins.ShouldAutoRetry()))

	// 流水线步骤失败自动重试（Job.max_retry 或 exit 2）
	if wantRetry {
		if isExitRetry || ins.ShouldAutoRetry() {
			// exit 2：即使 max_retry=0 也至少立即重试一次（计入 retry_count）
			if isExitRetry && !ins.ShouldAutoRetry() {
				if ins.MaxRetry() <= 0 {
					ins.SetMaxRetry(1)
				}
			}
			if isExitRetry || ins.ShouldAutoRetry() {
				failMsg := in.Message
				if in.Output != nil {
					ins.MergeTaskStateFromOutput(in.Output)
					ins.SpillTaskStateIfNeeded(ctx)
				}
				ins.IncRetryCount()
				oldStatus := ins.Status
				ins.ResetForRerun()
				ins.MarkQueued()
				ins.HydrateTaskState(ctx)
				ins.InjectStateIntoInput("retry")
				if ins.PipelineTaskId != "" {
					if err := i.injectPipelineOutputParams(ctx, ins); err != nil {
						i.log.Warn().Str("task_id", ins.Id).Err(err).Msg("auto retry inject pipeline output failed")
					}
				}
				if err := datasource.DBFromCtx(ctx).Save(ins).Error; err != nil {
					i.log.Error().Str("task_id", ins.Id).Err(err).Msg("auto retry persist queued failed")
					in.Message = fmt.Sprintf("自动重试落库失败: %s; 原错误: %s", err.Error(), failMsg)
				} else {
					i.releaseOccupancy(ctx, ins, oldStatus, task.STATUS_QUEUED)
					occupancyReleased = true
					if _, err := i.RunTask(ctx, ins); err == nil {
						i.log.Info().
							Str("task_id", ins.Id).
							Int("retry", ins.RetryCount()).
							Int("max_retry", ins.MaxRetry()).
							Msg("pipeline task auto retry dispatched")
						return nil
					} else {
						in.Message = fmt.Sprintf("自动重试调度失败: %s; 原错误: %s", err.Error(), failMsg)
					}
				}
			}
		}
	}

	// 失败且 pause 策略：进入待审核（重试耗尽后）
	reportedStatus := in.Status
	if reportedStatus == task.STATUS_FAILED && ins.ShouldPauseOnFailure() {
		msg := in.Message
		if strings.TrimSpace(msg) == "" {
			msg = "步骤失败，等待人工审核"
		}
		ins.ApplyReportedTaskStatus(in.TaskStatus)
		ins.MarkPendingAudit(msg, task.AuditReasonFailureReview)
		in.TaskStatus = ins.TaskStatus
	}

	// deferred：合并 state / wake_at，保留 Job 级 wake/audit/attempt 等 extras
	if reportedStatus == task.STATUS_WAITING {
		ins.ApplyReportedTaskStatus(in.TaskStatus)
		ins.MarkWaiting(in.Message, in.Output)
		ins.SpillTaskStateIfNeeded(ctx)
		in.TaskStatus = ins.TaskStatus
	}

	// 主动门禁：补全 audit 元数据（仅 Agent 直接上报待审核，不含 pause 转换）
	if reportedStatus == task.STATUS_PENDING_AUDIT {
		ins.ApplyReportedTaskStatus(in.TaskStatus)
		if strings.TrimSpace(ins.StatusExtras[task.StatusExtraAuditReason]) == "" {
			ins.MarkPendingAudit(in.Message, task.AuditReasonManualGate)
		}
		in.TaskStatus = ins.TaskStatus
	}

	// 非 parking 终态：仍需 merge durable extras，避免冲掉 max_retry 等
	if reportedStatus != task.STATUS_WAITING &&
		reportedStatus != task.STATUS_PENDING_AUDIT &&
		!(reportedStatus == task.STATUS_FAILED && ins.ShouldPauseOnFailure()) {
		ins.ApplyReportedTaskStatus(in.TaskStatus)
		in.TaskStatus = ins.TaskStatus
	}

	// 状态字段走 Updates；足迹必须 persistStatusExtras 合并，避免 Confirm 被 Result 覆盖。
	if err := persistTaskUpdateMergingExtras(ctx, in.TaskId, &task.TaskUpdate{
		TaskStatus: &in.TaskStatus,
	}); err != nil {
		i.log.Error().
			Str("task_id", in.TaskId).
			Str("status", string(in.Status)).
			Str("message", in.Message).
			Err(err).
			Msg("更新任务状态到数据库失败")
		return err
	}

	if prevStatus == task.STATUS_QUEUED {
		i.dropWaitIndex(ctx, ins)
	}

	if !occupancyReleased {
		i.releaseOccupancy(ctx, ins, prevStatus, in.Status)
	}

	if in.Status == task.STATUS_WAITING {
		tmp := *ins
		tmp.TaskStatus = in.TaskStatus
		tmp.AppendDeferredProgressLog(ctx)
	}

	// Secret 轮转：终态吊销 / 空转检测
	if in.Status.IsComplete() && isSecretRotationTask(ins) {
		rotErr := secret.GetService().HandleRotationTaskFinished(ctx, in.TaskId, string(in.Status), in.Message)
		if rotErr != nil {
			i.log.Warn().
				Str("task_id", in.TaskId).
				Err(rotErr).
				Msg("rotation task finished handler")
			if errors.Is(rotErr, secret.ErrRotationIncomplete) && in.Status == task.STATUS_SUCCESS {
				failMsg := secret.RedactRotationSecrets("ROTATION_RESULT=INCOMPLETE token not consumed; " + in.Message)
				now := time.Now()
				failSt := task.TaskStatus{
					Status:  task.STATUS_FAILED,
					Message: failMsg,
					EndAt:   &now,
				}
				_ = datasource.DBFromCtx(ctx).Model(&task.Task{}).Where("id = ?", in.TaskId).
					Updates(&task.TaskUpdate{TaskStatus: &failSt})
				in.Status = task.STATUS_FAILED
				in.Message = failMsg
				in.TaskStatus = failSt
			}
		}
	}

	// 流水线：终态推进；停泊态（等待中/待审核）仅回写不 Advance 下游
	if ins.PipelineTaskId != "" && (in.Status.IsComplete() || in.Status.IsParked()) {
		st := in.TaskStatus
		if _, err := pipeline.GetService().ReportTaskResult(ctx, &pipeline.UpdateTaskRequest{
			PipelineTaskId: ins.PipelineTaskId,
			TaskId:         in.TaskId,
			TaskStatus:     &st,
		}); err != nil {
			i.log.Error().
				Str("task_id", in.TaskId).
				Str("pipeline_task_id", ins.PipelineTaskId).
				Err(err).
				Msg("ReportTaskResult failed")
			return err
		}
	}
	return nil
}

func isSecretRotationTask(t *task.Task) bool {
	if t == nil || t.Label == nil {
		return false
	}
	return strings.TrimSpace(t.Label[secret.LabelPurpose]) == secret.PurposeRotation ||
		strings.TrimSpace(t.Label["rotation_token_id"]) != ""
}

// QueryAgent implements agent.Service.
func (s *TaskServiceImpl) QueryTask(ctx context.Context, in *task.QueryTaskRequest) (*types.Set[*task.Task], error) {
	if in == nil {
		in = task.NewQueryTaskRequest()
	}
	set := types.New[*task.Task]()
	query := datasource.DBFromCtx(ctx).Model(&task.Task{})
	if ns := strings.TrimSpace(in.Namespace); ns != "" {
		if ns == namespace.DEFAULT_NS_NAME {
			query = query.Where("namespace = ? OR namespace = '' OR namespace IS NULL", ns)
		} else {
			query = query.Where("namespace = ?", ns)
		}
	}
	if len(in.PipelineTaskId) > 0 {
		query = query.Where("pipeline_task_id IN ?", in.PipelineTaskId)
	}
	if in.ScheduledAgentId != "" {
		query = query.Where("scheduled_agent = ?", in.ScheduledAgentId)
	}
	if len(in.StatusIn) > 0 {
		query = query.Where("status IN ?", in.StatusIn)
	} else if in.Status != "" {
		query = query.Where("status = ?", in.Status)
	}
	if in.RefJobName != "" {
		query = query.Where("ref_job_name = ?", in.RefJobName)
	}
	if wr := strings.TrimSpace(in.WaitReason); wr != "" {
		query = query.Where("wait_reason = ?", wr)
	}
	for key, value := range in.Label {
		query = query.Where("JSON_EXTRACT(label, ?) = ?", "$."+key, value)
	}
	if !in.WithDetail {
		query = query.Omit("log", "detail")
	}
	if since, ok := task.ResolveListSince(in.Window, in.Since, time.Now()); ok {
		query = query.Where("create_at >= ?", since)
	}
	if in.MinRunMs > 0 {
		query = query.Where(task.SQLExprRunMs+" >= ?", in.MinRunMs)
	}
	if in.MinQueueMs > 0 {
		query = query.Where(task.SQLExprQueueMs+" >= ?", in.MinQueueMs)
	}

	err := query.Count(&set.Total).Error
	if err != nil {
		return nil, err
	}

	query = applyTaskDurationOrder(query, in.OrderBy).
		Limit(int(in.PageSize)).
		Offset(int(in.ComputeOffset()))

	if err := query.Find(&set.Items).
		Error; err != nil {
		return nil, err
	}

	now := time.Now()
	for i := range set.Items {
		if set.Items[i] != nil {
			set.Items[i].InitEmbeddedFields()
			set.Items[i].FillDuration(now)
		}
	}

	return set, nil
}

// DescribeAgent implements agent.Service.
func (i *TaskServiceImpl) DescribeTask(ctx context.Context, in *task.DescribeTaskRequest) (*task.Task, error) {
	ins := &task.Task{}
	query := datasource.DBFromCtx(ctx).Where("id = ?", in.TaskId)
	if ns := strings.TrimSpace(in.Namespace); ns != "" {
		if ns == namespace.DEFAULT_NS_NAME {
			query = query.Where("namespace = ? OR namespace = '' OR namespace IS NULL", ns)
		} else {
			query = query.Where("namespace = ?", ns)
		}
	}

	if err := query.Take(ins).Error; err != nil {
		if gorm.ErrRecordNotFound == err {
			return nil, exception.NewNotFound("task %s not found", in.TaskId)
		}
		return nil, err
	}

	// 初始化嵌入的指针字段
	ins.InitEmbeddedFields()
	ins.FillDuration(time.Now())
	return ins, nil
}

// injectPipelineOutputParams 注入 Pipeline 累积的输出参数到任务
func (i *TaskServiceImpl) injectPipelineOutputParams(ctx context.Context, t *task.Task) error {
	if t.PipelineTaskId == "" {
		return nil
	}
	p, err := pipeline.GetService().DescribePipelineTask(ctx, pipeline.NewDescribePipelineTask(t.PipelineTaskId))
	if err != nil {
		return err
	}
	// Describe 已 hydrate 子任务；用内存中对应行或当前 t 做注入
	cur := p.GetTaskById(t.Id)
	if cur == nil {
		cur = t
		p.Tasks = append(p.Tasks, t)
	}
	p.InjectOutputParams(cur)
	if cur != t {
		t.InputParams = cur.InputParams
	}
	i.log.Debug().Msgf("成功注入 Pipeline [%s] 的输出参数到任务 [%s]", t.PipelineTaskId, t.Id)
	return nil
}

func (i *TaskServiceImpl) SaveTask(ctx context.Context, in *task.Task) error {
	// 防御性检查:确保 Task 对象及其嵌入字段不为 nil
	if in == nil {
		return exception.NewBadRequest("task is nil")
	}

	i.log.Info().
		Str("task_id", in.Id).
		Str("status", string(in.Status)).
		Str("message", in.Message).
		Str("end_at", in.EndAt.String()).
		Msg("准备保存任务状态到数据库")

	_, err := i.DescribeTask(ctx, task.NewDescribeTaskRequest(in.Id))
	if err != nil {
		if exception.IsNotFoundError(err) {
			// 不存在则创建
			in.InitEmbeddedFields()
			result := datasource.DBFromCtx(ctx).
				Model(&task.Task{}).
				Create(in)
			if result.Error != nil {
				return result.Error
			}

			i.log.Info().
				Str("task_id", in.Id).
				Str("status", string(in.Status)).
				Int64("rows", result.RowsAffected).
				Msg("任务不存在，已新建记录")
			return nil
		}
		return err
	}

	if err := persistTaskUpdateMergingExtras(ctx, in.Id, &task.TaskUpdate{
		TaskStatus: &in.TaskStatus,
		Params:     in.InputParams,
		RunnerSpec: in.RunnerSpec,
	}); err != nil {
		i.log.Error().
			Str("task_id", in.Id).
			Str("status", string(in.Status)).
			Str("message", in.Message).
			Str("end_at", in.EndAt.String()).
			Err(err).
			Msg("更新任务状态到数据库失败")
		return err
	}

	i.log.Info().
		Str("task_id", in.Id).
		Str("status", string(in.Status)).
		Msg("任务状态已保存到数据库")
	return nil
}

// ReclaimOrphanRunningTasks 回收日志已 EOF、状态仍为运行中的任务。
// 典型原因：Agent 脚本失败时只上报了无 task_id 的合成结果，服务端无法终态。
//
// ⚠️ **必须带 grace**（真实事故 A37 的"结果丢失"根因 ✓，有线上证据 ✓）：
// Agent 的正常时序是「先发日志结束指令 ✓ → 再发结果帧 ✓」（见 agent 侧 task_log.go / read_message.go ✓），
// 所以 `log_upload_done_at` 一落库，**结果帧还没到** ✗ 是一个必然存在的窗口 ✓。
// 旧实现只判 `log_upload_done_at IS NOT NULL` ✗ ⇒ 谁在这个窗口里跑一次回收，谁就把**活着的任务判死** ✗
// （实测：20 并发突发下约 5% 任务被误判为「任务结果回写缺失」✗，而 Agent 侧 `executed_command`
// 显示它其实成功执行完了 ✓）。F0 的结果回写重试还要跨若干秒 ✓，所以 grace 必须大于重试总时长 ✓。
//
// ⚠️ **唯一入口 = 看门狗**（`@every 1m` ✓）：旧实现在 `RunTask` 每次下发时也调一次 ✗ ⇒
// 既在热点路径上做全表扫描 ✗，又把上面的竞态触发概率放大到"每次调度一次" ✗（日志里同一批
// task_id 被反复回收 ✓）。释放槽位的兜底职责收敛到看门狗一处 ✓。
func (i *TaskServiceImpl) ReclaimOrphanRunningTasks(ctx context.Context) (int, error) {
	now := time.Now()
	var tasks []*task.Task
	err := datasource.DBFromCtx(ctx).Model(&task.Task{}).
		Where("status IN ?", task.ActiveStatuses()).
		Where("log_upload_done_at IS NOT NULL AND log_upload_done_at <= ?", orphanReclaimCutoff(now)).
		Find(&tasks).Error
	if err != nil {
		return 0, err
	}
	reclaimed := 0
	for _, t := range tasks {
		if t == nil || t.Id == "" {
			continue
		}
		// 与 SQL 预筛同一把尺 ✓（`orphanIsReclaimable` 是规则的唯一定义 ✓，SQL 只是索引友好的预筛 ✓）
		if !orphanIsReclaimable(t.LogUploadDoneAt, now) {
			continue
		}
		t.Failedf("任务结果回写缺失，已按日志结束回收（释放 Agent 并发槽位）")
		if err := i.UpdateTaskStatus(ctx, &task.UpdateTaskStatusRequest{
			DescribeTaskRequest: task.DescribeTaskRequest{TaskId: t.Id},
			TaskStatus:          t.TaskStatus,
		}); err != nil {
			i.log.Error().Str("task_id", t.Id).Err(err).Msg("回收卡死运行中任务失败")
			continue
		}
		reclaimed++
		i.log.Warn().Str("task_id", t.Id).Msg("已回收卡死运行中任务")
	}
	return reclaimed, nil
}

// CheckScheduleTimeout 检查并处理调度超时的任务
// 对于Agent模式下运行超过指定秒数但未被调度的任务，标记为失败
func (i *TaskServiceImpl) CheckScheduleTimeout(ctx context.Context, timeoutSeconds int) error {
	query := datasource.DBFromCtx(ctx).Model(&task.Task{}).
		Where("status IN ?", occupyingStatuses).
		Where("scheduled_confirmed = false")

	var tasks []*task.Task
	if err := query.Find(&tasks).Error; err != nil {
		i.log.Error().Err(err).Msg("查询调度超时任务失败")
		return err
	}
	if len(tasks) == 0 {
		return nil
	}

	for _, t := range tasks {
		ttl := timeoutSeconds
		if t.ScheduledAt != nil || strings.TrimSpace(t.GetScheduledAgentId()) != "" {
			if t.ScheduledConfirmTTL > 0 {
				ttl = int(t.ScheduledConfirmTTL)
			}
		}
		if ttl <= 0 {
			ttl = 15
		}
		if t.IsCancelRequested() {
			continue
		}
		if !t.IsScheduleTimeout(ttl) {
			continue
		}
		i.log.Warn().
			Str("task_id", t.Id).
			Int("timeout_seconds", ttl).
			Msg("Confirm 超时，禁止改派")
		if err := i.reclaimOccupying(ctx, t, agent.CodeConfirmTimeout); err != nil {
			i.log.Error().Str("task_id", t.Id).Err(err).Msg("保存 Confirm 超时失败")
		}
	}
	return nil
}

// UpdateScheduleConfirmed 更新任务的调度确认状态
// 只更新 scheduled_confirmed 字段，避免覆盖任务的其他字段
func (i *TaskServiceImpl) ConfirmSchedule(ctx context.Context, taskId, agentId string) error {
	taskId = strings.TrimSpace(taskId)
	if taskId == "" {
		return exception.NewBadRequest("task_id required")
	}
	ins, err := i.DescribeTask(ctx, task.NewDescribeTaskRequest(taskId))
	if err != nil {
		return err
	}
	hop := task.DispatchHop{Hop: agent.HopConfirm, AgentID: agentId}
	if ins.Status.IsComplete() {
		hop.Code = agent.CodeAgentStaleResult
	}
	ins.AppendDispatchHop(hop)
	if err := persistStatusExtras(ctx, taskId, ins.StatusExtras); err != nil {
		i.log.Warn().Str("task_id", taskId).Err(err).Msg("Confirm 足迹落库失败")
	}
	if ins.Status.IsComplete() {
		i.log.Warn().Str("task_id", taskId).Msg(agent.CodeAgentStaleResult)
		return nil
	}
	if !ins.Status.OccupiesSlot() || ins.IsScheduleConfirmed() {
		return nil
	}
	now := time.Now()
	updates := map[string]any{
		"scheduled_confirmed": true,
		"status":              task.STATUS_RUNNING,
		"update_at":           now,
	}
	if strings.TrimSpace(agentId) != "" {
		updates["scheduled_agent"] = agentId
	}
	res := datasource.DBFromCtx(ctx).
		Model(&task.Task{}).
		Where("id = ? AND status IN ?", taskId, occupyingStatuses).
		Updates(updates)
	if res.Error != nil {
		i.log.Error().Str("task_id", taskId).Err(res.Error).Msg("ConfirmSchedule failed")
		return res.Error
	}
	if res.RowsAffected == 0 {
		return nil
	}
	ts := now.Format("2006-01-02 15:04:05")
	_ = task.AppendTaskLog(ctx, taskId, fmt.Sprintf("[SUCCESS] %s - Agent 已确认接收，开始执行脚本\n", ts))
	i.log.Info().Str("task_id", taskId).Str("agent_id", agentId).Msg("调度已确认，步骤进入运行中")
	return nil
}

func (i *TaskServiceImpl) UpdateScheduleConfirmed(ctx context.Context, taskId string, confirmed bool) error {
	err := datasource.DBFromCtx(ctx).
		Model(&task.Task{}).
		Where("id = ?", taskId).
		Update("scheduled_confirmed", confirmed).
		Error
	if err != nil {
		i.log.Error().
			Str("task_id", taskId).
			Bool("confirmed", confirmed).
			Err(err).
			Msg("更新调度确认状态失败")
		return err
	}

	i.log.Debug().
		Str("task_id", taskId).
		Bool("confirmed", confirmed).
		Msg("调度确认状态已更新")
	return nil
}

// MarkLogUploadDone Agent 上报日志上传结束指令后调用。
func (i *TaskServiceImpl) MarkLogUploadDone(ctx context.Context, taskId string) error {
	taskId = strings.TrimSpace(taskId)
	if taskId == "" {
		return exception.NewBadRequest("task_id is required")
	}
	now := time.Now()
	err := datasource.DBFromCtx(ctx).
		Model(&task.Task{}).
		Where("id = ?", taskId).
		Update("log_upload_done_at", now).Error
	if err != nil {
		i.log.Error().Str("task_id", taskId).Err(err).Msg("标记日志上传结束失败")
		return err
	}
	i.log.Info().Str("task_id", taskId).Msg("任务日志上传已标记完成")
	return nil
}
