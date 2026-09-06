package impl

import (
	"context"
	"sync"
	"testing"

	"github.com/infraboard/shipdeck/server/flow/agent"
	"github.com/infraboard/shipdeck/server/flow/agent/presence"

	"github.com/alicebob/miniredis/v2"
	"github.com/infraboard/mcube/v2/ioc/config/redis"
	"github.com/rs/zerolog"
)

var testRedisMu sync.Mutex

func testPresence(t *testing.T) *presence.Service {
	t.Helper()
	testRedisMu.Lock()
	t.Cleanup(testRedisMu.Unlock)
	mr := miniredis.RunT(t)
	cfg := redis.Get()
	cfg.Endpoints = []string{mr.Addr()}
	cfg.Trace = false
	cfg.Metric = false
	if err := cfg.Init(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cfg.Close(context.Background()) })
	return &presence.Service{LeaseSec: 90}
}

func testAgentLog() *zerolog.Logger {
	l := zerolog.Nop()
	return &l
}

func TestKickWithoutLocalConnDeletesSession(t *testing.T) {
	st := testPresence(t)
	ctx := context.Background()
	out, err := st.Put(ctx, &presence.Session{
		AgentID: "a1", Namespace: "ns", NodeID: "gw-a", Env: "dev", Indexed: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	i := &AgentServiceImpl{
		agents:   map[string]*agent.Connection{},
		presence: st,
		log:      testAgentLog(),
		NodeName: "gw-b",
	}
	if err := i.Kick(ctx, "a1"); err != nil {
		t.Fatal(err)
	}
	got, err := st.Get(ctx, "a1")
	if err != nil || got != nil {
		t.Fatalf("session should be deleted, got=%v err=%v", got, err)
	}
	gone, err := st.IsGone(ctx, "a1")
	if err != nil || !gone {
		t.Fatalf("kick del should mark gone: %v %v", gone, err)
	}
	if out.Epoch == 0 {
		t.Fatal("sanity epoch")
	}
}

func TestHeartbeatGoneRefusesPut(t *testing.T) {
	st := testPresence(t)
	ctx := context.Background()
	sess, err := st.Put(ctx, &presence.Session{
		AgentID: "a1", Namespace: "ns", NodeID: "gw-a", Env: "dev", Indexed: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := st.Del(ctx, "a1", sess.Epoch); err != nil {
		t.Fatal(err)
	}
	i := &AgentServiceImpl{
		agents: map[string]*agent.Connection{
			"a1": {Agent: &agent.Agent{Id: "a1", CreateAgentRequest: agent.CreateAgentRequest{Namespace: "ns"}}, Epoch: sess.Epoch},
		},
		presence: st,
		log:      testAgentLog(),
		NodeName: "gw-a",
	}
	_, err = i.HeartbeatReport(ctx, agent.NewHeartbeatReportRequest("a1"))
	if err == nil || agent.CodeOf(err) != agent.CodePresenceNoSession {
		t.Fatalf("want PRESENCE_NO_SESSION, got %v", err)
	}
	if i.Has("a1") {
		t.Fatal("kicked heartbeat should drop local conn")
	}
	got, err := st.Get(ctx, "a1")
	if err != nil || got != nil {
		t.Fatalf("heartbeat must not resurrect kicked session: %v %v", got, err)
	}
}

func TestOnPreStopCanceledKicksRemaining(t *testing.T) {
	st := testPresence(t)
	ctxPut := context.Background()
	sess, err := st.Put(ctxPut, &presence.Session{
		AgentID: "a1", Namespace: "ns", NodeID: "gw-a", Env: "dev", Indexed: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	i := &AgentServiceImpl{
		agents: map[string]*agent.Connection{
			"a1": {Agent: &agent.Agent{Id: "a1"}, Epoch: sess.Epoch},
		},
		presence:               st,
		log:                    testAgentLog(),
		NodeName:               "gw-a",
		GatewayDrainTimeoutSec: 30,
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_ = i.OnPreStop(ctx)
	if i.Has("a1") {
		t.Fatal("canceled OnPreStop should kick remaining connections")
	}
}
