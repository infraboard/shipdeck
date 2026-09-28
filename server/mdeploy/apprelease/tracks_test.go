package apprelease_test

import (
	"strings"
	"testing"

	"github.com/infraboard/shipdeck/server/mdeploy/apprelease"
)

func TestAssertMembersExecuted(t *testing.T) {
	t.Parallel()
	stage := &apprelease.ReleaseStage{
		Bindings: []apprelease.ServiceBinding{
			{ServiceId: "web", SessionId: "s1"},
			{ServiceId: "api"},
			{ServiceId: "worker"},
		},
	}
	if err := apprelease.AssertMembersExecuted(stage); err == nil {
		t.Fatal("expected block when bindings have no session")
	}
	stage.Bindings[1].SessionId = "s2"
	stage.Bindings[2].SessionId = "s3"
	if err := apprelease.AssertMembersExecuted(stage); err != nil {
		t.Fatal(err)
	}
	if err := apprelease.AssertMembersExecuted(&apprelease.ReleaseStage{}); err != nil {
		t.Fatal(err)
	}
}

func TestAssertRequiredTracksReady(t *testing.T) {
	t.Parallel()
	stage := &apprelease.ReleaseStage{
		Tracks: []apprelease.ReleaseStageTrack{
			{TrackKey: "e2e", Required: true, Status: apprelease.TRACK_STATUS_PENDING, Label: "E2E"},
			{TrackKey: "loadtest", Required: false, Status: apprelease.TRACK_STATUS_PENDING},
		},
	}
	if err := apprelease.AssertRequiredTracksReady(stage); err == nil {
		t.Fatal("expected block on pending required")
	}
	stage.Tracks[0].Status = apprelease.TRACK_STATUS_PASSED
	if err := apprelease.AssertRequiredTracksReady(stage); err != nil {
		t.Fatal(err)
	}
	stage.Tracks[0].Status = apprelease.TRACK_STATUS_SKIPPED
	if err := apprelease.AssertRequiredTracksReady(stage); err != nil {
		t.Fatal(err)
	}
}

func TestNormalizeAndDecideTracks(t *testing.T) {
	t.Parallel()
	tracks, err := apprelease.NormalizeStageTracks([]apprelease.ReleaseStageTrack{
		{TrackKey: "e2e", Required: true},
		{TrackKey: "e2e", Required: false, Label: "dup"},
		{TrackKey: "loadtest", Required: true},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(tracks) != 2 {
		t.Fatalf("want 2 unique keys, got %d", len(tracks))
	}
	if tracks[0].Required {
		t.Fatal("later e2e should overwrite required=false")
	}
	if _, err := apprelease.NormalizeStageTracks([]apprelease.ReleaseStageTrack{{TrackKey: "nope"}}); err == nil {
		t.Fatal("unknown key")
	}

	decided, err := apprelease.ApplyTrackDecision(tracks, "loadtest", apprelease.TRACK_STATUS_PASSED, "alice", "ok")
	if err != nil {
		t.Fatal(err)
	}
	var hit *apprelease.ReleaseStageTrack
	for i := range decided {
		if decided[i].TrackKey == "loadtest" {
			hit = &decided[i]
			break
		}
	}
	if hit == nil || hit.Status != apprelease.TRACK_STATUS_PASSED || hit.DecidedBy != "alice" {
		t.Fatalf("decide failed: %+v", hit)
	}
	if hit.Note != "ok" {
		t.Fatalf("note=%q", hit.Note)
	}
}

func TestResetStageTracksOnRetreat(t *testing.T) {
	t.Parallel()
	now := apprelease.TRACK_STATUS_PASSED
	_ = now
	tracks := []apprelease.ReleaseStageTrack{
		{TrackKey: "e2e", Required: true, Status: apprelease.TRACK_STATUS_PASSED, DecidedBy: "bob"},
	}
	out := apprelease.ResetStageTracksOnRetreat(tracks)
	if out[0].Status != apprelease.TRACK_STATUS_PENDING || out[0].DecidedBy != "" {
		t.Fatalf("%+v", out[0])
	}
	if !strings.EqualFold(string(out[0].TrackKey), "e2e") {
		t.Fatal("key changed")
	}
}
