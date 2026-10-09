package api

import (
	"github.com/infraboard/shipdeck/server/mcenter/permission"
	"github.com/infraboard/shipdeck/server/mcenter/token/middleware"
	"github.com/infraboard/shipdeck/server/mdeploy/gateway"

	restfulspec "github.com/emicklei/go-restful-openapi/v2"
	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/gorestful"
)

func init() {
	ioc.Api().Registry(&GatewayRestfulApiHandler{})
}

type GatewayRestfulApiHandler struct {
	ioc.ObjectImpl
	svc gateway.Service
}

func (h *GatewayRestfulApiHandler) Name() string { return gateway.APP_NAME }

func (h *GatewayRestfulApiHandler) Init() error {
	h.svc = gateway.GetService()
	tags := []string{"网关管理"}
	ws := gorestful.ObjectRouter(h)

	ws.Route(ws.GET("/catalog").To(h.GetCatalog).
		Doc("网关字典（引擎 / 共享模式）").
		Notes("网关字典（引擎 / 共享模式）。无筛选参数；返回枚举/选项供前端与集成方使用。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployGatewayRead)).
		Metadata(middleware.OpenAPI(true)).
		Writes(gateway.GatewayCatalog{}).
		Returns(200, "OK", gateway.GatewayCatalog{}))

	ws.Route(ws.GET("").To(h.QueryGateway).
		Doc("网关列表").
		Notes("网关列表。支持分页与筛选（见 Query 参数）。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployGatewayRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.QueryParameter("page_size", "页大小").DataType("integer")).
		Param(restful.QueryParameter("page_number", "页码").DataType("integer")).
		Param(restful.QueryParameter("environment_id", "环境 Id（可选，筛选）").DataType("string")).
		Param(restful.QueryParameter("keywords", "关键词").DataType("string")).
		Param(restful.QueryParameter("share_mode", "共享模式").DataType("string")).
		Param(restful.QueryParameter("status", "状态").DataType("string")).
		Param(restful.QueryParameter("enabled", "是否启用").DataType("boolean")).
		Writes(GatewaySet{}).
		Returns(200, "OK", GatewaySet{}))

	ws.Route(ws.POST("/probe").To(h.ProbeGateway).
		Doc("探测 APISIX Admin API（创建前可用 address + Secret）").
		Notes("探测 APISIX Admin API（创建前可用 address + Secret）。请求体字段见 Schema；成功返回资源对象。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployGatewayManage)).
		Reads(gateway.ProbeGatewayRequest{}).
		Writes(gateway.GatewayProbe{}).
		Returns(200, "OK", gateway.GatewayProbe{}))

	ws.Route(ws.POST("").To(h.CreateGateway).
		Doc("登记网关（写入 Facility kind=gateway）").
		Notes("登记网关（写入 Facility kind=gateway）。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployGatewayManage)).
		Reads(gateway.CreateGatewayRequest{}).
		Writes(gateway.Gateway{}).
		Returns(200, "OK", gateway.Gateway{}))

	ws.Route(ws.GET("/{id}/routes").To(h.ListRoutes).
		Doc("网关路由表（Admin list + 泳道左连）").
		Notes("网关路由表（Admin list + 泳道左连）。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployGatewayRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("id", "网关 Id")).
		Writes(GatewayRouteSet{}).
		Returns(200, "OK", GatewayRouteSet{}))

	ws.Route(ws.GET("/{id}/upstreams").To(h.ListUpstreams).
		Doc("网关上游").
		Notes("网关上游。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployGatewayRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("id", "网关 Id")).
		Writes(GatewayUpstreamSet{}).
		Returns(200, "OK", GatewayUpstreamSet{}))

	ws.Route(ws.GET("/{id}/bindings").To(h.ListBindings).
		Doc("绑到该网关的部署单元").
		Notes("绑到该网关的部署单元。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployGatewayRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("id", "网关 Id")).
		Writes(GatewayBindingSet{}).
		Returns(200, "OK", GatewayBindingSet{}))

	ws.Route(ws.GET("/{id}/usage").To(h.DescribeGatewayUsage).
		Doc("网关引用态势（退役 / 删除前先查引用）").
		Notes("只读。返回显式引用 + 隐式依赖该网关的部署单元明细，以及是否可安全删除（引用数为 0）与不可删除的原因。删除接口用的就是同一判据。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployGatewayRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("id", "网关 Id")).
		Writes(gateway.GatewayUsage{}).
		Returns(200, "OK", gateway.GatewayUsage{}))

	ws.Route(ws.GET("/{id}/metrics").To(h.GetMetrics).
		Doc("网关指标（Prometheus QPS / APISIX scrape 累计）").
		Notes("网关指标（Prometheus QPS / APISIX scrape 累计）。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployGatewayRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("id", "网关 Id")).
		Writes(gateway.GatewayMetrics{}).
		Returns(200, "OK", gateway.GatewayMetrics{}))

	ws.Route(ws.POST("/{id}/reconcile").To(h.ReconcileDataPlane).
		Doc("数据面对账（按账本重渲染正式 / 预发路由与上游）").
		Notes("幂等、非破坏：保留已调好的节点权重，只把数据面拉到与账本一致（增删差异节点、补建缺失的上游/路由）。"+
			"不改权重 / 准入 / 灰度；逐条泳道独立，一条失败不阻断其它。用于「账本已收敛、数据面未跟上」的收敛场景。"+
			"需鉴权并具备网关管理权限。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployGatewayManage)).
		Param(restful.PathParameter("id", "网关 Id")).
		Reads(gateway.DataPlaneReconcileRequest{}).
		Writes(gateway.DataPlaneReconcileResult{}).
		Returns(200, "OK", gateway.DataPlaneReconcileResult{}))

	ws.Route(ws.POST("/{id}/prune").To(h.PruneOrphans).
		Doc("清理真孤儿路由 / 上游").
		Notes("只删「纳管 + 账本左连不上 + 不在账本可推出的在用路由集合里」的对象；带 mdeploy 纳管标记是前提。"+
			"dry_run 缺省 true（只出清单），必须显式传 false 才真删。需鉴权并具备网关管理权限。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployGatewayManage)).
		Param(restful.PathParameter("id", "网关 Id")).
		Reads(gateway.PruneOrphansRequest{}).
		Writes(gateway.PruneOrphansResult{}).
		Returns(200, "OK", gateway.PruneOrphansResult{}))

	ws.Route(ws.POST("/{id}/probe").To(h.ProbeGatewayByID).
		Doc("探测已登记网关").
		Notes("探测已登记网关。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployGatewayManage)).
		Writes(gateway.GatewayProbe{}).
		Returns(200, "OK", gateway.GatewayProbe{}))

	ws.Route(ws.POST("/{id}/admit/sync").To(h.SyncAdmit).
		Doc("立即同步白名单").
		Notes("每个网关同时只跑一次。锁被占用时返回同步进行中。确认前规则不会变成已生效。需鉴权。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployGatewayManage)).
		Writes(gateway.AdmitSyncResult{}).
		Returns(200, "OK", gateway.AdmitSyncResult{}))

	ws.Route(ws.GET("/{id}/admit/snapshot").To(h.PullAdmitSnapshot).
		Doc("白名单快照").
		Notes("给数据面拉取。已删除的规则不在快照里。需鉴权。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployGatewayRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("id", "网关 Id")).
		Writes(gateway.AdmitSnapshot{}).
		Returns(200, "OK", gateway.AdmitSnapshot{}))

	ws.Route(ws.POST("/{id}/admit/ack").To(h.AckAdmit).
		Doc("数据面确认白名单世代").
		Notes("旧世代的确认会被忽略。数据面 PAT 须具备网关管理权限。需鉴权。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployGatewayManage)).
		Metadata(middleware.OpenAPI(true)).
		Reads(gateway.AdmitAckRequest{}).
		Writes(gateway.AdmitSyncResult{}).
		Returns(200, "OK", gateway.AdmitSyncResult{}))

	ws.Route(ws.POST("/{id}/admit/rules/{rule_id}/sync").To(h.SyncAdmitRule).
		Doc("同步这一条白名单规则").
		Notes("确认规则还在后，对本网关再下发一轮快照。每个网关同时只跑一次。需鉴权。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployGatewayManage)).
		Metadata(middleware.OpenAPI(true)).
		Metadata(middleware.RequiredAudit(true)).
		Param(restful.PathParameter("id", "网关 Id")).
		Param(restful.PathParameter("rule_id", "规则 Id")).
		Writes(gateway.AdmitSyncResult{}).
		Returns(200, "OK", gateway.AdmitSyncResult{}))

	ws.Route(ws.GET("/{id}/admit/rules/{rule_id}").To(h.DescribeAdmitRule).
		Doc("一条白名单规则详情").
		Notes("只读。改值仍在发布会话或全链路。状态由清单和插件确认算出。需鉴权。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployGatewayRead)).
		Param(restful.PathParameter("id", "网关 Id")).
		Param(restful.PathParameter("rule_id", "规则 Id")).
		Writes(gateway.AdmitRuleView{}).
		Returns(200, "OK", gateway.AdmitRuleView{}))

	ws.Route(ws.GET("/{id}/admit").To(h.DescribeAdmit).
		Doc("网关白名单模式与规则清单").
		Notes("规则状态在插件确认前停在未生效或删除未生效。需鉴权。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployGatewayRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("id", "网关 Id")).
		Writes(gateway.AdmitView{}).
		Returns(200, "OK", gateway.AdmitView{}))

	ws.Route(ws.PUT("/{id}/admit").To(h.SaveAdmitMode).
		Doc("保存白名单模式和 key").
		Notes("还有规则不是已删除时不能切换模式。需鉴权。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployGatewayManage)).
		Reads(gateway.SaveAdmitModeRequest{}).
		Writes(gateway.AdmitConfig{}).
		Returns(200, "OK", gateway.AdmitConfig{}))

	ws.Route(ws.GET("/{id}").To(h.DescribeGateway).
		Doc("网关详情").
		Notes("网关详情。路径参数见 Path；部分字段可能按 Query 展开装配。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployGatewayRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("id", "网关 Id")).
		Writes(gateway.Gateway{}).
		Returns(200, "OK", gateway.Gateway{}))

	ws.Route(ws.PUT("/{id}").To(h.UpdateGateway).
		Doc("更新网关").
		Notes("更新网关。请求体字段见 Schema；成功返回资源对象。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployGatewayManage)).
		Reads(gateway.UpdateGatewayRequest{}).
		Writes(gateway.Gateway{}).
		Returns(200, "OK", gateway.Gateway{}))

	ws.Route(ws.DELETE("/{id}").To(h.DeleteGateway).
		Doc("删除网关").
		Notes("删除网关。请求体字段见 Schema；成功返回资源对象。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployGatewayManage)).
		Writes(gateway.Gateway{}).
		Returns(200, "OK", gateway.Gateway{}))

	return nil
}

type GatewaySet struct {
	Total int64              `json:"total" description:"总数"`
	Items []*gateway.Gateway `json:"items" description:"列表项"`
}

type GatewayRouteSet struct {
	Items []*gateway.GatewayRoute `json:"items" description:"列表项"`
	Probe *gateway.GatewayProbe   `json:"probe,omitempty" description:"探测结果"`
}

type GatewayUpstreamSet struct {
	Items []*gateway.GatewayUpstream `json:"items" description:"列表项"`
	Probe *gateway.GatewayProbe      `json:"probe,omitempty" description:"探测结果"`
}

type GatewayBindingSet struct {
	Items []*gateway.GatewayBinding `json:"items" description:"列表项"`
}
