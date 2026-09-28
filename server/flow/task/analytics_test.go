package task

import (
	"testing"
	"time"
)

func TestBuildTaskAnalyticsRanksSlowJobs(t *testing.T) {
	now := time.Date(2026, 9, 13, 12, 0, 0, 0, time.UTC)
	mk := func(id, job string, queue, run time.Duration, status STATUS) *Task {
		create := now.Add(-queue - run)
		sched := create.Add(queue)
		end := sched.Add(run)
		return &Task{
			TaskSpec: TaskSpec{
				Id:         id,
				Name:       job,
				RefJobName: job,
				CreateAt:   create,
			},
			TaskStatus: TaskStatus{
				Status:      status,
				ScheduledAt: &sched,
				EndAt:       &end,
			},
		}
	}
	items := []*Task{
		mk("a1", "slow-build", 10*time.Second, 8*time.Minute, STATUS_SUCCESS),
		mk("a2", "slow-build", 5*time.Second, 12*time.Minute, STATUS_FAILED),
		mk("b1", "fast-lint", 1*time.Second, 20*time.Second, STATUS_SUCCESS),
		mk("b2", "fast-lint", 1*time.Second, 15*time.Second, STATUS_SUCCESS),
	}
	items[0].SetScheduledAgentId("ag-slow")
	items[1].SetScheduledAgentId("ag-slow")
	items[2].SetScheduledAgentId("ag-fast")
	items[3].SetScheduledAgentId("ag-fast")
	liveStart := now.Add(-3 * time.Minute)
	items = append(items, &Task{
		TaskSpec: TaskSpec{
			Id:         "live1",
			Name:       "slow-build",
			RefJobName: "slow-build",
			CreateAt:   now.Add(-4 * time.Minute),
		},
		TaskStatus: TaskStatus{Status: STATUS_RUNNING, StartAt: &liveStart},
	})

	out := BuildTaskAnalytics(items, "24h", now.Add(-24*time.Hour), now)
	if out.Completed != 4 {
		t.Fatalf("completed=%d", out.Completed)
	}
	if out.Failed != 1 {
		t.Fatalf("failed=%d", out.Failed)
	}
	if out.Live != 1 {
		t.Fatalf("live=%d", out.Live)
	}
	if len(out.SlowJobs) < 1 || out.SlowJobs[0].JobKey != "slow-build" {
		t.Fatalf("slow jobs %+v", out.SlowJobs)
	}
	if out.SlowJobs[0].RunMaxMs != 12*60*1000 {
		t.Fatalf("max=%d", out.SlowJobs[0].RunMaxMs)
	}
	if len(out.Slowest) < 1 || out.Slowest[0].Id != "a2" {
		t.Fatalf("slowest %+v", out.Slowest)
	}
	if out.RunP95Ms < out.RunP50Ms {
		t.Fatalf("p95=%d p50=%d", out.RunP95Ms, out.RunP50Ms)
	}
	if DurationHistBucket(20*time.Second.Milliseconds()) != HistLt30s {
		t.Fatal("hist bucket 20s")
	}
	if DurationHistBucket(12 * 60 * 1000) != Hist5m15m {
		t.Fatal("hist bucket 12m")
	}
	var run12m, successN int
	for _, row := range out.RunHist {
		if row.Kind == Hist5m15m {
			run12m = row.Count
		}
	}
	if run12m < 1 {
		t.Fatalf("run hist %+v", out.RunHist)
	}
	for _, row := range out.Statuses {
		if row.Kind == string(STATUS_SUCCESS) {
			successN = row.Count
		}
	}
	if successN != 3 {
		t.Fatalf("statuses %+v", out.Statuses)
	}
	if len(out.SlowAgents) < 1 || out.SlowAgents[0].AgentId != "ag-slow" {
		t.Fatalf("slow agents %+v", out.SlowAgents)
	}
}

func TestQueryTaskAnalyticsRequestWindow(t *testing.T) {
	r := &QueryTaskAnalyticsRequest{Window: "nope"}
	if r.NormalizedWindow() != "24h" {
		t.Fatal(r.NormalizedWindow())
	}
	now := time.Date(2026, 9, 13, 12, 0, 0, 0, time.UTC)
	r.Window = "7d"
	if got := r.Since(now); !got.Equal(now.Add(-7 * 24 * time.Hour)) {
		t.Fatalf("since=%v", got)
	}
}
