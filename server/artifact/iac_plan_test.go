package artifact

import "testing"

func TestIacPlanEvidenceKindAndGate(t *testing.T) {
	if !ValidEvidenceKind(string(EVIDENCE_IAC_PLAN)) {
		t.Fatal("iac_plan must be a valid evidence kind")
	}
	if EvidenceTable(EVIDENCE_IAC_PLAN) != "mflow_artifact_iac_plans" {
		t.Fatalf("unexpected table %q", EvidenceTable(EVIDENCE_IAC_PLAN))
	}
	rule := QualityRule{Kind: EVIDENCE_IAC_PLAN, MaxCritical: intPtr(0), MaxHigh: intPtr(0)}
	pass, reasons := EvaluateAgainstProfile(&ArtifactQualityProfile{Enabled: true, Rules: []QualityRule{rule}}, map[string]*EvidenceSummary{
		"iac_plan": {Kind: EVIDENCE_IAC_PLAN, Status: EVIDENCE_STATUS_SUCCEEDED, Metrics: map[string]any{"critical": 1, "high": 0}},
	})
	if pass || len(reasons) != 1 || reasons[0].Passed {
		t.Fatalf("critical IaC finding must fail: pass=%v reasons=%+v", pass, reasons)
	}
	pass, _ = EvaluateAgainstProfile(&ArtifactQualityProfile{Enabled: true, Rules: []QualityRule{rule}}, map[string]*EvidenceSummary{
		"iac_plan": {Kind: EVIDENCE_IAC_PLAN, Status: EVIDENCE_STATUS_SUCCEEDED, Metrics: map[string]any{"critical": 0, "high": 0}},
	})
	if !pass {
		t.Fatal("clean IaC plan should pass")
	}
}
