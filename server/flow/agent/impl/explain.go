package impl

import (
	"context"
	"strings"

	"github.com/infraboard/shipdeck/server/flow/agent"
	"github.com/infraboard/shipdeck/server/flow/agent/presence"
	"github.com/infraboard/shipdeck/server/flow/task"

	"github.com/infraboard/mcube/v2/exception"
)

func (i *AgentServiceImpl) Explain(ctx context.Context, in *agent.ExplainRequest) (*agent.ExplainResult, error) {
	if in == nil {
		return nil, exception.NewBadRequest("explain request required")
	}
	env := strings.TrimSpace(in.Env)
	ns := strings.TrimSpace(in.Namespace)
	if env == "" {
		return nil, exception.NewBadRequest("env required")
	}
	out := &agent.ExplainResult{
		Env:       env,
		Namespace: ns,
		Algorithm: "rr",
		Agents:    []*agent.ExplainAgent{},
		Filters:   map[string]int{},
	}
	if err := envPausedErr(ctx, i.presence, ns, env); err != nil {
		out.Code = agent.CodeEnvPaused
		return out, nil
	}
	ids, err := i.presence.Candidates(ctx, ns, env)
	if err != nil {
		return nil, err
	}
	out.CandidateCount = len(ids)
	probe := &task.Task{}
	probe.Namespace = ns
	probe.AgentLable = map[string]string{"env_name": env}
	if feature := strings.TrimSpace(in.Feature); feature != "" {
		probe.AgentLable["feature"] = feature
	}
	inventory, err := i.loadInventory(ctx, probe, ns, env, ids)
	if err != nil {
		return nil, err
	}
	if len(ids) == 0 {
		if set, qerr := i.QueryAgent(ctx, agent.NewQueryAgentRequest().SetEnabled(true).SetEnvName(env)); qerr == nil && set.Total == 0 {
			out.Code = agent.CodeScheduleNoCandidate
		} else {
			out.Code = agent.CodePresenceNoSession
		}
		return out, nil
	}

	order := rrOrder(ctx, ids)
	for _, id := range order {
		out.Agents = append(out.Agents, explainOne(ctx, i.presence, inventory[id], id))
	}
	finishExplain(out)
	return out, nil
}

func finishExplain(out *agent.ExplainResult) {
	if out == nil {
		return
	}
	if out.Filters == nil {
		out.Filters = map[string]int{}
	}
	out.Selected = ""
	for _, row := range out.Agents {
		if row == nil {
			continue
		}
		if row.Code != agent.ExplainOK {
			out.Filters[filterKey(row.Code)]++
			continue
		}
		if out.Selected == "" {
			out.Selected = row.AgentID
		}
	}
	if out.Selected != "" {
		out.Code = agent.ExplainOK
		return
	}
	if out.Filters["full"] > 0 {
		out.Code = agent.CodeScheduleOccupancyFull
	} else if out.Filters["no_session"] > 0 {
		out.Code = agent.CodePresenceNoSession
	} else if out.Filters["disabled"] == len(out.Agents) {
		out.Code = agent.CodeInvDisabled
	} else if out.Filters["draining"] == len(out.Agents) {
		out.Code = agent.CodeAgentDraining
	} else {
		out.Code = agent.CodeScheduleNoCandidate
	}
}

func filterKey(code string) string {
	switch code {
	case agent.CodeScheduleOccupancyFull:
		return "full"
	case agent.CodePresenceNoSession:
		return "no_session"
	case agent.CodeInvDisabled:
		return "disabled"
	case agent.CodeAgentDraining:
		return "draining"
	default:
		return strings.ToLower(code)
	}
}

func explainOne(ctx context.Context, pres presence.Presence, ag *agent.Agent, id string) *agent.ExplainAgent {
	row := &agent.ExplainAgent{AgentID: id}
	if ag != nil {
		row.Name = ag.Name
		row.Enabled = ag.IsEnabled()
	}
	if pres == nil {
		row.Code = agent.CodePresenceUnavailable
		row.Reason = "Presence 未注入"
		return row
	}
	sess, err := pres.Get(ctx, id)
	if err != nil {
		row.Code = agent.CodeOf(err)
		if row.Code == "" {
			row.Code = agent.CodePresenceUnavailable
		}
		row.Reason = err.Error()
		return row
	}
	if sess == nil {
		row.Code = agent.CodePresenceNoSession
		row.Reason = "无会话"
		return row
	}
	row.HasSession = true
	row.Draining = sess.Draining
	row.MaxRunning = sess.MaxRunning
	n, rerr := pres.Running(ctx, id)
	if rerr != nil {
		row.Code = agent.CodeOf(rerr)
		if row.Code == "" {
			row.Code = agent.CodePresenceUnavailable
		}
		row.Reason = rerr.Error()
		return row
	}
	row.Running = n
	switch {
	case ag == nil:
		row.Code = agent.CodeInvNotFound
		row.Reason = "档案不匹配"
	case !ag.IsEnabled():
		row.Code = agent.CodeInvDisabled
		row.Reason = "已停用"
	case sess.Draining:
		row.Code = agent.CodeAgentDraining
		row.Reason = "排空中"
	case sess.MaxRunning != 0 && n >= sess.MaxRunning:
		row.Code = agent.CodeScheduleOccupancyFull
		row.Reason = "槽满"
	default:
		row.Code = agent.ExplainOK
		row.Reason = "可调度"
	}
	return row
}
