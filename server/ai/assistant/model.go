package assistant

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// Surface 页面 / 工具注入的上下文场景。
type Surface string

const (
	SurfacePipelineTaskFailed Surface = "pipeline_task_failed"
	SurfaceReleaseSession     Surface = "release_session"
	SurfaceArtifactQuality    Surface = "artifact_quality"
	SurfaceVerifyReport       Surface = "verify_report"
	SurfaceAlertChange        Surface = "alert_change"
	SurfaceGeneric            Surface = "generic"
	SurfaceChatOps            Surface = "chatops"
)

func (s Surface) String() string { return string(s) }

func ParseSurface(v string) (Surface, error) {
	s := Surface(strings.TrimSpace(v))
	switch s {
	case SurfacePipelineTaskFailed, SurfaceReleaseSession, SurfaceArtifactQuality,
		SurfaceVerifyReport, SurfaceAlertChange, SurfaceGeneric, SurfaceChatOps:
		return s, nil
	default:
		return "", fmt.Errorf("unsupported surface: %s", v)
	}
}

// ContextRef 前端 / MCP 传入的资源引用（禁止带敏感全文）。
type ContextRef struct {
	Namespace    string            `json:"namespace" description:"空间 code"`
	Surface      string            `json:"surface" description:"场景 surface"`
	ResourceKind string            `json:"resource_kind" description:"资源种类"`
	ResourceID   string            `json:"resource_id" description:"资源 Id"`
	Hints        map[string]string `json:"hints,omitempty" description:"辅助提示（env/service/failed_step 等）"`
	PresetPrompt string            `json:"preset_prompt,omitempty" description:"预设问题"`
}

func (r *ContextRef) Normalize() {
	if r == nil {
		return
	}
	r.Namespace = strings.TrimSpace(r.Namespace)
	r.Surface = strings.TrimSpace(r.Surface)
	r.ResourceKind = strings.TrimSpace(r.ResourceKind)
	r.ResourceID = strings.TrimSpace(r.ResourceID)
	r.PresetPrompt = strings.TrimSpace(r.PresetPrompt)
	if r.Hints == nil {
		r.Hints = map[string]string{}
	}
}

func (r *ContextRef) Validate() error {
	if r == nil {
		return fmt.Errorf("context ref is required")
	}
	r.Normalize()
	if r.Surface == "" {
		return fmt.Errorf("surface is required")
	}
	if _, err := ParseSurface(r.Surface); err != nil {
		return err
	}
	return nil
}

// Subject 组装 Pack 时的调用主体摘要。
type Subject struct {
	Kind string `json:"kind" description:"user|service_account"`
	ID   string `json:"id,omitempty"`
	Name string `json:"name,omitempty"`
}

// SCMBlock 制品 / 构建 SCM 信息（有则必带）。
type SCMBlock struct {
	Repository string `json:"repository,omitempty"`
	GitSHA     string `json:"git_sha,omitempty"`
	GitRef     string `json:"git_ref,omitempty"`
	CommitURL  string `json:"commit_url,omitempty"`
	MrOrPrURL  string `json:"mr_or_pr_url,omitempty"`
	BuildID    string `json:"build_id,omitempty"`
}

func (s *SCMBlock) Empty() bool {
	if s == nil {
		return true
	}
	return strings.TrimSpace(s.Repository) == "" &&
		strings.TrimSpace(s.GitSHA) == "" &&
		strings.TrimSpace(s.GitRef) == "" &&
		strings.TrimSpace(s.BuildID) == ""
}

// RedactionMeta 脱敏与缺省标记。
type RedactionMeta struct {
	TaskLogTruncated bool `json:"task_log_truncated"`
	SecretsStripped  bool `json:"secrets_stripped"`
	SCMMissing       bool `json:"scm_missing"`
	Partial          bool `json:"partial,omitempty" description:"部分字段因权限或资源缺失而降级"`
}

// ContextPack 控制面裁剪后的只读上下文包。
type ContextPack struct {
	GeneratedAt time.Time      `json:"generated_at"`
	Namespace   string         `json:"namespace"`
	Surface     string         `json:"surface"`
	Subject     *Subject       `json:"subject,omitempty"`
	Resources   map[string]any `json:"resources"`
	SCM         *SCMBlock      `json:"scm"`
	Knowledge   []any          `json:"knowledge,omitempty"`
	Redaction   RedactionMeta  `json:"redaction"`
	Links       map[string]string `json:"links,omitempty"`
	Notes       []string       `json:"notes,omitempty" description:"降级或未实现说明"`
}

// ChatMessage 对话消息。
type ChatMessage struct {
	Role    string `json:"role" description:"user|assistant|system"`
	Content string `json:"content"`
}

// ChatRequest 页内对话请求。
type ChatRequest struct {
	ContextRef *ContextRef   `json:"context_ref"`
	Messages   []ChatMessage `json:"messages,omitempty"`
}

func (r *ChatRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("chat request is required")
	}
	if r.ContextRef == nil {
		return fmt.Errorf("context_ref is required")
	}
	return r.ContextRef.Validate()
}

// ReportExcerptRequest 证据报告摘录（§9.4）。
type ReportExcerptRequest struct {
	EvidenceID string `json:"evidence_id"`
	Namespace  string `json:"namespace,omitempty"`
	MaxChars   int    `json:"max_chars,omitempty" description:"默认 8192，上限 65536"`
}

func (r *ReportExcerptRequest) Normalize() {
	if r == nil {
		return
	}
	r.EvidenceID = strings.TrimSpace(r.EvidenceID)
	r.Namespace = strings.TrimSpace(r.Namespace)
	if r.MaxChars <= 0 {
		r.MaxChars = 8192
	}
	if r.MaxChars > 65536 {
		r.MaxChars = 65536
	}
}

func (r *ReportExcerptRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("request is required")
	}
	r.Normalize()
	if r.EvidenceID == "" {
		return fmt.Errorf("evidence_id is required")
	}
	return nil
}

// ReportExcerptResponse 截断 + 脱敏后的报告片段。
type ReportExcerptResponse struct {
	EvidenceID  string `json:"evidence_id"`
	Kind        string `json:"kind,omitempty"`
	ContentType string `json:"content_type,omitempty"`
	Excerpt     string `json:"excerpt"`
	Truncated   bool   `json:"truncated"`
	Chars       int    `json:"chars"`
	ReportURI   string `json:"report_uri,omitempty"`
	HasReport   bool   `json:"has_report"`
}

// ChatOpsRequest 值班通道入站（§9.2）；不对 /chat 开放。
type ChatOpsRequest struct {
	Namespace         string `json:"namespace,omitempty"`
	Text              string `json:"text,omitempty" description:"自然语言；可解析 service_id=/environment_id="`
	ServiceID         string `json:"service_id,omitempty"`
	EnvironmentID     string `json:"environment_id,omitempty"`
	WindowStart       string `json:"window_start,omitempty" description:"RFC3339"`
	WindowEnd         string `json:"window_end,omitempty" description:"RFC3339"`
	ExternalAlertID   string `json:"external_alert_id,omitempty"`
	ExternalTicketURL string `json:"external_ticket_url,omitempty"`
	// Channel 通道标识（仅审计/文案）；P2 首通道为 webhook。
	Channel string `json:"channel,omitempty" description:"webhook|feishu|slack|teams"`
}

func (r *ChatOpsRequest) Normalize() {
	if r == nil {
		return
	}
	r.Namespace = strings.TrimSpace(r.Namespace)
	r.Text = strings.TrimSpace(r.Text)
	r.ServiceID = strings.TrimSpace(r.ServiceID)
	r.EnvironmentID = strings.TrimSpace(r.EnvironmentID)
	r.WindowStart = strings.TrimSpace(r.WindowStart)
	r.WindowEnd = strings.TrimSpace(r.WindowEnd)
	r.ExternalAlertID = strings.TrimSpace(r.ExternalAlertID)
	r.ExternalTicketURL = strings.TrimSpace(r.ExternalTicketURL)
	r.Channel = strings.ToLower(strings.TrimSpace(r.Channel))
	if r.Channel == "" {
		r.Channel = "webhook"
	}
}

// ChatOpsLink 工单 / 群消息可粘贴的深链（A5）。
type ChatOpsLink struct {
	Kind   string `json:"kind" description:"release_session|artifact"`
	ID     string `json:"id,omitempty"`
	Label  string `json:"label,omitempty"`
	UIPath string `json:"ui_path"`
	Digest string `json:"digest,omitempty"`
}

// ChatOpsResponse 只读摘要 + 深链（规则引擎；不调页内 /chat）。
type ChatOpsResponse struct {
	ReplyMarkdown string         `json:"reply_markdown"`
	DeepLinks     []ChatOpsLink  `json:"deep_links"`
	Engine        string         `json:"engine" description:"恒为 rules"`
	Channel       string         `json:"channel,omitempty"`
	ParseNotes    []string         `json:"parse_notes,omitempty"`
	PackMeta      *PackMeta        `json:"pack_meta,omitempty"`
	// TicketWriteback A5 工单回写块（首条深链）。
	TicketWriteback *TicketWriteback `json:"ticket_writeback,omitempty"`
}

// ChatOpsIngressRequest 飞书 / Slack / Teams 原生信封入站（无官方 SDK；§9.2）。
type ChatOpsIngressRequest struct {
	Channel   string          `json:"channel" description:"feishu|slack|teams"`
	Namespace string          `json:"namespace,omitempty"`
	Raw       json.RawMessage `json:"raw" description:"厂商事件/命令原始 JSON"`
	// 下列字段可覆盖从 raw 解析出的值。
	Text              string `json:"text,omitempty"`
	ServiceID         string `json:"service_id,omitempty"`
	EnvironmentID     string `json:"environment_id,omitempty"`
	WindowStart       string `json:"window_start,omitempty"`
	WindowEnd         string `json:"window_end,omitempty"`
	ExternalAlertID   string `json:"external_alert_id,omitempty"`
	ExternalTicketURL string `json:"external_ticket_url,omitempty"`
}

func (r *ChatOpsIngressRequest) Normalize() {
	if r == nil {
		return
	}
	r.Channel = strings.ToLower(strings.TrimSpace(r.Channel))
	r.Namespace = strings.TrimSpace(r.Namespace)
	r.Text = strings.TrimSpace(r.Text)
	r.ServiceID = strings.TrimSpace(r.ServiceID)
	r.EnvironmentID = strings.TrimSpace(r.EnvironmentID)
	r.WindowStart = strings.TrimSpace(r.WindowStart)
	r.WindowEnd = strings.TrimSpace(r.WindowEnd)
	r.ExternalAlertID = strings.TrimSpace(r.ExternalAlertID)
	r.ExternalTicketURL = strings.TrimSpace(r.ExternalTicketURL)
}

// ChatOpsIngressResponse 含统一 ChatOps 结果 + 通道回贴载荷。
type ChatOpsIngressResponse struct {
	HandledAs string `json:"handled_as" description:"verification|message|ignored"`
	// Challenge URL 校验回显（飞书/Slack url_verification；Teams 少见）。
	Challenge string `json:"challenge,omitempty"`
	// ChatOps 业务结果（message 时有）。
	ReplyMarkdown   string           `json:"reply_markdown,omitempty"`
	DeepLinks       []ChatOpsLink    `json:"deep_links,omitempty"`
	Engine          string           `json:"engine,omitempty"`
	Channel         string           `json:"channel,omitempty"`
	ParseNotes      []string         `json:"parse_notes,omitempty"`
	PackMeta        *PackMeta        `json:"pack_meta,omitempty"`
	TicketWriteback *TicketWriteback `json:"ticket_writeback,omitempty"`
	// ChannelReply Bot 可直接 POST 回群的厂商载荷（无 SDK）。
	ChannelReply map[string]any `json:"channel_reply,omitempty"`
}

// Citation 回答引用。
type Citation struct {
	Kind   string `json:"kind" description:"pipeline_task|evidence|release_session|scm|runbook|event"`
	ID     string `json:"id,omitempty"`
	Label  string `json:"label,omitempty"`
	UIPath string `json:"ui_path,omitempty"`
}

// SuggestedAction 深链建议（P0～P2 只导航；P3 可标 requires_confirm 由 UI 二次确认）。
type SuggestedAction struct {
	ID              string `json:"id"`
	Label           string `json:"label"`
	UIPath          string `json:"ui_path"`
	RequiresConfirm bool   `json:"requires_confirm"`
	// ConfirmMessage 二次确认文案（requires_confirm=true 时建议填写）。
	ConfirmMessage string `json:"confirm_message,omitempty"`
}

// PackMeta 回传给前端的 Pack 摘要。
type PackMeta struct {
	Surface     string        `json:"surface"`
	GeneratedAt time.Time     `json:"generated_at"`
	Redaction   RedactionMeta `json:"redaction"`
}

// ChatResponse 聊天响应契约（设计 §6.2）。
type ChatResponse struct {
	AnswerMarkdown   string             `json:"answer_markdown"`
	Engine           string             `json:"engine" description:"rules|llm"`
	Citations        []Citation         `json:"citations"`
	SuggestedActions []SuggestedAction  `json:"suggested_actions"`
	PackMeta         *PackMeta          `json:"pack_meta,omitempty"`
	// QuotaHint 超限回落规则引擎时的提示（设计 §7.7）。
	QuotaHint string `json:"quota_hint,omitempty"`
}
