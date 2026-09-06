package impl

import (
	"context"
	"testing"

	"github.com/infraboard/shipdeck/server/flow/agent"
	"github.com/infraboard/shipdeck/server/flow/agent/presence"
)

func enabledAgent(id, name string) *agent.Agent {
	on := true
	return &agent.Agent{
		Id: id,
		CreateAgentRequest: agent.CreateAgentRequest{
			Name:    name,
			Enabled: &on,
		},
	}
}

func TestExplainOneOccupancyFull(t *testing.T) {
	st := testPresence(t)
	ctx := context.Background()
	if _, err := st.Put(ctx, &presence.Session{
		AgentID: "a1", Namespace: "ns", NodeID: "gw", Env: "dev", Indexed: true, MaxRunning: 1,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := st.TryIncrRunning(ctx, "a1"); err != nil {
		t.Fatal(err)
	}
	row := explainOne(ctx, st, enabledAgent("a1", "n1"), "a1")
	if row.Code != agent.CodeScheduleOccupancyFull {
		t.Fatalf("want OCCUPANCY_FULL, got %s", row.Code)
	}
	if row.Reason != "槽满" {
		t.Fatalf("reason=%s", row.Reason)
	}
	if row.Running != 1 || row.MaxRunning != 1 {
		t.Fatalf("running=%d max=%d", row.Running, row.MaxRunning)
	}
}

func TestExplainOneDoesNotOccupy(t *testing.T) {
	st := testPresence(t)
	ctx := context.Background()
	if _, err := st.Put(ctx, &presence.Session{
		AgentID: "a1", Namespace: "ns", NodeID: "gw", Env: "dev", Indexed: true, MaxRunning: 1,
	}); err != nil {
		t.Fatal(err)
	}
	row := explainOne(ctx, st, enabledAgent("a1", "n1"), "a1")
	if row.Code != agent.ExplainOK {
		t.Fatalf("want ok, got %s", row.Code)
	}
	n, err := st.Running(ctx, "a1")
	if err != nil || n != 0 {
		t.Fatalf("Explain must not TryIncr, running=%d err=%v", n, err)
	}
}

func TestFinishExplainOccupancyFull(t *testing.T) {
	out := &agent.ExplainResult{Agents: []*agent.ExplainAgent{
		{AgentID: "a1", Code: agent.CodeScheduleOccupancyFull, Reason: "槽满"},
		{AgentID: "a2", Code: agent.CodeScheduleOccupancyFull, Reason: "槽满"},
	}}
	finishExplain(out)
	if out.Code != agent.CodeScheduleOccupancyFull {
		t.Fatalf("want OCCUPANCY_FULL, got %s", out.Code)
	}
	if out.Selected != "" {
		t.Fatal("must not select when all full")
	}
	if out.Filters["full"] != 2 {
		t.Fatalf("filters.full=%d", out.Filters["full"])
	}
}

func TestFinishExplainPicksIdle(t *testing.T) {
	out := &agent.ExplainResult{Agents: []*agent.ExplainAgent{
		{AgentID: "a1", Code: agent.CodeScheduleOccupancyFull, Reason: "槽满"},
		{AgentID: "a2", Code: agent.ExplainOK, Reason: "可调度"},
	}}
	finishExplain(out)
	if out.Code != agent.ExplainOK || out.Selected != "a2" {
		t.Fatalf("code=%s selected=%s", out.Code, out.Selected)
	}
}
