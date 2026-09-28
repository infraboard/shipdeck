package pipeline

import (
	"testing"
	"time"

	"github.com/infraboard/shipdeck/server/flow/task"
)

func TestNormalizeAnomalyKind(t *testing.T) {
	if NormalizeAnomalyKind(" TIMEOUT ") != AnomalyTimeout {
		t.Fatal("timeout")
	}
	if NormalizeAnomalyKind("live_slow") != AnomalyLiveSlow {
		t.Fatal("live_slow")
	}
	if NormalizeAnomalyKind("nope") != "" {
		t.Fatal("unknown")
	}
}

func TestComputeDurationLiveAndComplete(t *testing.T) {
	start := time.Date(2026, 9, 13, 10, 0, 0, 0, time.UTC)
	end := start.Add(8 * time.Minute)
	p := &PipelineTask{
		PipelineTaskStatus: &PipelineTaskStatus{Status: STATUS_SUCCESS, StartAt: start, EndAt: &end},
	}
	d := ComputeDuration(p, end)
	if d.Live {
		t.Fatal("complete should not be live")
	}
	if d.RunMs != 8*60*1000 {
		t.Fatalf("run=%d", d.RunMs)
	}
	live := &PipelineTask{
		PipelineTaskStatus: &PipelineTaskStatus{Status: STATUS_RUNNING, StartAt: start},
	}
	now := start.Add(90 * time.Second)
	ld := ComputeDuration(live, now)
	if !ld.Live || ld.RunMs != 90_000 {
		t.Fatalf("live=%v run=%d", ld.Live, ld.RunMs)
	}
}

func TestBuildPipelineAnalyticsAnomaliesAndSlowTpl(t *testing.T) {
	now := time.Date(2026, 9, 13, 12, 0, 0, 0, time.UTC)
	mk := func(id, tpl string, run time.Duration, st STATUS) *PipelineTask {
		start := now.Add(-run)
		end := now
		return &PipelineTask{
			Id: id,
			RunPipelineRequest: &RunPipelineRequest{
				TemplateId:  tpl,
				Description: tpl,
			},
			PipelineTaskStatus: &PipelineTaskStatus{Status: st, StartAt: start, EndAt: &end},
		}
	}
	items := []*PipelineTask{
		mk("a", "java-ci", 20*time.Minute, STATUS_FAILED),
		mk("b", "java-ci", 12*time.Minute, STATUS_SUCCESS),
		mk("c", "node-ci", 40*time.Second, STATUS_SUCCESS),
	}
	items[0].Message = CodePipelineTimeout + ": 流水线超过 60 秒未结束"
	waiting := &PipelineTask{
		Id: "w1",
		RunPipelineRequest: &RunPipelineRequest{
			TemplateId:     "java-ci",
			AdmissionState: ADMISSION_STATE_WAITING,
		},
		PipelineTaskStatus: &PipelineTaskStatus{Status: STATUS_PENDDING, StartAt: now.Add(-3 * time.Minute)},
	}
	items = append(items, waiting)
	parked := &ParkedIndex{
		Audit:   map[string]bool{"b": true},
		Waiting: map[string]bool{},
	}
	out := BuildPipelineAnalytics(items, "24h", now.Add(-24*time.Hour), now, parked)
	if out.Completed != 3 {
		t.Fatalf("completed=%d", out.Completed)
	}
	if out.Failed != 1 {
		t.Fatalf("failed=%d", out.Failed)
	}
	if out.Live != 1 {
		t.Fatalf("live=%d", out.Live)
	}
	if len(out.SlowTpls) < 1 || out.SlowTpls[0].TemplateId != "java-ci" {
		t.Fatalf("slow tpls %+v", out.SlowTpls)
	}
	if len(out.Slowest) < 1 || out.Slowest[0].Id != "a" {
		t.Fatalf("slowest %+v", out.Slowest)
	}
	kinds := map[string]int{}
	for _, a := range out.Anomalies {
		kinds[a.Kind] = a.Count
	}
	if kinds[AnomalyFailed] != 1 || kinds[AnomalyTimeout] != 1 || kinds[AnomalyAdmissionWait] != 1 || kinds[AnomalyAudit] != 1 {
		t.Fatalf("anomalies %+v", out.Anomalies)
	}
	var hist5m, successN int
	for _, row := range out.RunHist {
		if row.Kind == task.Hist5m15m {
			hist5m = row.Count
		}
	}
	if hist5m < 1 {
		t.Fatalf("run hist %+v", out.RunHist)
	}
	for _, row := range out.Statuses {
		if row.Kind == string(STATUS_SUCCESS) {
			successN = row.Count
		}
	}
	if successN != 2 {
		t.Fatalf("statuses %+v", out.Statuses)
	}
}
