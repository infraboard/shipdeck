package impl

import (
	"context"
	"time"

	"github.com/infraboard/shipdeck/server/artifact/artifact"
	artifactpolicy "github.com/infraboard/shipdeck/server/artifact/policy"
)

// CreateQualityWaiver 为质量门禁失败项创建 pending 的有时限 waiver。
func (i *ArtifactServiceImpl) CreateQualityWaiver(ctx context.Context, in *artifact.CreateArtifactQualityWaiverRequest) (*artifact.ArtifactQualityWaiver, error) {
	return artifactpolicy.GetService().CreateQualityWaiver(ctx, in)
}

// ListQualityWaivers 查询当前空间的质量门禁 waiver。
func (i *ArtifactServiceImpl) ListQualityWaivers(ctx context.Context, in *artifact.QueryArtifactQualityWaiversRequest) (*artifact.ArtifactQualityWaiverSet, error) {
	return artifactpolicy.GetService().ListQualityWaivers(ctx, in)
}

// ApproveQualityWaiver 审批 waiver，使 active waiver 生效。
func (i *ArtifactServiceImpl) ApproveQualityWaiver(ctx context.Context, in *artifact.ApproveArtifactQualityWaiverRequest) (*artifact.ArtifactQualityWaiver, error) {
	return artifactpolicy.GetService().ApproveQualityWaiver(ctx, in)
}

// RevokeQualityWaiver 撤销 waiver。
func (i *ArtifactServiceImpl) RevokeQualityWaiver(ctx context.Context, in *artifact.RevokeArtifactQualityWaiverRequest) (*artifact.ArtifactQualityWaiver, error) {
	return artifactpolicy.GetService().RevokeQualityWaiver(ctx, in)
}

func (i *ArtifactServiceImpl) listActiveQualityWaiversForEval(ctx context.Context, namespace, serviceID, environmentID string, now time.Time) ([]*artifact.ArtifactQualityWaiver, error) {
	return artifactpolicy.GetService().ListActiveQualityWaiversForEval(ctx, namespace, serviceID, environmentID, now)
}

func (i *ArtifactServiceImpl) ensureQualityProfiles(ctx context.Context) error {
	return artifactpolicy.GetService().EnsureQualityProfiles(ctx)
}

// ListQualityProfiles 列出系统质量门禁档位。
func (i *ArtifactServiceImpl) ListQualityProfiles(ctx context.Context) ([]*artifact.ArtifactQualityProfile, error) {
	return artifactpolicy.GetService().ListQualityProfiles(ctx)
}

// GetQualityProfile 按服务关键级读取质量档位。
func (i *ArtifactServiceImpl) GetQualityProfile(ctx context.Context, criticality string) (*artifact.ArtifactQualityProfile, error) {
	return artifactpolicy.GetService().GetQualityProfile(ctx, criticality)
}

// UpdateQualityProfile 更新质量档位阈值。
func (i *ArtifactServiceImpl) UpdateQualityProfile(ctx context.Context, in *artifact.UpdateQualityProfileRequest) (*artifact.ArtifactQualityProfile, error) {
	return artifactpolicy.GetService().UpdateQualityProfile(ctx, in)
}

// DescribeSpaceQualityPolicy 读取空间 quality policy 及合并后的生效视图。
func (i *ArtifactServiceImpl) DescribeSpaceQualityPolicy(ctx context.Context, nsCode string) (*artifact.SpaceQualityPolicy, error) {
	return artifactpolicy.GetService().DescribeSpaceQualityPolicy(ctx, nsCode)
}

// UpsertSpaceQualityPolicy 创建或更新空间 quality policy。
func (i *ArtifactServiceImpl) UpsertSpaceQualityPolicy(ctx context.Context, in *artifact.UpsertSpaceQualityPolicyRequest) (*artifact.SpaceQualityPolicy, error) {
	return artifactpolicy.GetService().UpsertSpaceQualityPolicy(ctx, in)
}

func (i *ArtifactServiceImpl) loadSpaceQualityPolicy(ctx context.Context, nsCode string) (*artifact.SpaceQualityPolicy, error) {
	return artifactpolicy.GetService().LoadSpaceQualityPolicy(ctx, nsCode)
}

// GetQualityEnvSettings 读取环境质量门禁设置；未配置时返回默认值。
func (i *ArtifactServiceImpl) GetQualityEnvSettings(ctx context.Context, in *artifact.GetQualityEnvSettingsRequest) (*artifact.ArtifactQualityEnvSettings, error) {
	return artifactpolicy.GetService().GetQualityEnvSettings(ctx, in)
}

// UpdateQualityEnvSettings 创建或更新环境质量门禁设置。
func (i *ArtifactServiceImpl) UpdateQualityEnvSettings(ctx context.Context, in *artifact.UpdateQualityEnvSettingsRequest) (*artifact.ArtifactQualityEnvSettings, error) {
	return artifactpolicy.GetService().UpdateQualityEnvSettings(ctx, in)
}

// EvaluateQuality 计算单个 artifact 的质量门禁评估结果。
func (i *ArtifactServiceImpl) EvaluateQuality(ctx context.Context, in *artifact.EvaluateQualityRequest) (*artifact.ArtifactQualityEval, error) {
	return artifactpolicy.GetService().EvaluateQuality(ctx, in)
}

// BatchEvaluateQuality 批量评估多个 artifact 的质量门禁。
func (i *ArtifactServiceImpl) BatchEvaluateQuality(ctx context.Context, in *artifact.BatchEvaluateQualityRequest) (*artifact.BatchEvaluateQualityResponse, error) {
	return artifactpolicy.GetService().BatchEvaluateQuality(ctx, in)
}
