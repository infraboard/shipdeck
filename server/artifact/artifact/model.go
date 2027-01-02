package artifact

import (
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/validator"
	"github.com/infraboard/mcube/v2/tools/pretty"
)

// NewAppArtifact 根据登记信息构造 AppArtifact。
func NewAppArtifact(spec CreateAppArtifactSpec) *AppArtifact {
	now := time.Now()
	return &AppArtifact{
		Id:                    uuid.NewString(),
		CreateAt:              now,
		CreateAppArtifactSpec: spec,
	}
}

// AppArtifact 应用制品实例（环境内可用版本）。
type AppArtifact struct {
	// Id：制品 Id。
	Id string `json:"id" gorm:"column:id;type:varchar(64);primaryKey" description:"制品 Id"`
	// CreateAt：创建时间。
	CreateAt time.Time `json:"create_at" gorm:"column:create_at;index" description:"创建时间"`
	// UpdateAt：更新时间。
	UpdateAt *time.Time `json:"update_at" gorm:"column:update_at" description:"更新时间"`

	CreateAppArtifactSpec
	// Status：制品状态。
	Status ARTIFACT_STATUS `json:"status" gorm:"column:status;type:varchar(32);index" description:"制品状态"`

	// Pinned：是否钉住（免 GC）。
	Pinned bool `json:"pinned" gorm:"column:pinned;index" description:"是否钉住（免 GC）"`
	// StoragePriority：存储优先级。
	StoragePriority STORAGE_PRIORITY `json:"storage_priority" gorm:"column:storage_priority;type:varchar(32);index" description:"存储优先级"`
	// LastSelectedAt：最近选版时间。
	LastSelectedAt *time.Time `json:"last_selected_at,omitempty" gorm:"column:last_selected_at" description:"最近选版时间"`
	// PromotedFromId：晋级来源制品 Id。
	PromotedFromId string `json:"promoted_from_id,omitempty" gorm:"column:promoted_from_id;type:varchar(64);index" description:"晋级来源制品 Id"`

	// ServiceName：服务名称（详情装配）。
	ServiceName string `json:"service_name,omitempty" gorm:"-" description:"服务名称（详情装配）"`
	// ApplicationName：应用名称（详情装配）。
	ApplicationName string `json:"application_name,omitempty" gorm:"-" description:"应用名称（详情装配）"`
	// EnvironmentName：环境名称（详情装配）。
	EnvironmentName string `json:"environment_name,omitempty" gorm:"-" description:"环境名称（详情装配）"`
}

// TableName 返回 t 的数据库表名。
func (a *AppArtifact) TableName() string { return "mflow_app_artifacts" }

// String 返回 t 的可读 JSON 表示，用于日志和调试。
func (a *AppArtifact) String() string { return pretty.ToJSON(a) }

// CreateAppArtifactSpec 是创建/登记制品时的业务归属和内容信息。
type CreateAppArtifactSpec struct {
	// Namespace：所属空间 code。
	Namespace string `json:"namespace" gorm:"column:namespace;type:varchar(100);index" validate:"required" description:"所属空间 code"`
	// CreateBy：创建人（服务账号/用户名）。
	CreateBy string `json:"create_by" gorm:"column:create_by;type:varchar(60)" description:"创建人（服务账号/用户名）"`
	// ApplicationId：应用 Id，可选。
	ApplicationId string `json:"application_id" gorm:"column:application_id;type:varchar(64);index" description:"应用 Id，可选"`
	// ServiceId：应用服务 Id。
	ServiceId string `json:"service_id" gorm:"column:service_id;type:varchar(64);index" validate:"required" description:"应用服务 Id"`
	// EnvironmentId：目标环境 Id。
	EnvironmentId string `json:"environment_id" gorm:"column:environment_id;type:varchar(64);index" validate:"required" description:"目标环境 Id"`
	// EnvName：环境名称（冗余，便于展示）。
	EnvName string `json:"env_name" gorm:"column:env_name;type:varchar(64);index" description:"环境名称（冗余，便于展示）"`

	// Type：制品类型，如 image/helm/file。
	Type ARTIFACT_TYPE `json:"type" gorm:"column:type;type:varchar(32);index" validate:"required" description:"制品类型，如 image/helm/file"`
	// Slot：槽位，默认 main。
	Slot string `json:"slot" gorm:"column:slot;type:varchar(64);index" description:"槽位，默认 main"`
	// Variant：变体，默认 release。
	Variant string `json:"variant" gorm:"column:variant;type:varchar(64);index" description:"变体，默认 release"`
	// Platform：平台架构，如 linux/amd64。
	Platform string `json:"platform" gorm:"column:platform;type:varchar(64);index" description:"平台架构，如 linux/amd64"`

	// Name：制品显示名。
	Name string `json:"name" gorm:"column:name;type:varchar(256)" description:"制品显示名"`
	// Repository：仓库路径/项目名。
	Repository string `json:"repository" gorm:"column:repository;type:varchar(512)" description:"仓库路径/项目名"`
	// Tag：镜像 tag / 版本号。
	Tag string `json:"tag" gorm:"column:tag;type:varchar(128);index" description:"镜像 tag / 版本号"`
	// Digest：内容摘要（如 sha256:...），幂等键之一。
	Digest string `json:"digest" gorm:"column:digest;type:varchar(256);index" description:"内容摘要（如 sha256:...），幂等键之一"`
	// RegistryFacilityId：制品库设施 Id。
	RegistryFacilityId string `json:"registry_facility_id" gorm:"column:registry_facility_id;type:varchar(64)" description:"制品库设施 Id"`
	// URI：拉取/下载地址。
	URI string `json:"uri" gorm:"column:uri;type:varchar(1024)" description:"拉取/下载地址"`

	// BuildId：构建 Id；可与流水线任务 Id 对齐。
	BuildId string `json:"build_id" gorm:"column:build_id;type:varchar(64);index" description:"构建 Id；可与流水线任务 Id 对齐"`
	// PipelineTaskId：流水线任务 Id。
	PipelineTaskId string `json:"pipeline_task_id" gorm:"column:pipeline_task_id;type:varchar(64);index" description:"流水线任务 Id"`
	// GitSha：Git commit SHA。
	GitSha string `json:"git_sha" gorm:"column:git_sha;type:varchar(64);index" description:"Git commit SHA"`
	// GitRef：Git 分支/Tag 引用。
	GitRef string `json:"git_ref" gorm:"column:git_ref;type:varchar(256)" description:"Git 分支/Tag 引用"`

	// Deployable：是否允许部署；空表示未判定。
	Deployable *bool `json:"deployable" gorm:"column:deployable;index" description:"是否允许部署；空表示未判定"`
	// Labels：扩展标签。
	Labels map[string]string `json:"labels" gorm:"column:labels;serializer:json;type:json" description:"扩展标签"`
	// Remark：备注。
	Remark string `json:"remark" gorm:"column:remark;type:varchar(512)" description:"备注"`
}

// Validate 校验 c 的必填字段和业务约束。
func (r *CreateAppArtifactSpec) Validate() error {
	if err := validator.Validate(r); err != nil {
		return err
	}
	if !ValidType(r.Type) {
		return exception.NewBadRequest("invalid type: %s", r.Type)
	}
	if strings.TrimSpace(r.ServiceId) == "" {
		return exception.NewBadRequest("service_id is required")
	}
	if strings.TrimSpace(r.EnvironmentId) == "" {
		return exception.NewBadRequest("environment_id is required")
	}
	return nil
}

// Normalize 规范化 c 的空白、枚举和缺省值。
func (r *CreateAppArtifactSpec) Normalize() {
	if r == nil {
		return
	}
	r.Namespace = strings.TrimSpace(r.Namespace)
	r.CreateBy = strings.TrimSpace(r.CreateBy)
	r.ApplicationId = strings.TrimSpace(r.ApplicationId)
	r.ServiceId = strings.TrimSpace(r.ServiceId)
	r.EnvironmentId = strings.TrimSpace(r.EnvironmentId)
	r.EnvName = strings.TrimSpace(r.EnvName)
	r.Type = ARTIFACT_TYPE(strings.ToLower(strings.TrimSpace(string(r.Type))))
	r.Slot = strings.TrimSpace(r.Slot)
	if r.Slot == "" {
		r.Slot = SLOT_MAIN
	}
	r.Variant = strings.TrimSpace(r.Variant)
	if r.Variant == "" {
		r.Variant = VARIANT_RELEASE
	}
	r.Platform = strings.TrimSpace(r.Platform)
	r.Name = strings.TrimSpace(r.Name)
	r.Repository = strings.TrimSpace(r.Repository)
	r.Tag = strings.TrimSpace(r.Tag)
	r.Digest = strings.TrimSpace(r.Digest)
	r.RegistryFacilityId = strings.TrimSpace(r.RegistryFacilityId)
	r.URI = strings.TrimSpace(r.URI)
	r.BuildId = strings.TrimSpace(r.BuildId)
	r.PipelineTaskId = strings.TrimSpace(r.PipelineTaskId)
	if r.BuildId == "" && r.PipelineTaskId != "" {
		r.BuildId = r.PipelineTaskId
	}
	r.GitSha = strings.TrimSpace(r.GitSha)
	r.GitRef = strings.TrimSpace(r.GitRef)
	r.Remark = strings.TrimSpace(r.Remark)
	if r.Labels == nil {
		r.Labels = map[string]string{}
	}
	if r.Deployable == nil {
		v := r.Variant != VARIANT_COVERAGE
		r.Deployable = &v
	}
	if r.Name == "" {
		if r.Tag != "" {
			r.Name = r.ServiceId + ":" + r.Tag
		} else if r.Digest != "" {
			r.Name = r.ServiceId + "@" + shortDigest(r.Digest)
		} else {
			r.Name = r.ServiceId
		}
	}
	if r.URI == "" {
		r.URI = buildURI(r.Repository, r.Tag, r.Digest)
	}
}

func shortDigest(d string) string {
	d = strings.TrimPrefix(d, "sha256:")
	if len(d) > 12 {
		return d[:12]
	}
	return d
}

func buildURI(repo, tag, digest string) string {
	repo = strings.TrimSpace(repo)
	if repo == "" {
		return ""
	}
	if digest != "" {
		if strings.Contains(digest, ":") {
			return repo + "@" + digest
		}
		return repo + "@sha256:" + digest
	}
	if tag != "" {
		return repo + ":" + tag
	}
	return repo
}

// IsDeployable 返回该制品是否可部署。
func IsDeployable(a *AppArtifact) bool {
	if a == nil {
		return false
	}
	if a.Deployable != nil && !*a.Deployable {
		return false
	}
	switch a.Status {
	case STATUS_AVAILABLE, STATUS_DEPRECATED:
		return strings.TrimSpace(a.Digest) != ""
	default:
		return false
	}
}

// --- Retention policy ---

// DefaultRetentionPolicy 返回指定环境的默认制品保留策略。
func DefaultRetentionPolicy(environmentId string) *ArtifactRetentionPolicy {
	return &ArtifactRetentionPolicy{
		Id:                   uuid.NewString(),
		EnvironmentId:        environmentId,
		Enabled:              true,
		KeepLast:             30,
		PendingTTLDays:       7,
		DeprecatedTTLDays:    14,
		YankedTTLDays:        30,
		ProtectRecentDeploys: 3,
		VariantOverrides:     map[string]int{VARIANT_COVERAGE: 10, VARIANT_DEBUG: 15},
		CreateAt:             time.Now(),
	}
}

// ArtifactRetentionPolicy 环境级制品清理策略。
type ArtifactRetentionPolicy struct {
	// Id：资源 Id。
	Id string `json:"id" gorm:"column:id;type:varchar(64);primaryKey" description:"资源 Id"`
	// EnvironmentId：环境 Id。
	EnvironmentId string `json:"environment_id" gorm:"column:environment_id;type:varchar(64);uniqueIndex" validate:"required" description:"环境 Id"`
	// Namespace：所属空间 code。
	Namespace string `json:"namespace" gorm:"column:namespace;type:varchar(100);index" description:"所属空间 code"`
	// CreateAt：创建时间。
	CreateAt time.Time `json:"create_at" gorm:"column:create_at" description:"创建时间"`
	// UpdateAt：更新时间。
	UpdateAt *time.Time `json:"update_at" gorm:"column:update_at" description:"更新时间"`
	// UpdateBy：更新人。
	UpdateBy string `json:"update_by" gorm:"column:update_by;type:varchar(60)" description:"更新人"`

	// Enabled：是否启用。
	Enabled bool `json:"enabled" gorm:"column:enabled" description:"是否启用"`
	// KeepLast：保留最近 N 个。
	KeepLast int `json:"keep_last" gorm:"column:keep_last" description:"保留最近 N 个"`
	// PendingTTLDays：pending TTL（天）。
	PendingTTLDays int `json:"pending_ttl_days" gorm:"column:pending_ttl_days" description:"pending TTL（天）"`
	// DeprecatedTTLDays：deprecated TTL（天）。
	DeprecatedTTLDays int `json:"deprecated_ttl_days" gorm:"column:deprecated_ttl_days" description:"deprecated TTL（天）"`
	// YankedTTLDays：yanked TTL（天）。
	YankedTTLDays int `json:"yanked_ttl_days" gorm:"column:yanked_ttl_days" description:"yanked TTL（天）"`
	// ProtectRecentDeploys：保护最近部署数。
	ProtectRecentDeploys int `json:"protect_recent_deploys" gorm:"column:protect_recent_deploys" description:"保护最近部署数"`
	// VariantOverrides：变体覆盖。
	VariantOverrides map[string]int `json:"variant_overrides" gorm:"column:variant_overrides;serializer:json;type:json" description:"变体覆盖"`
}

// TableName 返回 y 的数据库表名。
func (p *ArtifactRetentionPolicy) TableName() string { return "mflow_artifact_retention_policies" }

// String 返回 y 的可读 JSON 表示，用于日志和调试。
func (p *ArtifactRetentionPolicy) String() string { return pretty.ToJSON(p) }

// Normalize 规范化 y 的空白、枚举和缺省值。
func (p *ArtifactRetentionPolicy) Normalize() {
	if p == nil {
		return
	}
	p.EnvironmentId = strings.TrimSpace(p.EnvironmentId)
	p.Namespace = strings.TrimSpace(p.Namespace)
	p.UpdateBy = strings.TrimSpace(p.UpdateBy)
	if p.KeepLast <= 0 {
		p.KeepLast = 30
	}
	if p.PendingTTLDays < 0 {
		p.PendingTTLDays = 7
	}
	if p.DeprecatedTTLDays < 0 {
		p.DeprecatedTTLDays = 14
	}
	if p.YankedTTLDays < 0 {
		p.YankedTTLDays = 30
	}
	if p.ProtectRecentDeploys < 0 {
		p.ProtectRecentDeploys = 0
	}
	if p.VariantOverrides == nil {
		p.VariantOverrides = map[string]int{}
	}
}

// KeepLastForVariant 返回该环境/槽位/变体/平台是否仅保留最新若干件的策略。
func (p *ArtifactRetentionPolicy) KeepLastForVariant(variant string) int {
	if p == nil {
		return 30
	}
	variant = strings.TrimSpace(variant)
	if n, ok := p.VariantOverrides[variant]; ok && n > 0 {
		return n
	}
	if p.KeepLast > 0 {
		return p.KeepLast
	}
	return 30
}

// Validate 校验 y 的必填字段和业务约束。
func (p *ArtifactRetentionPolicy) Validate() error {
	if p == nil || strings.TrimSpace(p.EnvironmentId) == "" {
		return exception.NewBadRequest("environment_id is required")
	}
	p.Normalize()
	return nil
}
