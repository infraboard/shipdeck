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

const APP_NAME = "artifact"

func GetService() Service {
	return ioc.Controller().Get(APP_NAME).(Service)
}

type Service interface {
	Catalog(ctx context.Context) (*CatalogResponse, error)

	CreateArtifact(ctx context.Context, in *CreateArtifactRequest) (*AppArtifact, error)
	RegisterArtifact(ctx context.Context, in *RegisterArtifactRequest) (*AppArtifact, error)
	UpdateArtifact(ctx context.Context, in *UpdateArtifactRequest) (*AppArtifact, error)
	QueryArtifact(ctx context.Context, in *QueryArtifactRequest) (*types.Set[*AppArtifact], error)
	DescribeArtifact(ctx context.Context, in *DescribeArtifactRequest) (*AppArtifact, error)
	DeleteArtifact(ctx context.Context, in *DeleteArtifactRequest) (*AppArtifact, error)
	DeprecateArtifact(ctx context.Context, in *ChangeStatusRequest) (*AppArtifact, error)
	YankArtifact(ctx context.Context, in *ChangeStatusRequest) (*AppArtifact, error)
	PinArtifact(ctx context.Context, in *PinArtifactRequest) (*AppArtifact, error)

	GetRetentionPolicy(ctx context.Context, in *GetRetentionPolicyRequest) (*ArtifactRetentionPolicy, error)
	UpdateRetentionPolicy(ctx context.Context, in *UpdateRetentionPolicyRequest) (*ArtifactRetentionPolicy, error)
	RunGC(ctx context.Context, in *RunGCRequest) (*RunGCResult, error)

	ReportEvidence(ctx context.Context, in *ReportEvidenceRequest) (*EvidenceSummary, error)
	ListArtifactEvidence(ctx context.Context, in *ListArtifactEvidenceRequest) (*ArtifactEvidenceBundle, error)

	CreateEvidenceUploadURL(ctx context.Context, in *CreateEvidenceUploadURLRequest) (*CreateEvidenceUploadURLResponse, error)
	GetEvidenceReportURL(ctx context.Context, in *GetEvidenceReportURLRequest) (*EvidenceReportURLResponse, error)
	OpenEvidenceReport(ctx context.Context, evidenceID string) (body io.ReadCloser, contentType string, contentLength int64, meta EvidenceMeta, err error)
	// OpenEvidenceReportNamed name 为空打开主报告；否则按 reports.name 打开其中一份。
	OpenEvidenceReportNamed(ctx context.Context, evidenceID, name string) (body io.ReadCloser, contentType string, contentLength int64, meta EvidenceMeta, err error)

	ListQualityProfiles(ctx context.Context) ([]*ArtifactQualityProfile, error)
	GetQualityProfile(ctx context.Context, criticality string) (*ArtifactQualityProfile, error)
	UpdateQualityProfile(ctx context.Context, in *UpdateQualityProfileRequest) (*ArtifactQualityProfile, error)

	GetQualityEnvSettings(ctx context.Context, in *GetQualityEnvSettingsRequest) (*ArtifactQualityEnvSettings, error)
	UpdateQualityEnvSettings(ctx context.Context, in *UpdateQualityEnvSettingsRequest) (*ArtifactQualityEnvSettings, error)
	EvaluateQuality(ctx context.Context, in *EvaluateQualityRequest) (*ArtifactQualityEval, error)
	BatchEvaluateQuality(ctx context.Context, in *BatchEvaluateQualityRequest) (*BatchEvaluateQualityResponse, error)
	CreateQualityWaiver(ctx context.Context, in *CreateArtifactQualityWaiverRequest) (*ArtifactQualityWaiver, error)
	ListQualityWaivers(ctx context.Context, in *QueryArtifactQualityWaiversRequest) (*ArtifactQualityWaiverSet, error)
	RevokeQualityWaiver(ctx context.Context, in *RevokeArtifactQualityWaiverRequest) (*ArtifactQualityWaiver, error)
	ApproveQualityWaiver(ctx context.Context, in *ApproveArtifactQualityWaiverRequest) (*ArtifactQualityWaiver, error)
	CreateFindingBaseline(ctx context.Context, in *CreateFindingBaselineRequest) (*ArtifactFindingBaseline, error)
	ListFindingBaselines(ctx context.Context, in *QueryFindingBaselinesRequest) (*ArtifactFindingBaselineSet, error)
	RevokeFindingBaseline(ctx context.Context, in *RevokeFindingBaselineRequest) (*ArtifactFindingBaseline, error)
	IndexArtifactSBOM(ctx context.Context, in *IndexArtifactSBOMRequest) (*SBOMIndexResult, error)
	CheckIACApply(ctx context.Context, in *CheckIACApplyRequest) (*CheckIACApplyResponse, error)
	QuerySBOMComponents(ctx context.Context, in *QuerySBOMComponentsRequest) (*SBOMComponentHitSet, error)
	QueryArtifactSBOMSecurity(ctx context.Context, in *QueryArtifactSBOMSecurityRequest) (*ArtifactSBOMSecurityView, error)
	CreateSBOMDisposition(ctx context.Context, in *CreateSBOMDispositionRequest) (*ArtifactSBOMFindingDisposition, error)
	QuerySBOMDispositions(ctx context.Context, in *QuerySBOMDispositionsRequest) (*ArtifactSBOMFindingDispositionSet, error)
	ApproveSBOMDisposition(ctx context.Context, in *ApproveSBOMDispositionRequest) (*ArtifactSBOMFindingDisposition, error)
	RevokeSBOMDisposition(ctx context.Context, in *RevokeSBOMDispositionRequest) (*ArtifactSBOMFindingDisposition, error)
	QueryArtifactsByVulnerability(ctx context.Context, in *QueryArtifactsByVulnerabilityRequest) (*ArtifactVulnerabilityMatchSet, error)
	RegisterPluginManifest(ctx context.Context, in *RegisterPluginManifestRequest) (*PluginManifest, error)
	QueryPluginManifests(ctx context.Context, in *QueryPluginManifestsRequest) (*PluginManifestSet, error)
	QueryArtifactAnalytics(ctx context.Context, in *QueryArtifactAnalyticsRequest) (*ArtifactAnalytics, error)

	DescribeSpaceQualityPolicy(ctx context.Context, namespace string) (*SpaceQualityPolicy, error)
	UpsertSpaceQualityPolicy(ctx context.Context, in *UpsertSpaceQualityPolicyRequest) (*SpaceQualityPolicy, error)
}

type CreateArtifactRequest struct {
	CreateAppArtifactSpec
	Status ARTIFACT_STATUS `json:"status" description:"状态"`
}

func (r *CreateArtifactRequest) Normalize() {
	r.CreateAppArtifactSpec.Normalize()
	r.Status = ARTIFACT_STATUS(strings.ToLower(strings.TrimSpace(string(r.Status))))
}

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

func (r *RegisterArtifactRequest) Normalize() { r.CreateAppArtifactSpec.Normalize() }
func (r *RegisterArtifactRequest) Validate() error {
	return r.CreateAppArtifactSpec.Validate()
}

type UpdateArtifactRequest struct {
	ArtifactId string `json:"id" validate:"required" description:"资源 Id"`
	UpdateBy   string `json:"update_by" description:"更新人"`
	Namespace  string `json:"-"`

	Name               string            `json:"name" description:"名称"`
	Tag                string            `json:"tag" description:"tag"`
	Digest             string            `json:"digest" description:"内容摘要"`
	URI                string            `json:"uri" description:"uri"`
	RegistryFacilityId string            `json:"registry_facility_id" description:"registry facility Id"`
	Slot               string            `json:"slot" description:"slot"`
	Variant            string            `json:"variant" description:"variant"`
	Platform           string            `json:"platform" description:"平台"`
	Deployable         *bool             `json:"deployable" description:"deployable"`
	Labels             map[string]string `json:"labels" description:"标签"`
	Remark             string            `json:"remark" description:"备注"`
	Status             ARTIFACT_STATUS   `json:"status" description:"状态"`
	StoragePriority    STORAGE_PRIORITY  `json:"storage_priority" description:"storage priority"`
}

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

type QueryArtifactRequest struct {
	*request.PageRequest
	Namespace     string          `json:"namespace" form:"namespace" description:"所属空间 code"`
	ArtifactIds   []string        `json:"artifact_ids,omitempty" form:"artifact_ids" description:"制品 Id 列表（批量过滤，供运行时暴露面 batch 查询使用）"`
	EnvironmentId string          `json:"environment_id" form:"environment_id" description:"环境 Id"`
	ServiceId     string          `json:"service_id" form:"service_id" description:"服务 Id"`
	ApplicationId string          `json:"application_id" form:"application_id" description:"应用 Id"`
	Type          ARTIFACT_TYPE   `json:"type" form:"type"`
	Status        ARTIFACT_STATUS `json:"status" form:"status" description:"状态"`
	Slot          string          `json:"slot" form:"slot"`
	Variant       string          `json:"variant" form:"variant"`
	Platform      string          `json:"platform" form:"platform" description:"平台"`
	BuildId       string          `json:"build_id" form:"build_id" description:"构建 Id"`
	Keywords      string          `json:"keywords" form:"keywords" description:"关键词"`
	Deployable    *bool           `json:"deployable" form:"deployable"`
	Pinned        *bool           `json:"pinned" form:"pinned"`
	Window        string          `json:"window" form:"window" description:"时间窗 24h|7d|30d"`
	Since         string          `json:"since" form:"since" description:"登记时间下界 RFC3339"`
	Eval          string          `json:"eval" form:"eval" description:"门禁结论 pass|warn|fail|off"`
	Missing       string          `json:"missing" form:"missing" description:"缺某类成功证据 kind"`
	Criticality   string          `json:"criticality" form:"criticality" description:"服务关键级"`
	MinCritical   int             `json:"min_critical" form:"min_critical" description:"SCA 或镜像扫描 critical 下限"`
	MinHigh       int             `json:"min_high" form:"min_high" description:"SCA 或镜像扫描 high 下限"`
}

func NewQueryArtifactRequest() *QueryArtifactRequest {
	return &QueryArtifactRequest{PageRequest: request.NewDefaultPageRequest()}
}

type DescribeArtifactRequest struct {
	ArtifactId string `json:"id" validate:"required" description:"资源 Id"`
	Namespace  string `json:"namespace" description:"所属空间 code"`
}

func NewDescribeArtifactRequest(id string) *DescribeArtifactRequest {
	return &DescribeArtifactRequest{ArtifactId: id}
}
func (r *DescribeArtifactRequest) Validate() error { return validator.Validate(r) }

type DeleteArtifactRequest struct {
	ArtifactId string `json:"id" validate:"required" description:"资源 Id"`
	Namespace  string `json:"namespace" description:"所属空间 code"`
	Operator   string `json:"-"`
}

func (r *DeleteArtifactRequest) Validate() error { return validator.Validate(r) }

type ChangeStatusRequest struct {
	ArtifactId string `json:"id" validate:"required" description:"资源 Id"`
	Namespace  string `json:"namespace" description:"所属空间 code"`
	Operator   string `json:"-"`
}

func (r *ChangeStatusRequest) Validate() error { return validator.Validate(r) }

type PinArtifactRequest struct {
	ArtifactId string `json:"id" validate:"required" description:"资源 Id"`
	Namespace  string `json:"namespace" description:"所属空间 code"`
	Pinned     bool   `json:"pinned" description:"pinned"`
	Operator   string `json:"-"`
}

func (r *PinArtifactRequest) Validate() error {
	if strings.TrimSpace(r.ArtifactId) == "" {
		return exception.NewBadRequest("id is required")
	}
	return nil
}

type GetRetentionPolicyRequest struct {
	EnvironmentId string `json:"environment_id" form:"environment_id" validate:"required" description:"环境 Id"`
	Namespace     string `json:"namespace" form:"namespace" description:"所属空间 code"`
}

func (r *GetRetentionPolicyRequest) Validate() error {
	if strings.TrimSpace(r.EnvironmentId) == "" {
		return exception.NewBadRequest("environment_id is required")
	}
	return nil
}

type UpdateRetentionPolicyRequest struct {
	EnvironmentId        string         `json:"environment_id" validate:"required" description:"环境 Id"`
	Namespace            string         `json:"namespace" description:"所属空间 code"`
	UpdateBy             string         `json:"update_by" description:"更新人"`
	Enabled              *bool          `json:"enabled" description:"是否启用保留策略"`
	KeepLast             *int           `json:"keep_last" description:"每种变体至少保留最近 N 个"`
	PendingTTLDays       *int           `json:"pending_ttl_days" description:"pending 状态 TTL（天）"`
	DeprecatedTTLDays    *int           `json:"deprecated_ttl_days" description:"deprecated 状态 TTL（天）"`
	YankedTTLDays        *int           `json:"yanked_ttl_days" description:"yanked 状态 TTL（天）"`
	ProtectRecentDeploys *int           `json:"protect_recent_deploys" description:"保护最近 N 次部署用过的制品"`
	VariantOverrides     map[string]int `json:"variant_overrides" description:"按 variant 覆盖 keep_last"`
}

func (r *UpdateRetentionPolicyRequest) Normalize() {
	r.EnvironmentId = strings.TrimSpace(r.EnvironmentId)
	r.Namespace = strings.TrimSpace(r.Namespace)
	r.UpdateBy = strings.TrimSpace(r.UpdateBy)
}

func (r *UpdateRetentionPolicyRequest) Validate() error {
	if strings.TrimSpace(r.EnvironmentId) == "" {
		return exception.NewBadRequest("environment_id is required")
	}
	return nil
}

type RunGCRequest struct {
	EnvironmentId string `json:"environment_id" validate:"required" description:"环境 Id"`
	Namespace     string `json:"namespace" description:"所属空间 code"`
	DryRun        bool   `json:"dry_run" description:"dry run"`
	Operator      string `json:"-"`
}

func (r *RunGCRequest) Validate() error {
	if strings.TrimSpace(r.EnvironmentId) == "" {
		return exception.NewBadRequest("environment_id is required")
	}
	return nil
}

type RunGCResult struct {
	EnvironmentId        string   `json:"environment_id" description:"环境 Id"`
	DryRun               bool     `json:"dry_run" description:"dry run"`
	DeletedCount         int      `json:"deleted_count" description:"deleted count"`
	DeprecatedCount      int      `json:"deprecated_count" description:"deprecated count"`
	EvidenceDeletedCount int      `json:"evidence_deleted_count" description:"evidence deleted count"`
	DeletedIds           []string `json:"deleted_ids,omitempty" description:"deleted ids"`
	Message              string   `json:"message" description:"说明信息"`
}
