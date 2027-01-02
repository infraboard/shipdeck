// Package sbom is the Artifact Security SBOM subdomain: artifact component
// inventory, component query and the composed SBOM security view.
//
// It may import the shared artifact value types, but must not import
// artifact/impl, artifact/api, or runtime/deployment packages.
package sbom

import (
	"context"

	"github.com/infraboard/shipdeck/server/artifact/artifact"
)

type Service interface {
	IndexArtifactSBOM(ctx context.Context, in *artifact.IndexArtifactSBOMRequest) (*artifact.SBOMIndexResult, error)
	QuerySBOMComponents(ctx context.Context, in *artifact.QuerySBOMComponentsRequest) (*artifact.SBOMComponentHitSet, error)
	QueryArtifactSBOMSecurity(ctx context.Context, in *artifact.QueryArtifactSBOMSecurityRequest) (*artifact.ArtifactSBOMSecurityView, error)
}

// ServiceImpl is stateless; persistence comes from datasource.DBFromCtx(ctx).
type ServiceImpl struct{}

func NewService() Service { return &ServiceImpl{} }
