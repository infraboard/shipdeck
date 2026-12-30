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

func TestSessionPhasesForDisplay(t *testing.T) {
	t.Parallel()
	got := SessionPhasesForDisplay(nil)
	if len(got) != 1 || got[0] != "formal" {
		t.Fatalf("empty -> %v", got)
	}
	got = SessionPhasesForDisplay([]string{"pre", "gray"})
	if len(got) != 3 || got[0] != "pre" || got[1] != "gray" || got[2] != "formal" {
		t.Fatalf("prod-like -> %v", got)
	}
}

func TestPhaseDeployStates(t *testing.T) {
	t.Parallel()
	rows := PhaseDeployStates(
		[]string{"pre", "gray", "formal"},
		"art-1",
		map[string]string{"pre": "art-1", "gray": "old", "formal": ""},
		map[string]bool{"pre": true, "gray": true, "formal": true},
	)
	if len(rows) != 3 {
		t.Fatalf("len %d", len(rows))
	}
	if !rows[0].Aligned || rows[0].Phase != "pre" {
		t.Fatalf("pre %+v", rows[0])
	}
	if rows[1].Aligned || rows[1].Unknown || rows[1].LiveArtifactId != "old" {
		t.Fatalf("gray %+v", rows[1])
	}
	if !rows[2].Unknown || rows[2].Aligned {
		t.Fatalf("formal %+v", rows[2])
	}
	dev := PhaseDeployStates(nil, "art-1", map[string]string{"formal": "art-1"}, map[string]bool{"formal": true})
	if len(dev) != 1 || !dev[0].Aligned || dev[0].Phase != "formal" {
		t.Fatalf("dev %+v", dev)
	}
	missing := PhaseDeployStates([]string{"pre", "formal"}, "art-1", nil, map[string]bool{"formal": true})
	if !missing[0].MissingSlot || missing[1].MissingSlot {
		t.Fatalf("missing slot %+v", missing)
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
	if err := FormalPublishReady("slot_rollout", 40, ""); err == nil {
		t.Fatal("slot_rollout must reach 100% before finishing")
	}
	if err := FormalPublishReady("slot_rollout", 100, ""); err != nil {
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

func TestFlattenLegacyPhases(t *testing.T) {
	t.Parallel()
	stage := &ReleaseStage{
		Bindings: []ServiceBinding{{ServiceId: "svc-1", ArtifactId: "art-1"}},
		Phases: []ReleasePhase{
			{
				Phase:        "pre",
				Status:       STAGE_STATUS_RELEASING,
				ExecutionRef: &ExecutionRef{ReleaseSessionId: "sess-1"},
				Members:      []PhaseMember{{ServiceId: "svc-1", SessionId: "sess-1", DeployUnitId: "pre-1"}},
				Tracks:       []ReleaseStageTrack{{TrackKey: "e2e", Status: TRACK_STATUS_PENDING}},
			},
			{Phase: "gray", Status: STAGE_STATUS_PENDING},
			{Phase: "formal", Status: STAGE_STATUS_PENDING},
		},
	}
	if !FlattenLegacyPhases(stage) {
		t.Fatal("expected flatten")
	}
	if len(stage.Phases) != 0 {
		t.Fatalf("phases left: %d", len(stage.Phases))
	}
	if len(stage.RequiredPhases) != 3 || stage.RequiredPhases[0] != "pre" {
		t.Fatalf("required %v", stage.RequiredPhases)
	}
	if stage.Bindings[0].SessionId != "sess-1" || stage.Bindings[0].DeployUnitId != "pre-1" {
		t.Fatalf("binding %#v", stage.Bindings[0])
	}
	if stage.ExecutionRef == nil || stage.ExecutionRef.ReleaseSessionId != "sess-1" {
		t.Fatalf("exec %#v", stage.ExecutionRef)
	}
	if len(stage.Tracks) != 1 || stage.Tracks[0].Step != "pre" {
		t.Fatalf("tracks %#v", stage.Tracks)
	}
	if FlattenLegacyPhases(stage) {
		t.Fatal("second flatten should be no-op")
	}
}

func TestResolveOpenReleasePhase(t *testing.T) {
	t.Parallel()
	if got := ResolveOpenReleasePhase("pre", "formal", "gray", []string{"pre", "gray", "formal"}); got != "pre" {
		t.Fatalf("legacy %s", got)
	}
	if got := ResolveOpenReleasePhase("", "pre", "gray", []string{"pre", "gray", "formal"}); got != "gray" {
		t.Fatalf("wave beats request %s", got)
	}
	if got := ResolveOpenReleasePhase("", "gray", "", []string{"pre", "gray", "formal"}); got != "gray" {
		t.Fatalf("request %s", got)
	}
	if got := ResolveOpenReleasePhase("", "", "", []string{"pre", "gray", "formal"}); got != "pre" {
		t.Fatalf("first required %s", got)
	}
	if got := ResolveOpenReleasePhase("", "", "", nil); got != "formal" {
		t.Fatalf("default %s", got)
	}
}

func TestTracksForPhasePreSecurityDefaults(t *testing.T) {
	t.Parallel()
	located := map[string]bool{"security": true}
	got := TracksForPhase(PATH_PROFILE_STANDARD, "prod", "pre", "high", located)
	if len(got) != 1 || got[0].TrackKey != "security" || got[0].Step != TRACK_STEP_PRE || !got[0].Required {
		t.Fatalf("pre high DAST: %#v", got)
	}
	if got := TracksForPhase(PATH_PROFILE_STANDARD, "prod", "pre", "critical", nil); len(got) != 0 {
		t.Fatalf("pre critical without DAST location should stay empty: %#v", got)
	}
	if got := TracksForPhase(PATH_PROFILE_STANDARD, "prod", "pre", "medium", located); len(got) != 0 {
		t.Fatalf("pre medium must not add DAST: %#v", got)
	}
	if got := TracksForPhase(PATH_PROFILE_HOTFIX, "test", "pre", "high", located); len(got) != 0 {
		t.Fatalf("hotfix must not add DAST: %#v", got)
	}
}
