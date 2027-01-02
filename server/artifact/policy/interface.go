// Package policy 是 Artifact Security 的 Policy/Gate 子域：负责质量档位、空间策略、
// 环境门禁设置、质量评估和有时限质量 waiver。
package policy

import (
	"context"
	"time"

	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/shipdeck/server/artifact/artifact"
)

// APP_NAME 是 policy 领域的 IoC 组件名；使用 artifact_ 前缀避免与其它领域重名。
const APP_NAME = "artifact_policy"

// GetService 从 IoC 容器返回 policy 领域的 Service 实现。
func GetService() Service { return ioc.Controller().Get(APP_NAME).(Service) }

// ArtifactReader 是读取 artifact 详情与 evidence bundle 的跨域端口。
type ArtifactReader interface {
	// DescribeArtifact 通过 artifact core 读取制品详情。
	DescribeArtifact(ctx context.Context, in *artifact.DescribeArtifactRequest) (*artifact.AppArtifact, error)
	// ListArtifactEvidence 通过 Evidence 子域读取 artifact 证据聚合。
	ListArtifactEvidence(ctx context.Context, in *artifact.ListArtifactEvidenceRequest) (*artifact.ArtifactEvidenceBundle, error)
}

// QualityProfileSet 是质量档位列表的 API 响应集合。
type QualityProfileSet struct {
	// Items：列表项。
	Items []*artifact.ArtifactQualityProfile `json:"items" description:"列表项"`
}

// Service 定义 policy 领域对外提供的业务能力。
type Service interface {
	// GetQualityEnvSettings 读取环境质量门禁设置；未配置时返回默认值。
	GetQualityEnvSettings(ctx context.Context, in *artifact.GetQualityEnvSettingsRequest) (*artifact.ArtifactQualityEnvSettings, error)
	// UpdateQualityEnvSettings 创建或更新环境质量门禁设置。
	UpdateQualityEnvSettings(ctx context.Context, in *artifact.UpdateQualityEnvSettingsRequest) (*artifact.ArtifactQualityEnvSettings, error)
	// EvaluateQuality 计算单个 artifact 的质量门禁评估结果。
	EvaluateQuality(ctx context.Context, in *artifact.EvaluateQualityRequest) (*artifact.ArtifactQualityEval, error)
	// BatchEvaluateQuality 批量评估多个 artifact 的质量门禁。
	BatchEvaluateQuality(ctx context.Context, in *artifact.BatchEvaluateQualityRequest) (*artifact.BatchEvaluateQualityResponse, error)
	// CreateQualityWaiver 为质量门禁失败项创建 pending 的有时限 waiver。
	CreateQualityWaiver(ctx context.Context, in *artifact.CreateArtifactQualityWaiverRequest) (*artifact.ArtifactQualityWaiver, error)
	// ListQualityWaivers 查询当前空间的质量门禁 waiver。
	ListQualityWaivers(ctx context.Context, in *artifact.QueryArtifactQualityWaiversRequest) (*artifact.ArtifactQualityWaiverSet, error)
	// ApproveQualityWaiver 审批 waiver，使 active waiver 生效。
	ApproveQualityWaiver(ctx context.Context, in *artifact.ApproveArtifactQualityWaiverRequest) (*artifact.ArtifactQualityWaiver, error)
	// RevokeQualityWaiver 撤销 waiver。
	RevokeQualityWaiver(ctx context.Context, in *artifact.RevokeArtifactQualityWaiverRequest) (*artifact.ArtifactQualityWaiver, error)
	// ListActiveQualityWaiversForEval 读取质量评估时仍生效的 waiver。
	ListActiveQualityWaiversForEval(ctx context.Context, namespace, serviceID, environmentID string, now time.Time) ([]*artifact.ArtifactQualityWaiver, error)
	// EnsureQualityProfiles 幂等生成并回填四档系统质量档位。
	EnsureQualityProfiles(ctx context.Context) error
	// ListQualityProfiles 列出系统质量门禁档位。
	ListQualityProfiles(ctx context.Context) ([]*artifact.ArtifactQualityProfile, error)
	// GetQualityProfile 按服务关键级读取质量档位。
	GetQualityProfile(ctx context.Context, criticality string) (*artifact.ArtifactQualityProfile, error)
	// UpdateQualityProfile 更新质量档位阈值。
	UpdateQualityProfile(ctx context.Context, in *artifact.UpdateQualityProfileRequest) (*artifact.ArtifactQualityProfile, error)
	// DescribeSpaceQualityPolicy 读取空间 quality policy 及合并后的生效视图。
	DescribeSpaceQualityPolicy(ctx context.Context, nsCode string) (*artifact.SpaceQualityPolicy, error)
	// UpsertSpaceQualityPolicy 创建或更新空间 quality policy。
	UpsertSpaceQualityPolicy(ctx context.Context, in *artifact.UpsertSpaceQualityPolicyRequest) (*artifact.SpaceQualityPolicy, error)
	// LoadSpaceQualityPolicy 读取空间 quality policy 原始记录；无记录返回 nil。
	LoadSpaceQualityPolicy(ctx context.Context, nsCode string) (*artifact.SpaceQualityPolicy, error)
}
