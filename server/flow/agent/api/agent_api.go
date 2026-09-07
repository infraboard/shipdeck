package api

import (
	"github.com/infraboard/shipdeck/server/flow/agent"
	"github.com/infraboard/shipdeck/server/mcenter/permission"
	"github.com/infraboard/shipdeck/server/mcenter/token/middleware"

	restfulspec "github.com/emicklei/go-restful-openapi/v2"
	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/gorestful"
)

func init() {
	ioc.Api().Registry(&AgentRestfulApiHandler{})
}

type AgentRestfulApiHandler struct {
	ioc.ObjectImpl

	// 依赖控制器
	svc agent.Service
}

func (h *AgentRestfulApiHandler) Name() string {
	return agent.APP_NAME
}

func (h *AgentRestfulApiHandler) Init() error {
	h.svc = agent.GetService()

	tags := []string{"Agent管理"}
	ws := gorestful.ObjectRouter(h)

	ws.Route(ws.GET("/catalog").To(h.GetCatalog).
		Doc("Agent 字典").
		Notes("在线状态与运行面错误码。需鉴权。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowAgentRead)).
		Writes(agent.AgentCatalog{}).
		Returns(200, "OK", agent.AgentCatalog{}))

	ws.Route(ws.GET("/gateway/board").To(h.GatewayBoard).
		Doc("Agent Gateway 看板：按 session.node_id 聚合当前在线 Agent").
		Notes("Presence 只读投影，不是 Gateway 档案。空进程若为本副本也会列出。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowAgentRead)).
		Writes(agent.GatewayBoard{}).
		Returns(200, "OK", agent.GatewayBoard{}))

	ws.Route(ws.GET("/gateway/self").To(h.GetGatewaySelf).
		Doc("本进程 Gateway 快照").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowAgentRead)).
		Writes(agent.GatewaySelf{}).
		Returns(200, "OK", agent.GatewaySelf{}))

	ws.Route(ws.POST("/gateway/drain").To(h.DrainGateway).
		Doc("本进程 Gateway Drain").
		Notes("拒新注册；已有连接仍可 Write。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowAgentManage)).
		Reads(agent.DrainRequest{}).
		Writes(agent.GatewaySelf{}).
		Returns(200, "OK", agent.GatewaySelf{}))

	ws.Route(ws.POST("/gateway/rebalance").To(h.Rebalance).
		Doc("Gateway 连接再均衡：从最胖节点 Kick 空闲 Agent").
		Notes("只踢空闲连接（running=0 且无占槽 Task）；dry_run 只返回候选。不指定目标副本，靠入口重连放置。禁止加回入场拒绝。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowAgentManage)).
		Reads(agent.RebalanceRequest{}).
		Writes(agent.RebalanceResult{}).
		Returns(200, "OK", agent.RebalanceResult{}))

	ws.Route(ws.POST("/explain").To(h.Explain).
		Doc("Explain 选人（只读，不占槽）").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowAgentRead)).
		Reads(agent.ExplainRequest{}).
		Writes(agent.ExplainResult{}).
		Returns(200, "OK", agent.ExplainResult{}))

	ws.Route(ws.GET("/runtime").To(h.RuntimeByEnv).
		Doc("按环境看 runtime / ghost idx").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowAgentRead)).
		Param(restful.QueryParameter("env", "环境").DataType("string").Required(true)).
		Writes(agent.EnvRuntime{}).
		Returns(200, "OK", agent.EnvRuntime{}))

	ws.Route(ws.POST("/env/pause").To(h.PauseEnv).
		Doc("暂停某 env 新调度").
		Notes("until 必填；已占槽任务不受影响。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowAgentManage)).
		Reads(agent.PauseEnvRequest{}).
		Returns(200, "OK", map[string]string{}))

	ws.Route(ws.POST("/env/resume").To(h.ResumeEnv).
		Doc("恢复 env 调度并 Wake").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowAgentManage)).
		Reads(agent.ResumeEnvRequest{}).
		Returns(200, "OK", map[string]string{}))

	ws.Route(ws.POST("/repair_occupancy").To(h.RepairOccupancyAll).
		Doc("校正全部在线 Agent 的 Redis running").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowAgentManage)).
		Returns(200, "OK", []*agent.RepairOccupancyResult{}))

	ws.Route(ws.GET("").To(h.QueryAgent).
		Doc("Agent列表查询").
		Notes("Agent列表查询。支持分页与筛选（见 Query 参数）。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowAgentRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.QueryParameter("page_size", "页大小").DataType("integer")).
		Param(restful.QueryParameter("page_number", "页码").DataType("integer")).
		Param(restful.QueryParameter("env_name", "环境名称").DataType("string")).
		Param(restful.QueryParameter("enabled", "是否启用").DataType("boolean")).
		Param(restful.QueryParameter("status", "状态").DataType("string")).
		Param(restful.QueryParameter("feature", "特性").DataType("string")).
		Writes(AgentSet{}).
		Returns(200, "OK", AgentSet{}))

	ws.Route(ws.GET("/{id}").To(h.DescribeAgent).
		Doc("Agent详情查询").
		Notes("Agent详情查询。支持分页与筛选（见 Query 参数）。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowAgentRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("id", "Agent Id")).
		Writes(agent.Agent{}).
		Returns(200, "OK", agent.Agent{}))

	ws.Route(ws.DELETE("/{id}").To(h.DeleteAgent).
		Doc("删除Agent档案").
		Notes("Kick 本机/跨节点连接并立刻回收名下占槽（AGENT_DELETED）。不可再附着。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowAgentManage)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("id", "Agent Id")).
		Returns(200, "OK", map[string]string{}))

	ws.Route(ws.GET("/{id}/runtime").To(h.Runtime).
		Doc("Agent runtime 快照").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowAgentRead)).
		Param(restful.PathParameter("id", "Agent Id")).
		Writes(agent.AgentRuntime{}).
		Returns(200, "OK", agent.AgentRuntime{}))

	ws.Route(ws.GET("/{id}/metrics").To(h.QueryMetrics).
		Doc("Agent 运行实例指标历史").
		Notes("只读展示；不参与 Select。按 report_time 倒序。hours 为回溯小时（库默认约保留 24h）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowAgentRead)).
		Param(restful.PathParameter("id", "Agent Id")).
		Param(restful.QueryParameter("hours", "回溯小时数，如 1/6/12/24；库默认约保留 24h").DataType("integer")).
		Param(restful.QueryParameter("page_size", "页大小").DataType("integer")).
		Param(restful.QueryParameter("page_number", "页码").DataType("integer")).
		Returns(200, "OK", MetricSet{}))

	ws.Route(ws.POST("/{id}/kick").To(h.Kick).
		Doc("Kick：关本进程 WS + Del session").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowAgentManage)).
		Param(restful.PathParameter("id", "Agent Id")).
		Returns(200, "OK", map[string]string{}))

	ws.Route(ws.POST("/{id}/echo").To(h.Echo).
		Doc("Echo：定点 ACK 探测").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowAgentManage)).
		Param(restful.PathParameter("id", "Agent Id")).
		Writes(agent.EchoResponse{}).
		Returns(200, "OK", agent.EchoResponse{}))

	ws.Route(ws.POST("/{id}/drain").To(h.DrainAgent).
		Doc("Agent Drain：session.draining=1 并下发 drain 帧").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowAgentManage)).
		Param(restful.PathParameter("id", "Agent Id")).
		Reads(agent.DrainRequest{}).
		Returns(200, "OK", map[string]string{}))

	ws.Route(ws.POST("/{id}/cache/prune").To(h.CachePrune).
		Doc("清理 Agent 构建缓存（cache/ns/<namespace>/）").
		Notes("非 SharedDir；scope=all|buildkit|lang；namespace 空=_default，*=全部 ns。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowAgentManage)).
		Param(restful.PathParameter("id", "Agent Id")).
		Reads(agent.CachePruneRequest{}).
		Returns(200, "OK", map[string]string{}))

	ws.Route(ws.POST("/{id}/repair_occupancy").To(h.RepairOccupancy).
		Doc("用占槽态 Task 数 SET Redis running").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowAgentManage)).
		Param(restful.PathParameter("id", "Agent Id")).
		Writes(agent.RepairOccupancyResult{}).
		Returns(200, "OK", agent.RepairOccupancyResult{}))

	ws.Route(ws.POST("").To(h.CreateAgent).
		Doc("创建Agent").
		Notes("创建Agent。请求体字段见 Schema；成功返回资源对象。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowAgentManage)).
		Reads(agent.CreateAgentRequest{}).
		Writes(agent.Agent{}).
		Returns(200, "OK", agent.Agent{}))

	ws.Route(ws.PUT("/{id}").To(h.UpdateAgent).
		Doc("更新Agent").
		Notes("更新Agent。请求体字段见 Schema；成功返回资源对象。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowAgentManage)).
		Param(restful.PathParameter("id", "Agent Id")).
		Reads(agent.CreateAgentRequest{}).
		Writes(agent.Agent{}).
		Returns(200, "OK", agent.Agent{}))

	return nil
}
