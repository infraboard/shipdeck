package deployconfig

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/validator"
	"github.com/infraboard/mcube/v2/tools/pretty"
)

func NewConfigBlock(spec CreateConfigBlockSpec) *ConfigBlock {
	return &ConfigBlock{
		Id:                    uuid.NewString(),
		CreateAt:              time.Now(),
		CreateConfigBlockSpec: spec,
		Status:                BLOCK_STATUS_ACTIVE,
		Revision:              1,
	}
}

func NewConfigBlockRevision(blockID string, rev uint64, content BlockContentSnapshot, summary, createBy string) *ConfigBlockRevision {
	return &ConfigBlockRevision{
		Id:                   uuid.NewString(),
		ConfigBlockId:        blockID,
		Revision:             rev,
		CreateAt:             time.Now(),
		CreateBy:             createBy,
		ChangeSummary:        summary,
		BlockContentSnapshot: content,
		ContentDigest:        content.Digest(),
	}
}

func NewConfigAttachment(spec CreateConfigAttachmentSpec) *ConfigAttachment {
	return &ConfigAttachment{
		Id:                         uuid.NewString(),
		CreateAt:                   time.Now(),
		CreateConfigAttachmentSpec: spec,
	}
}

func NewConfigRelease(spec CreateConfigReleaseSpec) *ConfigRelease {
	return &ConfigRelease{
		Id:                      uuid.NewString(),
		CreateAt:                time.Now(),
		CreateConfigReleaseSpec: spec,
	}
}

func NewDeployConfig(spec CreateDeployConfigSpec) *DeployConfig {
	return &DeployConfig{
		Id:                     uuid.NewString(),
		CreateAt:               time.Now(),
		CreateDeployConfigSpec: spec,
		Revision:               0,
		ReleaseStatus:          RELEASE_STATUS_DRAFT,
	}
}

func NewConfigPolicy(spec CreateConfigPolicySpec) *ConfigPolicy {
	return &ConfigPolicy{
		Id:                     uuid.NewString(),
		CreateAt:               time.Now(),
		CreateConfigPolicySpec: spec,
	}
}

// ---- ConfigBlock ----

type ConfigBlock struct {
	Id       string     `json:"id" gorm:"column:id;type:varchar(64);primaryKey" description:"资源 Id"`
	CreateAt time.Time  `json:"create_at" gorm:"column:create_at" description:"创建时间"`
	UpdateAt *time.Time `json:"update_at" gorm:"column:update_at" description:"更新时间"`

	CreateConfigBlockSpec
	Status   BLOCK_STATUS `json:"status" gorm:"column:status;type:varchar(32);index" description:"状态"`
	Revision uint64       `json:"revision" gorm:"column:revision" description:"修订号"`
}

func (b *ConfigBlock) TableName() string { return "mdeploy_config_blocks" }
func (b *ConfigBlock) String() string    { return pretty.ToJSON(b) }

type CreateConfigBlockSpec struct {
	Namespace     string `json:"namespace" gorm:"column:namespace;type:varchar(100);index;uniqueIndex:uk_block_ns_env_name" validate:"required" description:"所属空间 code"`
	EnvironmentId string `json:"environment_id" gorm:"column:environment_id;type:varchar(64);index;uniqueIndex:uk_block_ns_env_name" validate:"required" description:"环境 Id"`
	Name          string `json:"name" gorm:"column:name;type:varchar(128);uniqueIndex:uk_block_ns_env_name" validate:"required" description:"名称"`
	DisplayName   string `json:"display_name" gorm:"column:display_name;type:varchar(128)" description:"展示名称"`
	Description   string `json:"description" gorm:"column:description;type:text" description:"描述"`

	Kind       BLOCK_KIND `json:"kind" gorm:"column:kind;type:varchar(16);index" validate:"required" description:"类型/形态"`
	Visibility VISIBILITY `json:"visibility" gorm:"column:visibility;type:varchar(16);index" validate:"required" description:"可见性"`

	OwnerDeployUnitId string      `json:"owner_deploy_unit_id" gorm:"column:owner_deploy_unit_id;type:varchar(64);index" description:"归属部署单元 Id"`
	ShareScope        SHARE_SCOPE `json:"share_scope" gorm:"column:share_scope;type:varchar(32)" description:"共享范围"`
	ServiceIds        []string    `json:"service_ids" gorm:"column:service_ids;serializer:json;type:json" description:"service Id 列表"`
	WriteMode         WRITE_MODE  `json:"write_mode" gorm:"column:write_mode;type:varchar(32)" description:"写入模式"`
	Maintainers       []string    `json:"maintainers" gorm:"column:maintainers;serializer:json;type:json" description:"维护人列表"`

	FileFormat       FILE_FORMAT `json:"file_format" gorm:"column:file_format;type:varchar(32)" description:"文件格式"`
	FileContent      string      `json:"file_content" gorm:"column:file_content;type:longtext" description:"文件正文"`
	FileEntries      []FileEntry `json:"file_entries" gorm:"column:file_entries;serializer:json;type:json" description:"文件条目"`
	DefaultMountPath string      `json:"default_mount_path" gorm:"column:default_mount_path;type:varchar(512)" description:"默认挂载路径"`
	FileMode         string      `json:"file_mode" gorm:"column:file_mode;type:varchar(8)" description:"文件模式"`
	EnvEntries       []EnvEntry  `json:"env_entries" gorm:"column:env_entries;serializer:json;type:json" description:"环境变量条目"`

	CopiedFromBlockId string `json:"copied_from_block_id,omitempty" gorm:"column:copied_from_block_id;type:varchar(64);index" description:"复制来源配置块 Id"`

	CreateBy string `json:"create_by" gorm:"column:create_by;type:varchar(60)" description:"创建人"`
	UpdateBy string `json:"update_by" gorm:"column:update_by;type:varchar(60)" description:"更新人"`
}

func (r *CreateConfigBlockSpec) Validate() error {
	if err := validator.Validate(r); err != nil {
		return err
	}
	if strings.TrimSpace(r.EnvironmentId) == "" {
		return exception.NewBadRequest("environment_id is required")
	}
	switch r.Kind {
	case BLOCK_KIND_ENV, BLOCK_KIND_FILE:
	default:
		return exception.NewBadRequest("kind must be env or file")
	}
	switch r.Visibility {
	case VISIBILITY_PRIVATE, VISIBILITY_PUBLIC:
	default:
		return exception.NewBadRequest("visibility must be private or public")
	}
	if r.Kind == BLOCK_KIND_ENV {
		if strings.TrimSpace(string(r.FileFormat)) != "" || strings.TrimSpace(r.FileContent) != "" {
			return exception.NewBadRequest("env block must not set file_format/file_content")
		}
		if strings.TrimSpace(r.DefaultMountPath) != "" {
			return exception.NewBadRequest("env block must not set default_mount_path")
		}
		if strings.TrimSpace(r.FileMode) != "" {
			return exception.NewBadRequest("env block must not set file_mode")
		}
		if err := validateEnvEntries(r.EnvEntries); err != nil {
			return err
		}
	}
	if r.Kind == BLOCK_KIND_FILE {
		if len(r.EnvEntries) > 0 {
			return exception.NewBadRequest("file block must not set env_entries")
		}
		if r.FileFormat == "" {
			r.FileFormat = FILE_FORMAT_TEXT
		}
		if !isValidFileFormat(r.FileFormat) {
			return exception.NewBadRequest("invalid file_format: %s", r.FileFormat)
		}
		NormalizeFileBlockFields(r)
		if len(r.FileEntries) == 0 {
			return exception.NewBadRequest("file block requires at least one file entry")
		}
		if err := validateFileEntries(r.FileFormat, r.FileEntries); err != nil {
			return err
		}
		r.DefaultMountPath = r.FileEntries[0].MountPath
		r.FileMode = r.FileEntries[0].FileMode
		r.FileContent = r.FileEntries[0].Content
	} else {
		r.DefaultMountPath = ""
		r.FileMode = ""
	}
	if r.Visibility == VISIBILITY_PRIVATE {
		if strings.TrimSpace(r.OwnerDeployUnitId) == "" {
			return exception.NewBadRequest("owner_deploy_unit_id is required for private block")
		}
		r.ShareScope = ""
		r.ServiceIds = nil
		r.WriteMode = ""
		r.Maintainers = nil
	} else {
		r.OwnerDeployUnitId = ""
		if r.ShareScope == "" {
			return exception.NewBadRequest("share_scope is required for public block")
		}
		if r.ShareScope != SHARE_SCOPE_NAMESPACE && r.ShareScope != SHARE_SCOPE_SERVICES {
			return exception.NewBadRequest("share_scope must be namespace or services")
		}
		if r.ShareScope == SHARE_SCOPE_SERVICES && len(r.ServiceIds) == 0 {
			return exception.NewBadRequest("service_ids is required when share_scope=services")
		}
		if r.WriteMode == "" {
			r.WriteMode = WRITE_MODE_OPEN
		}
		if r.WriteMode != WRITE_MODE_OPEN && r.WriteMode != WRITE_MODE_MAINTAINERS {
			return exception.NewBadRequest("write_mode must be open or maintainers")
		}
		if r.WriteMode == WRITE_MODE_MAINTAINERS && len(r.Maintainers) == 0 {
			return exception.NewBadRequest("maintainers is required when write_mode=maintainers")
		}
	}
	return nil
}

func (r *CreateConfigBlockSpec) Normalize() {
	if r == nil {
		return
	}
	r.Namespace = strings.TrimSpace(r.Namespace)
	r.EnvironmentId = strings.TrimSpace(r.EnvironmentId)
	r.Name = strings.TrimSpace(r.Name)
	r.DisplayName = strings.TrimSpace(r.DisplayName)
	r.Description = strings.TrimSpace(r.Description)
	r.OwnerDeployUnitId = strings.TrimSpace(r.OwnerDeployUnitId)
	r.CopiedFromBlockId = strings.TrimSpace(r.CopiedFromBlockId)
	r.DefaultMountPath = strings.TrimSpace(r.DefaultMountPath)
	if r.Kind == BLOCK_KIND_FILE {
		r.FileMode = normalizeFileMode(r.FileMode)
		NormalizeFileBlockFields(r)
	}
	r.CreateBy = strings.TrimSpace(r.CreateBy)
	r.UpdateBy = strings.TrimSpace(r.UpdateBy)
	if r.ServiceIds == nil {
		r.ServiceIds = []string{}
	}
	if r.Maintainers == nil {
		r.Maintainers = []string{}
	}
	if r.EnvEntries == nil {
		r.EnvEntries = []EnvEntry{}
	}
	if r.FileEntries == nil {
		r.FileEntries = []FileEntry{}
	}
	for i := range r.EnvEntries {
		r.EnvEntries[i].Normalize()
	}
}

// EnvEntry 环境变量条目
type EnvEntry struct {
	Key        string     `json:"key" description:"键"`
	ValueMode  VALUE_MODE `json:"value_mode" description:"取值模式"`
	Value      string     `json:"value,omitempty" description:"值"`
	SecretName string     `json:"secret_name,omitempty" description:"secret name"`
	Enabled    bool       `json:"enabled" description:"是否启用"`
	// Remark 配置项说明，便于协作时理解该 Key 的用途
	Remark string `json:"remark,omitempty" description:"Remark 配置项说明，便于协作时理解该 Key 的用途"`
}

func (e *EnvEntry) Normalize() {
	if e == nil {
		return
	}
	e.Key = strings.TrimSpace(e.Key)
	e.ValueMode = VALUE_MODE(strings.TrimSpace(string(e.ValueMode)))
	e.SecretName = strings.TrimSpace(e.SecretName)
	e.Remark = strings.TrimSpace(e.Remark)
	if e.ValueMode == "" {
		e.ValueMode = VALUE_MODE_PLAIN
	}
	if e.ValueMode == VALUE_MODE_SECRET {
		e.Value = ""
	}
}

func validateEnvEntries(entries []EnvEntry) error {
	seen := map[string]struct{}{}
	for i, e := range entries {
		e.Normalize()
		if e.Key == "" {
			return exception.NewBadRequest("env_entries[%d].key is required", i)
		}
		if _, ok := seen[e.Key]; ok {
			return exception.NewBadRequest("duplicate env key: %s", e.Key)
		}
		seen[e.Key] = struct{}{}
		switch e.ValueMode {
		case VALUE_MODE_PLAIN:
		case VALUE_MODE_SECRET:
			if e.SecretName == "" {
				return exception.NewBadRequest("env_entries[%d].secret_name is required when value_mode=secret", i)
			}
		default:
			return exception.NewBadRequest("env_entries[%d].value_mode must be plain or secret", i)
		}
		entries[i] = e
	}
	return nil
}

func isValidFileFormat(f FILE_FORMAT) bool {
	switch f {
	case FILE_FORMAT_TEXT, FILE_FORMAT_JSON, FILE_FORMAT_YAML, FILE_FORMAT_PROPERTIES,
		FILE_FORMAT_TOML, FILE_FORMAT_XML, FILE_FORMAT_NGINX, FILE_FORMAT_LUA, FILE_FORMAT_OTHER:
		return true
	default:
		return false
	}
}

func NormalizeFileMode(mode string) string {
	return normalizeFileMode(mode)
}

func ValidateFileMode(mode string) error {
	return validateFileMode(mode)
}

func normalizeFileMode(mode string) string {
	mode = strings.TrimSpace(mode)
	if mode == "" {
		return "0644"
	}
	return mode
}

func validateFileMode(mode string) error {
	mode = normalizeFileMode(mode)
	if len(mode) != 3 && len(mode) != 4 {
		return exception.NewBadRequest("file_mode must be 3 or 4 digit octal, e.g. 0644")
	}
	for _, c := range mode {
		if c < '0' || c > '7' {
			return exception.NewBadRequest("file_mode must be octal, e.g. 0644")
		}
	}
	return nil
}

// BlockContentSnapshot 内容快照（块头 / revision 共用）
type BlockContentSnapshot struct {
	FileFormat  FILE_FORMAT `json:"file_format" gorm:"column:file_format;type:varchar(32)" description:"文件格式"`
	FileContent string      `json:"file_content" gorm:"column:file_content;type:longtext" description:"文件正文"`
	FileEntries []FileEntry `json:"file_entries" gorm:"column:file_entries;serializer:json;type:json" description:"文件条目"`
	EnvEntries  []EnvEntry  `json:"env_entries" gorm:"column:env_entries;serializer:json;type:json" description:"环境变量条目"`
}

func (c BlockContentSnapshot) Digest() string {
	type snap struct {
		FileFormat  FILE_FORMAT `json:"file_format" description:"文件格式"`
		FileContent string      `json:"file_content" description:"文件正文"`
		FileEntries []FileEntry `json:"file_entries" description:"文件条目"`
		EnvEntries  []EnvEntry  `json:"env_entries" description:"环境变量条目"`
	}
	// secret 条目只参与 digest 的 secret_name，不参与明文
	entries := make([]EnvEntry, 0, len(c.EnvEntries))
	for _, e := range c.EnvEntries {
		ee := e
		ee.Normalize()
		if ee.ValueMode == VALUE_MODE_SECRET {
			ee.Value = ""
		}
		entries = append(entries, ee)
	}
	b, _ := json.Marshal(snap{
		FileFormat: c.FileFormat, FileContent: c.FileContent,
		FileEntries: c.FileEntries, EnvEntries: entries,
	})
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func (b *ConfigBlock) ContentSnapshot() BlockContentSnapshot {
	entries := make([]EnvEntry, len(b.EnvEntries))
	copy(entries, b.EnvEntries)
	for i := range entries {
		entries[i].Normalize()
		if entries[i].ValueMode == VALUE_MODE_SECRET {
			entries[i].Value = ""
		}
	}
	return BlockContentSnapshot{
		FileFormat:  b.FileFormat,
		FileContent: b.FileContent,
		FileEntries: append([]FileEntry(nil), b.FileEntries...),
		EnvEntries:  entries,
	}
}

// ---- ConfigBlockRevision ----

type ConfigBlockRevision struct {
	Id            string    `json:"id" gorm:"column:id;type:varchar(64);primaryKey" description:"资源 Id"`
	ConfigBlockId string    `json:"config_block_id" gorm:"column:config_block_id;type:varchar(64);uniqueIndex:uk_block_rev;index" description:"配置块 Id"`
	Revision      uint64    `json:"revision" gorm:"column:revision;uniqueIndex:uk_block_rev" description:"修订号"`
	CreateAt      time.Time `json:"create_at" gorm:"column:create_at" description:"创建时间"`
	CreateBy      string    `json:"create_by" gorm:"column:create_by;type:varchar(60)" description:"创建人"`
	ChangeSummary string    `json:"change_summary" gorm:"column:change_summary;type:varchar(512)" description:"变更摘要"`
	ContentDigest string    `json:"content_digest" gorm:"column:content_digest;type:varchar(128)" description:"内容摘要"`

	BlockContentSnapshot
}

func (r *ConfigBlockRevision) TableName() string { return "mdeploy_config_block_revisions" }
func (r *ConfigBlockRevision) String() string    { return pretty.ToJSON(r) }

// ---- ConfigAttachment ----

type ConfigAttachment struct {
	Id       string     `json:"id" gorm:"column:id;type:varchar(64);primaryKey" description:"资源 Id"`
	CreateAt time.Time  `json:"create_at" gorm:"column:create_at" description:"创建时间"`
	UpdateAt *time.Time `json:"update_at" gorm:"column:update_at" description:"更新时间"`
	CreateConfigAttachmentSpec
}

func (a *ConfigAttachment) TableName() string { return "mdeploy_config_attachments" }
func (a *ConfigAttachment) String() string    { return pretty.ToJSON(a) }

type CreateConfigAttachmentSpec struct {
	Namespace     string `json:"namespace" gorm:"column:namespace;type:varchar(100);index" validate:"required" description:"所属空间 code"`
	DeployUnitId  string `json:"deploy_unit_id" gorm:"column:deploy_unit_id;type:varchar(64);index;uniqueIndex:uk_att_unit_block" validate:"required" description:"部署单元 Id"`
	ConfigBlockId string `json:"config_block_id" gorm:"column:config_block_id;type:varchar(64);index;uniqueIndex:uk_att_unit_block" validate:"required" description:"配置块 Id"`
	Enabled       bool   `json:"enabled" gorm:"column:enabled;type:bool;default:true" description:"是否启用"`
	SortOrder     int    `json:"sort_order" gorm:"column:sort_order;type:int;default:0" description:"挂载排序，越小越靠前"`
	MountPath     string `json:"mount_path" gorm:"column:mount_path;type:varchar(512)" description:"挂载路径"`
	// MountMergeMode 同路径后续块策略：merge 深度合并 / overwrite 覆盖；空=自动（可合并格式默认 merge）
	MountMergeMode MOUNT_MERGE_MODE `json:"mount_merge_mode" gorm:"column:mount_merge_mode;type:varchar(32)" description:"MountMergeMode 同路径后续块策略：merge 深度合并 / overwrite 覆盖；空=自动（可合并格式默认 merge）"`
	// PinRevision 空=跟随最新；发布时固化
	PinRevision *uint64 `json:"pin_revision" gorm:"column:pin_revision" description:"PinRevision 空=跟随最新；发布时固化"`
	Remark      string  `json:"remark" gorm:"column:remark;type:varchar(512)" description:"备注"`
	CreateBy    string  `json:"create_by" gorm:"column:create_by;type:varchar(60)" description:"创建人"`
	UpdateBy    string  `json:"update_by" gorm:"column:update_by;type:varchar(60)" description:"更新人"`
}

func (r *CreateConfigAttachmentSpec) Validate() error {
	if err := validator.Validate(r); err != nil {
		return err
	}
	return nil
}

func (r *CreateConfigAttachmentSpec) Normalize() {
	if r == nil {
		return
	}
	r.Namespace = strings.TrimSpace(r.Namespace)
	r.DeployUnitId = strings.TrimSpace(r.DeployUnitId)
	r.ConfigBlockId = strings.TrimSpace(r.ConfigBlockId)
	r.MountPath = strings.TrimSpace(r.MountPath)
	r.MountMergeMode = NormalizeMountMergeMode(r.MountMergeMode)
	r.Remark = strings.TrimSpace(r.Remark)
	r.CreateBy = strings.TrimSpace(r.CreateBy)
	r.UpdateBy = strings.TrimSpace(r.UpdateBy)
}

// ---- ConfigRelease ----

type ConfigRelease struct {
	Id       string    `json:"id" gorm:"column:id;type:varchar(64);primaryKey" description:"资源 Id"`
	CreateAt time.Time `json:"create_at" gorm:"column:create_at" description:"创建时间"`
	CreateConfigReleaseSpec

	// 计算态，不落库
	RolloutStatus ROLLOUT_STATUS `json:"rollout_status,omitempty" gorm:"-" description:"计算态，不落库"`
}

func (r *ConfigRelease) TableName() string { return "mdeploy_config_releases" }
func (r *ConfigRelease) String() string    { return pretty.ToJSON(r) }

type CreateConfigReleaseSpec struct {
	Namespace             string                   `json:"namespace" gorm:"column:namespace;type:varchar(100);index" validate:"required" description:"所属空间 code"`
	DeployUnitId          string                   `json:"deploy_unit_id" gorm:"column:deploy_unit_id;type:varchar(64);uniqueIndex:uk_unit_release;index" validate:"required" description:"部署单元 Id"`
	ReleaseNo             uint64                   `json:"release_no" gorm:"column:release_no;uniqueIndex:uk_unit_release" description:"发布号"`
	DeployConfigRevision  uint64                   `json:"deploy_config_revision" gorm:"column:deploy_config_revision" description:"配置根修订"`
	AttachmentsSnapshot   []AttachmentSnapshotItem `json:"attachments_snapshot" gorm:"column:attachments_snapshot;serializer:json;type:json" description:"关联快照"`
	EffectivePreview      *EffectiveConfigPreview  `json:"effective_preview" gorm:"column:effective_preview;serializer:json;type:json" description:"生效预览"`
	EffectiveDigest       string                   `json:"effective_digest" gorm:"column:effective_digest;type:varchar(128)" description:"生效摘要"`
	Source                RELEASE_SOURCE           `json:"source" gorm:"column:source;type:varchar(32)" description:"来源"`
	RollbackFromReleaseNo *uint64                  `json:"rollback_from_release_no,omitempty" gorm:"column:rollback_from_release_no" description:"回滚自发布号"`
	Remark                string                   `json:"remark" gorm:"column:remark;type:varchar(512)" description:"备注"`
	CreateBy              string                   `json:"create_by" gorm:"column:create_by;type:varchar(60)" description:"创建人"`
}

type AttachmentSnapshotItem struct {
	BlockId        string           `json:"block_id" description:"block Id"`
	BlockRevision  uint64           `json:"block_revision" description:"block revision"`
	Kind           BLOCK_KIND       `json:"kind" description:"类型/形态"`
	MountPath      string           `json:"mount_path,omitempty" description:"mount path"`
	MountMergeMode MOUNT_MERGE_MODE `json:"mount_merge_mode,omitempty" description:"mount merge mode"`
	FileMode       string           `json:"file_mode,omitempty" description:"file mode"`
	FileEntryCount int              `json:"file_entry_count,omitempty" description:"file entry count"`
	FileEntryPaths []string         `json:"file_entry_paths,omitempty" description:"file entry paths"`
	SortOrder      int              `json:"sort_order" description:"sort order"`
	Enabled        bool             `json:"enabled" description:"是否启用"`
	BlockName      string           `json:"block_name" description:"block name"`
}

// ---- DeployConfig ----

type DeployConfig struct {
	Id       string     `json:"id" gorm:"column:id;type:varchar(64);primaryKey" description:"资源 Id"`
	CreateAt time.Time  `json:"create_at" gorm:"column:create_at" description:"创建时间"`
	UpdateAt *time.Time `json:"update_at" gorm:"column:update_at" description:"更新时间"`

	CreateDeployConfigSpec
	Revision            uint64         `json:"revision" gorm:"column:revision" description:"修订号"`
	ReleaseStatus       RELEASE_STATUS `json:"release_status" gorm:"column:release_status;type:varchar(32);index" description:"发布状态"`
	CurrentReleaseNo    uint64         `json:"current_release_no" gorm:"column:current_release_no" description:"当前发布号"`
	LiveReleaseNo       *uint64        `json:"live_release_no,omitempty" gorm:"column:live_release_no" description:"当前生效发布号"`
	LiveServiceDeployId string         `json:"live_service_deploy_id,omitempty" gorm:"column:live_service_deploy_id;type:varchar(64)" description:"当前生效服务部署 Id"`
	LiveAt              *time.Time     `json:"live_at,omitempty" gorm:"column:live_at" description:"生效时间"`
	LastEffectiveDigest string         `json:"last_effective_digest,omitempty" gorm:"column:last_effective_digest;type:varchar(128)" description:"最近生效配置摘要"`
}

func (d *DeployConfig) TableName() string { return "mdeploy_deploy_configs" }
func (d *DeployConfig) String() string    { return pretty.ToJSON(d) }

type CreateDeployConfigSpec struct {
	Namespace    string `json:"namespace" gorm:"column:namespace;type:varchar(100);index" validate:"required" description:"所属空间 code"`
	DeployUnitId string `json:"deploy_unit_id" gorm:"column:deploy_unit_id;type:varchar(64);uniqueIndex" validate:"required" description:"部署单元 Id"`
	CreateBy     string `json:"create_by" gorm:"column:create_by;type:varchar(60)" description:"创建人"`
	UpdateBy     string `json:"update_by" gorm:"column:update_by;type:varchar(60)" description:"更新人"`
}

func (r *CreateDeployConfigSpec) Validate() error {
	if err := validator.Validate(r); err != nil {
		return err
	}
	if strings.TrimSpace(r.DeployUnitId) == "" {
		return exception.NewBadRequest("deploy_unit_id is required")
	}
	return nil
}

func (r *CreateDeployConfigSpec) Normalize() {
	if r == nil {
		return
	}
	r.Namespace = strings.TrimSpace(r.Namespace)
	r.DeployUnitId = strings.TrimSpace(r.DeployUnitId)
	r.CreateBy = strings.TrimSpace(r.CreateBy)
	r.UpdateBy = strings.TrimSpace(r.UpdateBy)
}

// ---- ConfigPolicy ----

type ConfigPolicy struct {
	Id       string     `json:"id" gorm:"column:id;type:varchar(64);primaryKey" description:"资源 Id"`
	CreateAt time.Time  `json:"create_at" gorm:"column:create_at" description:"创建时间"`
	UpdateAt *time.Time `json:"update_at" gorm:"column:update_at" description:"更新时间"`
	CreateBy string     `json:"create_by" gorm:"column:create_by;type:varchar(60)" description:"创建人"`
	UpdateBy string     `json:"update_by" gorm:"column:update_by;type:varchar(60)" description:"更新人"`

	CreateConfigPolicySpec

	// 计算态
	DerivedFromDefault bool `json:"derived_from_default,omitempty" gorm:"-" description:"计算态"`
}

func (p *ConfigPolicy) TableName() string { return "mdeploy_config_policies" }
func (p *ConfigPolicy) String() string    { return pretty.ToJSON(p) }

type CreateConfigPolicySpec struct {
	Namespace string       `json:"namespace" gorm:"column:namespace;type:varchar(100);index" description:"所属空间 code"`
	Scope     POLICY_SCOPE `json:"scope" gorm:"column:scope;type:varchar(32);uniqueIndex:uk_cfg_policy_scope" validate:"required" description:"作用域"`
	// ScopeRef: environment_id 或 env_type
	ScopeRef string `json:"scope_ref" gorm:"column:scope_ref;type:varchar(128);uniqueIndex:uk_cfg_policy_scope" validate:"required" description:"ScopeRef: environment_id 或 env_type"`
	Enabled  bool   `json:"enabled" gorm:"column:enabled;type:bool;default:true;index" description:"是否启用"`

	AllowNamespaceShare         bool       `json:"allow_namespace_share" gorm:"column:allow_namespace_share;type:bool;default:true" description:"允许空间共享"`
	RequireServiceScopeOnCreate bool       `json:"require_service_scope_on_create" gorm:"column:require_service_scope_on_create;type:bool;default:false" description:"创建时是否要求服务范围"`
	PublicWriteModeDefault      WRITE_MODE `json:"public_write_mode_default" gorm:"column:public_write_mode_default;type:varchar(32)" description:"公共写模式默认"`
	AllowCrossEnvCopyIn         bool       `json:"allow_cross_env_copy_in" gorm:"column:allow_cross_env_copy_in;type:bool;default:true" description:"允许跨环境拷入"`
	AllowCrossEnvCopyOut        bool       `json:"allow_cross_env_copy_out" gorm:"column:allow_cross_env_copy_out;type:bool;default:true" description:"允许跨环境拷出"`
	AllowDeployUnpublished      bool       `json:"allow_deploy_unpublished" gorm:"column:allow_deploy_unpublished;type:bool;default:true" description:"允许未发布配置部署"`

	Remark string `json:"remark" gorm:"column:remark;type:varchar(512)" description:"备注"`
}

func (r *CreateConfigPolicySpec) Validate() error {
	if err := validator.Validate(r); err != nil {
		return err
	}
	switch r.Scope {
	case POLICY_SCOPE_ENVIRONMENT, POLICY_SCOPE_ENV_TYPE:
		if strings.TrimSpace(r.ScopeRef) == "" {
			return exception.NewBadRequest("scope_ref is required")
		}
	default:
		return exception.NewBadRequest("scope must be environment or env_type")
	}
	if r.PublicWriteModeDefault == "" {
		r.PublicWriteModeDefault = WRITE_MODE_OPEN
	}
	if r.PublicWriteModeDefault != WRITE_MODE_OPEN && r.PublicWriteModeDefault != WRITE_MODE_MAINTAINERS {
		return exception.NewBadRequest("public_write_mode_default must be open or maintainers")
	}
	return nil
}

func (r *CreateConfigPolicySpec) Normalize() {
	if r == nil {
		return
	}
	r.Namespace = strings.TrimSpace(r.Namespace)
	r.Scope = POLICY_SCOPE(strings.TrimSpace(string(r.Scope)))
	r.ScopeRef = strings.TrimSpace(r.ScopeRef)
	r.Remark = strings.TrimSpace(r.Remark)
	if r.PublicWriteModeDefault == "" {
		r.PublicWriteModeDefault = WRITE_MODE_OPEN
	}
}

func DefaultConfigPolicyFromProduction(isProduction bool, environmentId string) *ConfigPolicy {
	spec := CreateConfigPolicySpec{
		Scope:                       POLICY_SCOPE_ENVIRONMENT,
		ScopeRef:                    environmentId,
		Enabled:                     true,
		AllowNamespaceShare:         !isProduction,
		RequireServiceScopeOnCreate: isProduction,
		PublicWriteModeDefault:      WRITE_MODE_OPEN,
		AllowCrossEnvCopyIn:         !isProduction,
		AllowCrossEnvCopyOut:        !isProduction,
		AllowDeployUnpublished:      !isProduction,
		Remark:                      "derived from environment is_production (not persisted)",
	}
	if isProduction {
		spec.PublicWriteModeDefault = WRITE_MODE_MAINTAINERS
	}
	p := NewConfigPolicy(spec)
	p.DerivedFromDefault = true
	return p
}

// ---- EffectiveConfig ----

type EffectiveConfig struct {
	Env           map[string]string    `json:"env" description:"环境变量"`
	Files         map[string]*FileBlob `json:"files" description:"文件列表"`
	SecretEnvKeys []string             `json:"secret_env_keys,omitempty" description:"密钥环境变量键"`
	SecretRefs    []string             `json:"secret_refs,omitempty" description:"密钥引用"`
	SourceTrace   []MergeTrace         `json:"source_trace,omitempty" description:"配置来源追溯"`
	// EnvSealed Accept-Sealed 时 SecretEnvKeys 对应值的 JWE（明文 env 键置空）
	EnvSealed map[string]*SealedValue `json:"env_sealed,omitempty" description:"密封的环境变量值"`
	// FilesContentSealed Accept-Sealed 且解析过 Secret 引用时，文件 content_text 的 JWE
	FilesContentSealed map[string]*SealedValue `json:"files_content_sealed,omitempty" description:"密封的文件内容"`
	Seal               *SealMeta               `json:"seal,omitempty" description:"密封算法元信息"`
}

// SealedValue 与 token/encryption.SealedValue JSON 对齐。
type SealedValue struct {
	Kid string `json:"kid" description:"kid"`
	JWE string `json:"jwe" description:"JWE Compact"`
}

// SealMeta 密封算法。
type SealMeta struct {
	Alg string `json:"alg" description:"alg"`
	Enc string `json:"enc" description:"enc"`
}

type FileBlob struct {
	Format      FILE_FORMAT `json:"format" description:"format"`
	FileMode    string      `json:"file_mode,omitempty" description:"file mode"`
	Content     []byte      `json:"-"`
	ContentText string      `json:"content_text" description:"content text"`
	// Secret 内容敏感：下发时应走 Secret 而不是 ConfigMap。
	Secret bool `json:"secret,omitempty" description:"内容敏感，走 Secret 下发"`
}

type MergeTrace struct {
	KeyOrPath string `json:"key_or_path" description:"key or path"`
	BlockId   string `json:"block_id" description:"block Id"`
	BlockName string `json:"block_name,omitempty" description:"block name"`
	Kind      string `json:"kind" description:"类型/形态"`
}

// EffectiveConfigPreview 脱敏预览（落库）
type EffectiveConfigPreview struct {
	EnvKeys       []string `json:"env_keys" description:"env keys"`
	FilePaths     []string `json:"file_paths" description:"file paths"`
	SecretEnvKeys []string `json:"secret_env_keys,omitempty" description:"secret env keys"`
	SecretRefs    []string `json:"secret_refs,omitempty" description:"secret refs"`
}

func (e *EffectiveConfig) ToPreview() *EffectiveConfigPreview {
	if e == nil {
		return &EffectiveConfigPreview{EnvKeys: []string{}, FilePaths: []string{}}
	}
	keys := make([]string, 0, len(e.Env))
	for k := range e.Env {
		keys = append(keys, k)
	}
	paths := make([]string, 0, len(e.Files))
	for p := range e.Files {
		paths = append(paths, p)
	}
	return &EffectiveConfigPreview{
		EnvKeys:       keys,
		FilePaths:     paths,
		SecretEnvKeys: append([]string{}, e.SecretEnvKeys...),
		SecretRefs:    append([]string{}, e.SecretRefs...),
	}
}

func (e *EffectiveConfig) Digest() string {
	prev := e.ToPreview()
	b, _ := json.Marshal(prev)
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func EmptyEffectiveConfig() *EffectiveConfig {
	return &EffectiveConfig{
		Env:           map[string]string{},
		Files:         map[string]*FileBlob{},
		SecretEnvKeys: []string{},
		SecretRefs:    []string{},
		SourceTrace:   []MergeTrace{},
	}
}

func MaskEffectiveConfig(e *EffectiveConfig) *EffectiveConfig {
	if e == nil {
		return EmptyEffectiveConfig()
	}
	out := EmptyEffectiveConfig()
	secretKeys := map[string]struct{}{}
	for _, k := range e.SecretEnvKeys {
		secretKeys[k] = struct{}{}
	}
	for k, v := range e.Env {
		if _, ok := secretKeys[k]; ok {
			out.Env[k] = "***"
		} else {
			out.Env[k] = v
		}
	}
	for p, f := range e.Files {
		if f == nil {
			continue
		}
		cp := &FileBlob{Format: f.Format, FileMode: f.FileMode, ContentText: f.ContentText, Secret: f.Secret}
		if len(e.SecretRefs) > 0 {
			// 文件内密文已替换时预览掩码：简单替换为 *** 占位提示
			cp.ContentText = maskSecretPlaceholders(f.ContentText)
		}
		out.Files[p] = cp
	}
	out.SecretEnvKeys = append([]string{}, e.SecretEnvKeys...)
	out.SecretRefs = append([]string{}, e.SecretRefs...)
	out.SourceTrace = append([]MergeTrace{}, e.SourceTrace...)
	return out
}

func maskSecretPlaceholders(s string) string {
	// 已解析密文无法还原；预览时若含不可打印则整段提示
	if strings.Contains(s, "\x00") {
		return "***"
	}
	return s
}

func AutoPrivateBlockName(unitName, kind string) string {
	base := strings.TrimSpace(unitName)
	if base == "" {
		base = "unit"
	}
	return fmt.Sprintf("%s-%s-%s", base, kind, strings.ReplaceAll(uuid.NewString()[:8], "-", ""))
}
