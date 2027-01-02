// Package attestation is the Artifact Security attestation read subdomain:
// signature / provenance verification facts for an artifact digest.
package attestation

import (
	"context"

	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/shipdeck/server/artifact/artifact"
)

const APP_NAME = "artifact_attestation"

func GetService() Service { return ioc.Controller().Get(APP_NAME).(Service) }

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
