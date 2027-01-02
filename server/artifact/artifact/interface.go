package artifact

import (
	"context"
	"io"
	"strings"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/http/request"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/validator"
	"github.com/infraboard/mcube/v2/types"
)

// APP_NAME 是制品核心领域在 IoC 容器中的组件名。
const APP_NAME = "artifact"

// GetService 从 IoC 容器返回制品核心 Service 实现。
func GetService() Service {
	return ioc.Controller().Get(APP_NAME).(Service)
}

// Service 是 Artifact Core 对外提供的历史兼容接口；新代码应优先使用子域 Service。
type Service interface {
	// Catalog 返回制品字典。
	Catalog(ctx context.Context) (*CatalogResponse, error)

	// CreateArtifact 创建/补录制品。
	CreateArtifact(ctx context.Context, in *CreateArtifactRequest) (*AppArtifact, error)
	// RegisterArtifact 幂等登记制品。
	RegisterArtifact(ctx context.Context, in *RegisterArtifactRequest) (*AppArtifact, error)
	// UpdateArtifact 更新制品元数据。
	UpdateArtifact(ctx context.Context, in *UpdateArtifactRequest) (*AppArtifact, error)
	// QueryArtifact 分页查询制品。
	QueryArtifact(ctx context.Context, in *QueryArtifactRequest) (*types.Set[*AppArtifact], error)
	// DescribeArtifact 读取制品详情。
	DescribeArtifact(ctx context.Context, in *DescribeArtifactRequest) (*AppArtifact, error)
	// DeleteArtifact 删除制品。
	DeleteArtifact(ctx context.Context, in *DeleteArtifactRequest) (*AppArtifact, error)
	// DeprecateArtifact 将制品标为 deprecated。
	DeprecateArtifact(ctx context.Context, in *ChangeStatusRequest) (*AppArtifact, error)
	// YankArtifact 将制品标为 yanked。
	YankArtifact(ctx context.Context, in *ChangeStatusRequest) (*AppArtifact, error)
	// PinArtifact 设置或取消制品钉住。
	PinArtifact(ctx context.Context, in *PinArtifactRequest) (*AppArtifact, error)

	// GetRetentionPolicy 读取环境制品保留策略。
	GetRetentionPolicy(ctx context.Context, in *GetRetentionPolicyRequest) (*ArtifactRetentionPolicy, error)
	// UpdateRetentionPolicy 更新环境制品保留策略。
	UpdateRetentionPolicy(ctx context.Context, in *UpdateRetentionPolicyRequest) (*ArtifactRetentionPolicy, error)
	// RunGC 执行环境制品清理。
	RunGC(ctx context.Context, in *RunGCRequest) (*RunGCResult, error)

	// ReportEvidence 上报制品证据
	ReportEvidence(ctx context.Context, in *ReportEvidenceRequest) (*EvidenceSummary, error)
	// ListArtifactEvidence 返回 artifact 的最新证据摘要与可选历史。
	ListArtifactEvidence(ctx context.Context, in *ListArtifactEvidenceRequest) (*ArtifactEvidenceBundle, error)

	// CreateEvidenceUploadURL 申请证据报告上传预签名
	CreateEvidenceUploadURL(ctx context.Context, in *CreateEvidenceUploadURLRequest) (*CreateEvidenceUploadURLResponse, error)
	// GetEvidenceReportURL 获取证据报告短时 URL
	GetEvidenceReportURL(ctx context.Context, in *GetEvidenceReportURLRequest) (*EvidenceReportURLResponse, error)
	// OpenEvidenceReport 打开证据主报告的对象流。
	OpenEvidenceReport(ctx context.Context, evidenceID string) (body io.ReadCloser, contentType string, contentLength int64, meta EvidenceMeta, err error)
	// OpenEvidenceReportNamed name 为空打开主报告；否则按 reports.name 打开其中一份。
	OpenEvidenceReportNamed(ctx context.Context, evidenceID, name string) (body io.ReadCloser, contentType string, contentLength int64, meta EvidenceMeta, err error)

	// ListQualityProfiles 质量门禁档位列表
	ListQualityProfiles(ctx context.Context) ([]*ArtifactQualityProfile, error)
	// GetQualityProfile 质量门禁档位详情
	GetQualityProfile(ctx context.Context, criticality string) (*ArtifactQualityProfile, error)
	// UpdateQualityProfile 更新质量门禁档位阈值
	UpdateQualityProfile(ctx context.Context, in *UpdateQualityProfileRequest) (*ArtifactQualityProfile, error)

	// GetQualityEnvSettings 环境质量门禁模式
	GetQualityEnvSettings(ctx context.Context, in *GetQualityEnvSettingsRequest) (*ArtifactQualityEnvSettings, error)
	// UpdateQualityEnvSettings 保存环境质量门禁模式
	UpdateQualityEnvSettings(ctx context.Context, in *UpdateQualityEnvSettingsRequest) (*ArtifactQualityEnvSettings, error)
	// EvaluateQuality 评估制品质量门禁
	EvaluateQuality(ctx context.Context, in *EvaluateQualityRequest) (*ArtifactQualityEval, error)
	// BatchEvaluateQuality 批量评估制品质量门禁（列表/选版徽章）
	BatchEvaluateQuality(ctx context.Context, in *BatchEvaluateQualityRequest) (*BatchEvaluateQualityResponse, error)
	// CreateQualityWaiver 创建质量门禁例外
	CreateQualityWaiver(ctx context.Context, in *CreateArtifactQualityWaiverRequest) (*ArtifactQualityWaiver, error)
	// ListQualityWaivers 当前空间的质量门禁例外
	ListQualityWaivers(ctx context.Context, in *QueryArtifactQualityWaiversRequest) (*ArtifactQualityWaiverSet, error)
	// RevokeQualityWaiver 撤销质量门禁例外
	RevokeQualityWaiver(ctx context.Context, in *RevokeArtifactQualityWaiverRequest) (*ArtifactQualityWaiver, error)
	// ApproveQualityWaiver 批准质量门禁例外
	ApproveQualityWaiver(ctx context.Context, in *ApproveArtifactQualityWaiverRequest) (*ArtifactQualityWaiver, error)
	// CreateFindingBaseline 接受当前 finding 为基线
	CreateFindingBaseline(ctx context.Context, in *CreateFindingBaselineRequest) (*ArtifactFindingBaseline, error)
	// ListFindingBaselines 当前空间的 Finding baseline
	ListFindingBaselines(ctx context.Context, in *QueryFindingBaselinesRequest) (*ArtifactFindingBaselineSet, error)
	// RevokeFindingBaseline 撤销 Finding baseline
	RevokeFindingBaseline(ctx context.Context, in *RevokeFindingBaselineRequest) (*ArtifactFindingBaseline, error)
	// IndexArtifactSBOM 重建制品 SBOM 组件索引
	IndexArtifactSBOM(ctx context.Context, in *IndexArtifactSBOMRequest) (*SBOMIndexResult, error)
	// CheckIACApply 执行 IaC apply 前置预检。
	CheckIACApply(ctx context.Context, in *CheckIACApplyRequest) (*CheckIACApplyResponse, error)
	// QuerySBOMComponents 按 SBOM 组件反查制品
	QuerySBOMComponents(ctx context.Context, in *QuerySBOMComponentsRequest) (*SBOMComponentHitSet, error)
	// QueryArtifactSBOMSecurity 组合 SBOM 组件、finding 与人工评估，返回 SBOM 安全视图。
	QueryArtifactSBOMSecurity(ctx context.Context, in *QueryArtifactSBOMSecurityRequest) (*ArtifactSBOMSecurityView, error)
	// CreateSBOMDisposition 提交 SBOM finding 人工安全评估标签
	CreateSBOMDisposition(ctx context.Context, in *CreateSBOMDispositionRequest) (*ArtifactSBOMFindingDisposition, error)
	// QuerySBOMDispositions 查询 SBOM finding 人工安全评估
	QuerySBOMDispositions(ctx context.Context, in *QuerySBOMDispositionsRequest) (*ArtifactSBOMFindingDispositionSet, error)
	// ApproveSBOMDisposition 审批 SBOM finding 人工安全评估标签
	ApproveSBOMDisposition(ctx context.Context, in *ApproveSBOMDispositionRequest) (*ArtifactSBOMFindingDisposition, error)
	// RevokeSBOMDisposition 撤销 SBOM finding 人工安全评估标签
	RevokeSBOMDisposition(ctx context.Context, in *RevokeSBOMDispositionRequest) (*ArtifactSBOMFindingDisposition, error)
	// QueryArtifactsByVulnerability 按 CVE/OSV/GHSA 从成功的 finding snapshot 反查受影响 artifact。
	QueryArtifactsByVulnerability(ctx context.Context, in *QueryArtifactsByVulnerabilityRequest) (*ArtifactVulnerabilityMatchSet, error)
	// RegisterPluginManifest 注册 / 更新 Job 插件 manifest
	RegisterPluginManifest(ctx context.Context, in *RegisterPluginManifestRequest) (*PluginManifest, error)
	// QueryPluginManifests Job 插件 manifest 列表
	QueryPluginManifests(ctx context.Context, in *QueryPluginManifestsRequest) (*PluginManifestSet, error)
	// QueryArtifactAnalytics 查询空间制品质量分析结果。
	QueryArtifactAnalytics(ctx context.Context, in *QueryArtifactAnalyticsRequest) (*ArtifactAnalytics, error)

	// DescribeSpaceQualityPolicy 查询空间质量门禁策略
	DescribeSpaceQualityPolicy(ctx context.Context, namespace string) (*SpaceQualityPolicy, error)
	// UpsertSpaceQualityPolicy 创建或更新空间质量门禁策略
	UpsertSpaceQualityPolicy(ctx context.Context, in *UpsertSpaceQualityPolicyRequest) (*SpaceQualityPolicy, error)
}

// CreateArtifactRequest 是创建/补录制品的请求。
type CreateArtifactRequest struct {
	CreateAppArtifactSpec
	// Status：状态。
	Status ARTIFACT_STATUS `json:"status" description:"状态"`
}

// Normalize 规范化 t 的空白、枚举和缺省值。
func (r *CreateArtifactRequest) Normalize() {
	r.CreateAppArtifactSpec.Normalize()
	r.Status = ARTIFACT_STATUS(strings.ToLower(strings.TrimSpace(string(r.Status))))
}

// Validate 校验 t 的必填字段和业务约束。
func (r *CreateArtifactRequest) Validate() error {
	if err := r.CreateAppArtifactSpec.Validate(); err != nil {
		return err
	}
	return nil
}

// RegisterArtifactRequest 构建/推送回调登记（幂等）。
type RegisterArtifactRequest struct {
	CreateAppArtifactSpec
}

// Normalize 规范化 t 的空白、枚举和缺省值。
func (r *RegisterArtifactRequest) Normalize() { r.CreateAppArtifactSpec.Normalize() }

// Validate 校验 t 的必填字段和业务约束。
func (r *RegisterArtifactRequest) Validate() error {
	return r.CreateAppArtifactSpec.Validate()
}

// UpdateArtifactRequest 是更新制品元数据的请求。
type UpdateArtifactRequest struct {
	// ArtifactId：资源 Id。
	ArtifactId string `json:"id" validate:"required" description:"资源 Id"`
	// UpdateBy：更新人。
	UpdateBy string `json:"update_by" description:"更新人"`
	// Namespace：所属空间 code。
	Namespace string `json:"-"`

	// Name：名称。
	Name string `json:"name" description:"名称"`
	// Tag：tag。
	Tag string `json:"tag" description:"tag"`
	// Digest：内容摘要。
	Digest string `json:"digest" description:"内容摘要"`
	// URI：uri。
	URI string `json:"uri" description:"uri"`
	// RegistryFacilityId：registry facility Id。
	RegistryFacilityId string `json:"registry_facility_id" description:"registry facility Id"`
	// Slot：slot。
	Slot string `json:"slot" description:"slot"`
	// Variant：variant。
	Variant string `json:"variant" description:"variant"`
	// Platform：平台。
	Platform string `json:"platform" description:"平台"`
	// Deployable：deployable。
	Deployable *bool `json:"deployable" description:"deployable"`
	// Labels：标签。
	Labels map[string]string `json:"labels" description:"标签"`
	// Remark：备注。
	Remark string `json:"remark" description:"备注"`
	// Status：状态。
	Status ARTIFACT_STATUS `json:"status" description:"状态"`
	// StoragePriority：storage priority。
	StoragePriority STORAGE_PRIORITY `json:"storage_priority" description:"storage priority"`
}

// Normalize 规范化 t 的空白、枚举和缺省值。
func (r *UpdateArtifactRequest) Normalize() {
	r.ArtifactId = strings.TrimSpace(r.ArtifactId)
	r.UpdateBy = strings.TrimSpace(r.UpdateBy)
	r.Name = strings.TrimSpace(r.Name)
	r.Tag = strings.TrimSpace(r.Tag)
	r.Digest = strings.TrimSpace(r.Digest)
	r.URI = strings.TrimSpace(r.URI)
	r.RegistryFacilityId = strings.TrimSpace(r.RegistryFacilityId)
	r.Slot = strings.TrimSpace(r.Slot)
	r.Variant = strings.TrimSpace(r.Variant)
	r.Platform = strings.TrimSpace(r.Platform)
	r.Remark = strings.TrimSpace(r.Remark)
	r.Status = ARTIFACT_STATUS(strings.ToLower(strings.TrimSpace(string(r.Status))))
	r.StoragePriority = STORAGE_PRIORITY(strings.ToLower(strings.TrimSpace(string(r.StoragePriority))))
	if r.Labels == nil {
		r.Labels = map[string]string{}
	}
}

// Validate 校验 t 的必填字段和业务约束。
func (r *UpdateArtifactRequest) Validate() error {
	if strings.TrimSpace(r.ArtifactId) == "" {
		return exception.NewBadRequest("id is required")
	}
	if r.Status != "" && !ValidStatus(r.Status) {
		return exception.NewBadRequest("invalid status")
	}
	if r.StoragePriority != "" && !ValidPriority(r.StoragePriority) {
		return exception.NewBadRequest("invalid storage_priority")
	}
	return nil
}

// QueryArtifactRequest 是制品分页查询条件。
type QueryArtifactRequest struct {
	*request.PageRequest
	// Namespace：所属空间 code。
	Namespace string `json:"namespace" form:"namespace" description:"所属空间 code"`
	// ArtifactIds：制品 Id 列表（批量过滤，供运行时暴露面 batch 查询使用）。
	ArtifactIds []string `json:"artifact_ids,omitempty" form:"artifact_ids" description:"制品 Id 列表（批量过滤，供运行时暴露面 batch 查询使用）"`
	// EnvironmentId：环境 Id。
	EnvironmentId string `json:"environment_id" form:"environment_id" description:"环境 Id"`
	// ServiceId：服务 Id。
	ServiceId string `json:"service_id" form:"service_id" description:"服务 Id"`
	// ApplicationId：应用 Id。
	ApplicationId string `json:"application_id" form:"application_id" description:"应用 Id"`
	// Type：类型。
	Type ARTIFACT_TYPE `json:"type" form:"type"`
	// Status：状态。
	Status ARTIFACT_STATUS `json:"status" form:"status" description:"状态"`
	// Slot：制品槽位。
	Slot string `json:"slot" form:"slot"`
	// Variant：制品变体。
	Variant string `json:"variant" form:"variant"`
	// Platform：平台。
	Platform string `json:"platform" form:"platform" description:"平台"`
	// BuildId：构建 Id。
	BuildId string `json:"build_id" form:"build_id" description:"构建 Id"`
	// Keywords：关键词。
	Keywords string `json:"keywords" form:"keywords" description:"关键词"`
	// Deployable：是否可部署。
	Deployable *bool `json:"deployable" form:"deployable"`
	// Pinned：是否钉住。
	Pinned *bool `json:"pinned" form:"pinned"`
	// Window：时间窗 24h|7d|30d。
	Window string `json:"window" form:"window" description:"时间窗 24h|7d|30d"`
	// Since：登记时间下界 RFC3339。
	Since string `json:"since" form:"since" description:"登记时间下界 RFC3339"`
	// Eval：门禁结论 pass|warn|fail|off。
	Eval string `json:"eval" form:"eval" description:"门禁结论 pass|warn|fail|off"`
	// Missing：缺某类成功证据 kind。
	Missing string `json:"missing" form:"missing" description:"缺某类成功证据 kind"`
	// Criticality：服务关键级。
	Criticality string `json:"criticality" form:"criticality" description:"服务关键级"`
	// MinCritical：SCA 或镜像扫描 critical 下限。
	MinCritical int `json:"min_critical" form:"min_critical" description:"SCA 或镜像扫描 critical 下限"`
	// MinHigh：SCA 或镜像扫描 high 下限。
	MinHigh int `json:"min_high" form:"min_high" description:"SCA 或镜像扫描 high 下限"`
}

// NewQueryArtifactRequest 返回带默认分页的制品查询条件。
func NewQueryArtifactRequest() *QueryArtifactRequest {
	return &QueryArtifactRequest{PageRequest: request.NewDefaultPageRequest()}
}

// DescribeArtifactRequest 是读取制品详情的请求。
type DescribeArtifactRequest struct {
	// ArtifactId：资源 Id。
	ArtifactId string `json:"id" validate:"required" description:"资源 Id"`
	// Namespace：所属空间 code。
	Namespace string `json:"namespace" description:"所属空间 code"`
}

// NewDescribeArtifactRequest 构造按 Id 查询制品的请求。
func NewDescribeArtifactRequest(id string) *DescribeArtifactRequest {
	return &DescribeArtifactRequest{ArtifactId: id}
}

// Validate 校验 t 的必填字段和业务约束。
func (r *DescribeArtifactRequest) Validate() error { return validator.Validate(r) }

// DeleteArtifactRequest 是删除制品的请求。
type DeleteArtifactRequest struct {
	// ArtifactId：资源 Id。
	ArtifactId string `json:"id" validate:"required" description:"资源 Id"`
	// Namespace：所属空间 code。
	Namespace string `json:"namespace" description:"所属空间 code"`
	// Operator：操作人。
	Operator string `json:"-"`
}

// Validate 校验 t 的必填字段和业务约束。
func (r *DeleteArtifactRequest) Validate() error { return validator.Validate(r) }

// ChangeStatusRequest 是制品状态变更（deprecate/yank）的请求。
type ChangeStatusRequest struct {
	// ArtifactId：资源 Id。
	ArtifactId string `json:"id" validate:"required" description:"资源 Id"`
	// Namespace：所属空间 code。
	Namespace string `json:"namespace" description:"所属空间 code"`
	// Operator：操作人。
	Operator string `json:"-"`
}

// Validate 校验 t 的必填字段和业务约束。
func (r *ChangeStatusRequest) Validate() error { return validator.Validate(r) }

// PinArtifactRequest 是钉住或取消钉住制品的请求。
type PinArtifactRequest struct {
	// ArtifactId：资源 Id。
	ArtifactId string `json:"id" validate:"required" description:"资源 Id"`
	// Namespace：所属空间 code。
	Namespace string `json:"namespace" description:"所属空间 code"`
	// Pinned：pinned。
	Pinned bool `json:"pinned" description:"pinned"`
	// Operator：操作人。
	Operator string `json:"-"`
}

// Validate 校验 t 的必填字段和业务约束。
func (r *PinArtifactRequest) Validate() error {
	if strings.TrimSpace(r.ArtifactId) == "" {
		return exception.NewBadRequest("id is required")
	}
	return nil
}

// GetRetentionPolicyRequest 是读取环境制品保留策略的请求。
type GetRetentionPolicyRequest struct {
	// EnvironmentId：环境 Id。
	EnvironmentId string `json:"environment_id" form:"environment_id" validate:"required" description:"环境 Id"`
	// Namespace：所属空间 code。
	Namespace string `json:"namespace" form:"namespace" description:"所属空间 code"`
}

// Validate 校验 t 的必填字段和业务约束。
func (r *GetRetentionPolicyRequest) Validate() error {
	if strings.TrimSpace(r.EnvironmentId) == "" {
		return exception.NewBadRequest("environment_id is required")
	}
	return nil
}

// UpdateRetentionPolicyRequest 是更新环境制品保留策略的请求。
type UpdateRetentionPolicyRequest struct {
	// EnvironmentId：环境 Id。
	EnvironmentId string `json:"environment_id" validate:"required" description:"环境 Id"`
	// Namespace：所属空间 code。
	Namespace string `json:"namespace" description:"所属空间 code"`
	// UpdateBy：更新人。
	UpdateBy string `json:"update_by" description:"更新人"`
	// Enabled：是否启用保留策略。
	Enabled *bool `json:"enabled" description:"是否启用保留策略"`
	// KeepLast：每种变体至少保留最近 N 个。
	KeepLast *int `json:"keep_last" description:"每种变体至少保留最近 N 个"`
	// PendingTTLDays：pending 状态 TTL（天）。
	PendingTTLDays *int `json:"pending_ttl_days" description:"pending 状态 TTL（天）"`
	// DeprecatedTTLDays：deprecated 状态 TTL（天）。
	DeprecatedTTLDays *int `json:"deprecated_ttl_days" description:"deprecated 状态 TTL（天）"`
	// YankedTTLDays：yanked 状态 TTL（天）。
	YankedTTLDays *int `json:"yanked_ttl_days" description:"yanked 状态 TTL（天）"`
	// ProtectRecentDeploys：保护最近 N 次部署用过的制品。
	ProtectRecentDeploys *int `json:"protect_recent_deploys" description:"保护最近 N 次部署用过的制品"`
	// VariantOverrides：按 variant 覆盖 keep_last。
	VariantOverrides map[string]int `json:"variant_overrides" description:"按 variant 覆盖 keep_last"`
}

// Normalize 规范化 t 的空白、枚举和缺省值。
func (r *UpdateRetentionPolicyRequest) Normalize() {
	r.EnvironmentId = strings.TrimSpace(r.EnvironmentId)
	r.Namespace = strings.TrimSpace(r.Namespace)
	r.UpdateBy = strings.TrimSpace(r.UpdateBy)
}

// Validate 校验 t 的必填字段和业务约束。
func (r *UpdateRetentionPolicyRequest) Validate() error {
	if strings.TrimSpace(r.EnvironmentId) == "" {
		return exception.NewBadRequest("environment_id is required")
	}
	return nil
}

// RunGCRequest 是执行环境制品清理的请求。
type RunGCRequest struct {
	// EnvironmentId：环境 Id。
	EnvironmentId string `json:"environment_id" validate:"required" description:"环境 Id"`
	// Namespace：所属空间 code。
	Namespace string `json:"namespace" description:"所属空间 code"`
	// DryRun：dry run。
	DryRun bool `json:"dry_run" description:"dry run"`
	// Operator：操作人。
	Operator string `json:"-"`
}

// Validate 校验 t 的必填字段和业务约束。
func (r *RunGCRequest) Validate() error {
	if strings.TrimSpace(r.EnvironmentId) == "" {
		return exception.NewBadRequest("environment_id is required")
	}
	return nil
}

// RunGCResult 是制品清理结果统计。
type RunGCResult struct {
	// EnvironmentId：环境 Id。
	EnvironmentId string `json:"environment_id" description:"环境 Id"`
	// DryRun：dry run。
	DryRun bool `json:"dry_run" description:"dry run"`
	// DeletedCount：deleted count。
	DeletedCount int `json:"deleted_count" description:"deleted count"`
	// DeprecatedCount：deprecated count。
	DeprecatedCount int `json:"deprecated_count" description:"deprecated count"`
	// EvidenceDeletedCount：evidence deleted count。
	EvidenceDeletedCount int `json:"evidence_deleted_count" description:"evidence deleted count"`
	// DeletedIds：deleted ids。
	DeletedIds []string `json:"deleted_ids,omitempty" description:"deleted ids"`
	// Message：说明信息。
	Message string `json:"message" description:"说明信息"`
}
