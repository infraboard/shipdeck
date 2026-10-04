package impl

import (
	"testing"

	"github.com/infraboard/shipdeck/server/mdeploy/apprelease"
	releasesession "github.com/infraboard/shipdeck/server/mdeploy/release_session"
)

func TestResolveLaneOccupant(t *testing.T) {
	t.Parallel()
	rel := &apprelease.ApplicationRelease{}
	rel.Id = "ar-1"

	same := &releasesession.ReleaseSession{}
	same.ApplicationReleaseId = "ar-1"
	same.LaneId = "lane-a"
	adopt, err := resolveLaneOccupant(rel, same)
	if err != nil || !adopt {
		t.Fatalf("same AR should adopt: adopt=%v err=%v", adopt, err)
	}

	orphan := &releasesession.ReleaseSession{}
	orphan.LaneId = "lane-a"
	adopt, err = resolveLaneOccupant(rel, orphan)
	if err != nil || !adopt {
		t.Fatalf("orphan should adopt: adopt=%v err=%v", adopt, err)
	}

	foreign := &releasesession.ReleaseSession{}
	foreign.Id = "sess-foreign-123"
	foreign.ApplicationReleaseId = "ar-other"
	foreign.LaneId = "lane-a"
	adopt, err = resolveLaneOccupant(rel, foreign)
	if err == nil || adopt {
		t.Fatal("foreign AR must conflict")
	}
}

func TestOverlayActiveMemberSessions(t *testing.T) {
	t.Parallel()
	rel := &apprelease.ApplicationRelease{}
	rel.Id = "ar-1"
	rel.Stages = []apprelease.ReleaseStage{{
		StageKey:      "test",
		EnvironmentId: "env-1",
	}}

	sess := &releasesession.ReleaseSession{}
	sess.Id = "sess-1"
	sess.ServiceId = "svc-gw"
	sess.ApplicationReleaseId = "ar-1"
	sess.ReleasePhase = "formal"
	sess.SessionType = releasesession.SESSION_CANARY
	sess.Status = releasesession.SESSION_STATUS_AWAITING_USER

	views := []apprelease.MemberExecutionView{{
		StageKey:  "test",
		ServiceId: "svc-gw",
	}}
	snaps := map[string]apprelease.SessionExecSnap{
		"sess-1": {Type: "canary", Status: "awaiting_user", CurrentPhase: "formal"},
	}
	active := map[string][]*releasesession.ReleaseSession{
		"test": {sess},
	}
	out := overlayActiveMemberSessions(rel, views, active, snaps)
	if out[0].SessionId != "sess-1" {
		t.Fatalf("expected overlay session, got %q", out[0].SessionId)
	}
	if out[0].SessionType != "canary" || out[0].SessionStatus != "awaiting_user" {
		t.Fatalf("snap not filled: %+v", out[0])
	}
}
