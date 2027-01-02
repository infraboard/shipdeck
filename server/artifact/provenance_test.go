package artifact

import (
	"testing"
	"time"
)

func TestProvenanceEvidenceKindIsValid(t *testing.T) {
	if !ValidEvidenceKind(string(EVIDENCE_PROVENANCE)) {
		t.Fatal("provenance must be a valid evidence kind")
	}
	if EvidenceTable(EVIDENCE_PROVENANCE) != "mflow_artifact_provenances" {
		t.Fatalf("unexpected provenance table: %q", EvidenceTable(EVIDENCE_PROVENANCE))
	}
}

func TestEvaluateProvenanceRequiresVerifiedWhenGatePassedRequested(t *testing.T) {
	rule := QualityRule{Kind: EVIDENCE_PROVENANCE, Require: true, RequireGatePassed: true}
	pass, reasons := EvaluateAgainstProfile(&ArtifactQualityProfile{Enabled: true, Rules: []QualityRule{rule}}, map[string]*EvidenceSummary{
		"provenance": {Kind: EVIDENCE_PROVENANCE, Status: EVIDENCE_STATUS_SUCCEEDED, Metrics: map[string]any{"verified": true}, RecordedAt: time.Now()},
	})
	if !pass || len(reasons) != 1 || !reasons[0].Passed {
		t.Fatalf("verified provenance should pass: pass=%v reasons=%+v", pass, reasons)
	}
	pass, reasons = EvaluateAgainstProfile(&ArtifactQualityProfile{Enabled: true, Rules: []QualityRule{rule}}, map[string]*EvidenceSummary{
		"provenance": {Kind: EVIDENCE_PROVENANCE, Status: EVIDENCE_STATUS_SUCCEEDED, Metrics: map[string]any{"verified": false}, RecordedAt: time.Now()},
	})
	if pass || len(reasons) != 1 || reasons[0].Passed {
		t.Fatalf("unverified provenance should fail: pass=%v reasons=%+v", pass, reasons)
	}
}
