package impl

import (
	"testing"

	"github.com/infraboard/shipdeck/server/mdeploy/apprelease"
)

func TestReopenTrackWhenLatestFailed(t *testing.T) {
	track := &apprelease.ReleaseStageTrack{
		Status: apprelease.TRACK_STATUS_PASSED,
		Note:   "已有符合本阶段的证据",
		Runs: []apprelease.TrackRun{
			{Subject: "svc", Status: "passed", Report: &apprelease.TrackReport{Summary: "通过"}},
			{Subject: "svc", Status: "failed", Note: "验证没有跑完"},
		},
	}
	if !reopenTrack(track, []suiteSubject{{Key: "svc"}}) {
		t.Fatal("expected reopen")
	}
	if track.Status != apprelease.TRACK_STATUS_FAILED || track.Note != "验证没有跑完" {
		t.Fatalf("status=%s note=%s", track.Status, track.Note)
	}
}

func TestReopenTrackKeepsPassedReport(t *testing.T) {
	track := &apprelease.ReleaseStageTrack{
		Status: apprelease.TRACK_STATUS_PASSED,
		Runs: []apprelease.TrackRun{
			{Subject: "app", Status: "passed", Report: &apprelease.TrackReport{RawRef: "reports/e2e.html", Summary: "通过 1，失败 0"}},
		},
	}
	if reopenTrack(track, []suiteSubject{{Key: "app"}}) {
		t.Fatal("passed report should stay")
	}
}

func TestReopenTrackWithoutReport(t *testing.T) {
	track := &apprelease.ReleaseStageTrack{
		Status: apprelease.TRACK_STATUS_PASSED,
		Runs: []apprelease.TrackRun{
			{Subject: "app", Status: "passed", Note: "已有符合本阶段的证据"},
		},
	}
	if !reopenTrack(track, []suiteSubject{{Key: "app"}}) {
		t.Fatal("passed without report should reopen")
	}
	if track.Status != apprelease.TRACK_STATUS_FAILED {
		t.Fatalf("status=%s", track.Status)
	}
}

func TestRepairReportedRun(t *testing.T) {
	rel := &apprelease.ApplicationRelease{
		Stages: []apprelease.ReleaseStage{{
			Tracks: []apprelease.ReleaseStageTrack{{
				Runs: []apprelease.TrackRun{{
					Status: "failed",
					Note:   "跑完了，但没有本阶段的成功证据",
					Report: &apprelease.TrackReport{RawRef: "reports/api.html", Summary: "通过 1，失败 0", Cases: []apprelease.TrackReportCase{{Name: "GET", Passed: true}}},
				}},
			}},
		}},
	}
	if !repairReportedRuns(rel) {
		t.Fatal("expected repair")
	}
	run := rel.Stages[0].Tracks[0].Runs[0]
	if run.Status != "passed" || run.Note != "通过 1，失败 0" {
		t.Fatalf("%+v", run)
	}
}

func TestPutTrackReportRepairsMissingEvidence(t *testing.T) {
	rel := &apprelease.ApplicationRelease{
		Stages: []apprelease.ReleaseStage{{
			Phases: []apprelease.ReleasePhase{{
				Tracks: []apprelease.ReleaseStageTrack{{
					Runs: []apprelease.TrackRun{{
						PipelineTaskId: "task-1",
						Status:         "failed",
						Note:           "跑完了，但没有本阶段的成功证据",
					}},
				}},
			}},
		}},
	}
	if !putTrackReport(rel, "task-1", &apprelease.TrackReport{
		RawRef:  "osf://env/fac/bucket/report.html",
		Summary: "通过 1，失败 0",
	}) {
		t.Fatal("expected put")
	}
	run := rel.Stages[0].Phases[0].Tracks[0].Runs[0]
	if run.Status != "passed" || run.Note != "通过 1，失败 0" || !apprelease.ReportReady(run.Report) {
		t.Fatalf("%+v", run)
	}
}

func TestReopenTrackWhileRunning(t *testing.T) {
	track := &apprelease.ReleaseStageTrack{
		Status: apprelease.TRACK_STATUS_PASSED,
		Runs: []apprelease.TrackRun{
			{Subject: "svc", Status: "running"},
		},
	}
	if !reopenTrack(track, []suiteSubject{{Key: "svc"}}) {
		t.Fatal("expected reopen")
	}
	if track.Status != apprelease.TRACK_STATUS_PENDING || track.Note != "还有验证在跑" {
		t.Fatalf("status=%s note=%s", track.Status, track.Note)
	}
}
