package impl

import (
	"context"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/flow/agent"
	"github.com/infraboard/shipdeck/server/flow/agent/dispatch"
	"github.com/infraboard/shipdeck/server/flow/event"
	"github.com/infraboard/shipdeck/server/flow/task"

	"github.com/infraboard/mcube/v2/exception"
)

func (i *AgentServiceImpl) Kick(ctx context.Context, agentID string) error {
	agentID = strings.TrimSpace(agentID)
	if agentID == "" {
		return exception.NewBadRequest("agent_id required")
	}
	if i.Has(agentID) {
		return i.CloseConnection(ctx, agent.NewCloseConnectionRequest(agentID).SetReason("kick"))
	}
	sess, err := i.presence.Get(ctx, agentID)
	if err != nil {
		return err
	}
	if sess != nil && i.dispatcher != nil {
		out, _ := i.dispatcher.Dispatch(ctx, agentID, dispatch.Command{Kind: dispatch.KindKick})
		if out == dispatch.Acked {
			return nil
		}
	}
	if sess != nil {
		if err := i.presence.Del(ctx, agentID, sess.Epoch); err != nil {
			return err
		}
		i.recordAgentPresenceEvent(ctx, event.TypeAgentOffline, nil, agentID, "", sess.Namespace, sess.NodeID, sess.Epoch, "kick")
		return nil
	}
	return nil
}

func (i *AgentServiceImpl) Echo(ctx context.Context, agentID string) (*agent.EchoResponse, error) {
	agentID = strings.TrimSpace(agentID)
	if agentID == "" {
		return nil, exception.NewBadRequest("agent_id required")
	}
	start := time.Now()
	out, err := i.dispatcher.Dispatch(ctx, agentID, dispatch.Command{
		Kind:    dispatch.KindEcho,
		Message: agent.NewEchoMessage(),
	})
	resp := &agent.EchoResponse{
		AgentID:   agentID,
		Outcome:   out.String(),
		NodeID:    i.NodeName,
		LatencyMS: time.Since(start).Milliseconds(),
	}
	if out == dispatch.Acked {
		return resp, nil
	}
	if err != nil {
		return resp, err
	}
	switch out {
	case dispatch.NoSession:
		return resp, agent.NewError(agent.CodePresenceNoSession, "agent offline")
	case dispatch.Stale:
		return resp, agent.NewError(agent.CodeDispatchStaleNode, "stale epoch")
	case dispatch.AckTimeout:
		return resp, agent.NewError(agent.CodeDispatchAckTimeout, "echo ack timeout")
	default:
		return resp, agent.NewError(agent.CodeDispatchWriteFail, out.String())
	}
}

func (i *AgentServiceImpl) DrainAgent(ctx context.Context, agentID string, on bool) error {
	agentID = strings.TrimSpace(agentID)
	if agentID == "" {
		return exception.NewBadRequest("agent_id required")
	}
	if err := i.presence.SetDraining(ctx, agentID, on); err != nil {
		return err
	}
	mode := task.CancelModeGraceful
	grace := task.DefaultTerminationGraceSec
	if !on {
		mode = "off"
		grace = 0
	}
	msg, err := agent.NewDrainMessage(mode, grace)
	if err != nil {
		return err
	}
	out, err := i.dispatcher.Dispatch(ctx, agentID, dispatch.Command{
		Kind:    dispatch.KindDrain,
		Message: msg,
	})
	if out == dispatch.Acked || out == dispatch.AckTimeout || out == dispatch.NoSession {
		return nil
	}
	if err != nil {
		return err
	}
	return agent.NewError(agent.CodeDispatchWriteFail, out.String())
}

func (i *AgentServiceImpl) WorkspaceGC(ctx context.Context, agentID, pipelineTaskID string) error {
	agentID = strings.TrimSpace(agentID)
	pipelineTaskID = strings.TrimSpace(pipelineTaskID)
	if agentID == "" {
		return exception.NewBadRequest("agent_id required")
	}
	if pipelineTaskID == "" {
		return exception.NewBadRequest("pipeline_task_id required")
	}
	if i.dispatcher == nil {
		return exception.NewInternalServerError("dispatcher not ready")
	}
	msg, err := agent.NewWorkspaceGCMessage(pipelineTaskID)
	if err != nil {
		return err
	}
	out, err := i.dispatcher.Dispatch(ctx, agentID, dispatch.Command{
		Kind:    dispatch.KindWorkspaceGC,
		Message: msg,
	})
	if out == dispatch.Acked || out == dispatch.AckTimeout || out == dispatch.NoSession {
		// NoSession / AckTimeout：尽力而为；目录可能已不在或 Agent 短暂离线
		return nil
	}
	if err != nil {
		return err
	}
	return agent.NewError(agent.CodeDispatchWriteFail, out.String())
}

func (i *AgentServiceImpl) CachePrune(ctx context.Context, in *agent.CachePruneRequest) error {
	if in == nil {
		return exception.NewBadRequest("cache prune request required")
	}
	agentID := strings.TrimSpace(in.AgentId)
	if agentID == "" {
		return exception.NewBadRequest("agent_id required")
	}
	scope := strings.TrimSpace(strings.ToLower(in.Scope))
	if scope == "" {
		scope = "all"
	}
	switch scope {
	case "all", "buildkit", "lang":
	default:
		return exception.NewBadRequest("scope must be all|buildkit|lang")
	}
	if i.dispatcher == nil {
		return exception.NewInternalServerError("dispatcher not ready")
	}
	msg, err := agent.NewCachePruneMessage(in.Namespace, scope)
	if err != nil {
		return err
	}
	out, err := i.dispatcher.Dispatch(ctx, agentID, dispatch.Command{
		Kind:    dispatch.KindCachePrune,
		Message: msg,
	})
	if out == dispatch.Acked || out == dispatch.AckTimeout || out == dispatch.NoSession {
		return nil
	}
	if err != nil {
		return err
	}
	return agent.NewError(agent.CodeDispatchWriteFail, out.String())
}

func (i *AgentServiceImpl) PauseEnv(ctx context.Context, in *agent.PauseEnvRequest) error {
	if in == nil {
		return exception.NewBadRequest("pause request required")
	}
	ns := strings.TrimSpace(in.Namespace)
	env := strings.TrimSpace(in.Env)
	if env == "" {
		return exception.NewBadRequest("env required")
	}
	if in.Until.IsZero() {
		return exception.NewBadRequest("until required")
	}
	return i.presence.PauseEnv(ctx, ns, env, in.Until)
}

func (i *AgentServiceImpl) ResumeEnv(ctx context.Context, in *agent.ResumeEnvRequest) error {
	if in == nil {
		return exception.NewBadRequest("resume request required")
	}
	ns := strings.TrimSpace(in.Namespace)
	env := strings.TrimSpace(in.Env)
	if env == "" {
		return exception.NewBadRequest("env required")
	}
	if err := i.presence.ResumeEnv(ctx, ns, env); err != nil {
		return err
	}
	go func() {
		wctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
		defer cancel()
		_, _ = task.GetService().WakeQueued(wctx, ns, env, 8)
	}()
	return nil
}

func (i *AgentServiceImpl) RepairOccupancy(ctx context.Context, agentID string) (*agent.RepairOccupancyResult, error) {
	agentID = strings.TrimSpace(agentID)
	if agentID == "" {
		return nil, exception.NewBadRequest("agent_id required")
	}
	n, err := occupyingCount(ctx, agentID)
	if err != nil {
		return nil, err
	}
	return i.repairOccupancyTo(ctx, agentID, n)
}

func (i *AgentServiceImpl) RepairOccupancyAll(ctx context.Context) ([]*agent.RepairOccupancyResult, error) {
	counts, err := task.GetService().OccupyingCounts(ctx)
	if err != nil {
		return nil, err
	}
	// 用 session 扫描（不是 idx 集合 ✗）：`env` 为空的 agent（集群 agent ✓）不进 idx，
	// 用 LiveIDs 会**永远漏掉它** ⇒ 占槽漂移无法自愈 ✗（见 occupancyRepairPlan 注释 ✓）。
	sessions, err := i.presence.ListSessions(ctx, "")
	if err != nil {
		return nil, err
	}
	sessionIDs := make([]string, 0, len(sessions))
	for _, s := range sessions {
		if s == nil {
			continue
		}
		sessionIDs = append(sessionIDs, s.AgentID)
	}
	plan := occupancyRepairPlan(counts, sessionIDs)

	out := make([]*agent.RepairOccupancyResult, 0, len(plan))
	for id, n := range plan {
		row, err := i.repairOccupancyTo(ctx, id, n)
		if err != nil {
			i.log.Warn().Str("agent_id", id).Err(err).Msg("RepairOccupancy 失败")
			continue
		}
		out = append(out, row)
	}
	return out, nil
}
