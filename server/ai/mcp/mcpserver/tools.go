package mcpserver

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"

	"github.com/infraboard/shipdeck/server/ai/mcp/mcpclient"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// RegisterTools 注册 MCP Tool（只读集 + search/call_openapi）。
func RegisterTools(server *mcp.Server, client *mcpclient.Client) {
	mcp.AddTool(server, &mcp.Tool{
		Name: "get_my_capabilities",
		Description: "查看本 API Key 已授权能力（中文名+说明）、绑定空间与扩权指引。" +
			"用户问「我能做什么 / 有哪些能力」时先调此工具；查具体 HTTP 接口再用 search_openapi（看 granted）。",
	}, func(ctx context.Context, req *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, any, error) {
		raw, err := client.GetCatalog(ctx)
		if err != nil {
			return textResult(nil, err)
		}
		// 只回能力相关字段，避免整份 catalog 过长淹没模型。
		slim := map[string]any{
			"bound_namespace":         raw["bound_namespace"],
			"credential":              raw["credential"],
			"permission_guide":        raw["permission_guide"],
			"openapi":                 raw["openapi"],
			"suggested_audience":      raw["suggested_audience"],
			"suggested_audience_note": raw["suggested_audience_note"],
			"agent_policy":            raw["agent_policy"],
			"ai_audiences":            raw["ai_audiences"],
			"space_ai_resources":      raw["space_ai_resources"],
			"hint": "可调 HTTP = open_to_api_key ∩ 角色能力 ∩ Key scopes。credential.debug_surface=true 时为 AI Debug：非硬禁路由按 SA 有效能力开放（含环境只读），scopes 不再裁剪。下一步用 search_openapi 看 granted。" +
				"空间规范：search_space_ai_resources / get_space_ai_resource / get_space_ai_apply_plan / export_space_ai_resources。" +
				"作业角色：suggested_audience 能猜则用；猜不到请用户说「我是研发/测试/运维」或「安装项目共享资源」；页内助手可说「按运维看」。",
		}
		b, mErr := json.Marshal(slim)
		if mErr != nil {
			return textResult(nil, mErr)
		}
		return textResult(b, nil)
	})

	mcp.AddTool(server, &mcp.Tool{
		Name: "search_space_ai_resources",
		Description: "检索本空间 AI 共享资源（角色基线含平台改稿 ∪ 本项目覆盖 ∪ 运维知识只读）。" +
			"用户问「有哪些共享资源 / 开发规范 / 我是测试有哪些规范」时调用。" +
			"audience=dev|test|ops|all；指定工种时正文为该工种+全员，其它工种只回标题（body_elided，全文用 get_space_ai_resource）。",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in SearchSpaceAIResourcesInput) (*mcp.CallToolResult, any, error) {
		body := map[string]any{
			"include_body": true,
		}
		if in.Audience != "" {
			body["audience"] = in.Audience
		}
		if in.Kind != "" {
			body["kind"] = in.Kind
		}
		if in.Query != "" {
			body["query"] = in.Query
		}
		raw, err := client.SearchSpaceAIResources(ctx, body)
		return textResult(raw, err)
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_space_ai_resource",
		Description: "按 Id 取一条空间 AI 资源全文（角色基线 id 以 role. 开头）。先 search_space_ai_resources。",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in GetSpaceAIResourceInput) (*mcp.CallToolResult, any, error) {
		raw, err := client.GetSpaceAIResource(ctx, in.ID)
		return textResult(raw, err)
	})

	mcp.AddTool(server, &mcp.Tool{
		Name: "get_space_ai_apply_plan",
		Description: "生成把空间规范钉到工作区的安装计划（平台不写磁盘）。" +
			"用户说「我是研发，安装研发套装 / 切换到测试作业 / 安装项目共享资源」时调用。" +
			"指定 audience 或 bundle（role_dev|role_test|role_ops|onboarding）。" +
			"onboarding 且不指定角色则只装全员底线并停用工种文件。" +
			"client 可省略，默认用环境变量 SHIPDECK_CLIENT。" +
			"会 upsert all+当前作业角色的 rules 与 skills（仅 consume=pin|both），并停用其它作业角色文件。" +
			"mcp_snippet 以 create_only 钉到 .shipdeck/mcp/；已存在则跳过，不要覆盖 .cursor/mcp.json。" +
			"向用户展示 files 后，再按 path upsert/disable/create_only 写入；一次只激活一个作业角色。",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in GetSpaceAIApplyPlanInput) (*mcp.CallToolResult, any, error) {
		body := map[string]any{}
		if in.Client != "" {
			body["client"] = in.Client
		} else if c := client.AgentClient(); c != "" {
			body["client"] = c
		}
		if in.Audience != "" {
			body["audience"] = in.Audience
		}
		if in.Bundle != "" {
			body["bundle"] = in.Bundle
		}
		raw, err := client.GetSpaceAIApplyPlan(ctx, body)
		return textResult(raw, err)
	})

	mcp.AddTool(server, &mcp.Tool{
		Name: "export_space_ai_resources",
		Description: "导出空间交付规范的无密钥片段（路径均在 shipdeck/ 下），给 Team Repo 或其它 harness 手工落盘。" +
			"不含 knowledge；正文禁 API Key；不会写成员磁盘，也不覆盖 TeamAI skills 目录。" +
			"本机 Cursor 钉盘请用 get_space_ai_apply_plan，不要用本工具代替安装计划。",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in ExportSpaceAIResourcesInput) (*mcp.CallToolResult, any, error) {
		body := map[string]any{}
		if in.Audience != "" {
			body["audience"] = in.Audience
		}
		if in.Kind != "" {
			body["kind"] = in.Kind
		}
		raw, err := client.ExportSpaceAIResources(ctx, body)
		return textResult(raw, err)
	})

	mcp.AddTool(server, &mcp.Tool{
		Name: "get_context_pack",
		Description: "组装脱敏 Context Pack（主入口；surface/resource_id 等，见 /assistant/catalog）。" +
			"用户说「按运维看」时 hints.audience=ops（或 preset_prompt 含该句），会按运维手册现取。",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in GetContextPackInput) (*mcp.CallToolResult, any, error) {
		body := map[string]any{
			"surface":       in.Surface,
			"resource_id":   in.ResourceID,
			"resource_kind": in.ResourceKind,
			"preset_prompt": in.PresetPrompt,
		}
		if in.Namespace != "" {
			body["namespace"] = in.Namespace
		}
		if len(in.Hints) > 0 {
			body["hints"] = in.Hints
		}
		raw, err := client.GetContextPack(ctx, body)
		return textResult(raw, err)
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_pipeline_task",
		Description: "任务详情（失败诊断）",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in GetPipelineTaskInput) (*mcp.CallToolResult, any, error) {
		raw, err := client.GetPipelineTask(ctx, in.TaskID)
		return textResult(raw, err)
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_quality_eval",
		Description: "制品门禁 quality-eval",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in GetQualityEvalInput) (*mcp.CallToolResult, any, error) {
		raw, err := client.GetQualityEval(ctx, in.ArtifactID)
		return textResult(raw, err)
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_release_sessions",
		Description: "发布会话列表（只读）",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in ListReleaseSessionsInput) (*mcp.CallToolResult, any, error) {
		q := map[string]string{}
		if in.ServiceID != "" {
			q["service_id"] = in.ServiceID
		}
		if in.EnvironmentID != "" {
			q["environment_id"] = in.EnvironmentID
		}
		if in.Status != "" {
			q["status"] = in.Status
		}
		if in.PageSize > 0 {
			q["page_size"] = fmt.Sprintf("%d", in.PageSize)
		}
		raw, err := client.ListReleaseSessions(ctx, q)
		return textResult(raw, err)
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "resolve_facility",
		Description: "按环境 + kind 解析公共设施（monitor/log 入口 URL）",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in ResolveFacilityInput) (*mcp.CallToolResult, any, error) {
		raw, err := client.ResolveFacility(ctx, in.EnvironmentID, in.Kind)
		return textResult(raw, err)
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "search_events",
		Description: "审计 / 流水线事件查询（只读）",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in SearchEventsInput) (*mcp.CallToolResult, any, error) {
		q := map[string]string{}
		if in.Type != "" {
			q["type"] = in.Type
		}
		if in.ResourceKind != "" {
			q["resource_kind"] = in.ResourceKind
		}
		if in.Keywords != "" {
			q["keywords"] = in.Keywords
		}
		if in.PageSize > 0 {
			q["page_size"] = fmt.Sprintf("%d", in.PageSize)
		}
		raw, err := client.SearchEvents(ctx, q)
		return textResult(raw, err)
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "correlate_changes",
		Description: "告警→变更关联，返回 alert_change Context Pack（只读，不拉外部遥测）",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in CorrelateChangesInput) (*mcp.CallToolResult, any, error) {
		body := map[string]any{
			"service_id":          in.ServiceID,
			"environment_id":      in.EnvironmentID,
			"external_alert_id":   in.ExternalAlertID,
			"external_ticket_url": in.ExternalTicketURL,
		}
		if in.Namespace != "" {
			body["namespace"] = in.Namespace
		}
		if in.WindowStart != "" {
			body["window_start"] = in.WindowStart
		}
		if in.WindowEnd != "" {
			body["window_end"] = in.WindowEnd
		}
		raw, err := client.CorrelateChanges(ctx, body)
		return textResult(raw, err)
	})

	mcp.AddTool(server, &mcp.Tool{
		Name: "search_openapi",
		Description: "检索平台 HTTP API 文档（精简摘要；默认仅 x-open-to-api-key 可调用子集）。" +
			"返回 credential、每条 open_to_api_key/perm/granted/grant_blocker；先 get_my_capabilities 再按需搜索。",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in SearchOpenAPIInput) (*mcp.CallToolResult, any, error) {
		body := map[string]any{}
		if in.Query != "" {
			body["query"] = in.Query
		}
		if in.Tag != "" {
			body["tag"] = in.Tag
		}
		if in.Path != "" {
			body["path"] = in.Path
		}
		if in.Method != "" {
			body["method"] = in.Method
		}
		if in.Limit > 0 {
			body["limit"] = in.Limit
		}
		if in.OpenToAPIKeyOnly {
			body["open_to_api_key_only"] = true
		} else if in.Query == "" && in.Tag == "" && in.Path == "" {
			body["open_to_api_key_only"] = true
		}
		raw, err := client.SearchOpenAPI(ctx, body)
		return textResult(raw, err)
	})

	mcp.AddTool(server, &mcp.Tool{
		Name: "call_openapi",
		Description: "代理调用平台 HTTP OpenAPI（同一 API Key 鉴权；Header X-ShipDeck-Via=mcp）。" +
			"先 search_openapi 确认 granted；禁止 /assistant/chat 与 Secret 路径。高危 API 仍可能 202 pending。" +
			"202 后可用 headers.X-Execution-Approval 重放（仅此头被转发）。",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in CallOpenAPIInput) (*mcp.CallToolResult, any, error) {
		raw, status, err := client.CallOpenAPIWithHeaders(ctx, in.Method, in.Path, in.Query, in.Body, in.Headers)
		if err != nil {
			return textResult(nil, err)
		}
		wrapped, _ := json.Marshal(map[string]any{
			"status": status,
			"via":    "mcp",
			"body":   json.RawMessage(raw),
		})
		return textResult(wrapped, nil)
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_report_excerpt",
		Description: "证据报告摘录（截断+脱敏；走现有 report 鉴权，不进主 Pack）",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in GetReportExcerptInput) (*mcp.CallToolResult, any, error) {
		body := map[string]any{
			"evidence_id": in.EvidenceID,
		}
		if in.Namespace != "" {
			body["namespace"] = in.Namespace
		}
		if in.MaxChars > 0 {
			body["max_chars"] = in.MaxChars
		}
		raw, err := client.GetReportExcerpt(ctx, body)
		return textResult(raw, err)
	})

	mcp.AddTool(server, &mcp.Tool{
		Name: "list_uncovered_lines",
		Description: "增量覆盖未覆盖行结构化清单（按文件未覆盖数降序；含行号与可选源码摘录）。" +
			"优先用本工具指导补测，勿依赖 get_report_excerpt 截断 HTML。",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in ListUncoveredLinesInput) (*mcp.CallToolResult, any, error) {
		body := map[string]any{
			"evidence_id": in.EvidenceID,
		}
		if in.Namespace != "" {
			body["namespace"] = in.Namespace
		}
		if in.Limit > 0 {
			body["limit"] = in.Limit
		}
		if in.MaxFiles > 0 {
			body["max_files"] = in.MaxFiles
		}
		raw, err := client.ListUncoveredLines(ctx, body)
		return textResult(raw, err)
	})

	mcp.AddTool(server, &mcp.Tool{
		Name: "list_image_findings",
		Description: "镜像扫描结构化漏洞清单：package_fixes（按包升级建议）+ findings（CVE/包/当前版本/修复版本）。" +
			"优先用本工具指导修镜像，勿只看 critical/high 计数。",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in ListImageFindingsInput) (*mcp.CallToolResult, any, error) {
		body := map[string]any{
			"evidence_id": in.EvidenceID,
		}
		if in.Namespace != "" {
			body["namespace"] = in.Namespace
		}
		if in.Limit > 0 {
			body["limit"] = in.Limit
		}
		if in.Severities != "" {
			body["severities"] = in.Severities
		}
		if in.OnlyFixable {
			body["only_fixable"] = true
		}
		if in.MaxPackageFixes > 0 {
			body["max_package_fixes"] = in.MaxPackageFixes
		}
		raw, err := client.ListImageFindings(ctx, body)
		return textResult(raw, err)
	})

	mcp.AddTool(server, &mcp.Tool{
		Name: "list_sast_findings",
		Description: "SAST 结构化问题清单：rule_fixes（按规则聚合）+ findings（规则/file:line/修复建议）。" +
			"优先用本工具指导修代码，勿只看 high/medium 计数。",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in ListSastFindingsInput) (*mcp.CallToolResult, any, error) {
		body := map[string]any{
			"evidence_id": in.EvidenceID,
		}
		if in.Namespace != "" {
			body["namespace"] = in.Namespace
		}
		if in.Limit > 0 {
			body["limit"] = in.Limit
		}
		if in.Severities != "" {
			body["severities"] = in.Severities
		}
		if in.MaxRuleFixes > 0 {
			body["max_rule_fixes"] = in.MaxRuleFixes
		}
		raw, err := client.ListSastFindings(ctx, body)
		return textResult(raw, err)
	})

	mcp.AddTool(server, &mcp.Tool{
		Name: "list_sca_findings",
		Description: "SCA 结构化依赖漏洞清单：module_fixes（按模块升级建议）+ findings（OSV/模块/修复版本/调用点）。" +
			"优先用本工具指导升级依赖，勿只看 critical/high 计数。",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in ListScaFindingsInput) (*mcp.CallToolResult, any, error) {
		body := map[string]any{
			"evidence_id": in.EvidenceID,
		}
		if in.Namespace != "" {
			body["namespace"] = in.Namespace
		}
		if in.Limit > 0 {
			body["limit"] = in.Limit
		}
		if in.Severities != "" {
			body["severities"] = in.Severities
		}
		if in.OnlyFixable {
			body["only_fixable"] = true
		}
		if in.MaxModuleFixes > 0 {
			body["max_module_fixes"] = in.MaxModuleFixes
		}
		raw, err := client.ListScaFindings(ctx, body)
		return textResult(raw, err)
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "chatops_ask",
		Description: "ChatOps：解析值班问题 → 变更关联摘要 + UI 深链（只读，不调 /assistant/chat）",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in ChatOpsAskInput) (*mcp.CallToolResult, any, error) {
		body := map[string]any{
			"text":                in.Text,
			"service_id":          in.ServiceID,
			"environment_id":      in.EnvironmentID,
			"external_alert_id":   in.ExternalAlertID,
			"external_ticket_url": in.ExternalTicketURL,
			"channel":             firstNonEmptyMCP(in.Channel, "webhook"),
		}
		if in.Namespace != "" {
			body["namespace"] = in.Namespace
		}
		if in.WindowStart != "" {
			body["window_start"] = in.WindowStart
		}
		if in.WindowEnd != "" {
			body["window_end"] = in.WindowEnd
		}
		raw, err := client.ChatOps(ctx, body)
		return textResult(raw, err)
	})
}

type SearchSpaceAIResourcesInput struct {
	Audience string `json:"audience,omitempty" jsonschema:"作业角色 all|dev|test|ops；指定工种时含全员底线"`
	Kind     string `json:"kind,omitempty" jsonschema:"standard|playbook|skill|knowledge|mcp_snippet"`
	Query    string `json:"query,omitempty" jsonschema:"标题或正文关键词"`
}

type GetSpaceAIResourceInput struct {
	ID string `json:"id" jsonschema:"search 返回的 id"`
}

type GetSpaceAIApplyPlanInput struct {
	Client   string `json:"client,omitempty" jsonschema:"cursor|copilot|codex|claude|other；可省略，默认 SHIPDECK_CLIENT"`
	Audience string `json:"audience,omitempty" jsonschema:"all|dev|test|ops；可省略。onboarding 且空则只装全员"`
	Bundle   string `json:"bundle,omitempty" jsonschema:"role_dev|role_test|role_ops|onboarding"`
}

type ExportSpaceAIResourcesInput struct {
	Audience string `json:"audience,omitempty" jsonschema:"all|dev|test|ops；指定工种时含全员底线"`
	Kind     string `json:"kind,omitempty" jsonschema:"standard|playbook|skill|mcp_snippet；不含 knowledge"`
}

type GetContextPackInput struct {
	Namespace    string            `json:"namespace,omitempty" jsonschema:"空间 code；须等于 SHIPDECK_NAMESPACE"`
	Surface      string            `json:"surface" jsonschema:"Context surface，如 pipeline_task_failed"`
	ResourceKind string            `json:"resource_kind,omitempty"`
	ResourceID   string            `json:"resource_id,omitempty" jsonschema:"失败步骤 task id 等"`
	PresetPrompt string            `json:"preset_prompt,omitempty"`
	Hints        map[string]string `json:"hints,omitempty" jsonschema:"可含 audience=dev|test|ops|all，覆盖作业角色（用户说按运维看）"`
}

type GetPipelineTaskInput struct {
	TaskID string `json:"task_id" jsonschema:"任务 Id"`
}

type GetQualityEvalInput struct {
	ArtifactID string `json:"artifact_id" jsonschema:"制品 Id"`
}

type ListReleaseSessionsInput struct {
	ServiceID     string `json:"service_id,omitempty"`
	EnvironmentID string `json:"environment_id,omitempty"`
	Status        string `json:"status,omitempty"`
	PageSize      int    `json:"page_size,omitempty"`
}

type ResolveFacilityInput struct {
	EnvironmentID string `json:"environment_id" jsonschema:"环境 Id"`
	Kind          string `json:"kind,omitempty" jsonschema:"设施 kind，如 monitor|log|object_storage"`
}

type SearchEventsInput struct {
	Type         string `json:"type,omitempty"`
	ResourceKind string `json:"resource_kind,omitempty"`
	Keywords     string `json:"keywords,omitempty"`
	PageSize     int    `json:"page_size,omitempty"`
}

type CorrelateChangesInput struct {
	Namespace         string `json:"namespace,omitempty"`
	ServiceID         string `json:"service_id,omitempty" jsonschema:"服务 Id（与 environment_id 至少一个）"`
	EnvironmentID     string `json:"environment_id,omitempty"`
	WindowStart       string `json:"window_start,omitempty" jsonschema:"RFC3339 开始时间"`
	WindowEnd         string `json:"window_end,omitempty" jsonschema:"RFC3339 结束时间；省略则用当前时间，默认回看 2h"`
	ExternalAlertID   string `json:"external_alert_id,omitempty"`
	ExternalTicketURL string `json:"external_ticket_url,omitempty"`
}

type SearchOpenAPIInput struct {
	Query            string `json:"query,omitempty" jsonschema:"关键词：path/summary/tag/perm 等"`
	Tag              string `json:"tag,omitempty" jsonschema:"OpenAPI tag 过滤"`
	Path             string `json:"path,omitempty" jsonschema:"与 method 同传时返回单条详情（含参数）"`
	Method           string `json:"method,omitempty" jsonschema:"GET|POST|PUT|PATCH|DELETE"`
	OpenToAPIKeyOnly bool   `json:"open_to_api_key_only,omitempty" jsonschema:"为 true 时仅返回 Key 可调用接口；未传且无 query/tag/path 时默认 true"`
	Limit            int    `json:"limit,omitempty" jsonschema:"默认 20，上限 50"`
}

type CallOpenAPIInput struct {
	Method  string            `json:"method" jsonschema:"HTTP 方法，如 GET|POST|PUT|PATCH|DELETE"`
	Path    string            `json:"path" jsonschema:"相对 /api/devops-server/v1 的路径，如 /ai_knowledge"`
	Query   map[string]string `json:"query,omitempty" jsonschema:"query string"`
	Body    any               `json:"body,omitempty" jsonschema:"JSON body（写方法）"`
	Headers map[string]string `json:"headers,omitempty" jsonschema:"仅允许 X-Execution-Approval"`
}

type GetReportExcerptInput struct {
	Namespace  string `json:"namespace,omitempty"`
	EvidenceID string `json:"evidence_id" jsonschema:"证据 Id"`
	MaxChars   int    `json:"max_chars,omitempty" jsonschema:"默认 8192，上限 65536"`
}

type ListUncoveredLinesInput struct {
	Namespace  string `json:"namespace,omitempty"`
	EvidenceID string `json:"evidence_id" jsonschema:"coverage 证据 Id"`
	Limit      int    `json:"limit,omitempty" jsonschema:"最多未覆盖行数，默认 80"`
	MaxFiles   int    `json:"max_files,omitempty" jsonschema:"最多文件数，默认 40"`
}

type ListImageFindingsInput struct {
	Namespace       string `json:"namespace,omitempty"`
	EvidenceID      string `json:"evidence_id" jsonschema:"image_scan 证据 Id"`
	Limit           int    `json:"limit,omitempty" jsonschema:"最多 finding 条数，默认 80"`
	Severities      string `json:"severities,omitempty" jsonschema:"如 CRITICAL,HIGH"`
	OnlyFixable     bool   `json:"only_fixable,omitempty" jsonschema:"仅有 FixedVersion 的项"`
	MaxPackageFixes int    `json:"max_package_fixes,omitempty" jsonschema:"包升级建议条数，默认 40"`
}

type ListSastFindingsInput struct {
	Namespace    string `json:"namespace,omitempty"`
	EvidenceID   string `json:"evidence_id" jsonschema:"sast 证据 Id"`
	Limit        int    `json:"limit,omitempty" jsonschema:"最多 finding 条数，默认 80"`
	Severities   string `json:"severities,omitempty" jsonschema:"如 HIGH,MEDIUM"`
	MaxRuleFixes int    `json:"max_rule_fixes,omitempty" jsonschema:"规则修复建议条数，默认 40"`
}

type ListScaFindingsInput struct {
	Namespace      string `json:"namespace,omitempty"`
	EvidenceID     string `json:"evidence_id" jsonschema:"sca 证据 Id"`
	Limit          int    `json:"limit,omitempty" jsonschema:"最多 finding 条数，默认 80"`
	Severities     string `json:"severities,omitempty" jsonschema:"如 CRITICAL,HIGH"`
	OnlyFixable    bool   `json:"only_fixable,omitempty" jsonschema:"仅有 FixedVersion 的项"`
	MaxModuleFixes int    `json:"max_module_fixes,omitempty" jsonschema:"模块升级建议条数，默认 40"`
}

type ChatOpsAskInput struct {
	Namespace         string `json:"namespace,omitempty"`
	Text              string `json:"text,omitempty" jsonschema:"自然语言，可含 service_id 与 environment_id 线索"`
	ServiceID         string `json:"service_id,omitempty"`
	EnvironmentID     string `json:"environment_id,omitempty"`
	WindowStart       string `json:"window_start,omitempty"`
	WindowEnd         string `json:"window_end,omitempty"`
	ExternalAlertID   string `json:"external_alert_id,omitempty"`
	ExternalTicketURL string `json:"external_ticket_url,omitempty"`
	Channel           string `json:"channel,omitempty" jsonschema:"webhook|feishu|slack|teams"`
}

func firstNonEmptyMCP(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}

func textResult(raw json.RawMessage, err error) (*mcp.CallToolResult, any, error) {
	if err != nil {
		return &mcp.CallToolResult{
			Content: []mcp.Content{&mcp.TextContent{Text: err.Error()}},
			IsError: true,
		}, nil, nil
	}
	text := string(raw)
	if json.Valid(raw) {
		var buf bytes.Buffer
		if err := json.Indent(&buf, raw, "", "  "); err == nil {
			text = buf.String()
		}
	}
	return &mcp.CallToolResult{
		Content: []mcp.Content{&mcp.TextContent{Text: text}},
	}, nil, nil
}
