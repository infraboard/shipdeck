package impl

import (
	"context"
	"time"

	"github.com/infraboard/shipdeck/server/artifact/artifact"
	artifactpolicy "github.com/infraboard/shipdeck/server/artifact/policy"
)

func (i *ArtifactServiceImpl) CreateQualityWaiver(ctx context.Context, in *artifact.CreateArtifactQualityWaiverRequest) (*artifact.ArtifactQualityWaiver, error) {
	return artifactpolicy.GetService().CreateQualityWaiver(ctx, in)
}

func (i *ArtifactServiceImpl) ListQualityWaivers(ctx context.Context, in *artifact.QueryArtifactQualityWaiversRequest) (*artifact.ArtifactQualityWaiverSet, error) {
	return artifactpolicy.GetService().ListQualityWaivers(ctx, in)
}

func (i *ArtifactServiceImpl) ApproveQualityWaiver(ctx context.Context, in *artifact.ApproveArtifactQualityWaiverRequest) (*artifact.ArtifactQualityWaiver, error) {
	return artifactpolicy.GetService().ApproveQualityWaiver(ctx, in)
}

func (i *ArtifactServiceImpl) RevokeQualityWaiver(ctx context.Context, in *artifact.RevokeArtifactQualityWaiverRequest) (*artifact.ArtifactQualityWaiver, error) {
	return artifactpolicy.GetService().RevokeQualityWaiver(ctx, in)
}

func (i *ArtifactServiceImpl) listActiveQualityWaiversForEval(ctx context.Context, namespace, serviceID, environmentID string, now time.Time) ([]*artifact.ArtifactQualityWaiver, error) {
	return artifactpolicy.GetService().ListActiveQualityWaiversForEval(ctx, namespace, serviceID, environmentID, now)
}

func (i *ArtifactServiceImpl) ensureQualityProfiles(ctx context.Context) error {
	return artifactpolicy.GetService().EnsureQualityProfiles(ctx)
}

func (i *ArtifactServiceImpl) ListQualityProfiles(ctx context.Context) ([]*artifact.ArtifactQualityProfile, error) {
	return artifactpolicy.GetService().ListQualityProfiles(ctx)
}

func (i *ArtifactServiceImpl) GetQualityProfile(ctx context.Context, criticality string) (*artifact.ArtifactQualityProfile, error) {
	return artifactpolicy.GetService().GetQualityProfile(ctx, criticality)
}

func (i *ArtifactServiceImpl) UpdateQualityProfile(ctx context.Context, in *artifact.UpdateQualityProfileRequest) (*artifact.ArtifactQualityProfile, error) {
	return artifactpolicy.GetService().UpdateQualityProfile(ctx, in)
}

func (i *ArtifactServiceImpl) DescribeSpaceQualityPolicy(ctx context.Context, nsCode string) (*artifact.SpaceQualityPolicy, error) {
	return artifactpolicy.GetService().DescribeSpaceQualityPolicy(ctx, nsCode)
}

func (i *ArtifactServiceImpl) UpsertSpaceQualityPolicy(ctx context.Context, in *artifact.UpsertSpaceQualityPolicyRequest) (*artifact.SpaceQualityPolicy, error) {
	return artifactpolicy.GetService().UpsertSpaceQualityPolicy(ctx, in)
}

func (i *ArtifactServiceImpl) loadSpaceQualityPolicy(ctx context.Context, nsCode string) (*artifact.SpaceQualityPolicy, error) {
	return artifactpolicy.GetService().LoadSpaceQualityPolicy(ctx, nsCode)
}

func (i *ArtifactServiceImpl) GetQualityEnvSettings(ctx context.Context, in *artifact.GetQualityEnvSettingsRequest) (*artifact.ArtifactQualityEnvSettings, error) {
	return artifactpolicy.GetService().GetQualityEnvSettings(ctx, in)
}

func (i *ArtifactServiceImpl) UpdateQualityEnvSettings(ctx context.Context, in *artifact.UpdateQualityEnvSettingsRequest) (*artifact.ArtifactQualityEnvSettings, error) {
	return artifactpolicy.GetService().UpdateQualityEnvSettings(ctx, in)
}

func (i *ArtifactServiceImpl) EvaluateQuality(ctx context.Context, in *artifact.EvaluateQualityRequest) (*artifact.ArtifactQualityEval, error) {
	return artifactpolicy.GetService().EvaluateQuality(ctx, in)
}

func (i *ArtifactServiceImpl) BatchEvaluateQuality(ctx context.Context, in *artifact.BatchEvaluateQualityRequest) (*artifact.BatchEvaluateQualityResponse, error) {
	return artifactpolicy.GetService().BatchEvaluateQuality(ctx, in)
}
