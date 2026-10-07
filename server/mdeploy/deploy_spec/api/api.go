package api

import (
	"github.com/infraboard/shipdeck/server/mcenter/permission"
	"github.com/infraboard/shipdeck/server/mcenter/token/middleware"
	deployspec "github.com/infraboard/shipdeck/server/mdeploy/deploy_spec"

	restfulspec "github.com/emicklei/go-restful-openapi/v2"
	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/gorestful"
)

func init() {
	ioc.Api().Registry(&DeploySpecRestfulApiHandler{})
}

type DeploySpecRestfulApiHandler struct {
	ioc.ObjectImpl
	svc deployspec.Service
}

func (h *DeploySpecRestfulApiHandler) Name() string { return deployspec.APP_NAME }

func (h *DeploySpecRestfulApiHandler) Init() error {
	h.svc = deployspec.GetService()
	tags := []string{"部署规格"}
	ws := gorestful.ObjectRouter(h)

	ws.Route(ws.GET("/catalog").To(h.Catalog).
		Doc("部署规格字典 / 预置").
		Notes("部署规格字典 / 预置。无筛选参数；返回枚举/选项供前端与集成方使用。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployRead)).
		Metadata(middleware.OpenAPI(true)).
		Writes(deployspec.CatalogResponse{}).
		Returns(200, "OK", deployspec.CatalogResponse{}))

	ws.Route(ws.GET("/presets/{deploy_mode}/{profile}/{size}").To(h.GetPreset).
		Doc("获取预置规格").
		Notes("获取预置规格。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("deploy_mode", "部署模式：k8s|vm|lambda|aws_stack")).
		Param(restful.PathParameter("profile", "资源画像：general|cpu|memory|io|custom")).
		Param(restful.PathParameter("size", "规格档：tiny|small|medium|large|xlarge")).
		Writes(deployspec.PresetDetail{}).
		Returns(200, "OK", deployspec.PresetDetail{}))

	ws.Route(ws.POST("/import").To(h.Import).
		Doc("导入规格到环境").
		Notes("导入规格到环境。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployWrite)).
		Reads(deployspec.ImportRequest{}).
		Writes(deployspec.DeploySpec{}).
		Returns(200, "OK", deployspec.DeploySpec{}))

	ws.Route(ws.POST("/resolve").To(h.Resolve).
		Doc("解析规格（显式或环境默认）").
		Notes("按 environment_id + deploy_mode 解析最终规格：deploy_spec_id 显式优先，否则按 profile/环境默认档回落。返回 source 标明来源。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployRead)).
		Metadata(middleware.OpenAPI(true)).
		Reads(deployspec.ResolveRequest{}).
		Writes(deployspec.ResolveResult{}).
		Returns(200, "OK", deployspec.ResolveResult{}))

	ws.Route(ws.POST("/preview-scale").To(h.PreviewScale).
		Doc("预览 CPU/内存比例缩放").
		Notes("对给定 spec 按 cpu_scale / memory_scale 做比例缩放预览，不落库。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployRead)).
		Metadata(middleware.OpenAPI(true)).
		Reads(deployspec.PreviewScaleRequest{}).
		Writes(deployspec.PreviewScaleResult{}).
		Returns(200, "OK", deployspec.PreviewScaleResult{}))

	ws.Route(ws.GET("").To(h.QueryDeploySpec).
		Doc("环境规格列表").
		Notes("环境规格列表。支持分页与筛选（见 Query 参数）。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.QueryParameter("page_size", "页大小").DataType("integer")).
		Param(restful.QueryParameter("page_number", "页码").DataType("integer")).
		Param(restful.QueryParameter("environment_id", "环境 Id").DataType("string")).
		Param(restful.QueryParameter("keywords", "关键词").DataType("string")).
		Param(restful.QueryParameter("deploy_mode", "部署模式").DataType("string")).
		Param(restful.QueryParameter("profile", "资源画像").DataType("string")).
		Param(restful.QueryParameter("enabled", "是否启用").DataType("boolean")).
		Writes(DeploySpecSet{}).
		Returns(200, "OK", DeploySpecSet{}))

	ws.Route(ws.GET("/{id}").To(h.DescribeDeploySpec).
		Doc("规格详情").
		Notes("规格详情。路径参数见 Path；部分字段可能按 Query 展开装配。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("id", "规格 Id")).
		Writes(deployspec.DeploySpec{}).
		Returns(200, "OK", deployspec.DeploySpec{}))

	ws.Route(ws.POST("").To(h.CreateDeploySpec).
		Doc("创建规格").
		Notes("创建规格。请求体字段见 Schema；成功返回资源对象。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployWrite)).
		Reads(deployspec.CreateDeploySpecRequest{}).
		Writes(deployspec.DeploySpec{}).
		Returns(200, "OK", deployspec.DeploySpec{}))

	ws.Route(ws.PUT("/{id}").To(h.UpdateDeploySpec).
		Doc("更新规格").
		Notes("更新规格。请求体字段见 Schema；成功返回资源对象。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployWrite)).
		Reads(deployspec.UpdateDeploySpecRequest{}).
		Writes(deployspec.DeploySpec{}).
		Returns(200, "OK", deployspec.DeploySpec{}))

	ws.Route(ws.DELETE("/{id}").To(h.DeleteDeploySpec).
		Doc("删除规格").
		Notes("删除规格。请求体字段见 Schema；成功返回资源对象。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployWrite)).
		Writes(deployspec.DeploySpec{}).
		Returns(200, "OK", deployspec.DeploySpec{}))

	return nil
}

type DeploySpecSet struct {
	Total int64                    `json:"total" description:"总数"`
	Items []*deployspec.DeploySpec `json:"items" description:"列表项"`
}
