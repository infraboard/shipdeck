package api

import (
	"github.com/infraboard/shipdeck/server/ai/assistant"
	"github.com/infraboard/shipdeck/server/ai/correlate"
	"github.com/infraboard/shipdeck/server/mcenter/permission"
	"github.com/infraboard/shipdeck/server/mcenter/token/middleware"

	restfulspec "github.com/emicklei/go-restful-openapi/v2"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/gorestful"
)

func init() {
	ioc.Api().Registry(&AssistantRestfulApiHandler{})
}

type AssistantRestfulApiHandler struct {
	ioc.ObjectImpl
	svc assistant.Service
}

func (h *AssistantRestfulApiHandler) Name() string {
	return assistant.APP_NAME
}

func (h *AssistantRestfulApiHandler) Init() error {
	h.svc = assistant.GetService()
	tags := []string{"AI 助手"}
	ws := gorestful.ObjectRouter(h)

	ws.Route(ws.GET("/catalog").To(h.GetCatalog).
		Doc("AI 助手字典（surface / 引擎 / 限额）").
		Notes("前端与 MCP 枚举唯一数据源。需鉴权；API Key 须具备 ai.assistant:read。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermAiAssistantRead)).
		Metadata(middleware.OpenAPI(true)).
		Writes(assistant.AICatalog{}).
		Returns(200, "OK", assistant.AICatalog{}))

	ws.Route(ws.POST("/context-pack").To(h.BuildContextPack).
		Doc("组装 Context Pack（脱敏只读上下文）").
		Notes("body 为 Context Ref。用户会话或 AI API Key（open_to_api_key）均可；须具备 ai.assistant:read。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermAiAssistantRead)).
		Metadata(middleware.OpenAPI(true)).
		Reads(assistant.ContextRef{}).
		Writes(assistant.ContextPack{}).
		Returns(200, "OK", assistant.ContextPack{}))

	ws.Route(ws.POST("/chat").To(h.Chat).
		Doc("页内助手对话（P0 规则引擎）").
		Notes("仅用户会话；不对 API Key 开放（防刷模型额度）。须具备 ai.assistant:chat。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermAiAssistantChat)).
		Reads(assistant.ChatRequest{}).
		Writes(assistant.ChatResponse{}).
		Returns(200, "OK", assistant.ChatResponse{}))

	ws.Route(ws.POST("/correlate-changes").To(h.CorrelateChanges).
		Doc("告警 → 变更关联（返回 alert_change Pack）").
		Notes("body 为告警指纹。用户会话或 AI Key；须 ai.assistant:read。不调外部遥测。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermAiAssistantRead)).
		Metadata(middleware.OpenAPI(true)).
		Reads(correlate.Request{}).
		Writes(assistant.ContextPack{}).
		Returns(200, "OK", assistant.ContextPack{}))

	ws.Route(ws.POST("/report-excerpt").To(h.GetReportExcerpt).
		Doc("证据报告摘录（截断 + 脱敏）").
		Notes("经现有 OpenEvidenceReport 鉴权读 raw_ref；全文不进 Pack。须 ai.assistant:read；OpenAPI。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermAiAssistantRead)).
		Metadata(middleware.OpenAPI(true)).
		Reads(assistant.ReportExcerptRequest{}).
		Writes(assistant.ReportExcerptResponse{}).
		Returns(200, "OK", assistant.ReportExcerptResponse{}))

	ws.Route(ws.POST("/openapi-search").To(h.SearchOpenAPI).
		Doc("检索 HTTP API 文档（OpenAPI 精简摘要）").
		Notes("不返回整份 openapi.json；每条含 open_to_api_key / perm。MCP 建议 open_to_api_key_only=true。须 ai.assistant:read；OpenAPI。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermAiAssistantRead)).
		Metadata(middleware.OpenAPI(true)).
		Reads(assistant.OpenAPISearchRequest{}).
		Writes(assistant.OpenAPISearchResponse{}).
		Returns(200, "OK", assistant.OpenAPISearchResponse{}))

	ws.Route(ws.POST("/chatops").To(h.ChatOps).
		Doc("ChatOps 通道适配（只读摘要 + 深链）").
		Notes("Bot / webhook 用 ai_reader Key；解析 text 或结构化指纹后走 correlate；不调 /assistant/chat。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermAiAssistantRead)).
		Metadata(middleware.OpenAPI(true)).
		Reads(assistant.ChatOpsRequest{}).
		Writes(assistant.ChatOpsResponse{}).
		Returns(200, "OK", assistant.ChatOpsResponse{}))

	ws.Route(ws.POST("/chatops/ingress").To(h.ChatOpsIngress).
		Doc("ChatOps 飞书/Slack/Teams 原生信封入站").
		Notes("解析厂商事件 JSON → 同 chatops 业务；返回 channel_reply 供 Bot 回贴。无官方 SDK；不做长连接托管。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermAiAssistantRead)).
		Metadata(middleware.OpenAPI(true)).
		Reads(assistant.ChatOpsIngressRequest{}).
		Writes(assistant.ChatOpsIngressResponse{}).
		Returns(200, "OK", assistant.ChatOpsIngressResponse{}))

	return nil
}
