package impl

import (
	"context"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/flow/agent"
	"github.com/infraboard/shipdeck/server/flow/task"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
)

func (i *TaskServiceImpl) graceSec(t *task.Task) int {
	if t != nil && t.TerminationGraceSec > 0 {
		return task.ClampTerminationGraceSec(t.TerminationGraceSec)
	}
	return task.ClampTerminationGraceSec(i.TerminationGraceSec)
}

func (i *TaskServiceImpl) slackSec() int {
	if i.CancelSlackSec > 0 {
		return i.CancelSlackSec
	}
	return task.DefaultCancelSlackSec
}

// RequestCancel 先落账。pending/queued/停泊立刻 canceled；占槽态保持并 Dispatch cancel。
func (i *TaskServiceImpl) RequestCancel(ctx context.Context, in *task.CancelTaskRequest) (*task.Task, error) {
	if in == nil || strings.TrimSpace(in.TaskId) == "" {
		return nil, exception.NewBadRequest("task_id required")
	}
	ins, err := i.DescribeTask(ctx, &task.DescribeTaskRequest{TaskId: in.TaskId, Namespace: in.Namespace})
	if err != nil {
		return nil, err
	}
	if ins.Status.IsComplete() {
		return ins, nil
	}
	reason := strings.TrimSpace(in.Reason)
	if reason == "" {
		if in.Force {
			reason = "强制取消"
		} else {
			reason = "用户取消"
		}
	}
	mode := task.NormalizeCancelMode("", in.Force)

	if !ins.Status.OccupiesSlot() {
		if err := i.finishCancelNow(ctx, ins, reason); err != nil {
			return nil, err
		}
		return i.DescribeTask(ctx, task.NewDescribeTaskRequest(ins.Id))
	}

	now := time.Now()
	already := ins.IsCancelRequested()
	if already && mode == task.CancelModeGraceful && ins.CancelMode != task.CancelModeForce {
		i.dispatchCancel(ctx, ins, ins.CancelMode, i.graceSec(ins))
		return i.DescribeTask(ctx, task.NewDescribeTaskRequest(ins.Id))
	}

	deadline := task.CancelDeadlineAt(now, mode, i.graceSec(ins), i.slackSec())
	requestedAt := now
	if ins.CancelRequestedAt != nil && !ins.CancelRequestedAt.IsZero() {
		requestedAt = *ins.CancelRequestedAt
	}
	updates := map[string]any{
		"cancel_requested_at": requestedAt,
		"cancel_mode":         mode,
		"cancel_deadline":     deadline,
		"update_at":           now,
	}
	res := datasource.DBFromCtx(ctx).Model(&task.Task{}).
		Where("id = ? AND status IN ?", ins.Id, occupyingStatuses).
		Updates(updates)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		ins, err = i.DescribeTask(ctx, task.NewDescribeTaskRequest(ins.Id))
		if err != nil {
			return nil, err
		}
		if ins.Status.IsComplete() {
			return ins, nil
		}
		if !ins.Status.OccupiesSlot() {
			if err := i.finishCancelNow(ctx, ins, reason); err != nil {
				return nil, err
			}
			return i.DescribeTask(ctx, task.NewDescribeTaskRequest(ins.Id))
		}
	}
	ins.CancelRequestedAt = &requestedAt
	ins.CancelMode = mode
	ins.CancelDeadline = &deadline
	ins.AppendDispatchHop(task.DispatchHop{
		Hop:     agent.HopCancel,
		Code:    mode,
		AgentID: ins.GetScheduledAgentId(),
	})
	_ = task.AppendTaskLog(ctx, ins.Id, now.Format("2006-01-02 15:04:05")+" - 取消已落账 mode="+mode+"\n")
	if err := persistStatusExtras(ctx, ins.Id, ins.StatusExtras); err != nil {
		i.log.Warn().Str("task_id", ins.Id).Err(err).Msg("取消足迹落库失败")
	}

	out, err := i.dispatchCancel(ctx, ins, mode, i.graceSec(ins))
	code := ""
	if err != nil {
		code = agent.CodeOf(err)
	} else {
		code = out
	}
	if mode == task.CancelModeForce && (code == agent.CodePresenceNoSession || code == agent.CodeDispatchNoSession || code == agent.CodeDispatchWriteFail || code == agent.CodeDispatchStaleNode) {
		if ferr := i.finishCancelNow(ctx, ins, reason+"（Agent 离线，账本先结）"); ferr != nil {
			i.log.Warn().Str("task_id", ins.Id).Err(ferr).Msg("离线强制取消收口失败")
		}
	}
	i.armCancelDeadline(deadline)
	return i.DescribeTask(ctx, task.NewDescribeTaskRequest(ins.Id))
}

func (i *TaskServiceImpl) finishCancelNow(ctx context.Context, ins *task.Task, reason string) error {
	if ins == nil {
		return nil
	}
	st := task.TaskStatus{}
	st.Canceledf("%s", reason)
	return i.UpdateTaskStatus(ctx, &task.UpdateTaskStatusRequest{
		DescribeTaskRequest: task.DescribeTaskRequest{TaskId: ins.Id, Namespace: ins.Namespace},
		TaskStatus:          st,
	})
}

func (i *TaskServiceImpl) dispatchCancel(ctx context.Context, ins *task.Task, mode string, graceSec int) (string, error) {
	if ins == nil {
		return "", nil
	}
	agentID := strings.TrimSpace(ins.GetScheduledAgentId())
	if agentID == "" {
		return agent.CodePresenceNoSession, nil
	}
	err := agent.GetService().CancelTask(ctx, &agent.CancelTaskRequest{
		TaskID:   ins.Id,
		AgentID:  agentID,
		Mode:     mode,
		GraceSec: graceSec,
	})
	if err != nil {
		i.log.Warn().Str("task_id", ins.Id).Str("agent_id", agentID).Err(err).Msg("取消投递失败，意图保留")
		return agent.CodeOf(err), err
	}
	return "", nil
}

func (i *TaskServiceImpl) armCancelDeadline(deadline time.Time) {
	wait := time.Until(deadline) + time.Second
	if wait < time.Second {
		wait = time.Second
	}
	time.AfterFunc(wait, func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if n, err := i.ReapCancelDeadlines(ctx, 50); err != nil {
			i.log.Warn().Err(err).Msg("ReapCancelDeadlines 定时触发失败")
		} else if n > 0 {
			i.log.Info().Int("count", n).Msg("取消截止已收口")
		}
	})
}

// ReapCancelDeadlines graceful 到期再发 force；已 force 到期则 CAS canceled。
func (i *TaskServiceImpl) ReapCancelDeadlines(ctx context.Context, batch int) (int, error) {
	if batch <= 0 {
		batch = 50
	}
	now := time.Now()
	var items []*task.Task
	err := datasource.DBFromCtx(ctx).Model(&task.Task{}).
		Where("status IN ?", occupyingStatuses).
		Where("cancel_requested_at IS NOT NULL").
		Where("cancel_deadline IS NOT NULL AND cancel_deadline <= ?", now).
		Order("cancel_deadline ASC").
		Limit(batch).
		Find(&items).Error
	if err != nil {
		return 0, err
	}
	n := 0
	for _, t := range items {
		if t == nil {
			continue
		}
		mode := task.NormalizeCancelMode(t.CancelMode, false)
		if mode != task.CancelModeForce {
			next := now.Add(time.Duration(i.slackSec()) * time.Second)
			_ = datasource.DBFromCtx(ctx).Model(&task.Task{}).Where("id = ?", t.Id).Updates(map[string]any{
				"cancel_mode":     task.CancelModeForce,
				"cancel_deadline": next,
				"update_at":       now,
			}).Error
			t.CancelMode = task.CancelModeForce
			t.CancelDeadline = &next
			_ = task.AppendTaskLog(ctx, t.Id, now.Format("2006-01-02 15:04:05")+" - 取消宽限到期，改发 force\n")
			i.dispatchCancel(ctx, t, task.CancelModeForce, 0)
			i.armCancelDeadline(next)
			n++
			continue
		}
		if err := i.finishCancelNow(ctx, t, "取消宽限已过，控制面收口"); err != nil {
			i.log.Warn().Str("task_id", t.Id).Err(err).Msg("取消截止收口失败")
			continue
		}
		n++
	}
	return n, nil
}
