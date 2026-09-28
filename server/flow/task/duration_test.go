package task

import (
	"testing"
	"time"
)

func TestComputeDurationRunAndQueue(t *testing.T) {
	create := time.Date(2026, 9, 13, 10, 0, 0, 0, time.UTC)
	sched := create.Add(2 * time.Minute)
	end := sched.Add(5 * time.Minute)
	tk := &Task{
		TaskSpec:   TaskSpec{CreateAt: create},
		TaskStatus: TaskStatus{Status: STATUS_SUCCESS, ScheduledAt: &sched, EndAt: &end},
	}
	d := ComputeDuration(tk, end)
	if d.QueueMs != 120_000 {
		t.Fatalf("queue=%d", d.QueueMs)
	}
	if d.RunMs != 300_000 {
		t.Fatalf("run=%d", d.RunMs)
	}
	if d.TotalMs != 420_000 {
		t.Fatalf("total=%d", d.TotalMs)
	}
	if d.Live {
		t.Fatal("completed should not be live")
	}
}

func TestComputeDurationLiveRunning(t *testing.T) {
	create := time.Date(2026, 9, 13, 10, 0, 0, 0, time.UTC)
	start := create.Add(10 * time.Second)
	now := start.Add(30 * time.Second)
	tk := &Task{
		TaskSpec:   TaskSpec{CreateAt: create},
		TaskStatus: TaskStatus{Status: STATUS_RUNNING, StartAt: &start},
	}
	d := ComputeDuration(tk, now)
	if !d.Live {
		t.Fatal("running should be live")
	}
	if d.RunMs != 30_000 {
		t.Fatalf("run=%d", d.RunMs)
	}
	if d.QueueMs != 10_000 {
		t.Fatalf("queue=%d", d.QueueMs)
	}
}

func TestPercentileNearest(t *testing.T) {
	xs := []int64{10, 20, 30, 40, 50}
	if got := PercentileNearest(xs, 50); got != 30 {
		t.Fatalf("p50=%d", got)
	}
	if got := PercentileNearest(xs, 100); got != 50 {
		t.Fatalf("p100=%d", got)
	}
	if PercentileNearest(nil, 95) != 0 {
		t.Fatal("empty")
	}
}

func TestResolveListSincePrefersRFC3339(t *testing.T) {
	now := time.Date(2026, 9, 13, 18, 0, 0, 0, time.UTC)
	since, ok := ResolveListSince("24h", "2026-09-01T00:00:00Z", now)
	if !ok || !since.Equal(time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("since=%v ok=%v", since, ok)
	}
}

func TestSinceFromWindow(t *testing.T) {
	now := time.Date(2026, 9, 13, 18, 0, 0, 0, time.UTC)
	got, ok := SinceFromWindow("24h", now)
	if !ok || !got.Equal(now.Add(-24*time.Hour)) {
		t.Fatalf("24h=%v ok=%v", got, ok)
	}
	got, ok = SinceFromWindow("7d", now)
	if !ok || !got.Equal(now.Add(-7*24*time.Hour)) {
		t.Fatalf("7d=%v ok=%v", got, ok)
	}
	if _, ok := SinceFromWindow("", now); ok {
		t.Fatal("empty window should not bound")
	}
	if _, ok := SinceFromWindow("all", now); ok {
		t.Fatal("unknown window should not bound")
	}
}
