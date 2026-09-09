package assistant

import (
	"github.com/infraboard/shipdeck/server/ai/provider"
	"github.com/infraboard/shipdeck/server/pkg/catalog"
)

// CatalogOption 与 pkg/catalog.Option 同源。
type CatalogOption = catalog.Option

// AICatalog 助手字典（前端 / MCP 唯一数据源）。
type AICatalog struct {
	Surfaces       []*CatalogOption `json:"surfaces" description:"支持的 Context surface"`
	Engines        []*CatalogOption `json:"engines" description:"回答引擎"`
	CitationKinds  []*CatalogOption `json:"citation_kinds" description:"引用种类"`
	Limits         *AICatalogLimits `json:"limits" description:"Pack / 日志配额"`
	LLMEnabled     bool             `json:"llm_enabled" description:"上游 LLM 是否启用（provider.enabled）"`
	ChatOpenToAPIKey bool           `json:"chat_open_to_api_key" description:"/chat 是否对 API Key 开放（恒 false）"`
	// BoundNamespace 当前凭证绑定空间（Token.CurrentNamespace）；MCP 用于 M2 校验。
	BoundNamespace string `json:"bound_namespace,omitempty" description:"当前鉴权主体绑定的空间"`
}

// AICatalogLimits Pack 配额说明。
type AICatalogLimits struct {
	TaskLogMaxChars     int `json:"task_log_max_chars"`
	PackMaxJSONKiB      int `json:"pack_max_json_kib"`
	SpaceRPM            int `json:"space_rpm" description:"页内 LLM 每空间每分钟上限；0=不限"`
	SpaceDailyTokens    int `json:"space_daily_tokens" description:"页内 LLM 每空间每日 token；0=不限"`
	MaxInflightPerSpace int `json:"max_inflight_per_space"`
	MaxInflightPerUser  int    `json:"max_inflight_per_user"`
	QuotaBackend        string `json:"quota_backend" description:"memory|redis"`
}

const (
	DefaultTaskLogMaxChars = 12 * 1024
	DefaultPackMaxJSONKiB  = 256
)

// DefaultAICatalog 返回内置 AI 字典。
func DefaultAICatalog() *AICatalog {
	c := &AICatalog{
		Surfaces: []*CatalogOption{
			catalog.Opt(string(SurfacePipelineTaskFailed), "流水线任务失败",
				catalog.Desc("P0：解释失败原因与下一步"), catalog.Group("p0")),
			catalog.Opt(string(SurfaceReleaseSession), "发布会话",
				catalog.Desc("P1：门禁 / 窗口 / 阶段问答"), catalog.Group("p1")),
			catalog.Opt(string(SurfaceArtifactQuality), "制品门禁",
				catalog.Desc("P2：证据与 quality-eval"), catalog.Group("p2")),
			catalog.Opt(string(SurfaceAlertChange), "告警变更关联",
				catalog.Desc("P2：时间窗内疑似发布"), catalog.Group("p2")),
			catalog.Opt(string(SurfaceGeneric), "通用助手",
				catalog.Desc("P2：全局入口；用户自填问题"), catalog.Group("p2")),
			catalog.Opt(string(SurfaceChatOps), "ChatOps",
				catalog.Desc("P2：值班通道（webhook + 飞书/Slack/Teams ingress）"), catalog.Group("p2")),
		},
		Engines: []*CatalogOption{
			catalog.Opt("rules", "规则引擎", catalog.Desc("P0 默认；fail_code / 门禁模板")),
			catalog.Opt("llm", "大模型", catalog.Desc("P1+ OpenAI 兼容出口"), catalog.Disabled(true)),
		},
		CitationKinds: []*CatalogOption{
			catalog.Opt("pipeline_task", "流水线任务"),
			catalog.Opt("evidence", "制品证据"),
			catalog.Opt("release_session", "发布会话"),
			catalog.Opt("scm", "源码提交"),
			catalog.Opt("runbook", "空间 Runbook"),
			catalog.Opt("event", "审计事件"),
		},
		Limits: &AICatalogLimits{
			TaskLogMaxChars: DefaultTaskLogMaxChars,
			PackMaxJSONKiB:  DefaultPackMaxJSONKiB,
		},
		LLMEnabled:       false,
		ChatOpenToAPIKey: false,
	}
	if p := provider.TryService(); p != nil {
		if p.Enabled() {
			c.LLMEnabled = true
			for _, e := range c.Engines {
				if e != nil && e.Value == "llm" {
					e.Disabled = false
				}
			}
		}
		q := p.QuotaPolicy()
		if c.Limits != nil {
			c.Limits.SpaceRPM = q.SpaceRPM
			c.Limits.SpaceDailyTokens = q.SpaceDailyTokens
			c.Limits.MaxInflightPerSpace = q.MaxInflightPerSpace
			c.Limits.MaxInflightPerUser = q.MaxInflightPerUser
			c.Limits.QuotaBackend = q.Backend
		}
	}
	return c
}
