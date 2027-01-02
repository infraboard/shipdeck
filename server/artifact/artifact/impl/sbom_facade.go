package impl

import (
	"context"

	"github.com/infraboard/shipdeck/server/artifact/artifact"
	artifactassessment "github.com/infraboard/shipdeck/server/artifact/assessment"
	artifactsbom "github.com/infraboard/shipdeck/server/artifact/sbom"
)

// The old artifact.Service SBOM methods are compatibility facade wrappers while
// the SBOM implementation moves to the artifact/sbom subdomain. New callers
// should use the subdomain Service directly.

func (i *ArtifactServiceImpl) IndexArtifactSBOM(ctx context.Context, in *artifact.IndexArtifactSBOMRequest) (*artifact.SBOMIndexResult, error) {
	return artifactsbom.GetService().IndexArtifactSBOM(ctx, in)
}

func (i *ArtifactServiceImpl) QuerySBOMComponents(ctx context.Context, in *artifact.QuerySBOMComponentsRequest) (*artifact.SBOMComponentHitSet, error) {
	return artifactsbom.GetService().QuerySBOMComponents(ctx, in)
}

func (i *ArtifactServiceImpl) QueryArtifactSBOMSecurity(ctx context.Context, in *artifact.QueryArtifactSBOMSecurityRequest) (*artifact.ArtifactSBOMSecurityView, error) {
	return artifactsbom.GetService().QueryArtifactSBOMSecurity(ctx, in)
}

func (i *ArtifactServiceImpl) CreateSBOMDisposition(ctx context.Context, in *artifact.CreateSBOMDispositionRequest) (*artifact.ArtifactSBOMFindingDisposition, error) {
	return artifactassessment.GetService().CreateSBOMDisposition(ctx, in)
}

func (i *ArtifactServiceImpl) QuerySBOMDispositions(ctx context.Context, in *artifact.QuerySBOMDispositionsRequest) (*artifact.ArtifactSBOMFindingDispositionSet, error) {
	return artifactassessment.GetService().QuerySBOMDispositions(ctx, in)
}

func (i *ArtifactServiceImpl) ApproveSBOMDisposition(ctx context.Context, in *artifact.ApproveSBOMDispositionRequest) (*artifact.ArtifactSBOMFindingDisposition, error) {
	return artifactassessment.GetService().ApproveSBOMDisposition(ctx, in)
}

func (i *ArtifactServiceImpl) RevokeSBOMDisposition(ctx context.Context, in *artifact.RevokeSBOMDispositionRequest) (*artifact.ArtifactSBOMFindingDisposition, error) {
	return artifactassessment.GetService().RevokeSBOMDisposition(ctx, in)
}
