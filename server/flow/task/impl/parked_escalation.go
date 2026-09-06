package impl

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/flow/pipeline"
	"github.com/infraboard/shipdeck/server/flow/pipeline/watch"
	"github.com/infraboard/shipdeck/server/flow/task"

	"github.com/infraboard/mcube/v2/ioc/config/datasource"
)

// EscalateParkedApproachingTimeouts 在等待/审核超时前发出一次 escalation（幂等）。
// ratio ∈ (0,1)：elapsed/limit >= ratio 时触发；默认 0.8。
func (i *TaskServiceImpl) EscalateParkedApproachingTimeouts(ctx context.Context, maxWaitSec, auditTimeoutSec, batch int, ratio float64) (int, error) {
	if batch <= 0 {
		batch = 50
	}
	if ratio <= 0 || ratio >= 1 {
		ratio = 0.8
	}
	n := 0
	w, err := i.escalateWaiting(ctx, maxWaitSec, batch, ratio)
	n += w
	if err != nil {
		return n, err
	}
	a, err := i.escalateAudit(ctx, auditTimeoutSec, batch, ratio)
	n += a
	return n, err
}

func (i *TaskServiceImpl) escalateWaiting(ctx context.Context, defaultMaxWaitSec, batch int, ratio float64) (int, error) {
	if defaultMaxWaitSec <= 0 {
		defaultMaxWaitSec = defaultMaxWaitSeconds
	}
	var tasks []*task.Task
	err := datasource.DBFromCtx(ctx).Model(&task.Task{}).
		Where("status = ?", task.STATUS_WAITING).
		Order("end_at ASC").
		Limit(batch).
		Find(&tasks).Error
	if err != nil {
		return 0, err
	}
	now := time.Now()
	n := 0
	for _, t := range tasks {
		if t == nil {
			continue
		}
		t.InitEmbeddedFields()
		if strings.TrimSpace(t.StatusExtras[task.StatusExtraEscalationAt]) != "" {
			continue
		}
		limit := defaultMaxWaitSec
		if raw := strings.TrimSpace(t.StatusExtras[task.StatusExtraMaxWaitSec]); raw != "" {
			if v, e := strconv.Atoi(raw); e == nil && v > 0 {
				limit = v
			}
		}
		if limit < 60 {
			continue // 过短不告警，避免噪声
		}
		anchor := parkedAnchorTime(t)
		if anchor == nil {
			continue
		}
		elapsed := int(now.Sub(*anchor).Seconds())
		if elapsed < 0 {
			elapsed = 0
		}
		if !task.ShouldEscalateParked(elapsed, limit, ratio) {
			continue
		}
		remaining := limit - elapsed
		if remaining < 0 {
			remaining = 0
		}
		if err := i.markParkedEscalation(ctx, t, "waiting", elapsed, limit, remaining); err != nil {
			i.log.Warn().Str("task_id", t.Id).Err(err).Msg("escalate waiting failed")
			continue
		}
		n++
	}
	return n, nil
}

func (i *TaskServiceImpl) escalateAudit(ctx context.Context, defaultAuditSec, batch int, ratio float64) (int, error) {
	var tasks []*task.Task
	err := datasource.DBFromCtx(ctx).Model(&task.Task{}).
		Where("status = ?", task.STATUS_PENDING_AUDIT).
		Order("end_at ASC").
		Limit(batch).
		Find(&tasks).Error
	if err != nil {
		return 0, err
	}
	now := time.Now()
	n := 0
	for _, t := range tasks {
		if t == nil {
			continue
		}
		t.InitEmbeddedFields()
		if strings.TrimSpace(t.StatusExtras[task.StatusExtraEscalationAt]) != "" {
			continue
		}
		limit := defaultAuditSec
		if raw := strings.TrimSpace(t.StatusExtras[task.StatusExtraAuditTimeout]); raw != "" {
			if v, e := strconv.Atoi(raw); e == nil && v > 0 {
				limit = v
			}
		}
		if limit < 60 {
			continue
		}
		anchor := t.EndAt
		if anchor == nil {
			anchor = t.UpdateAt
		}
		if anchor == nil {
			continue
		}
		elapsed := int(now.Sub(*anchor).Seconds())
		if elapsed < 0 {
			elapsed = 0
		}
		if !task.ShouldEscalateParked(elapsed, limit, ratio) {
			continue
		}
		remaining := limit - elapsed
		if remaining < 0 {
			remaining = 0
		}
		if err := i.markParkedEscalation(ctx, t, "audit", elapsed, limit, remaining); err != nil {
			i.log.Warn().Str("task_id", t.Id).Err(err).Msg("escalate audit failed")
			continue
		}
		n++
	}
	return n, nil
}

func parkedAnchorTime(t *task.Task) *time.Time {
	if t == nil {
		return nil
	}
	if raw := strings.TrimSpace(t.StatusExtras[task.StatusExtraFirstWaitingAt]); raw != "" {
		if ts, e := time.Parse(time.RFC3339Nano, raw); e == nil {
			return &ts
		}
		if ts, e := time.Parse(time.RFC3339, raw); e == nil {
			return &ts
		}
	}
	if t.EndAt != nil {
		return t.EndAt
	}
	if t.UpdateAt != nil {
		return t.UpdateAt
	}
	return t.StartAt
}

func (i *TaskServiceImpl) markParkedEscalation(ctx context.Context, t *task.Task, kind string, elapsed, limit, remaining int) error {
	now := time.Now()
	t.InitEmbeddedFields()
	progress := strings.TrimSpace(t.StatusExtras[task.StatusExtraProgress])
	if progress == "" && t.Output != nil {
		progress = strings.TrimSpace(t.Output[task.OutputKeyProgress])
	}
	msg := fmt.Sprintf("即将超时告警（%s）：已等待 %ds / 上限 %ds，剩余约 %ds", kindLabel(kind), elapsed, limit, remaining)
	t.StatusExtras[task.StatusExtraEscalationAt] = now.Format(time.RFC3339Nano)
	t.StatusExtras[task.StatusExtraEscalationKind] = kind
	t.StatusExtras[task.StatusExtraEscalationMsg] = msg
	t.UpdateAt = &now
	if err := i.SaveTask(ctx, t); err != nil {
		return err
	}
	_ = task.AppendTaskLog(ctx, t.Id, "[ESCALATION] "+msg+"\n")

	ev := pipeline.ParkedEscalationEvent{
		PipelineTaskID: t.PipelineTaskId,
		TaskID:         t.Id,
		TaskName:       t.Name,
		Namespace:      t.Namespace,
		Kind:           kind,
		ElapsedSec:     elapsed,
		LimitSec:       limit,
		RemainingSec:   remaining,
		Progress:       progress,
		Message:        msg,
	}
	if pid := strings.TrimSpace(t.PipelineTaskId); pid != "" {
		p := &pipeline.PipelineTask{}
		if err := datasource.DBFromCtx(ctx).Where("id = ?", pid).First(p).Error; err == nil {
			hint := fmt.Sprintf("步骤 %s %s", t.Name, msg)
			_ = datasource.DBFromCtx(ctx).Model(&pipeline.PipelineTask{}).Where("id = ?", pid).
				Updates(map[string]any{"message": hint, "update_at": now})
			watch.GetHub().Notify(pid)
			ev.NotifyWebhookURL = p.EffectiveNotifyWebhookURL()
		}
	}
	if pipeline.AfterParkedEscalation != nil {
		func() {
			defer func() { _ = recover() }()
			pipeline.AfterParkedEscalation(ctx, ev)
		}()
	}
	i.log.Warn().
		Str("task_id", t.Id).
		Str("kind", kind).
		Int("elapsed_sec", elapsed).
		Int("limit_sec", limit).
		Msg("parked escalation")
	return nil
}

func kindLabel(kind string) string {
	switch kind {
	case "audit":
		return "待审核"
	default:
		return "等待中"
	}
}
