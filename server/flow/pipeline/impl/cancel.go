package impl

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/flow/pipeline"
	"github.com/infraboard/shipdeck/server/flow/task"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
)

// CancelPipeline 先把流水线标 canceled 阻止 Advance；未开工步骤立刻 canceled，占槽步骤只落账再尽力下发。
func (i *PipelineServiceImpl) CancelPipeline(ctx context.Context, in *pipeline.CancelPipelineRequest) (*pipeline.PipelineTask, error) {
	if in == nil || strings.TrimSpace(in.PipelineTaskId) == "" {
		return nil, exception.NewBadRequest("pipeline_task_id required")
	}
	p, err := i.loadPipelineWithTasks(ctx, in.PipelineTaskId, in.Namespace)
	if err != nil {
		return nil, err
	}
	if p.IsComplete() {
		return p, nil
	}
	reason := strings.TrimSpace(in.Reason)
	if reason == "" {
		if in.Force {
			reason = "流水线强制取消"
		} else {
			reason = "用户取消"
		}
	}
	if err := i.stopPipelineTasks(ctx, p, reason, in.Force, false, false); err != nil {
		return nil, err
	}
	return i.loadPipelineWithTasks(ctx, p.Id, in.Namespace)
}

func (i *PipelineServiceImpl) stopPipelineTasks(ctx context.Context, p *pipeline.PipelineTask, reason string, force bool, fail bool, skipKick bool) error {
	if p == nil {
		return nil
	}
	if fail {
		p.MarkedFailed("%s", reason)
	} else {
		p.MarkedCanceled("%s", reason)
	}
	// 终态清空准入态（含 materializing）
	st := pipeline.NormalizeAdmissionState(p.AdmissionState)
	if st == pipeline.ADMISSION_STATE_ACQUIRED ||
		st == pipeline.ADMISSION_STATE_WAITING ||
		st == pipeline.ADMISSION_STATE_MATERIALIZING {
		p.AdmissionState = pipeline.ADMISSION_STATE_NONE
	}
	if err := i.SavePipeline(ctx, p); err != nil {
		return err
	}
	pipeline.TriggerWorkspaceGC(ctx, p)
	for _, t := range p.Tasks {
		if t == nil || t.Status.IsComplete() {
			continue
		}
		if _, err := task.GetService().RequestCancel(ctx, &task.CancelTaskRequest{
			TaskId:    t.Id,
			Namespace: t.Namespace,
			Reason:    reason,
			Force:     force,
		}); err != nil && i.log != nil {
			i.log.Warn().Err(err).Str("task_id", t.Id).Msg("RequestCancel 失败，意图可能未送达 Agent")
		}
	}
	p.CurrentAuditTaskIds = []string{}
	if !skipKick {
		if key := strings.TrimSpace(p.AdmissionKey); key != "" {
			i.KickAdmissionWait(ctx, key)
		}
	}
	return nil
}

// FailTimedOutPipelines 扫描 TimeoutSecond>0 且已到期的非终态流水线，标 failed 并取消未完成步骤。
func (i *PipelineServiceImpl) FailTimedOutPipelines(ctx context.Context, batch int) (int, error) {
	if batch <= 0 {
		batch = 50
	}
	var rows []pipeline.PipelineTask
	err := datasource.DBFromCtx(ctx).Model(&pipeline.PipelineTask{}).
		Where("status IN ? AND timeout_second > 0", []pipeline.STATUS{pipeline.STATUS_PENDDING, pipeline.STATUS_RUNNING}).
		Where("admission_state IS NULL OR admission_state = '' OR admission_state <> ?", pipeline.ADMISSION_STATE_WAITING).
		Order("start_at ASC").
		Limit(batch).
		Find(&rows).Error
	if err != nil {
		return 0, err
	}
	now := time.Now()
	n := 0
	for idx := range rows {
		row := &rows[idx]
		row.InitEmbeddedFields()
		if !pipeline.DeadlineExceeded(row, now) {
			continue
		}
		p, err := i.loadPipelineWithTasks(ctx, row.Id, "")
		if err != nil {
			if i.log != nil {
				i.log.Warn().Err(err).Str("pipeline_task_id", row.Id).Msg("timeout load pipeline failed")
			}
			continue
		}
		if p.IsComplete() {
			continue
		}
		reason := fmt.Sprintf("%s: 流水线超过 %d 秒未结束", pipeline.CodePipelineTimeout, p.TimeoutSecond)
		if err := i.stopPipelineTasks(ctx, p, reason, false, true, false); err != nil {
			if i.log != nil {
				i.log.Warn().Err(err).Str("pipeline_task_id", p.Id).Msg("timeout fail pipeline failed")
			}
			continue
		}
		n++
	}
	return n, nil
}

// EscalateApproachingTimeouts 整单超时前按 ratio 告警一次（Message + webhook），幂等。
func (i *PipelineServiceImpl) EscalateApproachingTimeouts(ctx context.Context, batch int, ratio float64) (int, error) {
	if batch <= 0 {
		batch = 50
	}
	if ratio <= 0 || ratio >= 1 {
		ratio = 0.8
	}
	var rows []pipeline.PipelineTask
	err := datasource.DBFromCtx(ctx).Model(&pipeline.PipelineTask{}).
		Where("status IN ? AND timeout_second >= 60 AND escalation_at IS NULL", []pipeline.STATUS{pipeline.STATUS_PENDDING, pipeline.STATUS_RUNNING}).
		Order("start_at ASC").
		Limit(batch).
		Find(&rows).Error
	if err != nil {
		return 0, err
	}
	now := time.Now()
	n := 0
	for idx := range rows {
		row := &rows[idx]
		row.InitEmbeddedFields()
		if !pipeline.ShouldEscalateTimeout(row, now, ratio) {
			continue
		}
		p, err := i.loadPipelineWithTasks(ctx, row.Id, "")
		if err != nil {
			if i.log != nil {
				i.log.Warn().Err(err).Str("pipeline_task_id", row.Id).Msg("timeout escalate load failed")
			}
			continue
		}
		if p.IsComplete() || !pipeline.ShouldEscalateTimeout(p, now, ratio) {
			continue
		}
		elapsed := int(now.Sub(p.StartAt).Seconds())
		if elapsed < 0 {
			elapsed = 0
		}
		limit := int(p.TimeoutSecond)
		remaining := limit - elapsed
		if remaining < 0 {
			remaining = 0
		}
		msg := fmt.Sprintf("即将超时告警（整单）：已运行 %ds / 上限 %ds，剩余约 %ds", elapsed, limit, remaining)
		stamp := now
		p.EscalationAt = &stamp
		p.Message = msg
		if err := i.SavePipeline(ctx, p); err != nil {
			if i.log != nil {
				i.log.Warn().Err(err).Str("pipeline_task_id", p.Id).Msg("timeout escalate save failed")
			}
			continue
		}
		if pipeline.AfterParkedEscalation != nil {
			func() {
				defer func() { _ = recover() }()
				pipeline.AfterParkedEscalation(ctx, pipeline.ParkedEscalationEvent{
					PipelineTaskID:   p.Id,
					Namespace:        p.Namespace,
					Kind:             "pipeline",
					ElapsedSec:       elapsed,
					LimitSec:         limit,
					RemainingSec:     remaining,
					Message:          msg,
					NotifyWebhookURL: p.EffectiveNotifyWebhookURL(),
				})
			}()
		}
		n++
	}
	return n, nil
}
func (i *PipelineServiceImpl) ReconcileStuckPipelines(ctx context.Context, batch int) (int, error) {
	if batch <= 0 {
		batch = 50
	}
	var ids []string
	err := datasource.DBFromCtx(ctx).Model(&pipeline.PipelineTask{}).
		Where("status IN ?", []pipeline.STATUS{pipeline.STATUS_PENDDING, pipeline.STATUS_RUNNING}).
		Where("admission_state IS NULL OR admission_state = '' OR admission_state NOT IN ?", []pipeline.ADMISSION_STATE{
			pipeline.ADMISSION_STATE_WAITING,
			pipeline.ADMISSION_STATE_MATERIALIZING,
		}).
		Order("start_at ASC").
		Limit(batch).
		Pluck("id", &ids).Error
	if err != nil {
		return 0, err
	}
	reconciled := 0
	for _, id := range ids {
		p, err := i.loadPipelineWithTasks(ctx, id, "")
		if err != nil {
			i.log.Warn().Err(err).Str("pipeline_task_id", id).Msg("reconcile load pipeline failed")
			continue
		}
		if p.IsComplete() {
			continue
		}
		st := pipeline.NormalizeAdmissionState(p.AdmissionState)
		if st == pipeline.ADMISSION_STATE_WAITING || st == pipeline.ADMISSION_STATE_MATERIALIZING {
			continue
		}
		// 无子任务：禁止 Advance（含 acquired/running 崩溃半成品，防空 DAG 假成功）
		if len(p.Tasks) == 0 {
			continue
		}
		hasRunning := false
		for _, t := range p.Tasks {
			if t != nil && t.Status.IsActive() {
				hasRunning = true
				break
			}
		}
		if hasRunning {
			continue
		}
		if err := i.orch.Advance(ctx, p); err != nil {
			i.log.Warn().Err(err).Str("pipeline_task_id", id).Msg("reconcile advance failed")
			continue
		}
		reconciled++
	}
	return reconciled, nil
}
