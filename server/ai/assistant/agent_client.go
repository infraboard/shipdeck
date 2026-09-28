package assistant

import "github.com/infraboard/shipdeck/server/pkg/catalog"

// AgentClientGuide 项目智能体按客户端定制的本机接入文档（catalog 下发，前端禁止再写死全量 Tab）。
type AgentClientGuide struct {
	Value      string   `json:"value" description:"与 agent_clients.value / SA agent_client 对齐"`
	Label      string   `json:"label" description:"展示名"`
	ConfigHint string   `json:"config_hint" description:"配置文件/设置入口"`
	Steps      []string `json:"steps" description:"最短接入步骤"`
	Note       string   `json:"note,omitempty" description:"注意项"`
	// Story 完整用户故事（接入→验证→日常对话），面向终端用户。
	Story string `json:"story,omitempty" description:"用户故事摘要"`
	// UsagePrompts 可直接复制到 Agent 对话的自然语言示例。
	UsagePrompts []string `json:"usage_prompts,omitempty" description:"日常提问示例"`
	// Boundaries 能力边界与常见误解。
	Boundaries []string `json:"boundaries,omitempty" description:"能力边界"`
}

// SpaceAIUsagePrompts 接上 MCP 后可复制到对话的空间规范例句。
func SpaceAIUsagePrompts() []string {
	return []string{
		"这个空间有哪些共享资源",
		"安装项目共享资源",
		"我是研发，列出我的规范",
		"我是研发，安装研发套装",
		"我是测试，安装测试套装",
		"切换到运维作业",
		"按运维看这次失败",
	}
}

func withSpaceAIUsagePrompts(rest ...string) []string {
	out := append([]string{}, SpaceAIUsagePrompts()...)
	return append(out, rest...)
}

// DefaultAgentClients 项目智能体目标客户端（创建时指定，便于列表识别）。
// 取值与 MCP 接入指引 id 对齐；前端禁止再写死 OPTIONS。
func DefaultAgentClients() []*CatalogOption {
	return []*CatalogOption{
		catalog.Opt("cursor", "Cursor",
			catalog.Desc("Cursor IDE / Agent"), catalog.Hint("推荐")),
		catalog.Opt("copilot", "GitHub Copilot",
			catalog.Desc("VS Code / JetBrains Copilot Chat")),
		catalog.Opt("codex", "Codex",
			catalog.Desc("OpenAI Codex CLI / Desktop")),
		catalog.Opt("claude", "Claude Desktop",
			catalog.Desc("Anthropic Claude Desktop MCP")),
		catalog.Opt("other", "其他 / 多端共用",
			catalog.Desc("OpenAPI 脚本或不限定单一客户端")),
	}
}

// DefaultAgentClientGuides 与 DefaultAgentClients 同 id；工作台只展示 SA.agent_client 对应一篇。
func DefaultAgentClientGuides() []*AgentClientGuide {
	return []*AgentClientGuide{
		{
			Value:      "cursor",
			Label:      "Cursor",
			ConfigHint: "Cursor Settings → Tools & MCP；点开 shipdeck 可看 Connected / Tools；项目配置在 `.cursor/mcp.json`",
			Steps: []string{
				"本页：下载二进制 → chmod +x → command 填绝对路径 → 写入/下载 mcp.json（含签发 Key）",
				"本页「测连通」先确认 Key 有效（与 Cursor 是否 Connected 无关）",
				"Cmd+Shift+P → Reload Window",
				"Settings → Tools & MCP：启用 shipdeck；Configure 里 Local=Connected 且能看到 Tools",
				"若 Error：Show Output → 重新下载二进制覆盖 → Configure 点 Reload",
				"新开 Agent 对话，用自然语言提问（不必记 Tool 名）",
			},
			Note:  "成功标志：Configure 里 Local=Connected 且 Tools 有内容。本地 BASE_URL 用后端 :8080。",
			Story: "研发在工作台签发只读 Key → 下载 shipdeck-mcp 并写入项目 .cursor/mcp.json → 本页测通 Key → Cursor Reload 并启用 MCP → Configure 显示 Connected → 之后在 Agent 对话里用中文问空间里的模板、事件、任务失败原因；模型在 Cursor，ShipDeck 只提供工具与数据。",
			UsagePrompts: withSpaceAIUsagePrompts(
				"用 shipdeck 的 get_my_capabilities 看我这把 Key 有哪些中文能力",
				"用 shipdeck 查一下当前空间有哪些 Job（流水线插件）",
				"用 shipdeck 查一下当前空间有哪些流水线模板，并说明每个模板用了哪些 Job",
				"用 shipdeck 的 search_openapi 搜索关键词 job，看 granted 是否为 true",
				"用 shipdeck 查最近 5 条审计事件，有没有 api_key 相关记录",
				"任务 Id <填真实 Id> 失败了，用 get_context_pack（surface=pipeline_task_failed）总结原因",
			),
			Boundaries: []string{
				"直接自然语言即可，开 Agent 模式；不必手写 Tool 名",
				"默认只读：能查 Job/模板/任务/事件/开放 API，不能随便改删",
				"问「我有哪些能力」先调 get_my_capabilities；查具体接口用 search_openapi 看 granted",
				"插件市场 MCPs 空态 ≠ 本机 .cursor/mcp.json；看 Settings → Tools & MCP",
				"本页测通成功 ≠ Cursor 已 Connected；两边都要绿才算完整接入",
			},
		},
		{
			Value:      "copilot",
			Label:      "GitHub Copilot",
			ConfigHint: "VS Code / JetBrains 的 Copilot Chat → MCP 设置（或工作区 mcp 配置文件）",
			Steps: []string{
				"下载本机 shipdeck-mcp 二进制并 chmod +x（绝对路径写入 command）",
				"在 Copilot MCP 配置中加入下方 JSON（键名以客户端为准）",
				"填入 API Key 后重启 Chat",
				"用自然语言只读问题验证 Tool 可用",
			},
			Note:  "Copilot 模型在客户端；ShipDeck 只提供 Tool / OpenAPI，不代付模型费。",
			Story: "签发 Key → 配置 MCP → 重启 Chat → 用自然语言问空间流水线/任务/事件。",
			UsagePrompts: withSpaceAIUsagePrompts(
				"用 get_my_capabilities 看我有哪些能力",
				"查一下当前空间有哪些 Job（流水线插件）",
				"查一下当前空间有哪些流水线模板",
				"最近有哪些审计事件",
			),
			Boundaries: []string{
				"默认只读；模型在 Copilot，不占页内助手额度",
				"问能力用 get_my_capabilities；查接口用 search_openapi",
			},
		},
		{
			Value:      "codex",
			Label:      "Codex",
			ConfigHint: "OpenAI Codex CLI / Desktop 的 MCP 配置（或 `codex mcp` 相关命令）",
			Steps: []string{
				"下载本机 shipdeck-mcp 二进制",
				"按 Codex 文档添加 MCP，command 填下载文件的绝对路径",
				"设置环境变量与下方 JSON 一致；NAMESPACE 须与 Key 绑定空间一致",
				"新开任务用自然语言或显式调用 get_my_capabilities / search_openapi / get_context_pack",
			},
			Note:  "NAMESPACE 必须与 Key 绑定空间一致，否则 MCP 会拒绝启动。",
			Story: "签发 Key → 配置 Codex MCP → 新开任务用自然语言查询空间资源。",
			UsagePrompts: withSpaceAIUsagePrompts(
				"get_my_capabilities 看本 Key 能力",
				"列出当前空间 Job（流水线插件）",
				"列出当前空间流水线模板",
				"search_openapi 查 job 相关开放接口",
			),
			Boundaries: []string{
				"NAMESPACE 不一致会拒绝启动；默认只读",
			},
		},
		{
			Value:      "claude",
			Label:      "Claude Desktop",
			ConfigHint: "macOS：`~/Library/Application Support/Claude/claude_desktop_config.json`",
			Steps: []string{
				"下载本机 shipdeck-mcp 二进制",
				"合并下方 mcpServers 到桌面配置（command 用绝对路径）",
				"完全退出并重启 Claude Desktop",
				"对话中用自然语言提问，确认 Tools 出现 shipdeck",
			},
			Note:  "Windows 配置路径见 Anthropic 文档；勿把含 Key 的配置文件同步到公开云盘。",
			Story: "签发 Key → 写入 Claude Desktop MCP 配置 → 重启 → 用自然语言问空间交付数据。",
			UsagePrompts: withSpaceAIUsagePrompts(
				"我这把 Key 有哪些能力（get_my_capabilities）",
				"当前空间有哪些 Job（流水线插件）",
				"当前空间有哪些流水线模板",
				"最近审计事件里有没有创建 Key",
			),
			Boundaries: []string{
				"勿把含 Key 的配置同步到公开云盘；默认只读",
			},
		},
		{
			Value:      "other",
			Label:      "其他 / 多端",
			ConfigHint: "脚本、ChatOps、或多客户端共用同一 Key；可用 MCP 或直调 OpenAPI",
			Steps: []string{
				"下载本机 shipdeck-mcp，或跳过 MCP 仅用 Bearer 调 OpenAPI",
				"MCP 用下方 JSON；HTTP 用 Authorization: Bearer <API_KEY>",
				"先测通 catalog 确认空间与 scopes",
				"再调用业务 OpenAPI / Tool",
			},
			Note:  "多端共用时注意 Key 轮换与最小 scopes；勿把 Key 提交仓库。",
			Story: "同一 Key 可给 MCP 或脚本共用；先 catalog 测通，再按最小 scopes 调用。",
			UsagePrompts: withSpaceAIUsagePrompts(
				"GET /assistant/catalog 确认 bound_namespace 与 scopes",
			),
			Boundaries: []string{
				"多端共用注意轮换；勿提交 Key",
			},
		},
	}
}
