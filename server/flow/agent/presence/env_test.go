package presence

import (
	"context"
	"testing"
	"time"

	"github.com/infraboard/shipdeck/server/flow/agent"
)

func TestPauseEnvUntilRequired(t *testing.T) {
	st, _ := testStore(t, 90)
	err := st.PauseEnv(context.Background(), "ns", "dev", time.Time{})
	if agent.CodeOf(err) != agent.CodeEnvPaused {
		t.Fatalf("want ENV_PAUSED, got %v", err)
	}
	err = st.PauseEnv(context.Background(), "ns", "dev", time.Now().Add(-time.Minute))
	if agent.CodeOf(err) != agent.CodeEnvPaused {
		t.Fatalf("past until: %v", err)
	}
}

func TestPauseEnvBlocksUntilExpiry(t *testing.T) {
	st, _ := testStore(t, 90)
	ctx := context.Background()
	until := time.Now().Add(time.Hour)
	if err := st.PauseEnv(ctx, "ns", "dev", until); err != nil {
		t.Fatal(err)
	}
	got, err := st.EnvPausedUntil(ctx, "ns", "dev")
	if err != nil || got == nil {
		t.Fatalf("paused: %v %v", got, err)
	}
	if err := st.ResumeEnv(ctx, "ns", "dev"); err != nil {
		t.Fatal(err)
	}
	got, err = st.EnvPausedUntil(ctx, "ns", "dev")
	if err != nil || got != nil {
		t.Fatalf("resumed: %v %v", got, err)
	}
}

func TestWaitIndexFIFO(t *testing.T) {
	st, _ := testStore(t, 90)
	ctx := context.Background()
	t0 := time.UnixMilli(1000)
	t1 := time.UnixMilli(2000)
	t2 := time.UnixMilli(1500)
	if err := st.WaitPush(ctx, "ns", "dev", "a", t0); err != nil {
		t.Fatal(err)
	}
	if err := st.WaitPush(ctx, "ns", "dev", "b", t1); err != nil {
		t.Fatal(err)
	}
	if err := st.WaitPush(ctx, "ns", "dev", "c", t2); err != nil {
		t.Fatal(err)
	}
	n, err := st.WaitLen(ctx, "ns", "dev")
	if err != nil || n != 3 {
		t.Fatalf("len=%d err=%v", n, err)
	}
	ids, err := st.WaitPop(ctx, "ns", "dev", 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(ids) != 2 || ids[0] != "a" || ids[1] != "c" {
		t.Fatalf("fifo=%v", ids)
	}
	if err := st.WaitRemove(ctx, "ns", "dev", "b"); err != nil {
		t.Fatal(err)
	}
	left, err := st.WaitPop(ctx, "ns", "dev", 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(left) != 0 {
		t.Fatalf("removed still present: %v", left)
	}
}

func TestRunningCount(t *testing.T) {
	st, _ := testStore(t, 90)
	ctx := context.Background()
	_, err := st.Put(ctx, &Session{AgentID: "a1", Namespace: "ns", NodeID: "gw", Env: "dev", Indexed: true, MaxRunning: 2})
	if err != nil {
		t.Fatal(err)
	}
	n, err := st.Running(ctx, "a1")
	if err != nil || n != 0 {
		t.Fatalf("running=%d err=%v", n, err)
	}
	if _, err := st.TryIncrRunning(ctx, "a1"); err != nil {
		t.Fatal(err)
	}
	n, err = st.Running(ctx, "a1")
	if err != nil || n != 1 {
		t.Fatalf("running=%d err=%v", n, err)
	}
}
