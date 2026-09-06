package deploytemplate

import (
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/mcenter/namespace"
	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"

	"github.com/google/uuid"
	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/validator"
	"github.com/infraboard/mcube/v2/tools/pretty"
)

func NewDeployTemplate(spec CreateDeployTemplateSpec) *DeployTemplate {
	now := time.Now()
	return &DeployTemplate{
		Id:                       uuid.NewString(),
		CreateAt:                 now,
		UpdateAt:                 now,
		CreateDeployTemplateSpec: spec,
		Version:                  1,
	}
}

func NewCreateDeployTemplateSpec() *CreateDeployTemplateSpec {
	return &CreateDeployTemplateSpec{
		Namespace:     namespace.SYSTEM_NS_CODE,
		Enabled:       true,
		ContentFormat: CONTENT_YAML_GOTMPL,
		Labels:        map[string]string{},
		Params:        []ParamDecl{},
		SecretSlots:   []SecretSlot{},
		Defaults:      TemplateDefaults{},
	}
}

// DeployTemplate 环境级部署骨架模版。
type DeployTemplate struct {
	Id       string    `json:"id" gorm:"column:id;type:varchar(64);primaryKey" description:"资源 Id"`
	CreateAt time.Time `json:"create_at" gorm:"column:create_at" description:"创建时间"`
	UpdateAt time.Time `json:"update_at" gorm:"column:update_at" description:"更新时间"`
	Version  int       `json:"version" gorm:"column:version;type:int;default:1" description:"版本"`

	CreateDeployTemplateSpec
}

func (DeployTemplate) TableName() string { return "mdeploy_deploy_templates" }

func (t *DeployTemplate) String() string { return pretty.ToJSON(t) }

// CreateDeployTemplateSpec 创建字段。
type CreateDeployTemplateSpec struct {
	EnvironmentId string `json:"environment_id" gorm:"column:environment_id;type:varchar(64);index;uniqueIndex:idx_dt_env_plat_kind_lang_stack" validate:"required" description:"环境 Id"`
	Namespace     string `json:"namespace" gorm:"column:namespace;type:varchar(64);index" description:"所属空间 code"`
	Name          string `json:"name" gorm:"column:name;type:varchar(128)" validate:"required" description:"名称"`
	DisplayName   string `json:"display_name" gorm:"column:display_name;type:varchar(128)" description:"展示名称"`
	Description   string `json:"description" gorm:"column:description;type:text" description:"描述"`

	Platform  PLATFORM  `json:"platform" gorm:"column:platform;type:varchar(32);uniqueIndex:idx_dt_env_plat_kind_lang_stack" validate:"required" description:"平台"`
	Kind      UNIT_KIND `json:"kind" gorm:"column:kind;type:varchar(64);uniqueIndex:idx_dt_env_plat_kind_lang_stack" validate:"required" description:"类型/形态"`
	Language  string    `json:"language" gorm:"column:language;type:varchar(32);uniqueIndex:idx_dt_env_plat_kind_lang_stack" description:"编程语言（空表示全部）"`   // 空=所有语言
	TechStack string    `json:"tech_stack" gorm:"column:tech_stack;type:varchar(64);uniqueIndex:idx_dt_env_plat_kind_lang_stack" description:"技术栈（空表示该语言全部）"` // 空=该语言全部 / 配合 language 空=环境默认
	Scope     SCOPE     `json:"scope" gorm:"column:scope;type:varchar(32);index" description:"作用域"`

	Enabled       bool              `json:"enabled" gorm:"column:enabled;type:bool;default:true;index" description:"是否启用"`
	ContentFormat CONTENT_FORMAT    `json:"content_format" gorm:"column:content_format;type:varchar(32)" description:"内容格式"`
	Content       string            `json:"content" gorm:"column:content;type:longtext" description:"正文内容"`
	Params        []ParamDecl       `json:"params" gorm:"column:params;serializer:json;type:json" description:"参数"`
	SecretSlots   []SecretSlot      `json:"secret_slots" gorm:"column:secret_slots;serializer:json;type:json" description:"密钥槽位声明"`
	Defaults      TemplateDefaults  `json:"defaults" gorm:"column:defaults;serializer:json;type:json" description:"默认值"`
	Labels        map[string]string `json:"labels" gorm:"column:labels;serializer:json;type:json" description:"标签"`
	PipelineHint  string            `json:"pipeline_hint" gorm:"column:pipeline_hint;type:varchar(128)" description:"关联流水线提示"`

	// 溯源：来自哪个 starter
	FromStarter string `json:"from_starter,omitempty" gorm:"column:from_starter;type:varchar(128)" description:"溯源：来自哪个 starter"`

	CreateBy string `json:"create_by" gorm:"column:create_by;type:varchar(64)" description:"创建人"`
	UpdateBy string `json:"update_by" gorm:"column:update_by;type:varchar(64)" description:"更新人"`
}

func (r *CreateDeployTemplateSpec) Validate() error {
	if err := validator.Validate(r); err != nil {
		return err
	}
	if strings.TrimSpace(string(r.Platform)) == "" {
		return exception.NewBadRequest("platform is required")
	}
	if strings.TrimSpace(string(r.Kind)) == "" {
		return exception.NewBadRequest("kind is required")
	}
	if r.TechStack != "" && r.Language == "" {
		return exception.NewBadRequest("指定技术栈时必须选择语言")
	}
	return nil
}

func (r *CreateDeployTemplateSpec) Normalize() {
	if r == nil {
		return
	}
	r.EnvironmentId = strings.TrimSpace(r.EnvironmentId)
	r.Namespace = strings.TrimSpace(r.Namespace)
	if r.Namespace == "" {
		r.Namespace = namespace.SYSTEM_NS_CODE
	}
	r.Name = strings.TrimSpace(r.Name)
	r.DisplayName = strings.TrimSpace(r.DisplayName)
	if r.DisplayName == "" {
		r.DisplayName = r.Name
	}
	r.Description = strings.TrimSpace(r.Description)
	r.Platform = PLATFORM(strings.ToLower(strings.TrimSpace(string(r.Platform))))
	r.Kind = UNIT_KIND(strings.ToLower(strings.TrimSpace(string(r.Kind))))
	r.Language = strings.ToLower(strings.TrimSpace(r.Language))
	r.TechStack = strings.TrimSpace(r.TechStack)
	r.Scope = DeriveScope(r.Language, r.TechStack)
	if r.ContentFormat == "" {
		r.ContentFormat = CONTENT_YAML_GOTMPL
	}
	if r.Labels == nil {
		r.Labels = map[string]string{}
	}
	if r.Params == nil {
		r.Params = []ParamDecl{}
	}
	if r.SecretSlots == nil {
		r.SecretSlots = []SecretSlot{}
	}
	r.PipelineHint = strings.TrimSpace(r.PipelineHint)
	r.FromStarter = strings.TrimSpace(r.FromStarter)
	r.CreateBy = strings.TrimSpace(r.CreateBy)
	r.UpdateBy = strings.TrimSpace(r.UpdateBy)
}

// DeriveScope 由 language / tech_stack 推导作用域。
func DeriveScope(language, techStack string) SCOPE {
	language = strings.TrimSpace(language)
	techStack = strings.TrimSpace(techStack)
	switch {
	case techStack != "":
		return SCOPE_TECH_STACK
	case language != "":
		return SCOPE_LANGUAGE
	default:
		return SCOPE_ENVIRONMENT_DEFAULT
	}
}

// UpdateDeployTemplateSpec 可更新字段。
type UpdateDeployTemplateSpec struct {
	Name          string            `json:"name" description:"名称"`
	DisplayName   string            `json:"display_name" description:"展示名称"`
	Description   string            `json:"description" description:"描述"`
	Language      *string           `json:"language,omitempty" description:"编程语言（空表示全部）"`   // nil=不改；传空串切回所有语言
	TechStack     *string           `json:"tech_stack,omitempty" description:"技术栈（空表示该语言全部）"` // nil=不改；传空串切回该语言全部 / 配合 language
	Enabled       *bool             `json:"enabled,omitempty" description:"是否启用"`
	ContentFormat CONTENT_FORMAT    `json:"content_format" description:"内容格式"`
	Content       *string           `json:"content,omitempty"`
	Params        []ParamDecl       `json:"params" description:"参数"`
	SecretSlots   []SecretSlot      `json:"secret_slots" description:"密钥槽位声明"`
	Defaults      *TemplateDefaults `json:"defaults,omitempty"`
	Labels        map[string]string `json:"labels" description:"标签"`
	PipelineHint  string            `json:"pipeline_hint" description:"关联流水线提示"`
	UpdateBy      string            `json:"-"`
}

func (r *UpdateDeployTemplateSpec) Normalize() {
	if r == nil {
		return
	}
	r.Name = strings.TrimSpace(r.Name)
	r.DisplayName = strings.TrimSpace(r.DisplayName)
	r.Description = strings.TrimSpace(r.Description)
	if r.Language != nil {
		v := strings.ToLower(strings.TrimSpace(*r.Language))
		r.Language = &v
	}
	if r.TechStack != nil {
		v := strings.TrimSpace(*r.TechStack)
		r.TechStack = &v
	}
	r.ContentFormat = CONTENT_FORMAT(strings.TrimSpace(string(r.ContentFormat)))
	r.PipelineHint = strings.TrimSpace(r.PipelineHint)
	r.UpdateBy = strings.TrimSpace(r.UpdateBy)
	if r.Params == nil {
		r.Params = []ParamDecl{}
	}
	if r.SecretSlots == nil {
		r.SecretSlots = []SecretSlot{}
	}
	if r.Labels == nil {
		r.Labels = map[string]string{}
	}
}

type ParamDecl struct {
	Name        string   `json:"name" description:"名称"`
	Label       string   `json:"label,omitempty" description:"label"`
	Type        string   `json:"type,omitempty" description:"类型"` // string|int|bool|enum
	Required    bool     `json:"required,omitempty" description:"required"`
	Default     any      `json:"default,omitempty" description:"default"`
	EnumValues  []string `json:"enum_values,omitempty" description:"enum values"`
	Description string   `json:"description,omitempty" description:"描述"`
}

type SecretSlot struct {
	Key         string `json:"key" description:"键"`
	SecretKind  string `json:"secret_kind,omitempty" description:"secret kind"`
	Required    bool   `json:"required,omitempty" description:"required"`
	BindFrom    string `json:"bind_from,omitempty" description:"bind from"` // facility_credential|env_secret|manual
	Description string `json:"description,omitempty" description:"描述"`
	DefaultRef  string `json:"default_ref,omitempty" description:"default ref"`
}

type TemplateDefaults struct {
	K8sNamespace  string `json:"k8s_namespace,omitempty" description:"k8s namespace"`
	Placement     string `json:"placement,omitempty" description:"placement"` // facility|pool
	FacilityPool  string `json:"facility_pool,omitempty" description:"facility pool"`
	Replicas      *int   `json:"replicas,omitempty" description:"replicas"`
	ArtifactRef   string `json:"artifact_ref,omitempty" description:"artifact ref"`
	ArtifactTag   string `json:"artifact_tag,omitempty" description:"artifact tag"`
	ExposureType  string `json:"exposure_type,omitempty" description:"exposure type"`
	Port          int    `json:"port,omitempty" description:"port"`
	TargetPort    int    `json:"target_port,omitempty" description:"target port"`
}

// IsDefault 是否环境默认模版（所有语言 · 所有技术栈）。
func (t *DeployTemplate) IsDefault() bool {
	return t != nil && strings.TrimSpace(t.Language) == "" && strings.TrimSpace(t.TechStack) == ""
}

// ApplyUpdate 应用更新并 bump version。
func (t *DeployTemplate) ApplyUpdate(in *UpdateDeployTemplateSpec) {
	if t == nil || in == nil {
		return
	}
	if in.Name != "" {
		t.Name = in.Name
	}
	if in.DisplayName != "" {
		t.DisplayName = in.DisplayName
	}
	t.Description = in.Description
	if in.Language != nil {
		t.Language = *in.Language
	}
	if in.TechStack != nil {
		t.TechStack = *in.TechStack
	}
	if in.Language != nil || in.TechStack != nil {
		t.Scope = DeriveScope(t.Language, t.TechStack)
	}
	if in.Enabled != nil {
		t.Enabled = *in.Enabled
	}
	if in.ContentFormat != "" {
		t.ContentFormat = in.ContentFormat
	}
	if in.Content != nil {
		t.Content = *in.Content
	}
	t.Params = in.Params
	t.SecretSlots = in.SecretSlots
	if in.Defaults != nil {
		t.Defaults = *in.Defaults
	}
	t.Labels = in.Labels
	t.PipelineHint = in.PipelineHint
	t.UpdateBy = in.UpdateBy
	t.UpdateAt = time.Now()
	t.Version++
	t.CreateDeployTemplateSpec.Normalize()
}

// 确保 deployunit 枚举被引用（编译期）。
var _ = deployunit.KIND_DEPLOYMENT
