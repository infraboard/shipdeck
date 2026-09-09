package api

import (
	"github.com/infraboard/shipdeck/server/cmdb/facility"
	"github.com/infraboard/shipdeck/server/mcenter/permission"
	"github.com/infraboard/shipdeck/server/mcenter/token/middleware"

	restfulspec "github.com/emicklei/go-restful-openapi/v2"
	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/gorestful"
)

func init() {
	ioc.Api().Registry(&FacilityRestfulApiHandler{})
}

type FacilityRestfulApiHandler struct {
	ioc.ObjectImpl
	svc facility.Service
}

func (h *FacilityRestfulApiHandler) Name() string {
	return facility.APP_NAME
}

func (h *FacilityRestfulApiHandler) Init() error {
	h.svc = facility.GetService()
	tags := []string{"环境公共设施"}
	ws := gorestful.ObjectRouter(h)

	ws.Route(ws.GET("").To(h.QueryFacility).
		Doc("公共设施列表").
		Notes("公共设施列表。支持分页与筛选。AI Key（ai_reader）可读 monitor/log 入口。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermCmdbFacilityRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.QueryParameter("environment_id", "环境 Id").DataType("string").Required(true)).
		Param(restful.QueryParameter("keywords", "关键词").DataType("string")).
		Param(restful.QueryParameter("kind", "类型").DataType("string")).
		Param(restful.QueryParameter("status", "状态").DataType("string")).
		Writes(FacilitySet{}).
		Returns(200, "OK", FacilitySet{}))

	ws.Route(ws.GET("/catalog").To(h.GetFacilityCatalog).
		Doc("公共设施字典目录（类型分组/状态等；前端筛选项唯一数据源）").
		Notes("公共设施字典目录。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermCmdbFacilityRead)).
		Metadata(middleware.OpenAPI(true)).
		Writes(facility.FacilityCatalog{}).
		Returns(200, "OK", facility.FacilityCatalog{}))

	ws.Route(ws.GET("/{id}").To(h.DescribeFacility).
		Doc("公共设施详情").
		Notes("公共设施详情。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermCmdbFacilityRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("id", "设施 Id")).
		Writes(facility.Facility{}).
		Returns(200, "OK", facility.Facility{}))

	ws.Route(ws.POST("/kubernetes/probe").To(h.ProbeKubernetes).
		Doc("探测 Kubernetes 集群连通性（关联 kubeconfig Secret 后解析并调用 /version）").
		Notes("探测 Kubernetes 集群连通性（关联 kubeconfig Secret 后解析并调用 /version）。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermCmdbFacilityManage)).
		Reads(facility.ProbeKubernetesRequest{}).
		Writes(facility.ProbeKubernetesResult{}).
		Returns(200, "OK", facility.ProbeKubernetesResult{}))

	ws.Route(ws.POST("").To(h.CreateFacility).
		Doc("创建公共设施").
		Notes("创建公共设施。请求体字段见 Schema；成功返回资源对象。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermCmdbFacilityManage)).
		Reads(facility.CreateFacilityRequest{}).
		Writes(facility.Facility{}).
		Returns(200, "OK", facility.Facility{}))

	ws.Route(ws.PUT("/{id}").To(h.UpdateFacility).
		Doc("更新公共设施").
		Notes("更新公共设施。请求体字段见 Schema；成功返回资源对象。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermCmdbFacilityManage)).
		Param(restful.PathParameter("id", "设施 Id")).
		Reads(facility.UpdateFacilityRequest{}).
		Writes(facility.Facility{}).
		Returns(200, "OK", facility.Facility{}))

	ws.Route(ws.DELETE("/{id}").To(h.DeleteFacility).
		Doc("删除公共设施").
		Notes("删除公共设施。请求体字段见 Schema；成功返回资源对象。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermCmdbFacilityManage)).
		Param(restful.PathParameter("id", "设施 Id")).
		Writes(facility.Facility{}).
		Returns(200, "OK", facility.Facility{}))

	return nil
}

type FacilitySet struct {
	Total int64                `json:"total" description:"总数"`
	Items []*facility.Facility `json:"items" description:"列表项"`
}
