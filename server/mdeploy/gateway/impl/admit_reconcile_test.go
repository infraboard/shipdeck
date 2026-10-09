package impl

import (
	"context"
	"sort"
	"sync"
	"testing"
	"time"
)

// captureRun 收集每次收敛的入参，用来钉死"合并而不是叠加执行"。
type captureRun struct {
	mu    sync.Mutex
	calls []struct {
		namespace string
		ready     []string
		cleared   []string
	}
	ch chan struct{}
}

func newCaptureRun() *captureRun {
	return &captureRun{ch: make(chan struct{}, 64)}
}

func (c *captureRun) run(_ context.Context, namespace string, ready, cleared []string) {
	c.mu.Lock()
	c.calls = append(c.calls, struct {
		namespace string
		ready     []string
		cleared   []string
	}{namespace, ready, cleared})
	c.mu.Unlock()
	select {
	case c.ch <- struct{}{}:
	default:
	}
}

func (c *captureRun) snapshot() [][3]any {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make([][3]any, 0, len(c.calls))
	for _, call := range c.calls {
		out = append(out, [3]any{call.namespace, call.ready, call.cleared})
	}
	return out
}

// TestGraySlotReconcilerMergesBurst：同一网关的**突发 ack** 必须合并成一轮，
// 而不是一次 ack 跑一次重活（真实代价 ✗：6.6 ack/s × 逐会话 N+1 ⇒ 每秒数千条单行查询）。
func TestGraySlotReconcilerMergesBurst(t *testing.T) {
	cap := newCaptureRun()
	r := newGraySlotReconciler(time.Hour, 0, cap.run) // 间隔拉长：只验证合并，不等第二轮

	for i := 0; i < 20; i++ {
		r.schedule("default", "gw-1", []string{"s1", "s2"}, []string{"s3"})
	}
	select {
	case <-cap.ch:
	case <-time.After(2 * time.Second):
		t.Fatal("收敛没有跑起来")
	}
	// 给可能存在的多余轮次留出时间：间隔 1h，所以不该有第二轮。
	time.Sleep(100 * time.Millisecond)

	calls := cap.snapshot()
	if len(calls) != 1 {
		t.Fatalf("20 次 ack 应当合并成 1 轮收敛，实际 %d 轮: %+v", len(calls), calls)
	}
	if got := calls[0][1].([]string); len(got) != 2 {
		t.Fatalf("ready 应去重成 2 个，实际 %v", got)
	}
	if got := calls[0][2].([]string); joinIDs(got) != "s3" {
		t.Fatalf("cleared 应去重成 [s3]，实际 %v", got)
	}
}

// TestGraySlotReconcilerKeepsLateEvents：收敛进行中到达的新确认**不能丢**，
// 要在下一轮里补上（否则自愈会静默失效 ✗）。
func TestGraySlotReconcilerKeepsLateEvents(t *testing.T) {
	gate := make(chan struct{})
	started := make(chan struct{})
	cap := newCaptureRun()
	first := true
	r := newGraySlotReconciler(0, 0, func(ctx context.Context, ns string, ready, cleared []string) {
		if first {
			first = false
			close(started)
			<-gate // 卡住第一轮，制造"收敛进行中"
		}
		cap.run(ctx, ns, ready, cleared)
	})

	r.schedule("default", "gw-1", []string{"s1"}, nil)
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("第一轮没有开始")
	}
	r.schedule("default", "gw-1", []string{"s2"}, nil)
	close(gate)

	deadline := time.After(2 * time.Second)
	for {
		calls := cap.snapshot()
		if len(calls) >= 2 {
			got := calls[1][1].([]string)
			sort.Strings(got)
			if joinIDs(got) != "s2" {
				t.Fatalf("第二轮应带上进行中到达的 s2，实际 %v", got)
			}
			return
		}
		select {
		case <-deadline:
			t.Fatalf("进行中到达的确认被丢了：%+v", calls)
		case <-time.After(10 * time.Millisecond):
		}
	}
}

// TestGraySlotReconcilerStopsThisKeyOnly：空闲后协程必须退出（不能为每个网关留下常驻协程 ✗），
// 但同一 reconciler 上其它网关仍可正常工作 ✓。
func TestGraySlotReconcilerStopsThisKeyOnly(t *testing.T) {
	cap := newCaptureRun()
	r := newGraySlotReconciler(0, 0, cap.run)

	r.schedule("default", "gw-1", []string{"s1"}, nil)
	select {
	case <-cap.ch:
	case <-time.After(time.Second):
		t.Fatal("gw-1 没有收敛")
	}
	deadline := time.After(2 * time.Second)
	for {
		r.mu.Lock()
		_, alive := r.entries["gw-1"]
		r.mu.Unlock()
		if !alive {
			break
		}
		select {
		case <-deadline:
			t.Fatal("空闲后 gw-1 的收敛项没有回收")
		case <-time.After(10 * time.Millisecond):
		}
	}

	r.schedule("default", "gw-2", []string{"s9"}, nil)
	select {
	case <-cap.ch:
		if got := cap.snapshot(); len(got) < 2 {
			t.Fatalf("gw-2 没有收敛：%+v", got)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("gw-2 没有收敛")
	}
}

// TestGraySlotReconcilerIgnoresEmpty：没有 ready/cleared 的 ack（纯心跳 ✓）不该产生任何重活。
func TestGraySlotReconcilerIgnoresEmpty(t *testing.T) {
	cap := newCaptureRun()
	r := newGraySlotReconciler(0, 0, cap.run)
	r.schedule("default", "gw-1", nil, nil)
	r.schedule("default", "gw-1", []string{""}, []string{""})
	time.Sleep(100 * time.Millisecond)
	if calls := cap.snapshot(); len(calls) != 0 {
		t.Fatalf("纯心跳 ack 不该触发收敛，实际 %+v", calls)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.entries) != 0 {
		t.Fatalf("不该留下收敛项：%+v", r.entries)
	}
}

func joinIDs(v []string) string {
	if len(v) == 0 {
		return ""
	}
	out := v[0]
	for _, s := range v[1:] {
		out += "," + s
	}
	return out
}
