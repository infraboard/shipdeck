// Package finding is the Artifact Security Findings read subdomain. It owns
// CVE/vulnerability-to-artifact lookup. Snapshot/baseline mutation is still
// being moved from artifact/impl in subsequent slices.
package finding

import (
	"context"

	"github.com/infraboard/shipdeck/server/flow/artifact"
)

type Service interface {
	QueryArtifactsByVulnerability(ctx context.Context, in *artifact.QueryArtifactsByVulnerabilityRequest) (*artifact.ArtifactVulnerabilityMatchSet, error)
}

type ServiceImpl struct{}

func NewService() Service { return &ServiceImpl{} }
