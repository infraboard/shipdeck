package impl

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/infraboard/shipdeck/server/flow/agent"
	"github.com/infraboard/shipdeck/server/flow/agent/dispatch"
	"github.com/infraboard/shipdeck/server/flow/agent/presence"
	"github.com/infraboard/shipdeck/server/flow/scheduler"
	"github.com/infraboard/shipdeck/server/flow/task"

	"github.com/glebarez/sqlite"
	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/cache"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/ioc/config/gocache"
	"gorm.io/gorm"

	_ "github.com/infraboard/shipdeck/server/flow/task/impl"
)

var (
	cacheOnce sync.Once
	schedOnce sync.Once
)

type schedNoop struct{ ioc.ObjectImpl }

func (s *schedNoop) Name() string { return scheduler.AppName }

func (s *schedNoop) SelectBestAgent(context.Context, *scheduler.SelectBestAgentRequest) (string, error) {
	return "", nil
}

func ensureTestCache(t *testing.T) {
	t.Helper()
	cacheOnce.Do(func() {
		if err := gocache.Get().Init(); err != nil {
			t.Fatal(err)
		}
		if err := cache.Get().Init(); err != nil {
			t.Fatal(err)
		}
	})
}

func ensureSchedNoop() {
	schedOnce.Do(func() { ioc.Controller().Registry(&schedNoop{}) })
}

func testAgentDB(t *testing.T) (context.Context, *presence.Service) {
	t.Helper()
	st := testPresence(t)
	ensureTestCache(t)
	ensureSchedNoop()
	db, err := gorm.Open(sqlite.Open("file:"+t.Name()+"?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&agent.Agent{}, &task.Task{}); err != nil {
		t.Fatal(err)
	}
	return datasource.WithTransactionCtx(context.Background(), db), st
}

func insertEnabledAgent(t *testing.T, ctx context.Context, id, name, ns string) *agent.Agent {
	t.Helper()
	on := true
	ag := &agent.Agent{
		Id:         id,
		CreateTime: time.Now(),
		CreateAgentRequest: agent.CreateAgentRequest{
			Name:        name,
			Namespace:   ns,
			Description: "test",
			Enabled:     &on,
			Label:       map[string]string{},
			Features:    []string{},
			Metadata:    map[string]string{},
		},
	}
	if err := datasource.DBFromCtx(ctx).Create(ag).Error; err != nil {
		t.Fatal(err)
	}
	return ag
}

func putLive(t *testing.T, ctx context.Context, st *presence.Service, id, ns, env string) *presence.Session {
	t.Helper()
	sess, err := st.Put(ctx, &presence.Session{
		AgentID: id, Namespace: ns, NodeID: "gw", Env: env, Indexed: true, MaxRunning: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	return sess
}

type seqDispatcher struct {
	mu    sync.Mutex
	ids   []string
	fails int
}

func (s *seqDispatcher) Dispatch(_ context.Context, agentID string, _ dispatch.Command) (dispatch.Outcome, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ids = append(s.ids, agentID)
	if len(s.ids) <= s.fails {
		return dispatch.WriteFail, agent.NewError(agent.CodeDispatchWriteFail, "write fail")
	}
	return dispatch.Acked, nil
}

func (s *seqDispatcher) HandleFabric(context.Context, []byte) {}

func TestDeleteAgentKicksSessionAndDropsRow(t *testing.T) {
	ctx, st := testAgentDB(t)
	ag := insertEnabledAgent(t, ctx, "ag-del", "n-del", "ns")
	sess := putLive(t, ctx, st, ag.Id, "ns", "dev")
	i := &AgentServiceImpl{
		agents:   map[string]*agent.Connection{},
		presence: st,
		log:      testAgentLog(),
		NodeName: "gw",
	}
	i.AddConn(&agent.Connection{Agent: ag, Epoch: sess.Epoch})
	if err := i.DeleteAgent(ctx, agent.NewDeleteAgentRequestById(ag.Id)); err != nil {
		t.Fatal(err)
	}
	if i.Has(ag.Id) {
		t.Fatal("DeleteAgent must drop local connection")
	}
	got, err := st.Get(ctx, ag.Id)
	if err != nil || got != nil {
		t.Fatalf("session should be gone, got=%v err=%v", got, err)
	}
	_, err = i.DescribeAgent(ctx, agent.NewDescribeAgentRequestById(ag.Id))
	if err == nil || !exception.IsNotFoundError(err) {
		t.Fatalf("want NotFound, got %v", err)
	}
}

func TestRuntimeByEnvGhostWhenArchiveMissing(t *testing.T) {
	ctx, st := testAgentDB(t)
	_ = putLive(t, ctx, st, "ghost-1", "ns", "dev")
	i := &AgentServiceImpl{presence: st, log: testAgentLog(), agents: map[string]*agent.Connection{}}
	out, err := i.RuntimeByEnv(ctx, "ns", "dev")
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, id := range out.GhostIDs {
		if id == "ghost-1" {
			found = true
		}
	}
	if !found {
		t.Fatalf("want ghost-1 in GhostIDs, got %v", out.GhostIDs)
	}
	if out.LiveCount != 0 {
		t.Fatalf("missing archive is not live, live=%d", out.LiveCount)
	}
}

func TestGatewayBoardGroupsByNodeAndKeepsGhost(t *testing.T) {
	ctx, st := testAgentDB(t)
	a1 := insertEnabledAgent(t, ctx, "ag-a", "alpha", "ns")
	a2 := insertEnabledAgent(t, ctx, "ag-b", "beta", "ns")
	s1 := putLiveOn(t, ctx, st, a1.Id, "ns", "dev", "gw-a")
	_ = putLiveOn(t, ctx, st, a2.Id, "ns", "dev", "gw-b")
	_ = putLiveOn(t, ctx, st, "ghost-x", "ns", "dev", "gw-a")
	if err := st.SetDraining(ctx, a2.Id, true); err != nil {
		t.Fatal(err)
	}
	if _, err := st.TryIncrRunning(ctx, a1.Id); err != nil {
		t.Fatal(err)
	}
	i := &AgentServiceImpl{
		agents:   map[string]*agent.Connection{},
		presence: st,
		log:      testAgentLog(),
		NodeName: "gw-a",
	}
	i.AddConn(&agent.Connection{Agent: a1, Epoch: s1.Epoch})
	out, err := i.GatewayBoard(ctx, "ns")
	if err != nil {
		t.Fatal(err)
	}
	if out.SelfNodeID != "gw-a" || out.GatewayCount != 2 || out.AgentCount != 3 || out.DrainingCount != 1 {
		t.Fatalf("board=%+v", out)
	}
	if len(out.Gateways) != 2 || out.Gateways[0].NodeID != "gw-a" || !out.Gateways[0].IsSelf {
		t.Fatalf("self first, got %+v", out.Gateways)
	}
	if out.Gateways[1].NodeID != "gw-b" || out.Gateways[1].IsSelf {
		t.Fatalf("second gw %+v", out.Gateways[1])
	}
	selfAgents := out.Gateways[0].Agents
	if len(selfAgents) != 2 {
		t.Fatalf("self agents=%d", len(selfAgents))
	}
	var hold, ghost *agent.GatewayBoardAgent
	for _, ag := range selfAgents {
		switch ag.AgentID {
		case "ag-a":
			hold = ag
		case "ghost-x":
			ghost = ag
		}
	}
	if hold == nil || !hold.LocalHold || hold.Name != "alpha" || !hold.Enabled || hold.Running != 1 {
		t.Fatalf("hold %+v", hold)
	}
	if ghost == nil || ghost.Name != "ghost-x" || ghost.Enabled {
		t.Fatalf("ghost still listed by id, got %+v", ghost)
	}
	peer := out.Gateways[1].Agents
	if len(peer) != 1 || peer[0].AgentID != "ag-b" || !peer[0].Draining || peer[0].LocalHold {
		t.Fatalf("peer %+v", peer)
	}
}

func TestGatewayBoardIncludesEmptySelf(t *testing.T) {
	ctx, st := testAgentDB(t)
	i := &AgentServiceImpl{
		agents:   map[string]*agent.Connection{},
		presence: st,
		log:      testAgentLog(),
		NodeName: "gw-self",
	}
	out, err := i.GatewayBoard(ctx, "ns")
	if err != nil {
		t.Fatal(err)
	}
	if out.GatewayCount != 1 || out.AgentCount != 0 || len(out.Gateways) != 1 {
		t.Fatalf("empty self %+v", out)
	}
	if !out.Gateways[0].IsSelf || out.Gateways[0].NodeID != "gw-self" || len(out.Gateways[0].Agents) != 0 {
		t.Fatalf("self node %+v", out.Gateways[0])
	}
}

func putLiveOn(t *testing.T, ctx context.Context, st *presence.Service, id, ns, env, node string) *presence.Session {
	t.Helper()
	sess, err := st.Put(ctx, &presence.Session{
		AgentID: id, Namespace: ns, NodeID: node, Env: env, Indexed: true, MaxRunning: 2,
	})
	if err != nil {
		t.Fatal(err)
	}
	return sess
}

func TestRunTaskWriteFailDecrThenNextCandidate(t *testing.T) {
	ctx, st := testAgentDB(t)
	a1 := insertEnabledAgent(t, ctx, "ag-w1", "n1", "ns")
	a2 := insertEnabledAgent(t, ctx, "ag-w2", "n2", "ns")
	_ = putLive(t, ctx, st, a1.Id, "ns", "")
	_ = putLive(t, ctx, st, a2.Id, "ns", "")
	disp := &seqDispatcher{fails: 1}
	i := &AgentServiceImpl{
		agents:     map[string]*agent.Connection{},
		presence:   st,
		dispatcher: disp,
		log:        testAgentLog(),
		NodeName:   "gw",
	}
	tk := task.NewTask(task.NewTaskSpec())
	tk.Name = "docker_runner"
	tk.Namespace = "ns"
	tk.AgentLable = map[string]string{}
	tk.InitEmbeddedFields()
	out, err := i.RunTask(ctx, tk)
	if err != nil {
		t.Fatal(err)
	}
	disp.mu.Lock()
	n := len(disp.ids)
	winner := ""
	if n > 0 {
		winner = disp.ids[n-1]
	}
	disp.mu.Unlock()
	if n < 2 {
		t.Fatalf("want retry next candidate, dispatches=%v", disp.ids)
	}
	if out.GetScheduledAgentId() != winner {
		t.Fatalf("scheduled=%s winner=%s", out.GetScheduledAgentId(), winner)
	}
	if out.Status != task.STATUS_DISPATCHED {
		t.Fatalf("status=%s", out.Status)
	}
	failedID := disp.ids[0]
	nFail, err := st.Running(ctx, failedID)
	if err != nil || nFail != 0 {
		t.Fatalf("write_fail must DECR, running=%d err=%v", nFail, err)
	}
	nWin, err := st.Running(ctx, winner)
	if err != nil || nWin != 1 {
		t.Fatalf("winner must keep slot, running=%d err=%v", nWin, err)
	}
}
