package api

import (
	"github.com/infraboard/shipdeck/server/mcenter/permission"
	"github.com/infraboard/shipdeck/server/mcenter/token/middleware"
	deploycontrol "github.com/infraboard/shipdeck/server/mdeploy/deploy_control"

	restfulspec "github.com/emicklei/go-restful-openapi/v2"
	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/gorestful"
)

func init() {
	ioc.Api().Registry(&DeployControlRestfulApiHandler{})
}

type DeployControlRestfulApiHandler struct {
	ioc.ObjectImpl
	svc deploycontrol.Service
}

func (h *DeployControlRestfulApiHandler) Name() string { return deploycontrol.APP_NAME }

func (h *DeployControlRestfulApiHandler) Init() error {
	h.svc = deploycontrol.GetService()
	tags := []string{"部署管控"}
	ws := gorestful.ObjectRouter(h)

	ws.Route(ws.POST("/evaluate").To(h.Evaluate).
		Doc("部署管控预检").
		Notes("发布前预检：匹配生效策略与变更窗口，返回是否允许部署、是否需破窗及原因。不落库；真正部署走 CreateServiceDeploy。\n\n"+
			"封网/窗口外强制放行时填写 breakglass_reason。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployRead)).
		Metadata(middleware.OpenAPI(true)).
		Reads(deploycontrol.EvaluateRequest{}).
		Writes(deploycontrol.EvaluateResult{}).
		Returns(200, "OK", deploycontrol.EvaluateResult{}))

	ws.Route(ws.GET("/policies").To(h.QueryDeployPolicy).
		Doc("管控策略列表").
		Notes("管控策略列表。支持分页与筛选（见 Query 参数）。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.QueryParameter("page_size", "页大小").DataType("integer")).
		Param(restful.QueryParameter("page_number", "页码").DataType("integer")).
		Param(restful.QueryParameter("scope_type", "作用域类型：environment|env_type|namespace|global").DataType("string")).
		Param(restful.QueryParameter("scope_ref", "作用域引用").DataType("string")).
		Param(restful.QueryParameter("enabled", "是否启用").DataType("boolean")).
		Param(restful.QueryParameter("keywords", "关键词").DataType("string")).
		Writes(DeployPolicySet{}).
		Returns(200, "OK", DeployPolicySet{}))

	ws.Route(ws.GET("/policies/effective").To(h.DescribeEffectivePolicy).
		Doc("生效管控策略").
		Notes("生效管控策略。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.QueryParameter("environment_id", "环境 Id").DataType("string")).
		Writes(deploycontrol.DeployPolicy{}).
		Returns(200, "OK", deploycontrol.DeployPolicy{}))

	ws.Route(ws.GET("/policies/{id}").To(h.DescribeDeployPolicy).
		Doc("管控策略详情").
		Notes("管控策略详情。路径参数见 Path；部分字段可能按 Query 展开装配。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("id", "策略 Id")).
		Writes(deploycontrol.DeployPolicy{}).
		Returns(200, "OK", deploycontrol.DeployPolicy{}))

	ws.Route(ws.POST("/policies").To(h.EnsureDeployPolicy).
		Doc("创建或更新管控策略（按作用域 Ensure）").
		Notes("创建或更新管控策略（按作用域 Ensure）。请求体字段见 Schema；成功返回资源对象。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployWrite)).
		Reads(deploycontrol.EnsureDeployPolicyRequest{}).
		Writes(deploycontrol.DeployPolicy{}).
		Returns(200, "OK", deploycontrol.DeployPolicy{}))

	ws.Route(ws.PUT("/policies/{id}").To(h.UpdateDeployPolicy).
		Doc("更新管控策略").
		Notes("更新管控策略。请求体字段见 Schema；成功返回资源对象。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployWrite)).
		Param(restful.PathParameter("id", "策略 Id")).
		Reads(deploycontrol.UpdateDeployPolicyRequest{}).
		Writes(deploycontrol.DeployPolicy{}).
		Returns(200, "OK", deploycontrol.DeployPolicy{}))

	ws.Route(ws.DELETE("/policies/{id}").To(h.DeleteDeployPolicy).
		Doc("删除管控策略").
		Notes("删除管控策略。请求体字段见 Schema；成功返回资源对象。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployWrite)).
		Param(restful.PathParameter("id", "策略 Id")).
		Writes(deploycontrol.DeployPolicy{}).
		Returns(200, "OK", deploycontrol.DeployPolicy{}))

	ws.Route(ws.GET("/windows").To(h.QueryDeployWindow).
		Doc("变更窗口 / 封网列表").
		Notes("变更窗口 / 封网列表。支持分页与筛选（见 Query 参数）。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.QueryParameter("page_size", "页大小").DataType("integer")).
		Param(restful.QueryParameter("page_number", "页码").DataType("integer")).
		Param(restful.QueryParameter("kind", "窗口类型：deny|allow").DataType("string")).
		Param(restful.QueryParameter("scope_type", "作用域类型：environment|env_type|namespace|global").DataType("string")).
		Param(restful.QueryParameter("scope_ref", "作用域引用").DataType("string")).
		Param(restful.QueryParameter("enabled", "是否启用").DataType("boolean")).
		Param(restful.QueryParameter("keywords", "关键词").DataType("string")).
		Param(restful.QueryParameter("active_only", "仅返回当前时间命中的窗口").DataType("boolean")).
		Writes(DeployWindowSet{}).
		Returns(200, "OK", DeployWindowSet{}))

	ws.Route(ws.GET("/windows/{id}").To(h.DescribeDeployWindow).
		Doc("窗口详情").
		Notes("窗口详情。路径参数见 Path；部分字段可能按 Query 展开装配。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("id", "窗口 Id")).
		Writes(deploycontrol.DeployWindow{}).
		Returns(200, "OK", deploycontrol.DeployWindow{}))

	ws.Route(ws.POST("/windows").To(h.CreateDeployWindow).
		Doc("创建变更窗口 / 封网").
		Notes("创建变更窗口 / 封网。请求体字段见 Schema；成功返回资源对象。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployWrite)).
		Reads(deploycontrol.CreateDeployWindowRequest{}).
		Writes(deploycontrol.DeployWindow{}).
		Returns(200, "OK", deploycontrol.DeployWindow{}))

	ws.Route(ws.PUT("/windows/{id}").To(h.UpdateDeployWindow).
		Doc("更新窗口").
		Notes("更新窗口。请求体字段见 Schema；成功返回资源对象。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployWrite)).
		Param(restful.PathParameter("id", "窗口 Id")).
		Reads(deploycontrol.UpdateDeployWindowRequest{}).
		Writes(deploycontrol.DeployWindow{}).
		Returns(200, "OK", deploycontrol.DeployWindow{}))

	ws.Route(ws.DELETE("/windows/{id}").To(h.DeleteDeployWindow).
		Doc("删除窗口").
		Notes("删除窗口。请求体字段见 Schema；成功返回资源对象。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployWrite)).
		Param(restful.PathParameter("id", "窗口 Id")).
		Writes(deploycontrol.DeployWindow{}).
		Returns(200, "OK", deploycontrol.DeployWindow{}))

	ws.Route(ws.GET("/breakglass-events").To(h.QueryBreakglassEvents).
		Doc("破窗审计列表").
		Notes("破窗审计列表。支持分页与筛选（见 Query 参数）。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.QueryParameter("page_size", "页大小").DataType("integer")).
		Param(restful.QueryParameter("page_number", "页码").DataType("integer")).
		Param(restful.QueryParameter("namespace", "所属空间（可选过滤）").DataType("string")).
		Param(restful.QueryParameter("environment_id", "环境 Id").DataType("string")).
		Param(restful.QueryParameter("operator", "操作人").DataType("string")).
		Writes(BreakglassEventSet{}).
		Returns(200, "OK", BreakglassEventSet{}))

	ws.Route(ws.GET("/breakglass-events/{id}").To(h.DescribeBreakglassEvent).
		Doc("破窗审计详情").
		Notes("破窗审计详情。路径参数见 Path；部分字段可能按 Query 展开装配。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("id", "事件 Id")).
		Writes(deploycontrol.BreakglassEvent{}).
		Returns(200, "OK", deploycontrol.BreakglassEvent{}))

	ws.Route(ws.POST("/breakglass-events/{id}/review").To(h.ReviewBreakglassEvent).
		Doc("审阅破窗审计记录").
		Notes("标记破窗事件已审阅并写入 note。路径 id 即 event_id；审阅人由 Token 注入。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("id", "事件 Id")).
		Reads(deploycontrol.ReviewBreakglassEventRequest{}).
		Writes(deploycontrol.BreakglassEvent{}).
		Returns(200, "OK", deploycontrol.BreakglassEvent{}))

	return nil
}

type DeployPolicySet struct {
	Total int64                         `json:"total" description:"总数"`
	Items []*deploycontrol.DeployPolicy `json:"items" description:"列表项"`
}

type DeployWindowSet struct {
	Total int64                         `json:"total" description:"总数"`
	Items []*deploycontrol.DeployWindow `json:"items" description:"列表项"`
}

type BreakglassEventSet struct {
	Total int64                            `json:"total" description:"总数"`
	Items []*deploycontrol.BreakglassEvent `json:"items" description:"列表项"`
}
