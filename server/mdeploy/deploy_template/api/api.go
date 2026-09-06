package api

import (
	"github.com/infraboard/shipdeck/server/mcenter/permission"
	"github.com/infraboard/shipdeck/server/mcenter/token/middleware"
	deploytemplate "github.com/infraboard/shipdeck/server/mdeploy/deploy_template"

	restfulspec "github.com/emicklei/go-restful-openapi/v2"
	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/gorestful"
)

func init() {
	ioc.Api().Registry(&DeployTemplateRestfulApiHandler{})
}

type DeployTemplateRestfulApiHandler struct {
	ioc.ObjectImpl
	svc deploytemplate.Service
}

func (h *DeployTemplateRestfulApiHandler) Name() string { return deploytemplate.APP_NAME }

func (h *DeployTemplateRestfulApiHandler) Init() error {
	h.svc = deploytemplate.GetService()
	tags := []string{"部署模版"}
	ws := gorestful.ObjectRouter(h)

	ws.Route(ws.GET("/catalog").To(h.Catalog).
		Doc("部署模版字典 / starters / 变量").
		Notes("部署模版字典 / starters / 变量。无筛选参数；返回枚举/选项供前端与集成方使用。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployRead)).
		Metadata(middleware.OpenAPI(true)).
		Writes(deploytemplate.CatalogResponse{}).
		Returns(200, "OK", deploytemplate.CatalogResponse{}))

	ws.Route(ws.POST("/resolve").To(h.Resolve).
		Doc("解析部署模版（技术栈 → 默认 → 内置）").
		Notes("按环境与平台/形态解析模版：template_id 显式优先，否则 tech_stack → language → 环境默认 → 内置 starter。返回 source 与 allow_manual。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployRead)).
		Metadata(middleware.OpenAPI(true)).
		Reads(deploytemplate.ResolveRequest{}).
		Writes(deploytemplate.ResolveResult{}).
		Returns(200, "OK", deploytemplate.ResolveResult{}))

	ws.Route(ws.POST("/render").To(h.Render).
		Doc("渲染模版正文（展示默认脱敏）").
		Notes("用 template_id 或 content + 上下文变量渲染正文。展示场景默认 redact=true 脱敏密钥；CI 取真实值时需明确传 redact=false 并具备相应权限。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployRead)).
		Metadata(middleware.OpenAPI(true)).
		Reads(deploytemplate.RenderRequest{}).
		Writes(deploytemplate.RenderResult{}).
		Returns(200, "OK", deploytemplate.RenderResult{}))

	ws.Route(ws.GET("/starters/{platform}/{kind}/{starter_id}").To(h.GetStarter).
		Doc("获取常见起步模版正文").
		Notes("获取常见起步模版正文。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("platform", "部署平台")).
		Param(restful.PathParameter("kind", "形态")).
		Param(restful.PathParameter("starter_id", "起步模版 Id")).
		Writes(deploytemplate.StarterDetail{}).
		Returns(200, "OK", deploytemplate.StarterDetail{}))

	ws.Route(ws.GET("").To(h.QueryDeployTemplate).
		Doc("部署模版列表").
		Notes("部署模版列表。支持分页与筛选（见 Query 参数）。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.QueryParameter("page_size", "页大小").DataType("integer")).
		Param(restful.QueryParameter("page_number", "页码").DataType("integer")).
		Param(restful.QueryParameter("environment_id", "环境 Id").DataType("string")).
		Param(restful.QueryParameter("platform", "部署类型").DataType("string")).
		Param(restful.QueryParameter("kind", "形态").DataType("string")).
		Param(restful.QueryParameter("tech_stack", "技术栈").DataType("string")).
		Param(restful.QueryParameter("keywords", "关键词").DataType("string")).
		Param(restful.QueryParameter("language", "语言").DataType("string")).
		Param(restful.QueryParameter("scope", "匹配范围：environment_default|language|tech_stack").DataType("string")).
		Param(restful.QueryParameter("enabled", "是否启用").DataType("boolean")).
		Writes(DeployTemplateSet{}).
		Returns(200, "OK", DeployTemplateSet{}))

	ws.Route(ws.GET("/{id}").To(h.DescribeDeployTemplate).
		Doc("部署模版详情").
		Notes("部署模版详情。路径参数见 Path；部分字段可能按 Query 展开装配。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("id", "模版 Id")).
		Writes(deploytemplate.DeployTemplate{}).
		Returns(200, "OK", deploytemplate.DeployTemplate{}))

	ws.Route(ws.POST("").To(h.CreateDeployTemplate).
		Doc("创建部署模版").
		Notes("创建部署模版。请求体字段见 Schema；成功返回资源对象。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployWrite)).
		Reads(deploytemplate.CreateDeployTemplateRequest{}).
		Writes(deploytemplate.DeployTemplate{}).
		Returns(200, "OK", deploytemplate.DeployTemplate{}))

	ws.Route(ws.PUT("/{id}").To(h.UpdateDeployTemplate).
		Doc("更新部署模版").
		Notes("更新部署模版。请求体字段见 Schema；成功返回资源对象。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployWrite)).
		Param(restful.PathParameter("id", "模版 Id")).
		Reads(deploytemplate.UpdateDeployTemplateRequest{}).
		Writes(deploytemplate.DeployTemplate{}).
		Returns(200, "OK", deploytemplate.DeployTemplate{}))

	ws.Route(ws.DELETE("/{id}").To(h.DeleteDeployTemplate).
		Doc("删除部署模版").
		Notes("删除部署模版。请求体字段见 Schema；成功返回资源对象。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployWrite)).
		Param(restful.PathParameter("id", "模版 Id")).
		Writes(deploytemplate.DeployTemplate{}).
		Returns(200, "OK", deploytemplate.DeployTemplate{}))

	return nil
}

type DeployTemplateSet struct {
	Total int64                            `json:"total" description:"总数"`
	Items []*deploytemplate.DeployTemplate `json:"items" description:"列表项"`
}
