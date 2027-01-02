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
