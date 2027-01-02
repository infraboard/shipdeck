// Package sbom 是 Artifact Security 的 SBOM 子域：维护规范化组件主数据、artifact 关联和组合安全视图。
// 本包只依赖共享 artifact 契约，不依赖 core api/impl 或 mdeploy。
package sbom

import (
	"context"

	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/shipdeck/server/artifact/artifact"
)

// APP_NAME 是 sbom 领域的 IoC 组件名；使用 artifact_ 前缀避免与其它领域重名。
const APP_NAME = "artifact_sbom"

// GetService 从 IoC 容器返回 sbom 领域的 Service 实现。
func GetService() Service { return ioc.Controller().Get(APP_NAME).(Service) }

// Service 定义 sbom 领域对外提供的业务能力。
type Service interface {
	// IndexArtifactSBOM 根据 artifact 的 SBOM 证据重建规范化组件主数据与 artifact 关联。
	IndexArtifactSBOM(ctx context.Context, in *artifact.IndexArtifactSBOMRequest) (*artifact.SBOMIndexResult, error)
	// QuerySBOMComponents 按名称、版本、purl、artifact 等条件查询 SBOM 组件命中。
	QuerySBOMComponents(ctx context.Context, in *artifact.QuerySBOMComponentsRequest) (*artifact.SBOMComponentHitSet, error)
	// QueryArtifactSBOMSecurity 组合 SBOM 组件、finding snapshot 与 active 人工评估，返回组件级安全视图。
	QueryArtifactSBOMSecurity(ctx context.Context, in *artifact.QueryArtifactSBOMSecurityRequest) (*artifact.ArtifactSBOMSecurityView, error)
}
