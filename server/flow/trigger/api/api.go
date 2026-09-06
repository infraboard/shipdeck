package api

import (
	"github.com/infraboard/shipdeck/server/flow/trigger"
	"github.com/infraboard/shipdeck/server/mcenter/permission"
	"github.com/infraboard/shipdeck/server/mcenter/token/middleware"

	restfulspec "github.com/emicklei/go-restful-openapi/v2"
	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/gorestful"
)

func init() {
	ioc.Api().Registry(&TriggerRestfulApiHandler{})
}

type TriggerRestfulApiHandler struct {
	ioc.ObjectImpl
	svc trigger.Service
}

func (h *TriggerRestfulApiHandler) Name() string {
	return trigger.APP_NAME
}

type PolicySet struct {
	Total int64              `json:"total" description:"总数"`
	Items []*trigger.Policy  `json:"items" description:"列表项"`
}

type TriggerRecordSet struct {
	Total int64                     `json:"total" description:"总数"`
	Items []*trigger.TriggerRecord  `json:"items" description:"列表项"`
}

func (h *TriggerRestfulApiHandler) Init() error {
	h.svc = trigger.GetService()
	tags := []string{"流水线触发"}
	ws := gorestful.ObjectRouter(h)

	ws.Route(ws.GET("/records").To(h.QueryTriggerRecord).
		Doc("触发记录列表").
		Notes("触发记录列表。支持分页与筛选（见 Query 参数）。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowTriggerRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.QueryParameter("page_size", "页大小").DataType("integer")).
		Param(restful.QueryParameter("page_number", "页码").DataType("integer")).
		Param(restful.QueryParameter("match_policy_id", "匹配策略 Id").DataType("string")).
		Param(restful.QueryParameter("status", "记录状态").DataType("string")).
		Param(restful.QueryParameter("event_provider", "事件提供方").DataType("string")).
		Param(restful.QueryParameter("app_id", "应用 Id").DataType("string")).
		Param(restful.QueryParameter("trigger_type", "触发类型").DataType("string")).
		Param(restful.QueryParameter("with_refs", "是否填充关联对象摘要").DataType("boolean")).
		Writes(TriggerRecordSet{}).
		Returns(200, "OK", TriggerRecordSet{}))

	ws.Route(ws.GET("/records/{id}").To(h.DescribeTriggerRecord).
		Doc("触发记录详情").
		Notes("触发记录详情。默认 with_refs=true 填充策略/模板/流水线摘要。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowTriggerRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("id", "记录 ID")).
		Param(restful.QueryParameter("with_refs", "是否填充关联对象摘要，默认 true").DataType("boolean")).
		Writes(trigger.TriggerRecord{}).
		Returns(200, "OK", trigger.TriggerRecord{}))

	ws.Route(ws.POST("/manual").To(h.ManualTrigger).
		Doc("手动触发策略").
		Notes("按已配置的触发策略（policy_id）发起一次运行。可覆盖 branch/tag/commit、event_params，以及 Agent 环境 env_name。\n\n"+
			"返回 TriggerRecord；成功时会创建对应流水线运行（trigger_source=manual，并校验模板 run_roles）。\n"+
			"Webhook 入口见 POST /trigger/webhook/{provider}（免登录，靠 FLOW_TRIGGER_WEBHOOK_SECRET / Token / GitHub HMAC 校验）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowTriggerManage)).
		Metadata(middleware.OpenAPI(true)).
		Reads(trigger.ManualTriggerRequest{}).
		Writes(trigger.TriggerRecord{}).
		Returns(200, "OK", trigger.TriggerRecord{}))

	ws.Route(ws.POST("/webhook/{provider}").To(h.HandleWebhook).
		Doc("Webhook 入口（custom / gitlab / github）").
		Notes("免登录入口。须配置 FLOW_TRIGGER_WEBHOOK_SECRET，并在请求头携带其一：\n"+
			"- X-Gitlab-Token（GitLab Secret Token）\n"+
			"- X-Trigger-Webhook-Secret / X-Webhook-Secret（自定义）\n"+
			"- X-Hub-Signature-256（GitHub HMAC-SHA256，格式 sha256=<hex>）\n"+
			"未配置密钥且 FLOW_TRIGGER_WEBHOOK_ALLOW_INSECURE=true 时仅用于本地联调（默认 true）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(false)).
		Param(restful.PathParameter("provider", "custom / gitlab / github")).
		Param(restful.QueryParameter("namespace", "所属空间")).
		Param(restful.QueryParameter("app_id", "应用 ID（可选；GitLab/GitHub 可按仓库路径反查）")).
		Param(restful.HeaderParameter("X-Gitlab-Token", "GitLab Webhook Secret Token").DataType("string")).
		Param(restful.HeaderParameter("X-Trigger-Webhook-Secret", "平台 Webhook 共享密钥").DataType("string")).
		Param(restful.HeaderParameter("X-Hub-Signature-256", "GitHub HMAC 签名 sha256=<hex>").DataType("string")).
		Writes(trigger.HandleWebhookResponse{}).
		Returns(200, "OK", trigger.HandleWebhookResponse{}))

	ws.Route(ws.POST("/records/{id}/retry").To(h.RetryTriggerRecord).
		Doc("重投触发记录").
		Notes("仅 failed / unmatched 可重投：重新匹配策略并派发。同幂等键的 Webhook 重投也会走此逻辑。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowTriggerManage)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("id", "触发记录 ID")).
		Writes(trigger.TriggerRecord{}).
		Returns(200, "OK", trigger.TriggerRecord{}))

	ws.Route(ws.GET("/catalog").To(h.GetTriggerCatalog).
		Doc("触发字典目录（提供方/事件类型/记录状态；前端筛选项唯一数据源）").
		Notes("触发字典目录。无筛选参数；返回枚举/选项供前端与集成方使用。需鉴权。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowTriggerRead)).
		Metadata(middleware.OpenAPI(true)).
		Writes(trigger.TriggerCatalog{}).
		Returns(200, "OK", trigger.TriggerCatalog{}))

	ws.Route(ws.GET("").To(h.QueryPolicy).
		Doc("触发策略列表").
		Notes("触发策略列表。支持分页与筛选（见 Query 参数）。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowTriggerRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.QueryParameter("page_size", "页大小").DataType("integer")).
		Param(restful.QueryParameter("page_number", "页码").DataType("integer")).
		Param(restful.QueryParameter("keywords", "关键词").DataType("string")).
		Param(restful.QueryParameter("event_provider", "事件提供方").DataType("string")).
		Param(restful.QueryParameter("pipeline_template_id", "流水线模板 Id").DataType("string")).
		Param(restful.QueryParameter("service_id", "按绑定服务 Id 筛选").DataType("string")).
		Param(restful.QueryParameter("enabled", "是否启用").DataType("boolean")).
		Param(restful.QueryParameter("with_template", "是否附带流水线模板摘要").DataType("boolean")).
		Param(restful.QueryParameter("with_services", "是否附带绑定服务摘要").DataType("boolean")).
		Writes(PolicySet{}).
		Returns(200, "OK", PolicySet{}))

	ws.Route(ws.POST("").To(h.CreatePolicy).
		Doc("创建触发策略").
		Notes("创建触发策略。请求体字段见 Schema；成功返回资源对象。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowTriggerManage)).
		Reads(trigger.CreatePolicyRequest{}).
		Writes(trigger.Policy{}).
		Returns(200, "OK", trigger.Policy{}))

	ws.Route(ws.GET("/{id}").To(h.DescribePolicy).
		Doc("触发策略详情").
		Notes("触发策略详情。路径参数见 Path；部分字段可能按 Query 展开装配。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowTriggerRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("id", "策略 ID")).
		Param(restful.QueryParameter("with_template", "是否附带流水线模板").DataType("boolean")).
		Param(restful.QueryParameter("with_services", "是否附带绑定服务摘要").DataType("boolean")).
		Writes(trigger.Policy{}).
		Returns(200, "OK", trigger.Policy{}))

	ws.Route(ws.PUT("/{id}").To(h.UpdatePolicy).
		Doc("更新触发策略").
		Notes("更新触发策略。请求体字段见 Schema；成功返回资源对象。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowTriggerManage)).
		Param(restful.PathParameter("id", "策略 ID")).
		Reads(trigger.UpdatePolicyRequest{}).
		Writes(trigger.Policy{}).
		Returns(200, "OK", trigger.Policy{}))

	ws.Route(ws.DELETE("/{id}").To(h.DeletePolicy).
		Doc("删除触发策略").
		Notes("删除触发策略。请求体字段见 Schema；成功返回资源对象。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowTriggerManage)).
		Param(restful.PathParameter("id", "策略 ID")).
		Returns(200, "OK", map[string]string{}))

	return nil
}
