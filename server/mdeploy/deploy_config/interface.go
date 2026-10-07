package deployconfig

import (
	"context"
	"strings"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/http/request"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/validator"
	"github.com/infraboard/mcube/v2/types"
)

const APP_NAME = "deploy_config"

func GetService() Service {
	return ioc.Controller().Get(APP_NAME).(Service)
}

type Service interface {
	// ConfigBlock
	CreateConfigBlock(context.Context, *CreateConfigBlockRequest) (*ConfigBlock, error)
	UpdateConfigBlock(context.Context, *UpdateConfigBlockRequest) (*ConfigBlock, error)
	UpdateConfigBlockMeta(context.Context, *UpdateConfigBlockMetaRequest) (*ConfigBlock, error)
	QueryConfigBlock(context.Context, *QueryConfigBlockRequest) (*types.Set[*ConfigBlock], error)
	DescribeConfigBlock(context.Context, *DescribeConfigBlockRequest) (*ConfigBlock, error)
	DisableConfigBlock(context.Context, *DisableConfigBlockRequest) (*ConfigBlock, error)
	DeleteConfigBlock(context.Context, *DeleteConfigBlockRequest) (*ConfigBlock, error)
	QueryAvailableBlocks(context.Context, *QueryAvailableBlocksRequest) (*types.Set[*ConfigBlock], error)

	// Block revisions
	QueryBlockRevisions(context.Context, *QueryBlockRevisionsRequest) (*types.Set[*ConfigBlockRevision], error)
	DescribeBlockRevision(context.Context, *DescribeBlockRevisionRequest) (*ConfigBlockRevision, error)
	DiffBlockRevisions(context.Context, *DiffBlockRevisionsRequest) (*BlockRevisionDiff, error)
	RollbackConfigBlock(context.Context, *RollbackConfigBlockRequest) (*ConfigBlock, error)
	DescribeBlockRevisionRefs(context.Context, *DescribeBlockRevisionRefsRequest) (*BlockRevisionRefs, error)

	// Attachments
	CreateAttachment(context.Context, *CreateAttachmentRequest) (*ConfigAttachment, error)
	UpdateAttachment(context.Context, *UpdateAttachmentRequest) (*ConfigAttachment, error)
	DeleteAttachment(context.Context, *DeleteAttachmentRequest) (*ConfigAttachment, error)
	QueryAttachments(context.Context, *QueryAttachmentsRequest) (*types.Set[*ConfigAttachment], error)

	EnsureDeployConfig(context.Context, *EnsureDeployConfigRequest) (*DeployConfig, error)
	DescribeByDeployUnit(context.Context, *DescribeByDeployUnitRequest) (*DeployConfig, error)
	DeleteByDeployUnit(context.Context, *DeleteByDeployUnitRequest) error
	PreviewEffectiveConfig(context.Context, *PreviewEffectiveConfigRequest) (*EffectiveConfig, error)
	// ResolveEffectiveConfig 部署时取用：解析密文占位符后给出明文配置，供渲染挂载。
	// 与 PreviewEffectiveConfig 的区别是永远不脱敏 —— 页面预览要脱敏，下发要真值。
	ResolveEffectiveConfig(context.Context, *ResolveEffectiveConfigRequest) (*EffectiveConfig, error)
	PublishConfig(context.Context, *PublishConfigRequest) (*ConfigRelease, error)
	QueryConfigReleases(context.Context, *QueryConfigReleasesRequest) (*types.Set[*ConfigRelease], error)
	DescribeConfigRelease(context.Context, *DescribeConfigReleaseRequest) (*ConfigRelease, error)
	RollbackUnitConfig(context.Context, *RollbackUnitConfigRequest) (*ConfigRelease, error)
	MarkLiveRelease(context.Context, *MarkLiveReleaseRequest) (*DeployConfig, error)

	CopyPreview(context.Context, *CopyPreviewRequest) (*CopyPreviewResult, error)
	CopyApply(context.Context, *CopyApplyRequest) (*CopyApplyResult, error)

	EnsureConfigPolicy(context.Context, *EnsureConfigPolicyRequest) (*ConfigPolicy, error)
	UpdateConfigPolicy(context.Context, *UpdateConfigPolicyRequest) (*ConfigPolicy, error)
	DeleteConfigPolicy(context.Context, *DeleteConfigPolicyRequest) (*ConfigPolicy, error)
	QueryConfigPolicy(context.Context, *QueryConfigPolicyRequest) (*types.Set[*ConfigPolicy], error)
	DescribeEffectiveConfigPolicy(context.Context, *DescribeEffectiveConfigPolicyRequest) (*ConfigPolicy, error)
}

type CreateConfigBlockRequest struct {
	CreateConfigBlockSpec
}

func NewCreateConfigBlockRequest() *CreateConfigBlockRequest {
	return &CreateConfigBlockRequest{}
}

func (r *CreateConfigBlockRequest) Validate() error { return r.CreateConfigBlockSpec.Validate() }
func (r *CreateConfigBlockRequest) Normalize()      { r.CreateConfigBlockSpec.Normalize() }

type UpdateConfigBlockRequest struct {
	ConfigBlockId string  `json:"config_block_id" description:"配置块 Id"`
	Namespace     string  `json:"-" form:"-"`
	UpdateBy      string  `json:"-"`
	BaseRevision  *uint64 `json:"base_revision" description:"base revision"`
	ChangeSummary string  `json:"change_summary" description:"变更摘要"`

	FileFormat  FILE_FORMAT `json:"file_format" description:"文件格式"`
	FileContent string      `json:"file_content" description:"文件正文"`
	FileEntries []FileEntry `json:"file_entries" description:"文件条目"`
	EnvEntries  []EnvEntry  `json:"env_entries" description:"环境变量条目"`
}

func (r *UpdateConfigBlockRequest) Validate() error {
	if strings.TrimSpace(r.ConfigBlockId) == "" {
		return exception.NewBadRequest("config_block_id is required")
	}
	return nil
}

func (r *UpdateConfigBlockRequest) Normalize() {
	r.ConfigBlockId = strings.TrimSpace(r.ConfigBlockId)
	r.ChangeSummary = strings.TrimSpace(r.ChangeSummary)
	for i := range r.EnvEntries {
		r.EnvEntries[i].Normalize()
	}
	for i := range r.FileEntries {
		r.FileEntries[i].Normalize()
	}
}

type UpdateConfigBlockMetaRequest struct {
	ConfigBlockId    string       `json:"config_block_id" description:"配置块 Id"`
	Namespace        string       `json:"-" form:"-"`
	UpdateBy         string       `json:"-"`
	DisplayName      string       `json:"display_name" description:"展示名称"`
	Description      string       `json:"description" description:"描述"`
	ShareScope       SHARE_SCOPE  `json:"share_scope" description:"共享范围"`
	ServiceIds       []string     `json:"service_ids" description:"service Id 列表"`
	WriteMode        WRITE_MODE   `json:"write_mode" description:"写入模式"`
	Maintainers      []string     `json:"maintainers" description:"维护人列表"`
	DefaultMountPath *string      `json:"default_mount_path" description:"默认挂载路径"`
	FileMode         *string      `json:"file_mode" description:"文件模式"`
	Status           BLOCK_STATUS `json:"status" description:"状态"`
}

func (r *UpdateConfigBlockMetaRequest) Validate() error {
	if strings.TrimSpace(r.ConfigBlockId) == "" {
		return exception.NewBadRequest("config_block_id is required")
	}
	return nil
}

func NewQueryConfigBlockRequest() *QueryConfigBlockRequest {
	return &QueryConfigBlockRequest{PageRequest: request.NewDefaultPageRequest()}
}

type QueryConfigBlockRequest struct {
	*request.PageRequest
	Namespace         string       `json:"namespace" form:"namespace" description:"所属空间 code"`
	EnvironmentId     string       `json:"environment_id" form:"environment_id" description:"环境 Id"`
	Visibility        VISIBILITY   `json:"visibility" form:"visibility" description:"可见性"`
	Kind              BLOCK_KIND   `json:"kind" form:"kind" description:"类型/形态"`
	ServiceId         string       `json:"service_id" form:"service_id" description:"服务 Id"`
	Keywords          string       `json:"keywords" form:"keywords" description:"关键词"`
	Status            BLOCK_STATUS `json:"status" form:"status" description:"状态"`
	OwnerDeployUnitId string       `json:"owner_deploy_unit_id" form:"owner_deploy_unit_id" description:"归属部署单元 Id"`
}

type DescribeConfigBlockRequest struct {
	ConfigBlockId string `json:"config_block_id" validate:"required" description:"配置块 Id"`
	Namespace     string `json:"namespace" form:"namespace" description:"所属空间 code"`
}

func (r *DescribeConfigBlockRequest) Validate() error { return validator.Validate(r) }

type DisableConfigBlockRequest struct {
	ConfigBlockId string `json:"config_block_id" validate:"required" description:"配置块 Id"`
	Namespace     string `json:"-" form:"-"`
	UpdateBy      string `json:"-"`
}

func (r *DisableConfigBlockRequest) Validate() error { return validator.Validate(r) }

type DeleteConfigBlockRequest struct {
	ConfigBlockId string `json:"config_block_id" validate:"required" description:"配置块 Id"`
	Namespace     string `json:"-" form:"-"`
	Operator      string `json:"-"`
}

func (r *DeleteConfigBlockRequest) Validate() error { return validator.Validate(r) }

type QueryAvailableBlocksRequest struct {
	*request.PageRequest
	Namespace    string     `json:"namespace" form:"namespace" description:"所属空间 code"`
	DeployUnitId string     `json:"deploy_unit_id" form:"deploy_unit_id" validate:"required" description:"部署单元 Id"`
	Kind         BLOCK_KIND `json:"kind" form:"kind" description:"类型/形态"`
}

func NewQueryAvailableBlocksRequest() *QueryAvailableBlocksRequest {
	return &QueryAvailableBlocksRequest{PageRequest: request.NewDefaultPageRequest()}
}

func (r *QueryAvailableBlocksRequest) Validate() error {
	if strings.TrimSpace(r.DeployUnitId) == "" {
		return exception.NewBadRequest("deploy_unit_id is required")
	}
	return nil
}

func NewQueryBlockRevisionsRequest() *QueryBlockRevisionsRequest {
	return &QueryBlockRevisionsRequest{PageRequest: request.NewDefaultPageRequest()}
}

type QueryBlockRevisionsRequest struct {
	*request.PageRequest
	ConfigBlockId string `json:"config_block_id" form:"config_block_id" validate:"required" description:"配置块 Id"`
	Namespace     string `json:"namespace" form:"namespace" description:"所属空间 code"`
}

func (r *QueryBlockRevisionsRequest) Validate() error {
	if strings.TrimSpace(r.ConfigBlockId) == "" {
		return exception.NewBadRequest("config_block_id is required")
	}
	return nil
}

type DescribeBlockRevisionRequest struct {
	ConfigBlockId string `json:"config_block_id" validate:"required" description:"配置块 Id"`
	Revision      uint64 `json:"revision" validate:"required" description:"修订号"`
	Namespace     string `json:"namespace" form:"namespace" description:"所属空间 code"`
}

func (r *DescribeBlockRevisionRequest) Validate() error {
	if strings.TrimSpace(r.ConfigBlockId) == "" {
		return exception.NewBadRequest("config_block_id is required")
	}
	if r.Revision == 0 {
		return exception.NewBadRequest("revision is required")
	}
	return nil
}

type DiffBlockRevisionsRequest struct {
	ConfigBlockId string `json:"config_block_id" form:"config_block_id" validate:"required" description:"配置块 Id"`
	From          uint64 `json:"from" form:"from" validate:"required" description:"起始版本"`
	To            uint64 `json:"to" form:"to" validate:"required" description:"目标版本"`
	Namespace     string `json:"namespace" form:"namespace" description:"所属空间 code"`
}

func (r *DiffBlockRevisionsRequest) Validate() error {
	if strings.TrimSpace(r.ConfigBlockId) == "" {
		return exception.NewBadRequest("config_block_id is required")
	}
	if r.From == 0 || r.To == 0 {
		return exception.NewBadRequest("from and to revision are required")
	}
	return nil
}

type BlockRevisionDiff struct {
	From          uint64            `json:"from" description:"起始版本"`
	To            uint64            `json:"to" description:"目标版本"`
	EnvAdded      []EnvEntry        `json:"env_added,omitempty" description:"新增环境变量"`
	EnvRemoved    []EnvEntry        `json:"env_removed,omitempty" description:"删除环境变量"`
	EnvChanged    []EnvEntryDiff    `json:"env_changed,omitempty" description:"变更环境变量"`
	FileChanged   bool              `json:"file_changed" description:"文件是否变更"`
	FromFile      string            `json:"from_file,omitempty" description:"对比起始修订"`
	ToFile        string            `json:"to_file,omitempty" description:"对比目标修订"`
	FilesAdded    []FileEntry       `json:"files_added,omitempty" description:"新增文件"`
	FilesRemoved  []FileEntry       `json:"files_removed,omitempty" description:"删除文件"`
	FilesModified []FileEntryChange `json:"files_modified,omitempty" description:"修改文件"`
}

type EnvEntryDiff struct {
	Key  string   `json:"key" description:"键"`
	From EnvEntry `json:"from" description:"起始版本"`
	To   EnvEntry `json:"to" description:"目标版本"`
}

type RollbackConfigBlockRequest struct {
	ConfigBlockId string `json:"config_block_id" validate:"required" description:"配置块 Id"`
	ToRevision    uint64 `json:"to_revision" validate:"required" description:"to revision"`
	ChangeSummary string `json:"change_summary" description:"变更摘要"`
	Namespace     string `json:"-" form:"-"`
	UpdateBy      string `json:"-"`
}

func (r *RollbackConfigBlockRequest) Validate() error {
	if strings.TrimSpace(r.ConfigBlockId) == "" {
		return exception.NewBadRequest("config_block_id is required")
	}
	if r.ToRevision == 0 {
		return exception.NewBadRequest("to_revision is required")
	}
	return nil
}

type DescribeBlockRevisionRefsRequest struct {
	ConfigBlockId string `json:"config_block_id" validate:"required" description:"配置块 Id"`
	Revision      uint64 `json:"revision" validate:"required" description:"修订号"`
	Namespace     string `json:"namespace" form:"namespace" description:"所属空间 code"`
}

func (r *DescribeBlockRevisionRefsRequest) Validate() error {
	return (&DescribeBlockRevisionRequest{
		ConfigBlockId: r.ConfigBlockId,
		Revision:      r.Revision,
	}).Validate()
}

type BlockRevisionRefs struct {
	PinnedAttachments []RevisionRefAttachment `json:"pinned_attachments" description:"钉住关联"`
	InReleases        []RevisionRefRelease    `json:"in_releases" description:"出现在发布"`
	LiveOn            []RevisionRefLive       `json:"live_on" description:"当前生效于"`
	Summary           RevisionRefSummary      `json:"summary" description:"摘要"`
}

type RevisionRefAttachment struct {
	UnitId       string  `json:"unit_id" description:"unit Id"`
	UnitName     string  `json:"unit_name" description:"unit name"`
	EnvName      string  `json:"env_name" description:"环境名称"`
	PinRevision  *uint64 `json:"pin_revision" description:"pin revision"`
	FollowLatest bool    `json:"follow_latest" description:"follow latest"`
}

type RevisionRefRelease struct {
	UnitId    string         `json:"unit_id" description:"unit Id"`
	EnvName   string         `json:"env_name" description:"环境名称"`
	ReleaseNo uint64         `json:"release_no" description:"发布号"`
	Source    RELEASE_SOURCE `json:"source" description:"来源"`
	CreateAt  string         `json:"create_at" description:"创建时间"`
}

type RevisionRefLive struct {
	UnitId          string `json:"unit_id" description:"unit Id"`
	EnvName         string `json:"env_name" description:"环境名称"`
	LiveReleaseNo   uint64 `json:"live_release_no" description:"线上发布号"`
	LiveAt          string `json:"live_at" description:"生效时间"`
	ServiceDeployId string `json:"service_deploy_id" description:"service deploy Id"`
}

type RevisionRefSummary struct {
	AttachmentCount int `json:"attachment_count" description:"attachment count"`
	ReleaseCount    int `json:"release_count" description:"release count"`
	LiveUnitCount   int `json:"live_unit_count" description:"live unit count"`
}

type CreateAttachmentRequest struct {
	CreateConfigAttachmentSpec
}

func (r *CreateAttachmentRequest) Validate() error { return r.CreateConfigAttachmentSpec.Validate() }
func (r *CreateAttachmentRequest) Normalize()      { r.CreateConfigAttachmentSpec.Normalize() }

type UpdateAttachmentRequest struct {
	AttachmentId   string            `json:"attachment_id" description:"attachment Id"`
	Namespace      string            `json:"-" form:"-"`
	UpdateBy       string            `json:"-"`
	Enabled        *bool             `json:"enabled" description:"是否启用"`
	SortOrder      *int              `json:"sort_order" description:"排序"`
	MountPath      *string           `json:"mount_path" description:"挂载路径"`
	MountMergeMode *MOUNT_MERGE_MODE `json:"mount_merge_mode" description:"mount merge mode"`
	PinRevision    *uint64           `json:"pin_revision" description:"pin revision"`
	ClearPin       bool              `json:"clear_pin" description:"clear pin"`
	Remark         *string           `json:"remark" description:"备注"`
}

func (r *UpdateAttachmentRequest) Validate() error {
	if strings.TrimSpace(r.AttachmentId) == "" {
		return exception.NewBadRequest("attachment_id is required")
	}
	return nil
}

type DeleteAttachmentRequest struct {
	AttachmentId string `json:"attachment_id" validate:"required" description:"attachment Id"`
	Namespace    string `json:"-" form:"-"`
	Operator     string `json:"-"`
}

func (r *DeleteAttachmentRequest) Validate() error { return validator.Validate(r) }

func NewQueryAttachmentsRequest() *QueryAttachmentsRequest {
	return &QueryAttachmentsRequest{PageRequest: request.NewDefaultPageRequest()}
}

type QueryAttachmentsRequest struct {
	*request.PageRequest
	Namespace     string `json:"namespace" form:"namespace" description:"所属空间 code"`
	DeployUnitId  string `json:"deploy_unit_id" form:"deploy_unit_id" description:"部署单元 Id"`
	ConfigBlockId string `json:"config_block_id" form:"config_block_id" description:"配置块 Id"`
	Enabled       *bool  `json:"enabled" form:"enabled" description:"是否启用"`
}

type EnsureDeployConfigRequest struct {
	DeployUnitId string `json:"deploy_unit_id" validate:"required" description:"部署单元 Id"`
	Namespace    string `json:"namespace" description:"所属空间 code"`
	CreateBy     string `json:"create_by" description:"创建人"`
}

func (r *EnsureDeployConfigRequest) Validate() error { return validator.Validate(r) }

type DescribeByDeployUnitRequest struct {
	DeployUnitId string `json:"deploy_unit_id" validate:"required" description:"部署单元 Id"`
	Namespace    string `json:"namespace" form:"namespace" description:"所属空间 code"`
}

func (r *DescribeByDeployUnitRequest) Validate() error { return validator.Validate(r) }

type DeleteByDeployUnitRequest struct {
	DeployUnitId string `json:"deploy_unit_id" validate:"required" description:"部署单元 Id"`
	Namespace    string `json:"-" form:"-"`
	Operator     string `json:"-"`
}

func NewDeleteByDeployUnitRequest(id string) *DeleteByDeployUnitRequest {
	return &DeleteByDeployUnitRequest{DeployUnitId: id}
}

func (r *DeleteByDeployUnitRequest) Validate() error { return validator.Validate(r) }

type PreviewEffectiveConfigRequest struct {
	DeployUnitId string  `json:"deploy_unit_id" validate:"required" description:"部署单元 Id"`
	Namespace    string  `json:"namespace" form:"namespace" description:"所属空间 code"`
	MaskSecret   bool    `json:"mask_secret" form:"mask_secret"`
	ReleaseNo    *uint64 `json:"release_no" form:"release_no" description:"发布号"`
}

func (r *PreviewEffectiveConfigRequest) Validate() error { return validator.Validate(r) }

// ResolveEffectiveConfigRequest 部署时取用配置（不脱敏），按部署单元解析。
type ResolveEffectiveConfigRequest struct {
	DeployUnitId string `json:"deploy_unit_id" validate:"required" description:"部署单元 Id"`
	Namespace    string `json:"namespace" form:"namespace" description:"所属空间 code"`
}

func (r *ResolveEffectiveConfigRequest) Validate() error { return validator.Validate(r) }

type PublishConfigRequest struct {
	DeployUnitId string `json:"deploy_unit_id" validate:"required" description:"部署单元 Id"`
	Namespace    string `json:"-" form:"-"`
	UpdateBy     string `json:"-"`
	Remark       string `json:"remark" description:"备注"`
}

func (r *PublishConfigRequest) Validate() error {
	if strings.TrimSpace(r.DeployUnitId) == "" {
		return exception.NewBadRequest("deploy_unit_id is required")
	}
	return nil
}

func NewQueryConfigReleasesRequest() *QueryConfigReleasesRequest {
	return &QueryConfigReleasesRequest{PageRequest: request.NewDefaultPageRequest()}
}

type QueryConfigReleasesRequest struct {
	*request.PageRequest
	Namespace    string `json:"namespace" form:"namespace" description:"所属空间 code"`
	DeployUnitId string `json:"deploy_unit_id" form:"deploy_unit_id" validate:"required" description:"部署单元 Id"`
}

func (r *QueryConfigReleasesRequest) Validate() error {
	if strings.TrimSpace(r.DeployUnitId) == "" {
		return exception.NewBadRequest("deploy_unit_id is required")
	}
	return nil
}

type DescribeConfigReleaseRequest struct {
	ReleaseId    string `json:"release_id" form:"release_id" description:"release Id"`
	DeployUnitId string `json:"deploy_unit_id" form:"deploy_unit_id" description:"部署单元 Id"`
	ReleaseNo    uint64 `json:"release_no" form:"release_no" description:"发布号"`
	Namespace    string `json:"namespace" form:"namespace" description:"所属空间 code"`
}

func (r *DescribeConfigReleaseRequest) Validate() error {
	if strings.TrimSpace(r.ReleaseId) == "" && (strings.TrimSpace(r.DeployUnitId) == "" || r.ReleaseNo == 0) {
		return exception.NewBadRequest("release_id or (deploy_unit_id + release_no) is required")
	}
	return nil
}

type RollbackUnitConfigRequest struct {
	DeployUnitId string `json:"deploy_unit_id" validate:"required" description:"部署单元 Id"`
	ToReleaseNo  uint64 `json:"to_release_no" validate:"required" description:"to release no"`
	Remark       string `json:"remark" description:"备注"`
	Namespace    string `json:"-" form:"-"`
	UpdateBy     string `json:"-"`
}

func (r *RollbackUnitConfigRequest) Validate() error {
	if strings.TrimSpace(r.DeployUnitId) == "" {
		return exception.NewBadRequest("deploy_unit_id is required")
	}
	if r.ToReleaseNo == 0 {
		return exception.NewBadRequest("to_release_no is required")
	}
	return nil
}

type MarkLiveReleaseRequest struct {
	DeployUnitId    string `json:"deploy_unit_id" validate:"required" description:"部署单元 Id"`
	Namespace       string `json:"namespace" description:"所属空间 code"`
	ConfigReleaseNo uint64 `json:"config_release_no" validate:"required" description:"配置发布号"`
	ServiceDeployId string `json:"service_deploy_id" description:"service deploy Id"`
}

func (r *MarkLiveReleaseRequest) Validate() error {
	if strings.TrimSpace(r.DeployUnitId) == "" {
		return exception.NewBadRequest("deploy_unit_id is required")
	}
	if r.ConfigReleaseNo == 0 {
		return exception.NewBadRequest("config_release_no is required")
	}
	return nil
}

type CopyPreviewRequest struct {
	Namespace          string   `json:"namespace" form:"namespace" description:"所属空间 code"`
	SourceDeployUnitId string   `json:"source_deploy_unit_id" form:"source_deploy_unit_id" validate:"required" description:"source deploy unit Id"`
	TargetDeployUnitId string   `json:"target_deploy_unit_id" form:"target_deploy_unit_id" validate:"required" description:"target deploy unit Id"`
	AttachmentIds      []string `json:"attachment_ids" form:"attachment_ids" description:"attachment Id 列表"`
}

func (r *CopyPreviewRequest) Validate() error {
	if strings.TrimSpace(r.SourceDeployUnitId) == "" || strings.TrimSpace(r.TargetDeployUnitId) == "" {
		return exception.NewBadRequest("source_deploy_unit_id and target_deploy_unit_id are required")
	}
	return nil
}

type CopyPreviewResult struct {
	SourceEnvironmentId string             `json:"source_environment_id" description:"源环境 Id"`
	TargetEnvironmentId string             `json:"target_environment_id" description:"目标环境 Id"`
	Blocks              []CopyPreviewBlock `json:"blocks" description:"配置块列表"`
	Secrets             CopySecretPlan     `json:"secrets" description:"密钥列表"`
	Warnings            []string           `json:"warnings,omitempty" description:"复制预览警告"`
}

type CopyPreviewBlock struct {
	SourceBlockId   string     `json:"source_block_id" description:"source block Id"`
	SourceBlockName string     `json:"source_block_name" description:"source block name"`
	Kind            BLOCK_KIND `json:"kind" description:"类型/形态"`
	Visibility      VISIBILITY `json:"visibility" description:"可见性"`
	MountPath       string     `json:"mount_path,omitempty" description:"mount path"`
	FileEntryCount  int        `json:"file_entry_count,omitempty" description:"file entry count"`
	FileEntryPaths  []string   `json:"file_entry_paths,omitempty" description:"file entry paths"`
	SortOrder       int        `json:"sort_order" description:"sort order"`
	SecretNames     []string   `json:"secret_names,omitempty" description:"secret names"`
}

type CopySecretPlan struct {
	ReusedActive      []string `json:"reused_active_secrets" description:"reused active secrets"`
	PendingExisting   []string `json:"pending_existing_secrets" description:"pending existing secrets"`
	WillCreatePending []string `json:"will_create_pending_secrets" description:"will create pending secrets"`
	BlockedInactive   []string `json:"blocked_inactive_secrets" description:"blocked inactive secrets"`
}

type CopyApplyRequest struct {
	Namespace            string     `json:"namespace" description:"所属空间 code"`
	SourceDeployUnitId   string     `json:"source_deploy_unit_id" validate:"required" description:"source deploy unit Id"`
	TargetDeployUnitId   string     `json:"target_deploy_unit_id" validate:"required" description:"target deploy unit Id"`
	AttachmentIds        []string   `json:"attachment_ids" description:"attachment Id 列表"`
	EnsurePendingSecrets *bool      `json:"ensure_pending_secrets" description:"ensure pending secrets"`
	TargetVisibility     VISIBILITY `json:"target_visibility" description:"target visibility"`
	CreateBy             string     `json:"-"`
}

func (r *CopyApplyRequest) Validate() error {
	if strings.TrimSpace(r.SourceDeployUnitId) == "" || strings.TrimSpace(r.TargetDeployUnitId) == "" {
		return exception.NewBadRequest("source_deploy_unit_id and target_deploy_unit_id are required")
	}
	return nil
}

type CopyApplyResult struct {
	CreatedBlocks          []*ConfigBlock      `json:"created_blocks" description:"created blocks"`
	CreatedAttachments     []*ConfigAttachment `json:"created_attachments" description:"created attachments"`
	PendingSecrets         []string            `json:"pending_secrets" description:"pending secrets"`
	ReusedActiveSecrets    []string            `json:"reused_active_secrets" description:"reused active secrets"`
	BlockedInactiveSecrets []string            `json:"blocked_inactive_secrets" description:"blocked inactive secrets"`
}

type EnsureConfigPolicyRequest struct {
	CreateConfigPolicySpec
	CreateBy string `json:"-"`
}

func (r *EnsureConfigPolicyRequest) Validate() error { return r.CreateConfigPolicySpec.Validate() }
func (r *EnsureConfigPolicyRequest) Normalize()      { r.CreateConfigPolicySpec.Normalize() }

type UpdateConfigPolicyRequest struct {
	PolicyId string `json:"policy_id" description:"policy Id"`
	UpdateBy string `json:"-"`
	CreateConfigPolicySpec
}

func (r *UpdateConfigPolicyRequest) Validate() error {
	if strings.TrimSpace(r.PolicyId) == "" {
		return exception.NewBadRequest("policy_id is required")
	}
	return r.CreateConfigPolicySpec.Validate()
}

type DeleteConfigPolicyRequest struct {
	PolicyId string `json:"policy_id" validate:"required" description:"policy Id"`
	Operator string `json:"-"`
}

func (r *DeleteConfigPolicyRequest) Validate() error { return validator.Validate(r) }

func NewQueryConfigPolicyRequest() *QueryConfigPolicyRequest {
	return &QueryConfigPolicyRequest{PageRequest: request.NewDefaultPageRequest()}
}

type QueryConfigPolicyRequest struct {
	*request.PageRequest
	Namespace string       `json:"namespace" form:"namespace" description:"所属空间 code"`
	Scope     POLICY_SCOPE `json:"scope" form:"scope" description:"作用域"`
	ScopeRef  string       `json:"scope_ref" form:"scope_ref" description:"作用域引用"`
}

type DescribeEffectiveConfigPolicyRequest struct {
	EnvironmentId string `json:"environment_id" form:"environment_id" validate:"required" description:"环境 Id"`
	Namespace     string `json:"namespace" form:"namespace" description:"所属空间 code"`
}

func (r *DescribeEffectiveConfigPolicyRequest) Validate() error {
	if strings.TrimSpace(r.EnvironmentId) == "" {
		return exception.NewBadRequest("environment_id is required")
	}
	return nil
}
