package api

import (
	"github.com/infraboard/shipdeck/server/flow/application"
	"github.com/infraboard/shipdeck/server/mcenter/permission"
	"github.com/infraboard/shipdeck/server/mcenter/token/middleware"

	restfulspec "github.com/emicklei/go-restful-openapi/v2"
	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/gorestful"
)

func init() {
	ioc.Api().Registry(&ApplicationRestfulApiHandler{})
}

type ApplicationRestfulApiHandler struct {
	ioc.ObjectImpl

	svc application.Service
}

func (h *ApplicationRestfulApiHandler) Name() string {
	return application.APP_NAME
}

func (h *ApplicationRestfulApiHandler) Init() error {
	h.svc = application.GetService()

	tags := []string{"应用管理"}
	ws := gorestful.ObjectRouter(h)

	ws.Route(ws.GET("/catalog").To(h.Catalog).
		Doc("应用/服务字典（含业务关键级）").
		Notes("应用/服务字典（含业务关键级）。无筛选参数；返回枚举/选项供前端与集成方使用。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowApplicationRead)).
		Metadata(middleware.OpenAPI(true)).
		Writes(application.CatalogResponse{}).
		Returns(200, "OK", application.CatalogResponse{}))

	ws.Route(ws.GET("").To(h.QueryApplication).
		Doc("应用列表查询").
		Notes("应用列表查询。支持分页与筛选（见 Query 参数）。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowApplicationRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.QueryParameter("page_size", "页大小").DataType("integer")).
		Param(restful.QueryParameter("page_number", "页码").DataType("integer")).
		Param(restful.QueryParameter("keywords", "关键词").DataType("string")).
		Param(restful.QueryParameter("name", "应用名称").DataType("string")).
		Param(restful.QueryParameter("status", "状态: active/disabled").DataType("string")).
		Writes(ApplicationSet{}).
		Returns(200, "OK", ApplicationSet{}))

	ws.Route(ws.POST("").To(h.CreateApplication).
		Doc("创建应用").
		Notes("创建应用。请求体字段见 Schema；成功返回资源对象。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowApplicationManage)).
		Reads(application.CreateApplicationRequest{}).
		Writes(application.Application{}).
		Returns(200, "OK", application.Application{}))

	ws.Route(ws.GET("/{id}").To(h.DescribeApplication).
		Doc("应用详情查询").
		Notes("应用详情查询。支持分页与筛选（见 Query 参数）。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowApplicationRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("id", "应用 Id 或名称")).
		Param(restful.QueryParameter("with_services", "是否返回关联服务").DataType("boolean")).
		Writes(application.Application{}).
		Returns(200, "OK", application.Application{}))

	ws.Route(ws.PUT("/{id}").To(h.UpdateApplication).
		Doc("更新应用").
		Notes("更新应用。请求体字段见 Schema；成功返回资源对象。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowApplicationManage)).
		Param(restful.PathParameter("id", "应用 Id")).
		Reads(application.UpdateApplicationRequest{}).
		Writes(application.Application{}).
		Returns(200, "OK", application.Application{}).
		Returns(404, "Not Found", nil))

	ws.Route(ws.DELETE("").To(h.DeleteApplication).
		Doc("删除应用").
		Notes("删除应用。请求体字段见 Schema；成功返回资源对象。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowApplicationManage)).
		Reads(application.DeleteApplicationRequest{}).
		Writes(application.Application{}).
		Returns(200, "OK", application.Application{}).
		Returns(404, "Not Found", nil))

	ws.Route(ws.GET("/{id}/services").To(h.QueryService).
		Doc("应用服务列表查询").
		Notes("应用服务列表查询。支持分页与筛选（见 Query 参数）。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowApplicationRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("id", "应用 Id")).
		Param(restful.QueryParameter("page_size", "页大小").DataType("integer")).
		Param(restful.QueryParameter("page_number", "页码").DataType("integer")).
		Param(restful.QueryParameter("keywords", "关键词").DataType("string")).
		Param(restful.QueryParameter("name", "服务名称").DataType("string")).
		Param(restful.QueryParameter("status", "状态: active/disabled").DataType("string")).
		Writes(AppServiceSet{}).
		Returns(200, "OK", AppServiceSet{}))

	ws.Route(ws.POST("/{id}/services").To(h.CreateService).
		Doc("创建应用服务").
		Notes("创建应用服务。请求体字段见 Schema；成功返回资源对象。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowApplicationManage)).
		Param(restful.PathParameter("id", "应用 Id")).
		Reads(application.CreateServiceRequest{}).
		Writes(application.AppService{}).
		Returns(200, "OK", application.AppService{}))

	ws.Route(ws.GET("/{id}/services/{sid}").To(h.DescribeService).
		Doc("应用服务详情查询").
		Notes("应用服务详情查询。支持分页与筛选（见 Query 参数）。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowApplicationRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("id", "应用 Id")).
		Param(restful.PathParameter("sid", "服务 Id")).
		Writes(application.AppService{}).
		Returns(200, "OK", application.AppService{}))

	ws.Route(ws.PUT("/{id}/services/{sid}").To(h.UpdateService).
		Doc("更新应用服务").
		Notes("更新应用服务。请求体字段见 Schema；成功返回资源对象。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowApplicationManage)).
		Param(restful.PathParameter("id", "应用 Id")).
		Param(restful.PathParameter("sid", "服务 Id")).
		Reads(application.UpdateServiceRequest{}).
		Writes(application.AppService{}).
		Returns(200, "OK", application.AppService{}).
		Returns(404, "Not Found", nil))

	ws.Route(ws.DELETE("/{id}/services/{sid}").To(h.DeleteService).
		Doc("删除应用服务").
		Notes("删除应用服务。请求体字段见 Schema；成功返回资源对象。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowApplicationManage)).
		Param(restful.PathParameter("id", "应用 Id")).
		Param(restful.PathParameter("sid", "服务 Id")).
		Writes(application.AppService{}).
		Returns(200, "OK", application.AppService{}).
		Returns(404, "Not Found", nil))

	return nil
}

type ApplicationSet struct {
	Total int64                    `json:"total" description:"总数"`
	Items []*application.Application `json:"items" description:"列表项"`
}

type AppServiceSet struct {
	Total int64                   `json:"total" description:"总数"`
	Items []*application.AppService `json:"items" description:"列表项"`
}
