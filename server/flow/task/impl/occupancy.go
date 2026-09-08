package impl

import (
	"context"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/flow/agent/presence"
	"github.com/infraboard/shipdeck/server/flow/task"

	"github.com/infraboard/mcube/v2/ioc/config/datasource"
)

func (i *TaskServiceImpl) ClaimScheduling(ctx context.Context, taskID string) (bool, error) {
	taskID = strings.TrimSpace(taskID)
	if taskID == "" {
		return false, nil
	}
	now := time.Now()
	res := datasource.DBFromCtx(ctx).Model(&task.Task{}).
		Where("id = ? AND status IN ?", taskID, []task.STATUS{task.STATUS_QUEUED, task.STATUS_PENDDING}).
		Where("cancel_requested_at IS NULL").
		Updates(map[string]any{"status": task.STATUS_SCHEDULING, "update_at": now})
	if res.Error != nil {
		return false, res.Error
	}
	return res.RowsAffected == 1, nil
}

func (i *TaskServiceImpl) RevertSchedulingToQueued(ctx context.Context, taskID string) error {
	taskID = strings.TrimSpace(taskID)
	if taskID == "" {
		return nil
	}
	return datasource.DBFromCtx(ctx).Model(&task.Task{}).
		Where("id = ? AND status = ?", taskID, task.STATUS_SCHEDULING).
		Updates(map[string]any{"status": task.STATUS_QUEUED, "update_at": time.Now()}).Error
}

func (i *TaskServiceImpl) OccupyingCounts(ctx context.Context) (map[string]int, error) {
	type row struct {
		AgentID string `gorm:"column:scheduled_agent"`
		N       int64  `gorm:"column:n"`
	}
	var rows []row
	err := datasource.DBFromCtx(ctx).Model(&task.Task{}).
		Select("scheduled_agent, COUNT(*) AS n").
		Where("status IN ?", occupyingStatuses).
		Where("scheduled_agent IS NOT NULL AND scheduled_agent <> ''").
		Group("scheduled_agent").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	out := make(map[string]int, len(rows))
	for _, r := range rows {
		id := strings.TrimSpace(r.AgentID)
		if id == "" {
			continue
		}
		out[id] = int(r.N)
	}
	return out, nil
}

func (i *TaskServiceImpl) taskRowExists(ctx context.Context, taskID string) (bool, error) {
	taskID = strings.TrimSpace(taskID)
	if taskID == "" {
		return false, nil
	}
	var n int64
	err := datasource.DBFromCtx(ctx).Model(&task.Task{}).Where("id = ?", taskID).Count(&n).Error
	return n > 0, err
}

func (i *TaskServiceImpl) releaseOccupancy(ctx context.Context, t *task.Task, from, to task.STATUS) {
	if t == nil || !from.OccupiesSlot() || to.OccupiesSlot() {
		return
	}
	agentID := strings.TrimSpace(t.GetScheduledAgentId())
	if agentID == "" {
		return
	}
	pres := presence.GetService()
	if err := pres.DecrRunning(ctx, agentID); err != nil {
		i.log.Warn().Str("agent_id", agentID).Str("from", string(from)).Str("to", string(to)).Err(err).Msg("还槽失败")
	}
	if strings.EqualFold(strings.TrimSpace(t.Extras["cross_ns_platform_schedule"]), "true") {
		if err := pres.DecrPlatformQuota(ctx, strings.TrimSpace(t.Namespace)); err != nil {
			i.log.Warn().Str("namespace", t.Namespace).Err(err).Msg("还平台配额失败")
		}
	}
	ns := strings.TrimSpace(t.Namespace)
	ev := strings.TrimSpace(t.EnvName())
	if ns == "" || ev == "" {
		if sess, err := pres.Get(ctx, agentID); err == nil && sess != nil {
			if ns == "" {
				ns = sess.Namespace
			}
			if ev == "" {
				ev = sess.Env
			}
		}
	}
	i.KickWakeQueued(ns, ev, 1)
}
