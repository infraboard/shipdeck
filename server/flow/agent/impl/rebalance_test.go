package impl

import (
	"context"
	"testing"
	"time"

	"github.com/infraboard/shipdeck/server/flow/agent"
	"github.com/infraboard/shipdeck/server/flow/agent/presence"
	"github.com/infraboard/shipdeck/server/flow/task"

	"github.com/infraboard/mcube/v2/ioc/config/datasource"
)

func TestPickRebalanceSourceFattestAndSkipDraining(t *testing.T) {
	board := &agent.GatewayBoard{
		Gateways: []*agent.GatewayBoardNode{
			{NodeID: "gw-a", Agents: []*agent.GatewayBoardAgent{{AgentID: "a1"}, {AgentID: "a2"}}},
			{NodeID: "gw-b", Agents: []*agent.GatewayBoardAgent{{AgentID: "b1"}}},
			{NodeID: "gw-c", ProcessDraining: true, Agents: []*agent.GatewayBoardAgent{{AgentID: "c1"}, {AgentID: "c2"}, {AgentID: "c3"}}},
		},
	}
	got := pickRebalanceSource(board, "")
	if got == nil || got.NodeID != "gw-a" {
		t.Fatalf("want gw-a, got %+v", got)
	}
	if pickRebalanceSource(board, "gw-c") != nil {
		t.Fatal("draining node must not be rebalance source")
	}
	got = pickRebalanceSource(board, "gw-b")
	if got == nil || got.NodeID != "gw-b" {
		t.Fatalf("want gw-b, got %+v", got)
	}
}

func TestRebalanceDryRunSelectsIdleSkipsBusy(t *testing.T) {
	ctx, st := testAgentDB(t)
	a1 := insertEnabledAgent(t, ctx, "ag-idle-1", "idle1", "ns")
	a2 := insertEnabledAgent(t, ctx, "ag-idle-2", "idle2", "ns")
	a3 := insertEnabledAgent(t, ctx, "ag-busy", "busy", "ns")
	a4 := insertEnabledAgent(t, ctx, "ag-peer", "peer", "ns")
	old := time.Now().Add(-time.Hour)
	_ = putLiveOnAt(t, ctx, st, a1.Id, "ns", "dev", "gw-fat", old)
	_ = putLiveOnAt(t, ctx, st, a2.Id, "ns", "dev", "gw-fat", old)
	_ = putLiveOnAt(t, ctx, st, a3.Id, "ns", "dev", "gw-fat", old)
	_ = putLiveOnAt(t, ctx, st, a4.Id, "ns", "dev", "gw-thin", old)
	if _, err := st.TryIncrRunning(ctx, a3.Id); err != nil {
		t.Fatal(err)
	}
	insertOccupyingTask(t, ctx, "tk-busy", a3.Id)

	i := &AgentServiceImpl{
		agents:               map[string]*agent.Connection{},
		presence:             st,
		log:                  testAgentLog(),
		NodeName:             "gw-fat",
		RebalanceBatchK:      2,
		RebalanceCooldownSec: 60,
	}
	out, err := i.Rebalance(ctx, &agent.RebalanceRequest{Namespace: "ns", DryRun: true})
	if err != nil {
		t.Fatal(err)
	}
	if out.SourceNode != "gw-fat" {
		t.Fatalf("source=%s", out.SourceNode)
	}
	if len(out.Selected) != 2 {
		t.Fatalf("want 2 selected, got %+v skipped=%+v", out.Selected, out.Skipped)
	}
	ids := map[string]bool{}
	for _, s := range out.Selected {
		ids[s.AgentID] = true
		if s.Reason != rebalanceSelectIdle {
			t.Fatalf("selected reason=%s", s.Reason)
		}
	}
	if !ids["ag-idle-1"] || !ids["ag-idle-2"] {
		t.Fatalf("selected ids=%v", ids)
	}
	busySkipped := false
	for _, s := range out.Skipped {
		if s.AgentID == "ag-busy" && s.Reason == rebalanceSkipBusy {
			busySkipped = true
		}
	}
	if !busySkipped {
		t.Fatalf("busy should skip, skipped=%+v", out.Skipped)
	}
	if len(out.Kicked) != 0 {
		t.Fatalf("dry_run must not kick: %v", out.Kicked)
	}
}

func TestRebalanceKickRemovesSession(t *testing.T) {
	ctx, st := testAgentDB(t)
	a1 := insertEnabledAgent(t, ctx, "ag-k1", "k1", "ns")
	a2 := insertEnabledAgent(t, ctx, "ag-k2", "k2", "ns")
	old := time.Now().Add(-time.Hour)
	s1 := putLiveOnAt(t, ctx, st, a1.Id, "ns", "dev", "gw-a", old)
	_ = putLiveOnAt(t, ctx, st, a2.Id, "ns", "dev", "gw-a", old)
	i := &AgentServiceImpl{
		agents:               map[string]*agent.Connection{},
		presence:             st,
		log:                  testAgentLog(),
		NodeName:             "gw-a",
		RebalanceBatchK:      1,
		RebalanceCooldownSec: 60,
	}
	i.AddConn(&agent.Connection{Agent: a1, Epoch: s1.Epoch})
	out, err := i.Rebalance(ctx, &agent.RebalanceRequest{Namespace: "ns"})
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Kicked) != 1 {
		t.Fatalf("kicked=%+v selected=%+v skipped=%+v", out.Kicked, out.Selected, out.Skipped)
	}
	got, err := st.Get(ctx, out.Kicked[0])
	if err != nil || got != nil {
		t.Fatalf("session should be gone for %s got=%v err=%v", out.Kicked[0], got, err)
	}
}

func TestRebalanceSkipsCooldown(t *testing.T) {
	ctx, st := testAgentDB(t)
	a1 := insertEnabledAgent(t, ctx, "ag-fresh", "fresh", "ns")
	a2 := insertEnabledAgent(t, ctx, "ag-old", "old", "ns")
	fresh := time.Now().Add(-time.Second)
	old := time.Now().Add(-time.Hour)
	_ = putLiveOnAt(t, ctx, st, a1.Id, "ns", "dev", "gw-a", fresh)
	_ = putLiveOnAt(t, ctx, st, a2.Id, "ns", "dev", "gw-a", old)
	i := &AgentServiceImpl{
		agents:               map[string]*agent.Connection{},
		presence:             st,
		log:                  testAgentLog(),
		NodeName:             "gw-a",
		RebalanceBatchK:      2,
		RebalanceCooldownSec: 300,
	}
	out, err := i.Rebalance(ctx, &agent.RebalanceRequest{Namespace: "ns", DryRun: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Selected) != 1 || out.Selected[0].AgentID != "ag-old" {
		t.Fatalf("only aged idle selectable, got %+v skipped=%+v", out.Selected, out.Skipped)
	}
	found := false
	for _, s := range out.Skipped {
		if s.AgentID == "ag-fresh" && s.Reason == rebalanceSkipCooldown {
			found = true
		}
	}
	if !found {
		t.Fatalf("want cooldown skip, got %+v", out.Skipped)
	}
}

func TestRebalanceLeavesOneIdleWhenMany(t *testing.T) {
	ctx, st := testAgentDB(t)
	old := time.Now().Add(-time.Hour)
	ids := []string{"ag-i1", "ag-i2", "ag-i3"}
	for _, id := range ids {
		insertEnabledAgent(t, ctx, id, id, "ns")
		_ = putLiveOnAt(t, ctx, st, id, "ns", "dev", "gw-a", old)
	}
	i := &AgentServiceImpl{
		agents:               map[string]*agent.Connection{},
		presence:             st,
		log:                  testAgentLog(),
		NodeName:             "gw-a",
		RebalanceBatchK:      5,
		RebalanceCooldownSec: 60,
	}
	out, err := i.Rebalance(ctx, &agent.RebalanceRequest{Namespace: "ns", DryRun: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Selected) != 2 {
		t.Fatalf("leave one idle of three, got %+v skipped=%+v", out.Selected, out.Skipped)
	}
}

func putLiveOnAt(t *testing.T, ctx context.Context, st *presence.Service, id, ns, env, node string, at time.Time) *presence.Session {
	t.Helper()
	sess, err := st.Put(ctx, &presence.Session{
		AgentID: id, Namespace: ns, NodeID: node, Env: env, Indexed: true, MaxRunning: 2, ConnectedAt: at,
	})
	if err != nil {
		t.Fatal(err)
	}
	return sess
}

func insertOccupyingTask(t *testing.T, ctx context.Context, id, agentID string) {
	t.Helper()
	tk := task.NewTask(task.NewTaskSpec())
	tk.Id = id
	tk.Name = "docker_runner"
	tk.Namespace = "ns"
	tk.AgentLable = map[string]string{}
	tk.InitEmbeddedFields()
	tk.Status = task.STATUS_RUNNING
	tk.SetScheduledAgentId(agentID)
	past := time.Now().Add(-time.Minute)
	tk.ScheduledAt = &past
	tk.UpdateAt = &past
	if err := datasource.DBFromCtx(ctx).Create(tk).Error; err != nil {
		t.Fatal(err)
	}
}
