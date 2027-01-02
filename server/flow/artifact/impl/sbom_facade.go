package impl

import (
	"context"

	"github.com/infraboard/shipdeck/server/flow/artifact"
	artifactsbom "github.com/infraboard/shipdeck/server/flow/artifact/sbom"
)

// The old artifact.Service SBOM methods are compatibility facade wrappers while
// the SBOM implementation moves to the artifact/sbom subdomain. New callers
// should use the subdomain Service directly.
var artifactSBOMService = artifactsbom.NewService()

func (i *ArtifactServiceImpl) IndexArtifactSBOM(ctx context.Context, in *artifact.IndexArtifactSBOMRequest) (*artifact.SBOMIndexResult, error) {
	return artifactSBOMService.IndexArtifactSBOM(ctx, in)
}

func (i *ArtifactServiceImpl) QuerySBOMComponents(ctx context.Context, in *artifact.QuerySBOMComponentsRequest) (*artifact.SBOMComponentHitSet, error) {
	return artifactSBOMService.QuerySBOMComponents(ctx, in)
}

func (i *ArtifactServiceImpl) QueryArtifactSBOMSecurity(ctx context.Context, in *artifact.QueryArtifactSBOMSecurityRequest) (*artifact.ArtifactSBOMSecurityView, error) {
	return artifactSBOMService.QueryArtifactSBOMSecurity(ctx, in)
}
