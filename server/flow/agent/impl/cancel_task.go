package impl

import (
	"context"
	"strings"

	"github.com/infraboard/shipdeck/server/flow/agent"
	"github.com/infraboard/shipdeck/server/flow/agent/dispatch"
	"github.com/infraboard/shipdeck/server/flow/task"

	"github.com/google/uuid"
	"github.com/infraboard/mcube/v2/exception"
)

// CancelTask 向持有连接的 Agent 下发取消；跨副本走 cmd.{id}，禁止广播。
// ack_timeout 视为 maybe-delivered，意图由 L5 保留。
func (i *AgentServiceImpl) CancelTask(ctx context.Context, in *agent.CancelTaskRequest) error {
	if in == nil {
		return exception.NewBadRequest("cancel request required")
	}
	taskID := strings.TrimSpace(in.TaskID)
	agentID := strings.TrimSpace(in.AgentID)
	if taskID == "" {
		return exception.NewBadRequest("task_id required")
	}
	if agentID == "" {
		return agent.NewError(agent.CodePresenceNoSession, "no scheduled agent")
	}
	mode := task.NormalizeCancelMode(in.Mode, false)
	grace := in.GraceSec
	if mode == task.CancelModeGraceful && grace <= 0 {
		grace = task.DefaultTerminationGraceSec
	}
	msg, err := agent.NewTaskCancelMessage(uuid.New().String(), &agent.TaskCancelRequestMessage{
		TaskId:   taskID,
		Mode:     mode,
		GraceSec: grace,
	})
	if err != nil {
		return err
	}
	out, err := i.dispatcher.Dispatch(ctx, agentID, dispatch.Command{
		Kind:    dispatch.KindCancel,
		Message: msg,
	})
	if out == dispatch.AckTimeout {
		i.log.Warn().Str("task_id", taskID).Str("agent_id", agentID).Msg("取消投递 ACK 超时，按 maybe-delivered")
		return nil
	}
	if out == dispatch.Acked {
		return nil
	}
	if err != nil {
		return err
	}
	switch out {
	case dispatch.NoSession:
		return agent.NewError(agent.CodePresenceNoSession, "agent offline")
	case dispatch.Stale:
		return agent.NewError(agent.CodeDispatchStaleNode, "stale epoch")
	case dispatch.WriteFail:
		return agent.NewError(agent.CodeDispatchWriteFail, "cancel write failed")
	default:
		return agent.NewError(agent.CodeDispatchWriteFail, out.String())
	}
}
