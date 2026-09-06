package impl

import (
	"context"
	"testing"

	"github.com/infraboard/shipdeck/server/flow/agent"
	"github.com/infraboard/shipdeck/server/flow/agent/presence"
	"github.com/infraboard/shipdeck/server/flow/task"
)

func TestTryOccupyStillTryIncrWhenSpecified(t *testing.T) {
	st := testPresence(t)
	ctx := context.Background()
	_, err := st.Put(ctx, &presence.Session{
		AgentID: "a1", Namespace: "ns", NodeID: "gw", Env: "dev", Indexed: true, MaxRunning: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	i := &AgentServiceImpl{presence: st, log: testAgentLog()}
	tk := task.NewTask(task.NewTaskSpec())
	tk.ScheduleAgent = "a1"
	ag := &agent.Agent{Id: "a1", CreateAgentRequest: agent.CreateAgentRequest{Name: "n1"}}
	picked, err := i.tryOccupy(ctx, tk, ag)
	if err != nil || picked == nil {
		t.Fatalf("first occupy: %v", err)
	}
	if tk.GetScheduledAgentId() != "a1" {
		t.Fatal("scheduled_agent")
	}
	_, err = i.tryOccupy(ctx, tk, ag)
	if agent.CodeOf(err) != agent.CodeScheduleOccupancyFull {
		t.Fatalf("specified agent must TryIncr, want OCCUPANCY_FULL got %v", err)
	}
	n, err := st.Running(ctx, "a1")
	if err != nil || n != 1 {
		t.Fatalf("running=%d err=%v", n, err)
	}
}

func TestTryOccupyNoSession(t *testing.T) {
	st := testPresence(t)
	i := &AgentServiceImpl{presence: st, log: testAgentLog()}
	tk := task.NewTask(task.NewTaskSpec())
	ag := &agent.Agent{Id: "missing"}
	_, err := i.tryOccupy(context.Background(), tk, ag)
	if agent.CodeOf(err) != agent.CodePresenceNoSession {
		t.Fatalf("want PRESENCE_NO_SESSION, got %v", err)
	}
}

func TestTryOccupyDraining(t *testing.T) {
	st := testPresence(t)
	ctx := context.Background()
	_, err := st.Put(ctx, &presence.Session{
		AgentID: "a1", Namespace: "ns", NodeID: "gw", Env: "dev", Indexed: true, MaxRunning: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := st.SetDraining(ctx, "a1", true); err != nil {
		t.Fatal(err)
	}
	i := &AgentServiceImpl{presence: st, log: testAgentLog()}
	tk := task.NewTask(task.NewTaskSpec())
	ag := &agent.Agent{Id: "a1"}
	_, err = i.tryOccupy(ctx, tk, ag)
	if agent.CodeOf(err) != agent.CodeAgentDraining {
		t.Fatalf("want AGENT_DRAINING, got %v", err)
	}
}
