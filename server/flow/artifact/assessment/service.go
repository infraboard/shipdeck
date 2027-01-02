// Package assessment is the Artifact Security manual-assessment subdomain:
// security-team labels attached to concrete artifact finding fingerprints.
package assessment

import (
	"context"

	"github.com/infraboard/shipdeck/server/flow/artifact"
	artifactsbom "github.com/infraboard/shipdeck/server/flow/artifact/sbom"
)

type Service interface {
	CreateSBOMDisposition(ctx context.Context, in *artifact.CreateSBOMDispositionRequest) (*artifact.ArtifactSBOMFindingDisposition, error)
	QuerySBOMDispositions(ctx context.Context, in *artifact.QuerySBOMDispositionsRequest) (*artifact.ArtifactSBOMFindingDispositionSet, error)
	ApproveSBOMDisposition(ctx context.Context, in *artifact.ApproveSBOMDispositionRequest) (*artifact.ArtifactSBOMFindingDisposition, error)
	RevokeSBOMDisposition(ctx context.Context, in *artifact.RevokeSBOMDispositionRequest) (*artifact.ArtifactSBOMFindingDisposition, error)
}

// ServiceImpl depends on the SBOM subdomain for validating that a finding
// fingerprint exists in the current SBOM security view. It uses datasource for
// its own disposition table only.
type ServiceImpl struct {
	sbomSvc artifactsbom.Service
}

func NewService() Service { return &ServiceImpl{sbomSvc: artifactsbom.NewService()} }
