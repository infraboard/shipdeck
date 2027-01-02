package impl

import (
	"context"
	"testing"

	"github.com/infraboard/shipdeck/server/artifact/artifact"
	"github.com/infraboard/shipdeck/server/artifact/attestation"
)

type attestationEvidenceStub struct {
	bundle *artifact.ArtifactEvidenceBundle
}

func (s *attestationEvidenceStub) ListArtifactEvidence(context.Context, *artifact.ListArtifactEvidenceRequest) (*artifact.ArtifactEvidenceBundle, error) {
	return s.bundle, nil
}

func TestQueryAttestationStatus(t *testing.T) {
	bundle := &artifact.ArtifactEvidenceBundle{
		ArtifactId: "a1", Digest: "sha256:1",
		Latest: map[string]*artifact.EvidenceSummary{
			"provenance": {Kind: artifact.EVIDENCE_PROVENANCE, Metrics: map[string]any{"verified": true}},
			"signature":  {Kind: artifact.EVIDENCE_SIGNATURE, Metrics: map[string]any{"verified": false}},
		},
	}
	v, err := NewService(&attestationEvidenceStub{bundle: bundle}).Query(context.Background(), &attestation.QueryAttestationRequest{ArtifactId: "a1", Namespace: "ns"})
	if err != nil {
		t.Fatal(err)
	}
	if !v.ProvenanceVerified || v.SignatureVerified || v.Provenance == nil || v.Signature == nil {
		t.Fatalf("unexpected view: %+v", v)
	}
}
