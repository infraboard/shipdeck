package impl

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/flow/agent"
	"github.com/infraboard/shipdeck/server/flow/task"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
)

var occupyingStatuses = []task.STATUS{
	task.STATUS_SCHEDULING,
	task.STATUS_DISPATCHED,
	task.STATUS_RUNNING,
}

func dumpSet(ids []string) map[string]struct{} {
	out := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		id = strings.TrimSpace(id)
		if id != "" {
			out[id] = struct{}{}
		}
	}
	return out
}

func (i *TaskServiceImpl) occupyingByAgent(ctx context.Context, agentID string) ([]*task.Task, error) {
	agentID = strings.TrimSpace(agentID)
	if agentID == "" {
		return nil, nil
	}
	req := task.NewQueryTaskRequest()
	req.PageSize = 500
	req.SetScheduledAgentId(agentID)
	req.SetStatusIn(occupyingStatuses...)
	set, err := i.QueryTask(ctx, req)
	if err != nil {
		return nil, err
	}
	return set.Items, nil
}

// Reconcile 重连 Dump：命中则附着，不含则立刻 AGENT_EXEC_LOST。
func (i *TaskServiceImpl) Reconcile(ctx context.Context, agentID string, dump []string) error {
	return i.reconcileDump(ctx, agentID, dump, agent.CodeAgentExecLost)
}

// ReclaimDeleted 档案删除：名下占槽立刻 AGENT_DELETED，不可再附着。
func (i *TaskServiceImpl) ReclaimDeleted(ctx context.Context, agentID string) error {
	return i.reconcileDump(ctx, agentID, nil, agent.CodeAgentDeleted)
}

func (i *TaskServiceImpl) reconcileDump(ctx context.Context, agentID string, dump []string, missCode string) error {
	agentID = strings.TrimSpace(agentID)
	if agentID == "" {
		return exception.NewBadRequest("agent_id required")
	}
	items, err := i.occupyingByAgent(ctx, agentID)
	if err != nil {
		return err
	}
	hit := dumpSet(dump)
	for _, t := range items {
		if t == nil {
			continue
		}
		if _, ok := hit[t.Id]; ok {
			if err := i.attachOccupying(ctx, t, agentID); err != nil {
				i.log.Warn().Str("task_id", t.Id).Str("agent_id", agentID).Err(err).Msg("Dump 附着失败")
			}
			continue
		}
		if err := i.reclaimOccupying(ctx, t, missCode); err != nil {
			i.log.Warn().Str("task_id", t.Id).Str("agent_id", agentID).Str("code", missCode).Err(err).Msg("Dump 回收失败")
		}
	}
	i.abortDumpLeftovers(ctx, agentID, dump, occupyingIDs(items))
	return nil
}

func occupyingIDs(items []*task.Task) map[string]struct{} {
	out := make(map[string]struct{}, len(items))
	for _, t := range items {
		if t != nil && strings.TrimSpace(t.Id) != "" {
			out[t.Id] = struct{}{}
		}
	}
	return out
}

func (i *TaskServiceImpl) abortDumpLeftovers(ctx context.Context, agentID string, dump []string, occupying map[string]struct{}) {
	for _, id := range dump {
		id = strings.TrimSpace(id)
		if id == "" {
			continue
		}
		if _, ok := occupying[id]; ok {
			continue
		}
		i.abortStaleExecutor(ctx, agentID, id)
	}
}

func (i *TaskServiceImpl) abortStaleExecutor(ctx context.Context, agentID, taskID string) {
	agentID = strings.TrimSpace(agentID)
	taskID = strings.TrimSpace(taskID)
	if agentID == "" || taskID == "" {
		return
	}
	if err := agent.GetService().CancelTask(ctx, &agent.CancelTaskRequest{
		TaskID:  taskID,
		AgentID: agentID,
		Mode:    task.CancelModeForce,
	}); err != nil {
		i.log.Warn().Str("task_id", taskID).Str("agent_id", agentID).Err(err).Msg("迟到执行 ABORT 失败")
	}
}

func (i *TaskServiceImpl) attachOccupying(ctx context.Context, t *task.Task, agentID string) error {
	if t.IsCancelRequested() {
		mode := task.NormalizeCancelMode(t.CancelMode, false)
		grace := i.graceSec(t)
		i.log.Info().Str("task_id", t.Id).Str("agent_id", agentID).Str("mode", mode).Msg("Dump 命中且已取消，下发 ABORT")
		_ = task.AppendTaskLog(ctx, t.Id, time.Now().Format("2006-01-02 15:04:05")+" - Dump 命中已取消任务，下发 ABORT\n")
		if t.Status == task.STATUS_SCHEDULING || t.Status == task.STATUS_DISPATCHED {
			if err := i.ConfirmSchedule(ctx, t.Id, agentID); err != nil {
				i.log.Warn().Str("task_id", t.Id).Err(err).Msg("Dump 取消附着 Confirm 失败")
			}
		}
		t.AppendDispatchHop(task.DispatchHop{Hop: agent.HopCancel, Code: mode, AgentID: agentID})
		if err := persistStatusExtras(ctx, t.Id, t.StatusExtras); err != nil {
			i.log.Warn().Str("task_id", t.Id).Err(err).Msg("Dump 取消足迹落库失败")
		}
		_, _ = i.dispatchCancel(ctx, t, mode, grace)
		return nil
	}
	if t.Status == task.STATUS_SCHEDULING || t.Status == task.STATUS_DISPATCHED {
		if err := i.ConfirmSchedule(ctx, t.Id, agentID); err != nil {
			return err
		}
	} else {
		now := time.Now()
		_ = datasource.DBFromCtx(ctx).Model(&task.Task{}).Where("id = ?", t.Id).
			Update("update_at", now).Error
	}
	_ = task.AppendTaskLog(ctx, t.Id, time.Now().Format("2006-01-02 15:04:05")+" - 重连 Dump 命中，任务已附着\n")
	t.AppendDispatchHop(task.DispatchHop{Hop: agent.HopReattach, AgentID: agentID})
	if err := persistStatusExtras(ctx, t.Id, t.StatusExtras); err != nil {
		i.log.Warn().Str("task_id", t.Id).Err(err).Msg("附着足迹落库失败")
	}
	i.log.Info().Str("task_id", t.Id).Str("agent_id", agentID).Msg("Dump 附着")
	return nil
}

func (i *TaskServiceImpl) reclaimOccupying(ctx context.Context, t *task.Task, code string) error {
	if t.IsCancelRequested() {
		return i.finishCancelNow(ctx, t, "取消意图：执行已不在本进程")
	}
	msg := "执行已丢失"
	switch code {
	case agent.CodeAgentDeleted:
		msg = "Agent 档案已删除，占槽回收"
	case agent.CodeAgentOfflineActive:
		msg = "Agent 离线超时，占槽回收"
	case agent.CodeConfirmTimeout:
		msg = "已下发未确认且未附着"
	case agent.CodeTaskExecTimeout:
		msg = fmt.Sprintf("已确认占槽超过 timeout_second=%d 秒仍未回写终态，兜底回收释放槽位", t.TimeoutSecond)
	}
	t.AppendDispatchHop(task.DispatchHop{Hop: agent.HopReclaim, Code: code, AgentID: t.GetScheduledAgentId()})
	t.FailedCode(code, "%s", msg)
	return i.UpdateTaskStatus(ctx, &task.UpdateTaskStatusRequest{
		DescribeTaskRequest: task.DescribeTaskRequest{TaskId: t.Id},
		TaskStatus:          t.TaskStatus,
	})
}
