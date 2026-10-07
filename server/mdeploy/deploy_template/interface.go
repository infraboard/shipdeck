package deploytemplate

import (
	"context"
	"strings"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/http/request"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/validator"
	"github.com/infraboard/mcube/v2/types"
)

const APP_NAME = "deploy_template"

func GetService() Service {
	return ioc.Controller().Get(APP_NAME).(Service)
}

type Service interface {
	CreateDeployTemplate(context.Context, *CreateDeployTemplateRequest) (*DeployTemplate, error)
	UpdateDeployTemplate(context.Context, *UpdateDeployTemplateRequest) (*DeployTemplate, error)
	QueryDeployTemplate(context.Context, *QueryDeployTemplateRequest) (*types.Set[*DeployTemplate], error)
	DescribeDeployTemplate(context.Context, *DescribeDeployTemplateRequest) (*DeployTemplate, error)
	DeleteDeployTemplate(context.Context, *DeleteDeployTemplateRequest) (*DeployTemplate, error)

	Resolve(context.Context, *ResolveRequest) (*ResolveResult, error)
	Render(context.Context, *RenderRequest) (*RenderResult, error)
	GetStarter(context.Context, *GetStarterRequest) (*StarterDetail, error)
	Catalog(context.Context) (*CatalogResponse, error)
}

func NewCreateDeployTemplateRequest() *CreateDeployTemplateRequest {
	return &CreateDeployTemplateRequest{CreateDeployTemplateSpec: *NewCreateDeployTemplateSpec()}
}

type CreateDeployTemplateRequest struct {
	CreateDeployTemplateSpec
	// FromStarter 可选：platform/kind/starter_id，创建时拷贝正文
	FromStarterID string `json:"from_starter_id,omitempty" description:"FromStarter 可选：platform/kind/starter_id，创建时拷贝正文"`
}

func (r *CreateDeployTemplateRequest) Validate() error {
	return r.CreateDeployTemplateSpec.Validate()
}
func (r *CreateDeployTemplateRequest) Normalize() {
	r.CreateDeployTemplateSpec.Normalize()
	r.FromStarterID = strings.TrimSpace(r.FromStarterID)
}

func NewUpdateDeployTemplateRequest(id string) *UpdateDeployTemplateRequest {
	return &UpdateDeployTemplateRequest{TemplateId: id, UpdateDeployTemplateSpec: UpdateDeployTemplateSpec{}}
}

type UpdateDeployTemplateRequest struct {
	TemplateId string `json:"template_id" description:"模板 Id"`
	Namespace  string `json:"-" form:"-"`
	UpdateDeployTemplateSpec
}

func (r *UpdateDeployTemplateRequest) Validate() error {
	if strings.TrimSpace(r.TemplateId) == "" {
		return exception.NewBadRequest("template_id is required")
	}
	return nil
}
func (r *UpdateDeployTemplateRequest) Normalize() {
	r.TemplateId = strings.TrimSpace(r.TemplateId)
	r.UpdateDeployTemplateSpec.Normalize()
}

func NewQueryDeployTemplateRequest() *QueryDeployTemplateRequest {
	return &QueryDeployTemplateRequest{PageRequest: request.NewDefaultPageRequest()}
}

type QueryDeployTemplateRequest struct {
	*request.PageRequest
	EnvironmentId string    `json:"environment_id" form:"environment_id" description:"环境 Id"`
	Namespace     string    `json:"namespace" form:"namespace" description:"所属空间 code"`
	Keywords      string    `json:"keywords" form:"keywords" description:"关键词"`
	Platform      PLATFORM  `json:"platform" form:"platform" description:"平台"`
	Kind          UNIT_KIND `json:"kind" form:"kind" description:"类型/形态"`
	Language      string    `json:"language" form:"language" description:"编程语言（空表示全部）"`
	TechStack     string    `json:"tech_stack" form:"tech_stack" description:"技术栈（空表示该语言全部）"`
	Scope         SCOPE     `json:"scope" form:"scope" description:"作用域"`
	Enabled       *bool     `json:"enabled" form:"enabled" description:"是否启用"`
}

func NewDescribeDeployTemplateRequest(id string) *DescribeDeployTemplateRequest {
	return &DescribeDeployTemplateRequest{TemplateId: id}
}

type DescribeDeployTemplateRequest struct {
	TemplateId string `json:"template_id" validate:"required" description:"模板 Id"`
	Namespace  string `json:"namespace" form:"namespace" description:"所属空间 code"`
}

func (r *DescribeDeployTemplateRequest) Validate() error { return validator.Validate(r) }

func NewDeleteDeployTemplateRequest(id string) *DeleteDeployTemplateRequest {
	return &DeleteDeployTemplateRequest{TemplateId: id}
}

type DeleteDeployTemplateRequest struct {
	TemplateId string `json:"template_id" validate:"required" description:"模板 Id"`
	Namespace  string `json:"namespace" form:"namespace" description:"所属空间 code"`
	Operator   string `json:"-"`
}

func (r *DeleteDeployTemplateRequest) Validate() error { return validator.Validate(r) }

type ResolveRequest struct {
	EnvironmentId string    `json:"environment_id" validate:"required" description:"环境 Id"`
	Platform      PLATFORM  `json:"platform" validate:"required" description:"部署平台，如 k8s|host"`
	Kind          UNIT_KIND `json:"kind" validate:"required" description:"单元形态，如 deployment|job"`
	Language      string    `json:"language" description:"语言（解析回落用）"`
	TechStack     string    `json:"tech_stack" description:"技术栈（解析回落用）"`
	TemplateId    string    `json:"template_id" description:"显式钉死模版 Id；优先"`
}

func (r *ResolveRequest) Normalize() {
	r.EnvironmentId = strings.TrimSpace(r.EnvironmentId)
	r.Platform = PLATFORM(strings.ToLower(strings.TrimSpace(string(r.Platform))))
	r.Kind = UNIT_KIND(strings.ToLower(strings.TrimSpace(string(r.Kind))))
	r.Language = strings.ToLower(strings.TrimSpace(r.Language))
	r.TechStack = strings.TrimSpace(r.TechStack)
	r.TemplateId = strings.TrimSpace(r.TemplateId)
}

func (r *ResolveRequest) Validate() error {
	r.Normalize()
	return validator.Validate(r)
}

type ResolveSource string

const (
	ResolveSourceExplicit  ResolveSource = "explicit"
	ResolveSourceTechStack ResolveSource = "tech_stack"
	ResolveSourceLanguage  ResolveSource = "language"
	ResolveSourceDefault   ResolveSource = "environment_default"
	ResolveSourceStarter   ResolveSource = "builtin_starter"
	ResolveSourceNone      ResolveSource = "none"
)

type ResolveResult struct {
	Source      ResolveSource   `json:"source" description:"来源"`
	Template    *DeployTemplate `json:"template,omitempty" description:"命中的部署模板"`
	Starter     *StarterMeta    `json:"starter,omitempty" description:"推荐启动项"`
	Message     string          `json:"message,omitempty" description:"解析说明"`
	AllowManual bool            `json:"allow_manual" description:"是否允许用户手工指定模板"` // 允许创建页手写 YAML
}

type RenderRequest struct {
	TemplateId     string            `json:"template_id" description:"模版 Id；与 content 二选一"`
	EnvironmentId  string            `json:"environment_id" description:"环境 Id"`
	Content        string            `json:"content" description:"直接传模版正文（手写/预览）"`
	ContentFormat  CONTENT_FORMAT    `json:"content_format" description:"正文格式，如 yaml|json"`
	AppId          string            `json:"app_id" description:"应用 Id"`
	ServiceId      string            `json:"service_id" description:"服务 Id"`
	UnitName       string            `json:"unit_name" description:"部署单元名称"`
	Platform       PLATFORM          `json:"platform" description:"部署平台"`
	Kind           UNIT_KIND         `json:"kind" description:"单元形态"`
	Target         map[string]any    `json:"target" description:"目标上下文"`
	Workload       map[string]any    `json:"workload" description:"工作负载上下文"`
	Exposure       map[string]any    `json:"exposure" description:"暴露/网络上下文"`
	Params         map[string]any    `json:"params" description:"渲染参数"`
	SecretBindings map[string]string `json:"secret_bindings" description:"参数名→secret_id 绑定"`
	Redact         *bool             `json:"redact" description:"是否脱敏展示；默认 true"`
}

func (r *RenderRequest) Normalize() {
	r.TemplateId = strings.TrimSpace(r.TemplateId)
	r.EnvironmentId = strings.TrimSpace(r.EnvironmentId)
	r.AppId = strings.TrimSpace(r.AppId)
	r.ServiceId = strings.TrimSpace(r.ServiceId)
	r.UnitName = strings.TrimSpace(r.UnitName)
	if r.Params == nil {
		r.Params = map[string]any{}
	}
	if r.Target == nil {
		r.Target = map[string]any{}
	}
	if r.Workload == nil {
		r.Workload = map[string]any{}
	}
	if r.Exposure == nil {
		r.Exposure = map[string]any{}
	}
	if r.SecretBindings == nil {
		r.SecretBindings = map[string]string{}
	}
}

type RenderResult struct {
	Content         string            `json:"content" description:"正文内容"`
	Redacted        bool              `json:"redacted" description:"是否已脱敏"`
	SecretRefs      map[string]string `json:"secret_refs,omitempty" description:"密钥引用"`
	TemplateId      string            `json:"template_id,omitempty" description:"模板 Id"`
	TemplateVersion int               `json:"template_version,omitempty" description:"模板版本"`
}

type GetStarterRequest struct {
	Platform  PLATFORM  `json:"platform" form:"platform" description:"平台"`
	Kind      UNIT_KIND `json:"kind" form:"kind" description:"类型/形态"`
	StarterID string    `json:"starter_id" form:"starter_id" description:"starter Id"`
}

type StarterDetail struct {
	StarterMeta
	Content string `json:"content" description:"正文内容"`
}
