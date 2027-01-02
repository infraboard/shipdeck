// Package policy is the Artifact Security policy subdomain. This slice owns
// quality-gate waiver records and evaluation-time waiver lookup.
package policy

import (
	"context"
	"time"

	"github.com/infraboard/shipdeck/server/flow/artifact"
)

type Service interface {
	CreateQualityWaiver(ctx context.Context, in *artifact.CreateArtifactQualityWaiverRequest) (*artifact.ArtifactQualityWaiver, error)
	ListQualityWaivers(ctx context.Context, in *artifact.QueryArtifactQualityWaiversRequest) (*artifact.ArtifactQualityWaiverSet, error)
	ApproveQualityWaiver(ctx context.Context, in *artifact.ApproveArtifactQualityWaiverRequest) (*artifact.ArtifactQualityWaiver, error)
	RevokeQualityWaiver(ctx context.Context, in *artifact.RevokeArtifactQualityWaiverRequest) (*artifact.ArtifactQualityWaiver, error)
	ListActiveQualityWaiversForEval(ctx context.Context, namespace, serviceID, environmentID string, now time.Time) ([]*artifact.ArtifactQualityWaiver, error)
}

type ServiceImpl struct{}

func NewService() Service { return &ServiceImpl{} }
