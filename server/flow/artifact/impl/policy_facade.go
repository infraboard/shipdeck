package impl

import (
	"context"
	"time"

	"github.com/infraboard/shipdeck/server/flow/artifact"
	artifactpolicy "github.com/infraboard/shipdeck/server/flow/artifact/policy"
)

var artifactPolicyService = artifactpolicy.NewService()

func (i *ArtifactServiceImpl) CreateQualityWaiver(ctx context.Context, in *artifact.CreateArtifactQualityWaiverRequest) (*artifact.ArtifactQualityWaiver, error) {
	return artifactPolicyService.CreateQualityWaiver(ctx, in)
}

func (i *ArtifactServiceImpl) ListQualityWaivers(ctx context.Context, in *artifact.QueryArtifactQualityWaiversRequest) (*artifact.ArtifactQualityWaiverSet, error) {
	return artifactPolicyService.ListQualityWaivers(ctx, in)
}

func (i *ArtifactServiceImpl) ApproveQualityWaiver(ctx context.Context, in *artifact.ApproveArtifactQualityWaiverRequest) (*artifact.ArtifactQualityWaiver, error) {
	return artifactPolicyService.ApproveQualityWaiver(ctx, in)
}

func (i *ArtifactServiceImpl) RevokeQualityWaiver(ctx context.Context, in *artifact.RevokeArtifactQualityWaiverRequest) (*artifact.ArtifactQualityWaiver, error) {
	return artifactPolicyService.RevokeQualityWaiver(ctx, in)
}

func (i *ArtifactServiceImpl) listActiveQualityWaiversForEval(ctx context.Context, namespace, serviceID, environmentID string, now time.Time) ([]*artifact.ArtifactQualityWaiver, error) {
	return artifactPolicyService.ListActiveQualityWaiversForEval(ctx, namespace, serviceID, environmentID, now)
}
