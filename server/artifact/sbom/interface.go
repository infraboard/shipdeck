// Package sbom is the Artifact Security SBOM subdomain: artifact component
// inventory, component query and the composed SBOM security view.
//
// It may import the shared artifact value types, but must not import
// artifact/impl, artifact/api, or runtime/deployment packages.
package sbom

import (
	"context"

	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/shipdeck/server/artifact/artifact"
)

const APP_NAME = "artifact_sbom"

func GetService() Service { return ioc.Controller().Get(APP_NAME).(Service) }

type Service interface {
	IndexArtifactSBOM(ctx context.Context, in *artifact.IndexArtifactSBOMRequest) (*artifact.SBOMIndexResult, error)
	QuerySBOMComponents(ctx context.Context, in *artifact.QuerySBOMComponentsRequest) (*artifact.SBOMComponentHitSet, error)
	QueryArtifactSBOMSecurity(ctx context.Context, in *artifact.QueryArtifactSBOMSecurityRequest) (*artifact.ArtifactSBOMSecurityView, error)
}
