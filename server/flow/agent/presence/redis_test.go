package presence

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/infraboard/shipdeck/server/flow/agent"

	"github.com/alicebob/miniredis/v2"
	"github.com/infraboard/mcube/v2/ioc/config/redis"
)

var testRedisMu sync.Mutex

func testStore(t *testing.T, lease int) (*Service, *miniredis.Miniredis) {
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
	return &Service{LeaseSec: lease}, mr
}

func TestPutEpochIncrementsAndCandidates(t *testing.T) {
	st, _ := testStore(t, 90)
	ctx := context.Background()
	s := &Session{
		AgentID:   "a1",
		Namespace: "ns",
		NodeID:    "gw1",
		Env:       "dev",
		Indexed:   true,
		ProtoVer:  2,
	}
	out, err := st.Put(ctx, s)
	if err != nil {
		t.Fatal(err)
	}
	if out.Epoch != 1 {
		t.Fatalf("epoch=%d", out.Epoch)
	}
	out2, err := st.Put(ctx, s)
	if err != nil {
		t.Fatal(err)
	}
	if out2.Epoch != 2 {
		t.Fatalf("epoch=%d", out2.Epoch)
	}
	ids, err := st.Candidates(ctx, "ns", "dev")
	if err != nil {
		t.Fatal(err)
	}
	if len(ids) != 1 || ids[0] != "a1" {
		t.Fatalf("candidates=%v", ids)
	}
}

func TestDisabledNotInIndex(t *testing.T) {
	st, _ := testStore(t, 90)
	ctx := context.Background()
	_, err := st.Put(ctx, &Session{AgentID: "a1", Namespace: "ns", NodeID: "gw", Env: "dev", Indexed: false})
	if err != nil {
		t.Fatal(err)
	}
	got, err := st.Get(ctx, "a1")
	if err != nil || got == nil {
		t.Fatalf("session should exist: %v %v", got, err)
	}
	ids, err := st.Candidates(ctx, "ns", "dev")
	if err != nil {
		t.Fatal(err)
	}
	if len(ids) != 0 {
		t.Fatalf("disabled should not be selectable: %v", ids)
	}
}

func TestListSessionsIncludesDisabledAndFiltersNS(t *testing.T) {
	st, _ := testStore(t, 90)
	ctx := context.Background()
	if _, err := st.Put(ctx, &Session{AgentID: "a1", Namespace: "ns", NodeID: "gw-a", Env: "dev", Indexed: false}); err != nil {
		t.Fatal(err)
	}
	if _, err := st.Put(ctx, &Session{AgentID: "a2", Namespace: "other", NodeID: "gw-b", Env: "prod", Indexed: true}); err != nil {
		t.Fatal(err)
	}
	got, err := st.ListSessions(ctx, "ns")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].AgentID != "a1" || got[0].NodeID != "gw-a" {
		t.Fatalf("ns filter %+v", got)
	}
	all, err := st.ListSessions(ctx, "")
	if err != nil || len(all) != 2 {
		t.Fatalf("all=%d err=%v", len(all), err)
	}
}

func TestTouchMissingAndStaleEpoch(t *testing.T) {
	st, _ := testStore(t, 90)
	ctx := context.Background()
	err := st.Touch(ctx, "missing", 1)
	if agent.CodeOf(err) != agent.CodePresenceNoSession {
		t.Fatalf("want no session, got %v", err)
	}
	out, err := st.Put(ctx, &Session{AgentID: "a1", Namespace: "ns", NodeID: "gw", Env: "dev", Indexed: true})
	if err != nil {
		t.Fatal(err)
	}
	err = st.Touch(ctx, "a1", out.Epoch-1)
	if agent.CodeOf(err) != agent.CodeDispatchStaleNode {
		t.Fatalf("want stale, got %v", err)
	}
	if err := st.Touch(ctx, "a1", out.Epoch); err != nil {
		t.Fatal(err)
	}
}

func TestDelOnlyMatchingEpoch(t *testing.T) {
	st, _ := testStore(t, 90)
	ctx := context.Background()
	out, err := st.Put(ctx, &Session{AgentID: "a1", Namespace: "ns", NodeID: "gw", Env: "dev", Indexed: true})
	if err != nil {
		t.Fatal(err)
	}
	if err := st.Del(ctx, "a1", out.Epoch-1); err != nil {
		t.Fatal(err)
	}
	got, err := st.Get(ctx, "a1")
	if err != nil || got == nil {
		t.Fatal("stale del must not remove session")
	}
	if err := st.Del(ctx, "a1", out.Epoch); err != nil {
		t.Fatal(err)
	}
	got, err = st.Get(ctx, "a1")
	if err != nil {
		t.Fatal(err)
	}
	if got != nil {
		t.Fatal("session should be gone")
	}
	ids, _ := st.Candidates(ctx, "ns", "dev")
	if len(ids) != 0 {
		t.Fatalf("idx leftover %v", ids)
	}
}

func TestLeaseExpiryRemovesFromCandidates(t *testing.T) {
	st, mr := testStore(t, 2)
	ctx := context.Background()
	_, err := st.Put(ctx, &Session{AgentID: "a1", Namespace: "ns", NodeID: "gw", Env: "dev", Indexed: true, LeaseSec: 2})
	if err != nil {
		t.Fatal(err)
	}
	mr.FastForward(3 * time.Second)
	ids, err := st.Candidates(ctx, "ns", "dev")
	if err != nil {
		t.Fatal(err)
	}
	if len(ids) != 0 {
		t.Fatalf("expired session still selected: %v", ids)
	}
}

func TestGetMissingIsNotError(t *testing.T) {
	st, _ := testStore(t, 90)
	got, err := st.Get(context.Background(), "nope")
	if err != nil {
		t.Fatal(err)
	}
	if got != nil {
		t.Fatal("expected nil session")
	}
}

func TestNamespaceIsolation(t *testing.T) {
	st, _ := testStore(t, 90)
	ctx := context.Background()
	_, _ = st.Put(ctx, &Session{AgentID: "a1", Namespace: "ns1", NodeID: "gw", Env: "dev", Indexed: true})
	ids, err := st.Candidates(ctx, "ns2", "dev")
	if err != nil {
		t.Fatal(err)
	}
	if len(ids) != 0 {
		t.Fatalf("cross ns: %v", ids)
	}
}

func TestProjectIndexDisable(t *testing.T) {
	st, _ := testStore(t, 90)
	ctx := context.Background()
	_, err := st.Put(ctx, &Session{AgentID: "a1", Namespace: "ns", NodeID: "gw", Env: "dev", Indexed: true})
	if err != nil {
		t.Fatal(err)
	}
	if err := st.ProjectIndex(ctx, "a1", "ns", "dev", false, 1); err != nil {
		t.Fatal(err)
	}
	ids, _ := st.Candidates(ctx, "ns", "dev")
	if len(ids) != 0 {
		t.Fatalf("still indexed: %v", ids)
	}
	got, _ := st.Get(ctx, "a1")
	if got == nil {
		t.Fatal("session should remain for dump reattach")
	}
}

func TestTryIncrMaxOneOnlyOneSucceeds(t *testing.T) {
	st, _ := testStore(t, 90)
	ctx := context.Background()
	_, err := st.Put(ctx, &Session{AgentID: "a1", Namespace: "ns", NodeID: "gw", Env: "dev", Indexed: true, MaxRunning: 1})
	if err != nil {
		t.Fatal(err)
	}
	const n = 6
	type res struct {
		ok  bool
		err error
	}
	ch := make(chan res, n)
	for i := 0; i < n; i++ {
		go func() {
			_, e := st.TryIncrRunning(ctx, "a1")
			ch <- res{ok: e == nil, err: e}
		}()
	}
	ok, full := 0, 0
	for i := 0; i < n; i++ {
		r := <-ch
		if r.ok {
			ok++
			continue
		}
		if agent.CodeOf(r.err) == agent.CodeScheduleOccupancyFull {
			full++
			continue
		}
		t.Fatalf("unexpected: %v", r.err)
	}
	if ok != 1 || full != 5 {
		t.Fatalf("ok=%d full=%d", ok, full)
	}
}

func TestTryIncrUnlimitedZero(t *testing.T) {
	st, _ := testStore(t, 90)
	ctx := context.Background()
	_, err := st.Put(ctx, &Session{AgentID: "a1", Namespace: "ns", NodeID: "gw", Env: "dev", Indexed: true, MaxRunning: 0})
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 3; i++ {
		if _, err := st.TryIncrRunning(ctx, "a1"); err != nil {
			t.Fatal(err)
		}
	}
}

func TestTryIncrMissingMaxDefaultsOne(t *testing.T) {
	st, mr := testStore(t, 90)
	ctx := context.Background()
	_, err := st.Put(ctx, &Session{AgentID: "a1", Namespace: "ns", NodeID: "gw", Env: "dev", Indexed: true, MaxRunning: 1})
	if err != nil {
		t.Fatal(err)
	}
	mr.HDel("agent:session:a1", "max_running")
	if _, err := st.TryIncrRunning(ctx, "a1"); err != nil {
		t.Fatal(err)
	}
	if _, err := st.TryIncrRunning(ctx, "a1"); agent.CodeOf(err) != agent.CodeScheduleOccupancyFull {
		t.Fatalf("want full after default 1, got %v", err)
	}
}

func TestDecrFloorZero(t *testing.T) {
	st, _ := testStore(t, 90)
	ctx := context.Background()
	if err := st.DecrRunning(ctx, "a1"); err != nil {
		t.Fatal(err)
	}
	_, err := st.Put(ctx, &Session{AgentID: "a1", Namespace: "ns", NodeID: "gw", Env: "dev", Indexed: true, MaxRunning: 1})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.TryIncrRunning(ctx, "a1"); err != nil {
		t.Fatal(err)
	}
	if err := st.DecrRunning(ctx, "a1"); err != nil {
		t.Fatal(err)
	}
	if _, err := st.TryIncrRunning(ctx, "a1"); err != nil {
		t.Fatal(err)
	}
}

func TestTryIncrNoSession(t *testing.T) {
	st, _ := testStore(t, 90)
	_, err := st.TryIncrRunning(context.Background(), "missing")
	if agent.CodeOf(err) != agent.CodePresenceNoSession {
		t.Fatalf("got %v", err)
	}
}

func TestTryIncrDraining(t *testing.T) {
	st, _ := testStore(t, 90)
	ctx := context.Background()
	_, err := st.Put(ctx, &Session{AgentID: "a1", Namespace: "ns", NodeID: "gw", Env: "dev", Indexed: true, MaxRunning: 1, Draining: true})
	if err != nil {
		t.Fatal(err)
	}
	_, err = st.TryIncrRunning(ctx, "a1")
	if agent.CodeOf(err) != agent.CodeAgentDraining {
		t.Fatalf("got %v", err)
	}
}

func TestSetDrainingSkipsTryIncr(t *testing.T) {
	st, _ := testStore(t, 90)
	ctx := context.Background()
	_, err := st.Put(ctx, &Session{AgentID: "a1", Namespace: "ns", NodeID: "gw", Env: "dev", Indexed: true, MaxRunning: 2})
	if err != nil {
		t.Fatal(err)
	}
	if err := st.SetDraining(ctx, "a1", true); err != nil {
		t.Fatal(err)
	}
	sess, err := st.Get(ctx, "a1")
	if err != nil || sess == nil || !sess.Draining {
		t.Fatalf("want draining session, got %#v %v", sess, err)
	}
	if _, err := st.TryIncrRunning(ctx, "a1"); agent.CodeOf(err) != agent.CodeAgentDraining {
		t.Fatalf("got %v", err)
	}
	if err := st.SetDraining(ctx, "a1", false); err != nil {
		t.Fatal(err)
	}
	if _, err := st.TryIncrRunning(ctx, "a1"); err != nil {
		t.Fatal(err)
	}
}

func TestSetDrainingNoSession(t *testing.T) {
	st, _ := testStore(t, 90)
	err := st.SetDraining(context.Background(), "missing", true)
	if agent.CodeOf(err) != agent.CodePresenceNoSession {
		t.Fatalf("got %v", err)
	}
}

func TestRepairOccupancySetsCount(t *testing.T) {
	st, mr := testStore(t, 90)
	ctx := context.Background()
	_, err := st.Put(ctx, &Session{AgentID: "a1", Namespace: "ns", NodeID: "gw", Env: "dev", Indexed: true, MaxRunning: 4})
	if err != nil {
		t.Fatal(err)
	}
	mr.Set("agent:running:a1", "99")
	n, err := st.RepairOccupancy(ctx, "a1", 2)
	if err != nil {
		t.Fatal(err)
	}
	if n != 2 {
		t.Fatalf("got %d", n)
	}
	got, err := st.Running(ctx, "a1")
	if err != nil || got != 2 {
		t.Fatalf("running=%d %v", got, err)
	}
	n, err = st.RepairOccupancy(ctx, "a1", -3)
	if err != nil || n != 0 {
		t.Fatalf("clamp got %d %v", n, err)
	}
}

func TestCodedErrorIs(t *testing.T) {
	err := agent.NewError(agent.CodePresenceNoSession, "x")
	if !errors.Is(err, agent.NewError(agent.CodePresenceNoSession, "")) {
		t.Fatal("Is")
	}
}
