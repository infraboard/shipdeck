package impl

import (
	"context"

	"github.com/infraboard/shipdeck/server/artifact/artifact"
	artifactfinding "github.com/infraboard/shipdeck/server/artifact/finding"
)

// QueryArtifactsByVulnerability 是旧 artifact.Service 到 Findings 领域查询的兼容 facade。
func (i *ArtifactServiceImpl) QueryArtifactsByVulnerability(ctx context.Context, in *artifact.QueryArtifactsByVulnerabilityRequest) (*artifact.ArtifactVulnerabilityMatchSet, error) {
	return artifactfinding.GetService().QueryArtifactsByVulnerability(ctx, in)
}

// FindingBaseline methods remain on the old Service as compatibility facade
// while the subdomain implementation owns the lifecycle.

// CreateFindingBaseline 基于来源 artifact 的证据创建有期限的存量 finding baseline。
func (i *ArtifactServiceImpl) CreateFindingBaseline(ctx context.Context, in *artifact.CreateFindingBaselineRequest) (*artifact.ArtifactFindingBaseline, error) {
	return artifactfinding.GetService().CreateFindingBaseline(ctx, in)
}

// ListFindingBaselines 查询当前空间下的 finding baseline。
func (i *ArtifactServiceImpl) ListFindingBaselines(ctx context.Context, in *artifact.QueryFindingBaselinesRequest) (*artifact.ArtifactFindingBaselineSet, error) {
	return artifactfinding.GetService().ListFindingBaselines(ctx, in)
}

// RevokeFindingBaseline 撤销指定 finding baseline。
func (i *ArtifactServiceImpl) RevokeFindingBaseline(ctx context.Context, in *artifact.RevokeFindingBaselineRequest) (*artifact.ArtifactFindingBaseline, error) {
	return artifactfinding.GetService().RevokeFindingBaseline(ctx, in)
}
