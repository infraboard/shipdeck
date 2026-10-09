package apprelease

import "testing"

func TestAssessCDReadinessMissingUnit(t *testing.T) {
	row := AssessCDReadiness("svc", "env", CDReadinessSnapshot{})
	if len(row.Blockers) != 1 || row.Blockers[0].Code != BlockerMissingUnit {
		t.Fatalf("%+v", row.Blockers)
	}
}

func TestAssessCDReadinessMultiSlotDefaultsSlotRollout(t *testing.T) {
	// 双槽档案没声明放量方式：开会话即定型，默认「灰度」(slot_rollout)，其次「金丝雀」。
	// 不再报 session_type_ambiguous（用户可在创建页显式改选）。
	row := AssessCDReadiness("svc", "env", CDReadinessSnapshot{
		Units:        []CDUnitBrief{{Id: "u1", Shape: "multi_slot"}},
		Shape:        "multi_slot",
		NeedsTraffic: true,
		HasArtifact:  true,
	})
	for _, b := range row.Blockers {
		if b.Code == BlockerSessionTypeAmbiguous {
			t.Fatalf("multi_slot must not be ambiguous now, got %+v", row.Blockers)
		}
	}
	want := []string{"slot_rollout", "canary"}
	if len(row.AllowedSessionTypes) != len(want) {
		t.Fatalf("allowed=%v want %v", row.AllowedSessionTypes, want)
	}
	for i, v := range want {
		if row.AllowedSessionTypes[i] != v {
			t.Fatalf("allowed=%v want %v", row.AllowedSessionTypes, want)
		}
	}
}

func TestAssessCDReadinessMultiSlotIntendedCanary(t *testing.T) {
	row := AssessCDReadiness("svc", "env", CDReadinessSnapshot{
		Units:               []CDUnitBrief{{Id: "u1", Shape: "multi_slot"}},
		Shape:               "multi_slot",
		IntendedSessionType: "canary",
		HasArtifact:         true,
	})
	if len(row.AllowedSessionTypes) != 1 || row.AllowedSessionTypes[0] != "canary" {
		t.Fatalf("allowed=%v", row.AllowedSessionTypes)
	}
}

func TestAssessCDReadinessAccessIsWarning(t *testing.T) {
	row := AssessCDReadiness("svc", "env", CDReadinessSnapshot{
		Units:          []CDUnitBrief{{Id: "u1", Shape: "single"}},
		Shape:          "single",
		HasArtifact:    true,
		AccessUnbound:  true,
		LatestArtifact: &CDArtifactBrief{Id: "a1", Tag: "v1"},
		GateResult:     &CDGateResult{Blocked: false, OnFail: "warn"},
	})
	if len(row.Blockers) != 0 {
		t.Fatalf("access must not hard-block: %+v", row.Blockers)
	}
	if len(row.Warnings) != 1 || row.Warnings[0].Code != BlockerAccessUnbound {
		t.Fatalf("want access warning, got %+v", row.Warnings)
	}
	if row.LatestArtifact == nil || row.LatestArtifact.Id != "a1" {
		t.Fatalf("latest_artifact: %+v", row.LatestArtifact)
	}
	if row.GateResult == nil || row.GateResult.OnFail != "warn" {
		t.Fatalf("gate_result: %+v", row.GateResult)
	}
}

func TestCatalogCDBlockersComplete(t *testing.T) {
	cat := DefaultApplicationReleaseCatalog()
	want := []string{
		BlockerMissingUnit, BlockerLaneIncomplete, BlockerTrafficUnbound,
		BlockerNoArtifact, BlockerGateBlock, BlockerAdmissionRequired,
		BlockerSessionTypeAmbiguous, BlockerShapeSessionMismatch, BlockerAccessUnbound,
	}
	got := map[string]bool{}
	for _, o := range cat.CDBlockers {
		if o != nil {
			got[o.Value] = true
		}
	}
	for _, code := range want {
		if !got[code] {
			t.Errorf("catalog missing cd_blocker %s", code)
		}
	}
}
