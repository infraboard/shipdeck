package reconcile

import (
	"testing"
	"time"
)

func TestStoreSnapshotIsStableAndConcurrent(t *testing.T) {
	s := &Store{results: map[string]Result{}}
	// 并发写入（后台周期 + 接口读取会同时发生 ✓）
	done := make(chan struct{})
	go func() {
		for i := 0; i < 50; i++ {
			s.Save(Result{Kind: "slot", Checked: i, At: time.Now()})
			s.Save(Result{Kind: "secret", Checked: i, At: time.Now()})
		}
		close(done)
	}()
	for i := 0; i < 50; i++ {
		_ = s.Snapshot()
	}
	<-done

	snap := s.Snapshot()
	if len(snap) != 2 {
		t.Fatalf("应有 2 类结果，got %d", len(snap))
	}
	// 稳定排序：secret 在 slot 之前
	if snap[0].Kind != "secret" || snap[1].Kind != "slot" {
		t.Fatalf("快照应按 Kind 稳定排序，got %+v", snap)
	}
	if s.LastRunAt.IsZero() {
		t.Fatal("应记录最近一次完成时间")
	}
	// 最新一次覆盖旧的（不是累积）
	s.Save(Result{Kind: "slot", Checked: 999})
	if got := s.Snapshot(); len(got) != 2 || got[1].Checked != 999 {
		t.Fatalf("应保留最新一次结果，got %+v", got)
	}
	s.Reset()
	if len(s.Snapshot()) != 0 {
		t.Fatal("Reset 后应为空")
	}
}
