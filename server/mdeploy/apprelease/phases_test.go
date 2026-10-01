package apprelease

import (
	"strings"
	"testing"
)

func TestClosedReleaseRemediationError(t *testing.T) {
	t.Parallel()
	if err := ClosedReleaseRemediationError(RELEASE_STATUS_IN_PROGRESS); err != nil {
		t.Fatal(err)
	}
	if err := ClosedReleaseRemediationError(RELEASE_STATUS_DRAFT); err == nil {
		t.Fatal("draft must not start rollback")
	}
	for _, st := range []RELEASE_STATUS{RELEASE_STATUS_COMPLETED, RELEASE_STATUS_ABORTED, RELEASE_STATUS_FAILED} {
		err := ClosedReleaseRemediationError(st)
		if err == nil || !strings.Contains(err.Error(), "新建发版单") {
			t.Fatalf("%s: %v", st, err)
		}
	}
}

func TestEffectiveReleasePhases(t *testing.T) {
	t.Parallel()
	prod, err := EffectiveReleasePhases(PATH_PROFILE_STANDARD, "prod", nil)
	if err != nil || len(prod) != 3 || prod[0] != "pre" || prod[2] != "formal" {
		t.Fatalf("%v %v", prod, err)
	}
	dev, err := EffectiveReleasePhases(PATH_PROFILE_STANDARD, "test", nil)
	if err != nil || len(dev) != 1 || dev[0] != "formal" {
		t.Fatalf("%v %v", dev, err)
	}
	hotfix, err := EffectiveReleasePhases(PATH_PROFILE_HOTFIX, "prod", []PhasePlan{{
		EnvType: "prod",
		Phases:  []string{"pre", "gray", "formal"},
	}})
	if err != nil || len(hotfix) != 1 || hotfix[0] != "formal" {
		t.Fatalf("hotfix %v %v", hotfix, err)
	}
	custom, err := EffectiveReleasePhases(PATH_PROFILE_STANDARD, "test", []PhasePlan{{
		EnvType: "test",
		Phases:  []string{"gray"},
	}})
	if err != nil || len(custom) != 2 || custom[0] != "gray" || custom[1] != "formal" {
		t.Fatalf("custom %v %v", custom, err)
	}
	if _, err := NormalizeReleasePhases([]string{"canary"}, false); err == nil {
		t.Fatal("canary is not a phase")
	}
}

func TestTracksForPhase(t *testing.T) {
	t.Parallel()
	if got := TracksForPhase(PATH_PROFILE_STANDARD, "prod", "pre", "critical", nil); len(got) != 0 {
		t.Fatalf("pre %v", got)
	}
	gray := TracksForPhase(PATH_PROFILE_STANDARD, "prod", "gray", "low", map[string]bool{"e2e": true})
	if len(gray) != 1 || gray[0].TrackKey != "e2e" || !gray[0].Required || gray[0].Step != TRACK_STEP_GRAY {
		t.Fatalf("%#v", gray)
	}
	pending := TracksForPhase(PATH_PROFILE_STANDARD, "prod", "gray", "critical", nil)
	if len(pending) != 1 || pending[0].Required {
		t.Fatalf("unlocated gray e2e stays optional pending: %#v", pending)
	}
	formal := TracksForPhase(PATH_PROFILE_STANDARD, "test", "formal", "medium", map[string]bool{"e2e": true})
	if len(formal) == 0 || formal[0].Step != TRACK_STEP_FORMAL {
		t.Fatalf("%#v", formal)
	}
	if got := TracksForPhase(PATH_PROFILE_STANDARD, "prod", "formal", "critical", nil); len(got) != 0 {
		t.Fatalf("prod formal %v", got)
	}
	flat := TracksForRequiredPhases(PATH_PROFILE_STANDARD, "prod", []string{"pre", "gray", "formal"}, "low", map[string]bool{"e2e": true})
	if len(flat) != 1 || flat[0].Step != TRACK_STEP_GRAY {
		t.Fatalf("prod required phases only prefill gray e2e, got %#v", flat)
	}
}

func TestPublishReady(t *testing.T) {
	t.Parallel()
	if err := FormalPublishReady("canary", 5, ""); err == nil {
		t.Fatal("canary with weight>0 is still rolling out")
	}
	if err := FormalPublishReady("canary", 100, ""); err == nil {
		t.Fatal("canary at 100% still needs weight back to 0 on stable")
	}
	if err := FormalPublishReady("canary", 0, ""); err != nil {
		t.Fatal(err)
	}
	if err := FormalPublishReady("blue_green", 0, ""); err == nil {
		t.Fatal("blue-green must switch first")
	}
	if err := FormalPublishReady("direct", 0, ""); err != nil {
		t.Fatal(err)
	}
	if err := FormalPublishReady("gray", 0, ""); err == nil || !strings.Contains(err.Error(), "主流量槽未就绪") {
		t.Fatal("gray archive on formal must switch main traffic")
	}
	if err := FormalPublishReady("gray", 0, "slot_b"); err != nil {
		t.Fatal(err)
	}
	if err := GrayPublishReady(false); err == nil {
		t.Fatal("gray needs the whitelist")
	}
	if err := GrayPublishReady(true); err != nil {
		t.Fatal(err)
	}
}

func TestEarlierPhasesBlockNext(t *testing.T) {
	t.Parallel()
	stage := &ReleaseStage{Phases: []ReleasePhase{
		{Phase: "gray", Tracks: []ReleaseStageTrack{{TrackKey: "e2e", Required: true, Status: TRACK_STATUS_PENDING}}},
		{Phase: "formal"},
	}}
	if err := EarlierPhasesReady(stage, "formal"); err == nil {
		t.Fatal("gray e2e still pending")
	}
	stage.Phases[0].Tracks[0].Status = TRACK_STATUS_PASSED
	if err := EarlierPhasesReady(stage, "formal"); err != nil {
		t.Fatal(err)
	}
}

func TestSessionPurposeReady(t *testing.T) {
	t.Parallel()
	if err := SessionPurposeReady("gray", "pre", nil, false, 1); err == nil {
		t.Fatal("gray track must wait until the session reaches gray")
	}
	if err := SessionPurposeReady("gray", "gray", nil, false, 1); err == nil {
		t.Fatal("gray track needs the whitelist")
	}
	if err := SessionPurposeReady("gray", "gray", nil, true, 0); err != nil {
		t.Fatal(err)
	}
	if err := SessionPurposeReady("gray", "gray", []string{"gray"}, false, 0); err != nil {
		t.Fatal(err)
	}
	if err := SessionPurposeReady("gray", "formal", nil, false, 0); err != nil {
		t.Fatal(err)
	}
	if err := SessionPurposeReady("pre", "pre", nil, false, 0); err == nil {
		t.Fatal("pre track needs a deploy")
	}
	if err := SessionPurposeReady("pre", "pre", nil, false, 1); err != nil {
		t.Fatal(err)
	}
}

func TestGrayCandidateSessionID(t *testing.T) {
	t.Parallel()
	stage := &ReleaseStage{Bindings: []ServiceBinding{{ServiceId: "web", SessionId: "from-binding"}}}
	phase := &ReleasePhase{Members: []PhaseMember{{ServiceId: "web", SessionId: "from-phase"}}}
	if got := GrayCandidateSessionID(stage, phase, "web"); got != "from-phase" {
		t.Fatalf("phase member wins: %s", got)
	}
	if got := GrayCandidateSessionID(stage, nil, "web"); got != "from-binding" {
		t.Fatalf("binding: %s", got)
	}
}

func TestTrackTargetModeForPhase(t *testing.T) {
	t.Parallel()
	if TrackTargetModeForPhase("pre", TRACK_STEP_FORMAL) != "pre" {
		t.Fatal("pre entry")
	}
	if TrackTargetModeForPhase("gray", "") != "candidate" || TrackTargetModeForPhase("formal", "") != "public" {
		t.Fatal("phase mode")
	}
	if TrackTargetMode(TRACK_STEP_GRAY) != "candidate" {
		t.Fatal("old gray step")
	}
}

func TestCurrentReleasePhase(t *testing.T) {
	t.Parallel()
	stage := &ReleaseStage{Phases: []ReleasePhase{
		{Phase: "pre", Status: STAGE_STATUS_VERIFIED},
		{Phase: "gray", Status: STAGE_STATUS_PENDING},
		{Phase: "formal", Status: STAGE_STATUS_PENDING},
	}}
	cur := CurrentReleasePhase(stage)
	if cur == nil || cur.Phase != "gray" {
		t.Fatalf("%v", cur)
	}
}
