package artifact

import (
	"testing"
	"time"
)

func TestBuildQualityEvalEvidenceRefs(t *testing.T) {
	now := time.Now()
	latest := map[string]*EvidenceSummary{
		"sast":  {Kind: EVIDENCE_SAST, Id: "ev-sast", Digest: "sha256:1", Status: EVIDENCE_STATUS_SUCCEEDED, RecordedAt: now},
		"sca":   {Kind: EVIDENCE_SCA, Id: "ev-sca", Digest: "sha256:2", Status: EVIDENCE_STATUS_SUCCEEDED, RecordedAt: now.Add(-time.Minute)},
		"empty": nil,
	}
	refs := BuildQualityEvalEvidenceRefs(latest)
	if len(refs) != 2 {
		t.Fatalf("want 2 refs, got %d", len(refs))
	}
	if refs[0].Kind != EVIDENCE_SAST || refs[0].EvidenceId != "ev-sast" || refs[0].Digest != "sha256:1" {
		t.Fatalf("unexpected first ref: %+v", refs[0])
	}
	if refs[1].Kind != EVIDENCE_SCA || refs[1].EvidenceId != "ev-sca" {
		t.Fatalf("unexpected second ref: %+v", refs[1])
	}
}
