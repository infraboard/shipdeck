package api

import (
	"github.com/infraboard/shipdeck/server/mcenter/permission"
	"github.com/infraboard/shipdeck/server/mcenter/token/middleware"
	servicedeploy "github.com/infraboard/shipdeck/server/mdeploy/service_deploy"

	restfulspec "github.com/emicklei/go-restful-openapi/v2"
	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/gorestful"
)

func init() {
	ioc.Api().Registry(&ServiceDeployRestfulApiHandler{})
}

type ServiceDeployRestfulApiHandler struct {
	ioc.ObjectImpl
	svc servicedeploy.Service
}

func (h *ServiceDeployRestfulApiHandler) Name() string { return servicedeploy.APP_NAME }

func (h *ServiceDeployRestfulApiHandler) Init() error {
	h.svc = servicedeploy.GetService()
	tags := []string{"服务部署记录"}
	ws := gorestful.ObjectRouter(h)

	ws.Route(ws.GET("/catalog").To(h.GetServiceDeployCatalog).
		Doc("部署记录字典（意图/状态/来源）").
		Notes("部署记录字典。需鉴权。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployRead)).
		Metadata(middleware.OpenAPI(true)).
		Writes(servicedeploy.ServiceDeployCatalog{}).
		Returns(200, "OK", servicedeploy.ServiceDeployCatalog{}))

	ws.Route(ws.GET("").To(h.QueryServiceDeploy).
		Doc("部署记录列表").
		Notes("部署记录列表。支持分页与筛选（见 Query 参数）。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.QueryParameter("deploy_unit_id", "部署单元 Id").DataType("string")).
		Param(restful.QueryParameter("release_session_id", "发布会话 Id").DataType("string")).
		Param(restful.QueryParameter("status", "状态").DataType("string")).
		Param(restful.QueryParameter("strategy", "策略").DataType("string")).
		Param(restful.QueryParameter("keywords", "关键词").DataType("string")).
		Writes(ServiceDeploySet{}).
		Returns(200, "OK", ServiceDeploySet{}))

	ws.Route(ws.GET("/{id}").To(h.DescribeServiceDeploy).
		Doc("部署记录详情").
		Notes("部署记录详情。路径参数见 Path；部分字段可能按 Query 展开装配。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("id", "部署记录 Id")).
		Writes(servicedeploy.ServiceDeploy{}).
		Returns(200, "OK", servicedeploy.ServiceDeploy{}))

	ws.Route(ws.POST("").To(h.CreateServiceDeploy).
		Doc("创建部署记录").
		Notes("单元页直发不对 API Key 开放（须经发版会话）。请使用用户会话或 PAT。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployReleaseWrite)).
		Metadata(middleware.RequiredAudit(true)).
		Reads(servicedeploy.CreateServiceDeployRequest{}).
		Writes(servicedeploy.ServiceDeploy{}).
		Returns(200, "OK", servicedeploy.ServiceDeploy{}))

	ws.Route(ws.POST("/{id}/advance").To(h.AdvanceServiceDeploy).
		Doc("推进部署").
		Notes("推进部署。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployReleaseWrite)).
		Metadata(middleware.OpenAPI(true)).
		Metadata(middleware.RequiredAudit(true)).
		Param(restful.PathParameter("id", "部署记录 Id")).
		Reads(servicedeploy.AdvanceServiceDeployRequest{}).
		Writes(servicedeploy.ServiceDeploy{}).
		Returns(200, "OK", servicedeploy.ServiceDeploy{}))

	ws.Route(ws.POST("/{id}/cancel").To(h.CancelServiceDeploy).
		Doc("取消部署").
		Notes("取消部署。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployReleaseWrite)).
		Metadata(middleware.OpenAPI(true)).
		Metadata(middleware.RequiredAudit(true)).
		Param(restful.PathParameter("id", "部署记录 Id")).
		Reads(servicedeploy.CancelServiceDeployRequest{}).
		Writes(servicedeploy.ServiceDeploy{}).
		Returns(200, "OK", servicedeploy.ServiceDeploy{}))

	ws.Route(ws.POST("/{id}/sync").To(h.SyncServiceDeploy).
		Doc("从 Pipeline 同步部署状态").
		Notes("根据部署记录关联的流水线运行，拉取最新状态并回写 ServiceDeploy。无 body；适合流水线结束后轮询对齐。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("id", "部署记录 Id")).
		Writes(servicedeploy.ServiceDeploy{}).
		Returns(200, "OK", servicedeploy.ServiceDeploy{}))

	ws.Route(ws.POST("/{id}/retry").To(h.RetryServiceDeploy).
		Doc("重试失败的部署").
		Notes("重试失败的部署。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployReleaseWrite)).
		Metadata(middleware.OpenAPI(true)).
		Metadata(middleware.RequiredAudit(true)).
		Param(restful.PathParameter("id", "部署记录 Id")).
		Reads(servicedeploy.RetryServiceDeployRequest{}).
		Writes(servicedeploy.ServiceDeploy{}).
		Returns(200, "OK", servicedeploy.ServiceDeploy{}))

	ws.Route(ws.POST("/rollback").To(h.RollbackServiceDeploy).
		Doc("回滚部署（已废弃）").
		Notes("已废弃：请使用 POST /deploy_unit/{id}/rollback。双槽与对照选版不在此接口。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployRollback)).
		Metadata(middleware.OpenAPI(true)).
		Metadata(middleware.RequiredAudit(true)).
		Reads(servicedeploy.RollbackServiceDeployRequest{}).
		Writes(servicedeploy.ServiceDeploy{}).
		Returns(400, "已废弃", map[string]string{}))

	return nil
}

type ServiceDeploySet struct {
	Total int64                          `json:"total" description:"总数"`
	Items []*servicedeploy.ServiceDeploy `json:"items" description:"列表项"`
}
