package impl

import (
	"context"

	"github.com/infraboard/shipdeck/server/flow/artifact"
	artifactfinding "github.com/infraboard/shipdeck/server/flow/artifact/finding"
)

var artifactFindingService = artifactfinding.NewService()

// Compatibility facade while the Findings read subdomain moves out of impl.
func (i *ArtifactServiceImpl) QueryArtifactsByVulnerability(ctx context.Context, in *artifact.QueryArtifactsByVulnerabilityRequest) (*artifact.ArtifactVulnerabilityMatchSet, error) {
	return artifactFindingService.QueryArtifactsByVulnerability(ctx, in)
}

// FindingBaseline methods remain on the old Service as compatibility facade
// while the subdomain implementation owns the lifecycle.

func (i *ArtifactServiceImpl) CreateFindingBaseline(ctx context.Context, in *artifact.CreateFindingBaselineRequest) (*artifact.ArtifactFindingBaseline, error) {
	return artifactfinding.NewServiceWithEvidence(i).CreateFindingBaseline(ctx, in)
}

func (i *ArtifactServiceImpl) ListFindingBaselines(ctx context.Context, in *artifact.QueryFindingBaselinesRequest) (*artifact.ArtifactFindingBaselineSet, error) {
	return artifactfinding.NewServiceWithEvidence(i).ListFindingBaselines(ctx, in)
}

func (i *ArtifactServiceImpl) RevokeFindingBaseline(ctx context.Context, in *artifact.RevokeFindingBaselineRequest) (*artifact.ArtifactFindingBaseline, error) {
	return artifactfinding.NewServiceWithEvidence(i).RevokeFindingBaseline(ctx, in)
}
