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

// TestParseWaitKeyAllowsEmptyEnv 钉死 F2 的键解析 ✓：集群 agent 无环境归属 ✓，
// 其排队键 `agent:wait:<ns>:` 的 env 段**必须允许为空** ✓。
// 旧实现把空 env 当非法键 ✗ ⇒ `ListWaitQueues` 看不见这类队列 ✗ ⇒ 看门狗永远唤不醒它们 ✗（A37 ✓）。
func TestParseWaitKeyAllowsEmptyEnv(t *testing.T) {
	cases := []struct {
		key     string
		ns, env string
		ok      bool
	}{
		{"agent:wait:system:", "system", "", true},
		{"agent:wait:ns:dev", "ns", "dev", true},
		{"agent:wait:default:prod", "default", "prod", true},
		{"agent:wait::dev", "", "", false},
		{"agent:wait:", "", "", false},
		{"agent:wait:ns", "", "", false},
		{"agent:session:x", "", "", false},
	}
	for _, tc := range cases {
		ns, env, ok := parseWaitKey(tc.key)
		if ok != tc.ok || ns != tc.ns || env != tc.env {
			t.Fatalf("%s: got (%q,%q,%v) want (%q,%q,%v)", tc.key, ns, env, ok, tc.ns, tc.env, tc.ok)
		}
	}
}

// TestListWaitQueuesSeesEnvlessQueue env 为空的队列必须出现在看门狗的对账清单里 ✓（A37 的另一半成因 ✓）。
func TestListWaitQueuesSeesEnvlessQueue(t *testing.T) {
	st, _ := testStore(t, 90)
	ctx := context.Background()
	if err := st.WaitPush(ctx, "system", "", "t1", time.UnixMilli(1000)); err != nil {
		t.Fatal(err)
	}
	if err := st.WaitPush(ctx, "ns", "dev", "t2", time.UnixMilli(1000)); err != nil {
		t.Fatal(err)
	}
	queues, err := st.ListWaitQueues(ctx)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, q := range queues {
		seen[q.Namespace+"\x00"+q.Env] = true
	}
	if !seen["system\x00"] {
		t.Fatalf("env 为空的队列必须可见，got %+v", queues)
	}
	if !seen["ns\x00dev"] {
		t.Fatalf("普通队列必须可见，got %+v", queues)
	}
}

func TestWaitIndexFIFO(t *testing.T) {	st, _ := testStore(t, 90)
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
