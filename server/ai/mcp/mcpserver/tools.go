package mcpserver

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"

	"github.com/infraboard/shipdeck/server/ai/mcp/mcpclient"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// RegisterTools 注册 §8.1 P1 最小 Tool 集（写 Tool 不进）。
func RegisterTools(server *mcp.Server, client *mcpclient.Client) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_context_pack",
		Description: "组装脱敏 Context Pack（主入口；surface/resource_id 等，见 /assistant/catalog）",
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

type GetContextPackInput struct {
	Namespace    string            `json:"namespace,omitempty" jsonschema:"空间 code；须等于 SHIPDECK_NAMESPACE"`
	Surface      string            `json:"surface" jsonschema:"Context surface，如 pipeline_task_failed"`
	ResourceKind string            `json:"resource_kind,omitempty"`
	ResourceID   string            `json:"resource_id,omitempty" jsonschema:"失败步骤 task id 等"`
	PresetPrompt string            `json:"preset_prompt,omitempty"`
	Hints        map[string]string `json:"hints,omitempty"`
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
	WindowStart       string `json:"window_start,omitempty" jsonschema:"RFC3339"`
	WindowEnd         string `json:"window_end,omitempty" jsonschema:"RFC3339；缺省=现在，默认回看 2h"`
	ExternalAlertID   string `json:"external_alert_id,omitempty"`
	ExternalTicketURL string `json:"external_ticket_url,omitempty"`
}

type GetReportExcerptInput struct {
	Namespace  string `json:"namespace,omitempty"`
	EvidenceID string `json:"evidence_id" jsonschema:"证据 Id"`
	MaxChars   int    `json:"max_chars,omitempty" jsonschema:"默认 8192，上限 65536"`
}

type ChatOpsAskInput struct {
	Namespace         string `json:"namespace,omitempty"`
	Text              string `json:"text,omitempty" jsonschema:"自然语言，可含 service_id=/environment_id="`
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
