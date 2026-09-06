package impl

import (
	"context"
	"sort"
	"strings"

	"github.com/infraboard/shipdeck/server/flow/agent"
	"github.com/infraboard/shipdeck/server/flow/agent/presence"
	"github.com/infraboard/shipdeck/server/flow/agent_metric"
	"github.com/infraboard/shipdeck/server/flow/task"

	"github.com/infraboard/mcube/v2/exception"
)

func (i *AgentServiceImpl) Runtime(ctx context.Context, agentID string) (*agent.AgentRuntime, error) {
	agentID = strings.TrimSpace(agentID)
	if agentID == "" {
		return nil, exception.NewBadRequest("agent_id required")
	}
	ag, err := i.DescribeAgent(ctx, agent.NewDescribeAgentRequestById(agentID))
	if err != nil {
		return nil, err
	}
	return i.runtimeOf(ctx, ag)
}

func (i *AgentServiceImpl) RuntimeByEnv(ctx context.Context, namespace, env string) (*agent.EnvRuntime, error) {
	env = strings.TrimSpace(env)
	ns := strings.TrimSpace(namespace)
	if env == "" {
		return nil, exception.NewBadRequest("env required")
	}
	ids, err := i.presence.Candidates(ctx, ns, env)
	if err != nil {
		return nil, err
	}
	out := &agent.EnvRuntime{
		Namespace: ns,
		Env:       env,
		IdxCount:  len(ids),
		Agents:    []*agent.AgentRuntime{},
	}
	live := 0
	for _, id := range ids {
		rt, err := i.Runtime(ctx, id)
		if err != nil {
			if exception.IsNotFoundError(err) {
				out.GhostIDs = append(out.GhostIDs, id)
				continue
			}
			return nil, err
		}
		out.Agents = append(out.Agents, rt)
		if rt.Online {
			live++
		} else {
			out.GhostIDs = append(out.GhostIDs, id)
		}
	}
	out.LiveCount = live
	return out, nil
}

func (i *AgentServiceImpl) GatewayBoard(ctx context.Context, namespace string) (*agent.GatewayBoard, error) {
	ns := strings.TrimSpace(namespace)
	var sessions []*presence.Session
	if ns != "" {
		var err error
		sessions, err = i.presence.ListSessions(ctx, ns)
		if err != nil {
			return nil, err
		}
	}
	self := i.NodeName
	groups := map[string][]*agent.GatewayBoardAgent{}
	order := []string{}
	drainingTotal := 0
	for _, sess := range sessions {
		if sess == nil {
			continue
		}
		id := strings.TrimSpace(sess.AgentID)
		if id == "" {
			continue
		}
		nodeID := strings.TrimSpace(sess.NodeID)
		if nodeID == "" {
			nodeID = "(unknown)"
		}
		item := &agent.GatewayBoardAgent{
			AgentID:     id,
			Name:        id,
			LocalHold:   i.ConnExists(id),
			Env:         sess.Env,
			MaxRunning:  sess.MaxRunning,
			Draining:    sess.Draining,
			ConnectedAt: sess.ConnectedAt,
		}
		if ag, err := i.DescribeAgent(ctx, agent.NewDescribeAgentRequestById(id)); err == nil && ag != nil {
			item.Name = ag.Name
			item.Enabled = ag.IsEnabled()
		}
		if n, err := i.presence.Running(ctx, id); err == nil {
			item.Running = n
		}
		if item.Draining {
			drainingTotal++
		}
		if _, ok := groups[nodeID]; !ok {
			order = append(order, nodeID)
		}
		groups[nodeID] = append(groups[nodeID], item)
	}
	if _, ok := groups[self]; !ok && self != "" {
		order = append(order, self)
		groups[self] = []*agent.GatewayBoardAgent{}
	}
	sort.Strings(order)
	if self != "" {
		front := make([]string, 0, len(order))
		rest := make([]string, 0, len(order))
		for _, id := range order {
			if id == self {
				front = append(front, id)
			} else {
				rest = append(rest, id)
			}
		}
		order = append(front, rest...)
	}
	board := &agent.GatewayBoard{
		Namespace:     ns,
		SelfNodeID:    self,
		AgentCount:    0,
		DrainingCount: drainingTotal,
		Gateways:      make([]*agent.GatewayBoardNode, 0, len(order)),
	}
	for _, nodeID := range order {
		agents := groups[nodeID]
		sort.Slice(agents, func(a, b int) bool {
			if agents[a].Name != agents[b].Name {
				return agents[a].Name < agents[b].Name
			}
			return agents[a].AgentID < agents[b].AgentID
		})
		n := &agent.GatewayBoardNode{
			NodeID:          nodeID,
			IsSelf:          nodeID == self,
			ProcessDraining: nodeID == self && i.IsGatewayDraining(),
			AgentCount:      len(agents),
			Agents:          agents,
		}
		for _, ag := range agents {
			if ag.Draining {
				n.DrainingCount++
			}
			n.Running += ag.Running
		}
		board.AgentCount += n.AgentCount
		board.Gateways = append(board.Gateways, n)
	}
	board.GatewayCount = len(board.Gateways)
	return board, nil
}

func (i *AgentServiceImpl) runtimeOf(ctx context.Context, ag *agent.Agent) (*agent.AgentRuntime, error) {
	rt := &agent.AgentRuntime{
		AgentID:   ag.Id,
		Name:      ag.Name,
		Enabled:   ag.IsEnabled(),
		LocalHold: i.ConnExists(ag.Id),
	}
	sess, err := i.presence.Get(ctx, ag.Id)
	if err != nil {
		return nil, err
	}
	if sess != nil {
		rt.Online = true
		rt.Session = &agent.RuntimeSession{
			NodeID:      sess.NodeID,
			Epoch:       sess.Epoch,
			Env:         sess.Env,
			MaxRunning:  sess.MaxRunning,
			Draining:    sess.Draining,
			LeaseSec:    sess.LeaseSec,
			ConnectedAt: sess.ConnectedAt,
		}
	}
	n, err := i.presence.Running(ctx, ag.Id)
	if err != nil {
		return nil, err
	}
	rt.Running = n
	items, err := occupyingTasks(ctx, ag.Id)
	if err != nil {
		return nil, err
	}
	rt.Occupying = len(items)
	capN := agent.RuntimeOccupyingCap
	for idx, t := range items {
		if idx >= capN {
			break
		}
		rt.OccupyingTasks = append(rt.OccupyingTasks, &agent.OccupyingTask{
			ID:     t.Id,
			Name:   t.Name,
			Status: string(t.Status),
		})
	}
	if m, err := agent_metric.GetService().DescribeLatest(ctx, ag.Id); err == nil && m != nil {
		rt.Metric = snapshotMetric(m)
	}
	return rt, nil
}

func snapshotMetric(m *agent_metric.Metric) *agent.AgentMetricSnapshot {
	if m == nil {
		return nil
	}
	return &agent.AgentMetricSnapshot{
		ReportTime:             m.ReportTime,
		CPUUsagePercent:        m.CPUUsagePercent,
		CPUCores:               m.CPUCores,
		MemoryUsedMB:           m.MemoryUsedMB,
		MemoryTotalMB:          m.MemoryTotalMB,
		MemoryUsagePercent:     m.MemoryUsagePercent,
		DiskUsedGB:             m.DiskUsedGB,
		DiskTotalGB:            m.DiskTotalGB,
		DiskUsagePercent:       m.DiskUsagePercent,
		LoadAverage1:           m.LoadAverage1,
		LoadAverage5:           m.LoadAverage5,
		LoadAverage15:          m.LoadAverage15,
		ProcessCount:           m.ProcessCount,
		InodeUsagePercent:      m.InodeUsagePercent,
		FileHandleUsagePercent: m.FileHandleUsagePercent,
		RunningTasks:           m.RunningTasks,
		GoroutineCount:         m.GoroutineCount,
	}
}

func occupyingTasks(ctx context.Context, agentID string) ([]*task.Task, error) {
	req := task.NewQueryTaskRequest()
	req.PageSize = uint64(agent.RuntimeOccupyingCap)
	req.SetScheduledAgentId(agentID)
	req.SetStatusIn(task.STATUS_SCHEDULING, task.STATUS_DISPATCHED, task.STATUS_RUNNING)
	set, err := task.GetService().QueryTask(ctx, req)
	if err != nil {
		return nil, err
	}
	return set.Items, nil
}

func occupyingCount(ctx context.Context, agentID string) (int, error) {
	req := task.NewQueryTaskRequest()
	req.PageSize = 1
	req.SetScheduledAgentId(agentID)
	req.SetStatusIn(task.STATUS_SCHEDULING, task.STATUS_DISPATCHED, task.STATUS_RUNNING)
	set, err := task.GetService().QueryTask(ctx, req)
	if err != nil {
		return 0, err
	}
	return int(set.Total), nil
}

func (i *AgentServiceImpl) repairOccupancyTo(ctx context.Context, agentID string, n int) (*agent.RepairOccupancyResult, error) {
	before, err := i.presence.Running(ctx, agentID)
	if err != nil {
		return nil, err
	}
	after, err := i.presence.RepairOccupancy(ctx, agentID, n)
	if err != nil {
		return nil, err
	}
	return &agent.RepairOccupancyResult{
		AgentID:   agentID,
		Before:    before,
		After:     after,
		Occupying: n,
	}, nil
}
