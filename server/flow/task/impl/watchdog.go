package impl

import (
	"context"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/flow/agent"
	"github.com/infraboard/shipdeck/server/flow/agent/presence"
	"github.com/infraboard/shipdeck/server/flow/task"

	"github.com/infraboard/mcube/v2/ioc/config/datasource"
)

// CheckExecutionTimeout 已确认运行中任务超过 TimeoutSecond 则标失败并推进流水线。
func (i *TaskServiceImpl) CheckExecutionTimeout(ctx context.Context) (int, error) {
	var tasks []*task.Task
	err := datasource.DBFromCtx(ctx).Model(&task.Task{}).
		Where("status = ?", task.STATUS_RUNNING).
		Where("scheduled_confirmed = ?", true).
		Where("start_at IS NOT NULL").
		Where("timeout_second > 0").
		Find(&tasks).Error
	if err != nil {
		return 0, err
	}
	n := 0
	now := time.Now()
	for _, t := range tasks {
		if t == nil || t.StartAt == nil || t.TimeoutSecond <= 0 {
			continue
		}
		if t.IsCancelRequested() {
			continue
		}
		deadline := t.StartAt.Add(time.Duration(t.TimeoutSecond) * time.Second)
		if now.Before(deadline) {
			continue
		}
		t.Failedf("任务执行超时（超过 %d 秒）", t.TimeoutSecond)
		if err := i.UpdateTaskStatus(ctx, &task.UpdateTaskStatusRequest{
			DescribeTaskRequest: task.DescribeTaskRequest{TaskId: t.Id},
			TaskStatus:          t.TaskStatus,
		}); err != nil {
			i.log.Error().Str("task_id", t.Id).Err(err).Msg("execution timeout update failed")
			continue
		}
		n++
	}
	return n, nil
}

// ReconcileOfflineAgentTasks 无 session 且超过 grace 的占槽任务 → AGENT_OFFLINE_ACTIVE。
// Presence 不可用时冻结，不得屠宰。已重连走 Dump，不在这里 EXEC_LOST。
func (i *TaskServiceImpl) ReconcileOfflineAgentTasks(ctx context.Context, graceSeconds int) (int, error) {
	if graceSeconds <= 0 {
		graceSeconds = 120
	}
	pres := presence.GetService()
	if err := pres.Healthy(ctx); err != nil {
		i.log.Warn().Err(err).Msg("Presence 不可用，冻结离线回收")
		return 0, nil
	}
	var tasks []*task.Task
	err := datasource.DBFromCtx(ctx).Model(&task.Task{}).
		Where("status IN ?", occupyingStatuses).
		Where("scheduled_agent IS NOT NULL AND scheduled_agent <> ''").
		Find(&tasks).Error
	if err != nil {
		return 0, err
	}
	n := 0
	now := time.Now()
	grace := time.Duration(graceSeconds) * time.Second
	seen := map[string]*time.Time{}
	for _, t := range tasks {
		if t == nil {
			continue
		}
		agentID := strings.TrimSpace(t.GetScheduledAgentId())
		if agentID == "" {
			continue
		}
		since, ok := seen[agentID]
		if !ok {
			st, err := pres.AbsentSince(ctx, agentID)
			if err != nil {
				if agent.CodeOf(err) == agent.CodePresenceUnavailable {
					i.log.Warn().Err(err).Str("agent_id", agentID).Msg("Presence 不可用，跳过该 Agent 离线回收")
					seen[agentID] = nil
					continue
				}
				i.log.Warn().Err(err).Str("agent_id", agentID).Msg("查询离线时钟失败")
				continue
			}
			since = st
			seen[agentID] = st
		}
		if since == nil {
			continue
		}
		if now.Sub(*since) < grace {
			continue
		}
		if t.IsCancelRequested() {
			continue
		}
		if err := i.reclaimOccupying(ctx, t, agent.CodeAgentOfflineActive); err != nil {
			continue
		}
		n++
	}
	return n, nil
}
