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
