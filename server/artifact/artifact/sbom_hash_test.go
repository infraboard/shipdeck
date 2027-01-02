package artifact

import (
	"strings"
	"testing"
)

func TestReportEvidenceSBOMSha256Binding(t *testing.T) {
	hex64 := strings.Repeat("a", 64)
	r := &ReportEvidenceRequest{Kind: EVIDENCE_SBOM, Digest: "sha256:abc", Namespace: "ns", SBOMSha256: hex64}
	r.Normalize()
	if r.SBOMSha256 != "sha256:"+hex64 {
		t.Fatalf("normalized hash = %q", r.SBOMSha256)
	}
	if err := r.Validate(); err != nil {
		t.Fatalf("valid hash rejected: %v", err)
	}
	r.SBOMSha256 = "not-a-sha256"
	if err := r.Validate(); err == nil {
		t.Fatal("invalid sbom_sha256 must be rejected")
	}
	r.SBOMSha256 = ""
	if err := r.Validate(); err != nil {
		t.Fatalf("historical evidence without hash should remain valid: %v", err)
	}
}
