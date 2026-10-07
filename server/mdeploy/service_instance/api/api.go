package api

import (
	"github.com/infraboard/shipdeck/server/mcenter/permission"
	"github.com/infraboard/shipdeck/server/mcenter/token/middleware"
	serviceinstance "github.com/infraboard/shipdeck/server/mdeploy/service_instance"

	restfulspec "github.com/emicklei/go-restful-openapi/v2"
	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/gorestful"
)

func init() {
	ioc.Api().Registry(&ServiceInstanceRestfulApiHandler{})
}

type ServiceInstanceRestfulApiHandler struct {
	ioc.ObjectImpl
	svc serviceinstance.Service
}

func (h *ServiceInstanceRestfulApiHandler) Name() string { return serviceinstance.APP_NAME }

func (h *ServiceInstanceRestfulApiHandler) Init() error {
	h.svc = serviceinstance.GetService()
	tags := []string{"服务实例"}
	ws := gorestful.ObjectRouter(h)

	ws.Route(ws.GET("").To(h.QueryServiceInstance).
		Doc("服务实例列表").
		Notes("服务实例列表。支持分页与筛选（见 Query 参数）。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.QueryParameter("deploy_unit_id", "部署单元 Id").DataType("string")).
		Param(restful.QueryParameter("kind", "成员类型").DataType("string")).
		Param(restful.QueryParameter("status", "状态").DataType("string")).
		Param(restful.QueryParameter("keywords", "关键词（instance_key）").DataType("string")).
		Writes(ServiceInstanceSet{}).
		Returns(200, "OK", ServiceInstanceSet{}))

	ws.Route(ws.GET("/{id}").To(h.DescribeServiceInstance).
		Doc("服务实例详情").
		Notes("服务实例详情。路径参数见 Path；部分字段可能按 Query 展开装配。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("id", "服务实例 Id")).
		Writes(serviceinstance.ServiceInstance{}).
		Returns(200, "OK", serviceinstance.ServiceInstance{}))

	ws.Route(ws.POST("/sync").To(h.SyncServiceInstances).
		Doc("同步服务实例").
		Notes("同步服务实例。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployReleaseWrite)).
		Reads(serviceinstance.SyncServiceInstancesRequest{}).
		Writes(ServiceInstanceSet{}).
		Returns(200, "OK", ServiceInstanceSet{}))

	ws.Route(ws.POST("").To(h.UpsertServiceInstance).
		Doc("创建或更新服务实例").
		Notes("创建或更新服务实例。请求体字段见 Schema；成功返回资源对象。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployReleaseWrite)).
		Reads(serviceinstance.UpsertServiceInstanceRequest{}).
		Writes(serviceinstance.ServiceInstance{}).
		Returns(200, "OK", serviceinstance.ServiceInstance{}))

	ws.Route(ws.PUT("/{id}/status").To(h.UpdateServiceInstanceStatus).
		Doc("更新服务实例状态").
		Notes("更新服务实例状态。请求体字段见 Schema；成功返回资源对象。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployReleaseWrite)).
		Param(restful.PathParameter("id", "服务实例 Id")).
		Reads(serviceinstance.ServiceInstanceStatus{}).
		Writes(serviceinstance.ServiceInstance{}).
		Returns(200, "OK", serviceinstance.ServiceInstance{}))

	ws.Route(ws.DELETE("/{id}").To(h.DeleteServiceInstance).
		Doc("删除服务实例").
		Notes("删除服务实例。请求体字段见 Schema；成功返回资源对象。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployReleaseWrite)).
		Param(restful.PathParameter("id", "服务实例 Id")).
		Writes(serviceinstance.ServiceInstance{}).
		Returns(200, "OK", serviceinstance.ServiceInstance{}))

	return nil
}

type ServiceInstanceSet struct {
	Total int64                              `json:"total" description:"总数"`
	Items []*serviceinstance.ServiceInstance `json:"items" description:"列表项"`
}
