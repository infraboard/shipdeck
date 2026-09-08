package api

import (
	"github.com/infraboard/shipdeck/server/flow/template"
	"github.com/infraboard/shipdeck/server/mcenter/permission"
	"github.com/infraboard/shipdeck/server/mcenter/token/middleware"

	restfulspec "github.com/emicklei/go-restful-openapi/v2"
	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/gorestful"
)

func init() {
	ioc.Api().Registry(&TemplateRestfulApiHandler{})
}

type TemplateRestfulApiHandler struct {
	ioc.ObjectImpl
	svc template.Service
}

func (h *TemplateRestfulApiHandler) Name() string {
	return template.APP_NAME
}

type TemplateSet struct {
	Total int64                `json:"total" description:"总数"`
	Items []*template.Template `json:"items" description:"列表项"`
}

func (h *TemplateRestfulApiHandler) Init() error {
	h.svc = template.GetService()
	tags := []string{"流水线模板"}
	ws := gorestful.ObjectRouter(h)

	ws.Route(ws.GET("/catalog-options").To(h.QueryCatalogOptions).
		Doc("模板技术栈目录").
		Notes("模板技术栈目录。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowTemplateRead)).
		Metadata(middleware.OpenAPI(true)).
		Writes(template.CatalogOptionsResponse{}).
		Returns(200, "OK", template.CatalogOptionsResponse{}))

	ws.Route(ws.GET("").To(h.QueryTemplate).
		Doc("模板列表").
		Notes("模板列表。支持分页与筛选（见 Query 参数）。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowTemplateRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.QueryParameter("page_size", "页大小").DataType("integer")).
		Param(restful.QueryParameter("page_number", "页码").DataType("integer")).
		Param(restful.QueryParameter("namespace", "所属空间").DataType("string")).
		Param(restful.QueryParameter("keywords", "关键词").DataType("string")).
		Param(restful.QueryParameter("catalog", "技术栈").DataType("string")).
		Writes(TemplateSet{}).
		Returns(200, "OK", TemplateSet{}))

	ws.Route(ws.POST("").To(h.CreateTemplate).
		Doc("创建模板").
		Notes("创建模板。请求体字段见 Schema；成功返回资源对象。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowTemplateManage)).
		Reads(template.CreateTemplateRequest{}).
		Writes(template.Template{}).
		Returns(200, "OK", template.Template{}))

	ws.Route(ws.POST("/fork").To(h.ForkTemplate).
		Doc("Fork 平台模板").
		Notes("从系统空间平台模板 Fork 到当前业务空间：写 fork_meta+指纹，冻结步 env=ci。需 flow.template:fork（不由 pipeline:run 隐含）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowTemplateFork)).
		Reads(template.ForkTemplateRequest{}).
		Writes(template.Template{}).
		Returns(200, "OK", template.Template{}))

	ws.Route(ws.POST("/{id}/sync_fork").To(h.SyncForkFromSource).
		Doc("同步升级 Fork 副本").
		Notes("从平台源模板只升不降同步冻结步。body: dry_run 预览 Diff；restore_deleted_steps 恢复已删冻结步；skip_added_steps 跳过平台新增步。需 flow.template:fork。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowTemplateFork)).
		Param(restful.PathParameter("id", "模板 ID")).
		Reads(template.SyncForkFromSourceRequest{}).
		Writes(template.SyncForkDiff{}).
		Returns(200, "OK", template.SyncForkDiff{}))

	ws.Route(ws.GET("/{id}").To(h.DescribeTemplate).
		Doc("模板详情").
		Notes("模板详情。路径参数见 Path；部分字段可能按 Query 展开装配。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowTemplateRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("id", "模板 ID")).
		Writes(template.Template{}).
		Returns(200, "OK", template.Template{}))

	ws.Route(ws.PUT("/{id}").To(h.UpdateTemplate).
		Doc("更新模板").
		Notes("更新模板。请求体字段见 Schema；成功返回资源对象。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowTemplateManage)).
		Param(restful.PathParameter("id", "模板 ID")).
		Reads(template.UpdateTemplateRequest{}).
		Writes(template.Template{}).
		Returns(200, "OK", template.Template{}))

	ws.Route(ws.DELETE("/{id}").To(h.DeleteTemplate).
		Doc("删除模板").
		Notes("删除模板。请求体字段见 Schema；成功返回资源对象。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowTemplateManage)).
		Param(restful.PathParameter("id", "模板 ID")).
		Returns(200, "OK", map[string]string{}))

	return nil
}
