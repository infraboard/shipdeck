package assistant

import (
	"github.com/infraboard/shipdeck/server/ai/airesource"
	"github.com/infraboard/shipdeck/server/ai/provider"
	"github.com/infraboard/shipdeck/server/pkg/catalog"
)

// CatalogOption 与 pkg/catalog.Option 同源。
type CatalogOption = catalog.Option

// AICatalog 助手字典（前端 / MCP 唯一数据源）。
type AICatalog struct {
	Surfaces         []*CatalogOption          `json:"surfaces" description:"支持的 Context surface"`
	Engines          []*CatalogOption          `json:"engines" description:"回答引擎"`
	CitationKinds    []*CatalogOption          `json:"citation_kinds" description:"引用种类"`
	Limits           *AICatalogLimits          `json:"limits" description:"Pack / 日志配额"`
	LLMEnabled       bool                      `json:"llm_enabled" description:"上游 LLM 是否启用（provider.enabled）"`
	ChatOpenToAPIKey bool                      `json:"chat_open_to_api_key" description:"/chat 是否对 API Key 开放（恒 false）"`
	OpenAPI          *AICatalogOpenAPI         `json:"openapi,omitempty" description:"HTTP API 文档检索入口"`
	Credential       *AICatalogCredential      `json:"credential,omitempty" description:"当前凭证能力快照"`
	PermissionGuide  *AICatalogPermissionGuide `json:"permission_guide,omitempty" description:"扩权指引（AI 转述管理员）"`
	// AgentPurposes 项目 AI 机器人用途档位（P4a）；前端禁止私自维护 L0～Lx。
	AgentPurposes []*AgentPurpose `json:"agent_purposes,omitempty" description:"项目 AI 用途档位"`
	// AgentClients 项目智能体目标客户端（Cursor / Copilot 等）；创建时写入 SA extras。
	AgentClients []*CatalogOption `json:"agent_clients,omitempty" description:"智能体目标客户端"`
	// AgentClientGuides 按客户端定制的本机接入步骤；工作台只展示 SA.agent_client 对应一篇。
	AgentClientGuides []*AgentClientGuide `json:"agent_client_guides,omitempty" description:"按客户端定制接入文档"`
	// MCPInstall 本机安装 shipdeck-mcp 的最短指引（控制台接入面板）。
	MCPInstall *AICatalogMCPInstall `json:"mcp_install,omitempty" description:"MCP 二进制安装指引"`
	// AgentHardBanPerms 项目 AI SA 硬禁能力码（Secret / 自管 SA / chat 等）。
	AgentHardBanPerms []string `json:"agent_hard_ban_perms,omitempty" description:"AI SA 硬禁能力码"`
	// BoundNamespace 当前凭证绑定空间（Token.CurrentNamespace）；MCP 用于 M2 校验。
	BoundNamespace string `json:"bound_namespace,omitempty" description:"当前鉴权主体绑定的空间"`
	// AIAudiences 作业角色（研发/测试/运维/全员）；规范按此分发。
	AIAudiences           []*CatalogOption         `json:"ai_audiences,omitempty" description:"作业角色"`
	AIResourceKinds       []*CatalogOption         `json:"ai_resource_kinds,omitempty" description:"空间 AI 资源类型"`
	AIResourceConsumes    []*CatalogOption         `json:"ai_resource_consumes,omitempty" description:"现取 / 钉住"`
	AIGrantHints          []*CatalogOption         `json:"ai_grant_hints,omitempty" description:"升档提示（不隐藏资源）"`
	SpaceAIResources      *AICatalogSpaceResources `json:"space_ai_resources,omitempty" description:"空间 AI 资源检索入口"`
	SuggestedAudience     string                   `json:"suggested_audience,omitempty" description:"能从角色猜出的作业角色；仅 ai_reader 时为空"`
	SuggestedAudienceNote string                   `json:"suggested_audience_note,omitempty"`
	AgentPolicy           *SpaceAgentPolicyView    `json:"agent_policy,omitempty" description:"空间允许的智能体档位"`
	AgentDebugEnabled     bool                     `json:"agent_debug_enabled,omitempty" description:"平台 [ai_agent] debug；关则 Ld 不可绑、残留角色不生效"`
}

// AICatalogSpaceResources MCP / 控制台检索路径。
type AICatalogSpaceResources struct {
	SearchPath    string           `json:"search_path" description:"POST 检索（含正文）"`
	ListPath      string           `json:"list_path" description:"GET 目录（无正文）"`
	ApplyPlanPath string           `json:"apply_plan_path,omitempty" description:"POST 安装计划（不写磁盘）"`
	ApplyPlanTool string           `json:"apply_plan_tool,omitempty" description:"MCP Tool 名"`
	Hint          string           `json:"hint,omitempty"`
	Bundles       []*CatalogOption `json:"bundles,omitempty" description:"按作业角色安装套装"`
	UsagePrompts  []string         `json:"usage_prompts,omitempty" description:"可复制到 Agent 的例句"`
}

// AICatalogMCPInstall 控制台「本机接入」安装步骤数据源。
type AICatalogMCPInstall struct {
	BinaryName   string `json:"binary_name" description:"可执行文件名"`
	BuildCommand string `json:"build_command" description:"仓库根目录构建命令"`
	DocsPath     string `json:"docs_path,omitempty" description:"相对文档路径"`
	Hint         string `json:"hint,omitempty" description:"短提示"`
	// DownloadPath 相对 API 根的下载路径；Available=true 时可 GET。
	DownloadPath string   `json:"download_path,omitempty" description:"下载 API 路径"`
	Available    bool     `json:"available,omitempty" description:"服务端是否已有当前平台二进制"`
	RequiredEnv  []string `json:"required_env,omitempty" description:"MCP JSON 环境变量（全客户端同一套）"`
}

// AICatalogOpenAPI 文档全量 vs 可调用子集 vs 检索 Tool。
type AICatalogOpenAPI struct {
	SearchPath           string `json:"search_path" description:"POST 精简检索"`
	SpecPath             string `json:"spec_path" description:"GET 全量 OpenAPI"`
	SpecOpenToAPIKeyPath string `json:"spec_open_to_api_key_path" description:"GET 仅 x-open-to-api-key 子集"`
	ToolName             string `json:"tool_name" description:"MCP Tool 名"`
	MCPDefaultKeyOnly    bool   `json:"mcp_default_open_to_api_key_only" description:"MCP 默认只查 Key 可调用接口"`
}

// AICatalogLimits Pack 配额说明。
type AICatalogLimits struct {
	TaskLogMaxChars     int    `json:"task_log_max_chars"`
	PackMaxJSONKiB      int    `json:"pack_max_json_kib"`
	SpaceRPM            int    `json:"space_rpm" description:"页内 LLM 每空间每分钟上限；0=不限"`
	SpaceDailyTokens    int    `json:"space_daily_tokens" description:"页内 LLM 每空间每日 token；0=不限"`
	MaxInflightPerSpace int    `json:"max_inflight_per_space"`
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
			catalog.Opt(string(SurfaceVerifyReport), "验证报告",
				catalog.Desc("发版验证轨：用例结果与执行日志，指出失败原因和该改哪里"), catalog.Group("p2")),
			catalog.Opt(string(SurfaceAlertChange), "告警变更关联",
				catalog.Desc("P2：时间窗内疑似发布"), catalog.Group("p2")),
			catalog.Opt(string(SurfaceGeneric), "通用助手",
				catalog.Desc("P2：全局入口；用户自填问题"), catalog.Group("p2")),
			catalog.Opt(string(SurfaceChatOps), "ChatOps",
				catalog.Desc("P2：值班通道（webhook + 飞书/Slack/Teams ingress）"), catalog.Group("p2")),
		},
		Engines: []*CatalogOption{
			catalog.Opt("rules", "规则引擎", catalog.Desc("P0 默认；fail_code / 门禁模板")),
			catalog.Opt("llm", "大模型", catalog.Desc("P1+ OpenAI 兼容接入"), catalog.Disabled(true)),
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
		OpenAPI: &AICatalogOpenAPI{
			SearchPath:           "/api/devops-server/v1/assistant/openapi-search",
			SpecPath:             "/api/devops-server/v1/apidoc/openapi.json",
			SpecOpenToAPIKeyPath: "/api/devops-server/v1/apidoc/openapi.json?open_to_api_key=true",
			ToolName:             "search_openapi",
			MCPDefaultKeyOnly:    true,
		},
		AgentPurposes:     DefaultAgentPurposes(),
		AgentClients:      DefaultAgentClients(),
		AgentClientGuides: DefaultAgentClientGuides(),
		AgentHardBanPerms: AgentHardBanPermCodes(),
		MCPInstall: &AICatalogMCPInstall{
			BinaryName:   "shipdeck-mcp",
			BuildCommand: "make build-mcp", // 仅运维构建；终端用户走 DownloadPath
			DocsPath:     "server/ai/mcp/MCP.md",
			Hint:         "控制台下载本机二进制；command 填下载文件的绝对路径",
			RequiredEnv:  []string{"SHIPDECK_BASE_URL", "SHIPDECK_API_KEY", "SHIPDECK_NAMESPACE", "SHIPDECK_CLIENT"},
		},
		AIAudiences:        airesource.DefaultAudiences(),
		AIResourceKinds:    airesource.DefaultKinds(),
		AIResourceConsumes: airesource.DefaultConsumes(),
		AIGrantHints:       airesource.DefaultGrantHints(),
		SpaceAIResources: &AICatalogSpaceResources{
			SearchPath:    "/api/devops-server/v1/ai_resource/search",
			ListPath:      "/api/devops-server/v1/ai_resource",
			ApplyPlanPath: "/api/devops-server/v1/ai_resource/apply-plan",
			ApplyPlanTool: "get_space_ai_apply_plan",
			Hint:          "可说：这个空间有哪些共享资源；安装项目共享资源；我是研发，安装研发套装；切换到运维作业；页内助手可说按运维看",
			Bundles:       airesource.DefaultBundles(),
			UsagePrompts:  SpaceAIUsagePrompts(),
		},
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
