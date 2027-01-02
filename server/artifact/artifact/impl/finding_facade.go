package impl

import (
	"context"

	"github.com/infraboard/shipdeck/server/artifact/artifact"
	artifactfinding "github.com/infraboard/shipdeck/server/artifact/finding"
)

// Compatibility facade while the Findings read subdomain moves out of impl.
func (i *ArtifactServiceImpl) QueryArtifactsByVulnerability(ctx context.Context, in *artifact.QueryArtifactsByVulnerabilityRequest) (*artifact.ArtifactVulnerabilityMatchSet, error) {
	return artifactfinding.GetService().QueryArtifactsByVulnerability(ctx, in)
}

// FindingBaseline methods remain on the old Service as compatibility facade
// while the subdomain implementation owns the lifecycle.

func (i *ArtifactServiceImpl) CreateFindingBaseline(ctx context.Context, in *artifact.CreateFindingBaselineRequest) (*artifact.ArtifactFindingBaseline, error) {
	return artifactfinding.GetService().CreateFindingBaseline(ctx, in)
}

func (i *ArtifactServiceImpl) ListFindingBaselines(ctx context.Context, in *artifact.QueryFindingBaselinesRequest) (*artifact.ArtifactFindingBaselineSet, error) {
	return artifactfinding.GetService().ListFindingBaselines(ctx, in)
}

func (i *ArtifactServiceImpl) RevokeFindingBaseline(ctx context.Context, in *artifact.RevokeFindingBaselineRequest) (*artifact.ArtifactFindingBaseline, error) {
	return artifactfinding.GetService().RevokeFindingBaseline(ctx, in)
}
