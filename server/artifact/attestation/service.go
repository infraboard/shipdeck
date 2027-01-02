// Package attestation is the Artifact Security attestation read subdomain:
// signature / provenance verification facts for an artifact digest.
package attestation

import (
	"context"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/shipdeck/server/artifact/artifact"
)

type EvidenceReader interface {
	ListArtifactEvidence(ctx context.Context, in *artifact.ListArtifactEvidenceRequest) (*artifact.ArtifactEvidenceBundle, error)
}

type AttestationView struct {
	ArtifactId         string                    `json:"artifact_id"`
	Digest             string                    `json:"digest,omitempty"`
	Provenance         *artifact.EvidenceSummary `json:"provenance,omitempty"`
	Signature          *artifact.EvidenceSummary `json:"signature,omitempty"`
	ProvenanceVerified bool                      `json:"provenance_verified"`
	SignatureVerified  bool                      `json:"signature_verified"`
}

type Service interface {
	Query(ctx context.Context, in *QueryAttestationRequest) (*AttestationView, error)
}

type QueryAttestationRequest struct {
	ArtifactId string `json:"-"`
	Namespace  string `json:"-"`
}

type ServiceImpl struct {
	evidence EvidenceReader
}

func NewService(evidence EvidenceReader) Service { return &ServiceImpl{evidence: evidence} }

func (i *ServiceImpl) Query(ctx context.Context, in *QueryAttestationRequest) (*AttestationView, error) {
	if in == nil || in.ArtifactId == "" {
		return nil, exception.NewBadRequest("artifact_id is required")
	}
	bundle, err := i.evidence.ListArtifactEvidence(ctx, &artifact.ListArtifactEvidenceRequest{
		ArtifactId: in.ArtifactId, Namespace: in.Namespace,
	})
	if err != nil {
		return nil, err
	}
	view := &AttestationView{ArtifactId: bundle.ArtifactId, Digest: bundle.Digest}
	if ev := bundle.Latest[string(artifact.EVIDENCE_PROVENANCE)]; ev != nil {
		view.Provenance = ev
		view.ProvenanceVerified = metricBool(ev.Metrics, "verified")
	}
	if ev := bundle.Latest[string(artifact.EVIDENCE_SIGNATURE)]; ev != nil {
		view.Signature = ev
		view.SignatureVerified = metricBool(ev.Metrics, "verified")
	}
	return view, nil
}

func metricBool(metrics map[string]any, key string) bool {
	if metrics == nil {
		return false
	}
	v, ok := metrics[key].(bool)
	return ok && v
}
