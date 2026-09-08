package template

import (
	"context"
	"strings"

	"github.com/infraboard/shipdeck/server/mcenter/namespace"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/http/request"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/types"
)

const APP_NAME = "pipeline_template"

func GetService() Service {
	return ioc.Controller().Get(APP_NAME).(Service)
}

type Service interface {
	DescribeTemplate(ctx context.Context, req *DescribeTemplateRequest) (*Template, error)
	QueryTemplate(ctx context.Context, req *QueryTemplateRequest) (*types.Set[*Template], error)
	CreateTemplate(ctx context.Context, req *CreateTemplateRequest) (*Template, error)
	UpdateTemplate(ctx context.Context, req *UpdateTemplateRequest) (*Template, error)
	DeleteTemplate(ctx context.Context, req *DeleteTemplateRequest) error
	ForkTemplate(ctx context.Context, req *ForkTemplateRequest) (*Template, error)
	SyncForkFromSource(ctx context.Context, req *SyncForkFromSourceRequest) (*SyncForkDiff, error)
	QueryTemplateCatalogOptions(ctx context.Context) (*CatalogOptionsResponse, error)
}

func NewDescribeTemplateRequest(id string) *DescribeTemplateRequest {
	return &DescribeTemplateRequest{Id: id}
}

type DescribeTemplateRequest struct {
	Id        string `json:"id" form:"-" description:"资源 Id"`
	Namespace string `json:"namespace" form:"namespace" description:"所属空间 code"`
}

func (r *DescribeTemplateRequest) Validate() error {
	if r == nil || strings.TrimSpace(r.Id) == "" {
		return exception.NewBadRequest("id required")
	}
	return nil
}

func NewQueryTemplateRequest() *QueryTemplateRequest {
	return &QueryTemplateRequest{
		PageRequest: request.NewDefaultPageRequest(),
	}
}

type QueryTemplateRequest struct {
	*request.PageRequest
	Namespace string `json:"namespace" form:"namespace" description:"所属空间 code"`
	Keywords  string `json:"keywords" form:"keywords" description:"关键词"`
	Catalog   string `json:"catalog" form:"catalog" description:"目录"`
	Enabled   *bool  `json:"enabled" form:"enabled" description:"是否启用"`
	IsPublic  *bool  `json:"is_public" form:"is_public" description:"是否公开"`
	// IncludeSystem 列表附带 system 空间公开平台模板（货架）；写入仍隔离。
	IncludeSystem bool `json:"include_system" form:"include_system" description:"是否附带 system 平台货架"`
}

type CreateTemplateRequest struct {
	Creator string `json:"creator,omitempty" description:"creator"`
	TemplateSpec
}

func (r *CreateTemplateRequest) Validate() error {
	if r == nil {
		return exception.NewBadRequest("request required")
	}
	if strings.TrimSpace(r.Namespace) == "" {
		r.Namespace = namespace.DEFAULT_NS_NAME
	}
	if strings.TrimSpace(r.Name) == "" {
		return exception.NewBadRequest("name required")
	}
	ApplyTemplateSpecBoolDefaultsForCreate(&r.TemplateSpec)
	return r.TemplateSpec.Validate()
}

type UpdateTemplateRequest struct {
	Id string `json:"id" description:"资源 Id"`
	TemplateSpec
}

func (r *UpdateTemplateRequest) Validate() error {
	if r == nil || strings.TrimSpace(r.Id) == "" {
		return exception.NewBadRequest("id required")
	}
	if strings.TrimSpace(r.Namespace) == "" {
		r.Namespace = namespace.DEFAULT_NS_NAME
	}
	return r.TemplateSpec.Validate()
}

type DeleteTemplateRequest struct {
	Id        string `json:"id" description:"资源 Id"`
	Namespace string `json:"namespace" description:"所属空间 code"`
}

func (r *DeleteTemplateRequest) Validate() error {
	if r == nil || strings.TrimSpace(r.Id) == "" {
		return exception.NewBadRequest("id required")
	}
	return nil
}

// ForkTemplateRequest 从平台（默认 system）模板 Fork 到当前业务空间。
type ForkTemplateRequest struct {
	// SourceTemplateId 源模板 Id（通常位于系统空间）。
	SourceTemplateId string `json:"source_template_id" description:"源模板 Id"`
	// SourceNamespace 源空间；空则 system。
	SourceNamespace string `json:"source_namespace,omitempty" description:"源空间 code，默认 system"`
	// Namespace 目标业务空间；API 层从 token 写入。
	Namespace string `json:"namespace,omitempty" description:"目标空间 code"`
	// Name 可选新名称；空则「源名 (fork)」。
	Name string `json:"name,omitempty" description:"Fork 后模板名称"`
	// Creator Fork 操作者。
	Creator string `json:"creator,omitempty" description:"操作者"`
}

func (r *ForkTemplateRequest) Validate() error {
	if r == nil || strings.TrimSpace(r.SourceTemplateId) == "" {
		return exception.NewBadRequest("source_template_id required")
	}
	if strings.TrimSpace(r.SourceNamespace) == "" {
		r.SourceNamespace = namespace.SYSTEM_NS_CODE
	}
	if strings.TrimSpace(r.Namespace) == "" {
		r.Namespace = namespace.DEFAULT_NS_NAME
	}
	return nil
}
