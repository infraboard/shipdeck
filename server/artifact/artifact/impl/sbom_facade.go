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

// IndexArtifactSBOM 根据 artifact 的 SBOM 证据重建规范化组件主数据与关联。
func (i *ArtifactServiceImpl) IndexArtifactSBOM(ctx context.Context, in *artifact.IndexArtifactSBOMRequest) (*artifact.SBOMIndexResult, error) {
	return artifactsbom.GetService().IndexArtifactSBOM(ctx, in)
}

// QuerySBOMComponents 按名称、版本、purl、artifact 等条件查询 SBOM 组件命中。
func (i *ArtifactServiceImpl) QuerySBOMComponents(ctx context.Context, in *artifact.QuerySBOMComponentsRequest) (*artifact.SBOMComponentHitSet, error) {
	return artifactsbom.GetService().QuerySBOMComponents(ctx, in)
}

// QueryArtifactSBOMSecurity 组合 SBOM 组件、finding 与人工评估，返回 SBOM 安全视图。
func (i *ArtifactServiceImpl) QueryArtifactSBOMSecurity(ctx context.Context, in *artifact.QueryArtifactSBOMSecurityRequest) (*artifact.ArtifactSBOMSecurityView, error) {
	return artifactsbom.GetService().QueryArtifactSBOMSecurity(ctx, in)
}

// CreateSBOMDisposition 为 finding fingerprint 创建 pending 状态的人工安全评估。
func (i *ArtifactServiceImpl) CreateSBOMDisposition(ctx context.Context, in *artifact.CreateSBOMDispositionRequest) (*artifact.ArtifactSBOMFindingDisposition, error) {
	return artifactassessment.GetService().CreateSBOMDisposition(ctx, in)
}

// QuerySBOMDispositions 查询 artifact 的人工安全评估记录。
func (i *ArtifactServiceImpl) QuerySBOMDispositions(ctx context.Context, in *artifact.QuerySBOMDispositionsRequest) (*artifact.ArtifactSBOMFindingDispositionSet, error) {
	return artifactassessment.GetService().QuerySBOMDispositions(ctx, in)
}

// ApproveSBOMDisposition 审批通过人工安全评估，使 active 评估生效。
func (i *ArtifactServiceImpl) ApproveSBOMDisposition(ctx context.Context, in *artifact.ApproveSBOMDispositionRequest) (*artifact.ArtifactSBOMFindingDisposition, error) {
	return artifactassessment.GetService().ApproveSBOMDisposition(ctx, in)
}

// RevokeSBOMDisposition 撤销一条人工安全评估。
func (i *ArtifactServiceImpl) RevokeSBOMDisposition(ctx context.Context, in *artifact.RevokeSBOMDispositionRequest) (*artifact.ArtifactSBOMFindingDisposition, error) {
	return artifactassessment.GetService().RevokeSBOMDisposition(ctx, in)
}
