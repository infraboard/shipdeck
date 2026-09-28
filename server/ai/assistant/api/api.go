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

	ws.Route(ws.GET("/mcp-binary").To(h.DownloadMCPBinary).
		Doc("下载 shipdeck-mcp 预编译二进制（可选）").
		Notes("从 SHIPDECK_MCP_BIN_DIR（默认 dist/）按 ?os=&arch= 查找；无产物时 404。须 ai.assistant:read；OpenAPI。").
		Param(ws.QueryParameter("os", "目标 GOOS，如 darwin/linux/windows").DataType("string")).
		Param(ws.QueryParameter("arch", "目标 GOARCH，如 amd64/arm64").DataType("string")).
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermAiAssistantRead)).
		Metadata(middleware.OpenAPI(true)).
		Returns(200, "OK", nil).
		Returns(404, "未放置二进制", nil))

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

	ws.Route(ws.POST("/uncovered-lines").To(h.ListUncoveredLines).
		Doc("增量覆盖未覆盖行清单（结构化）").
		Notes("解析 coverage 报告内嵌 diff-coverage-data，返回按未覆盖行数排序的文件/行号，供 AI 补测。须 ai.assistant:read；OpenAPI。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermAiAssistantRead)).
		Metadata(middleware.OpenAPI(true)).
		Reads(assistant.ListUncoveredLinesRequest{}).
		Writes(assistant.ListUncoveredLinesResponse{}).
		Returns(200, "OK", assistant.ListUncoveredLinesResponse{}))

	ws.Route(ws.POST("/image-findings").To(h.ListImageFindings).
		Doc("镜像扫描漏洞明细（结构化）").
		Notes("解析 image_scan 产品报告内嵌 image-scan-data，返回 package_fixes + findings（CVE/包/修复版本），供指导修复。须 ai.assistant:read；OpenAPI。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermAiAssistantRead)).
		Metadata(middleware.OpenAPI(true)).
		Reads(assistant.ListImageFindingsRequest{}).
		Writes(assistant.ListImageFindingsResponse{}).
		Returns(200, "OK", assistant.ListImageFindingsResponse{}))

	ws.Route(ws.POST("/sast-findings").To(h.ListSastFindings).
		Doc("SAST 问题明细（结构化）").
		Notes("解析 sast 产品报告内嵌 sast-findings-data，返回 rule_fixes + findings（规则/file:line/修复建议），供指导修复。须 ai.assistant:read；OpenAPI。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermAiAssistantRead)).
		Metadata(middleware.OpenAPI(true)).
		Reads(assistant.ListSastFindingsRequest{}).
		Writes(assistant.ListSastFindingsResponse{}).
		Returns(200, "OK", assistant.ListSastFindingsResponse{}))

	ws.Route(ws.POST("/sca-findings").To(h.ListScaFindings).
		Doc("SCA 依赖漏洞明细（结构化）").
		Notes("解析 sca 产品报告内嵌 sca-findings-data，返回 module_fixes + findings（OSV/模块/修复版本），供指导升级。须 ai.assistant:read；OpenAPI。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermAiAssistantRead)).
		Metadata(middleware.OpenAPI(true)).
		Reads(assistant.ListScaFindingsRequest{}).
		Writes(assistant.ListScaFindingsResponse{}).
		Returns(200, "OK", assistant.ListScaFindingsResponse{}))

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

	ws.Route(ws.GET("/agent-policy").To(h.GetAgentPolicy).
		Doc("空间智能体允许档位").
		Notes("空策略表示不限制。需 ai.assistant:read。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermAiAssistantRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(ws.QueryParameter("namespace", "空间编码").DataType("string").Required(true)).
		Writes(assistant.SpaceAgentPolicyView{}).
		Returns(200, "OK", assistant.SpaceAgentPolicyView{}))

	ws.Route(ws.PUT("/agent-policy").To(h.PutAgentPolicy).
		Doc("设置空间允许的智能体档位").
		Notes("可禁 L3 等。必须保留 L0。不对 API Key 开放。需 mcenter.service_account:manage。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMcenterServiceAccountManage)).
		Reads(assistant.PutSpaceAgentPolicyRequest{}).
		Writes(assistant.SpaceAgentPolicyView{}).
		Returns(200, "OK", assistant.SpaceAgentPolicyView{}))

	ws.Route(ws.DELETE("/agent-policy").To(h.DeleteAgentPolicy).
		Doc("清除档位限制（恢复全部允许）").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMcenterServiceAccountManage)).
		Param(ws.QueryParameter("namespace", "空间编码").DataType("string").Required(true)).
		Returns(200, "OK", assistant.SpaceAgentPolicyView{}))

	return nil
}
