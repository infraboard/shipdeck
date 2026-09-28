package assistant

import (
	"github.com/infraboard/shipdeck/server/mcenter/permission"
	"github.com/infraboard/shipdeck/server/mcenter/role"
)

// AgentPurpose 项目 AI 能力档位说明（GET /assistant/catalog.agent_purposes）。
// 创建页已改为直接多选角色；本目录仍供文档 / 列表摘要对齐 L0～Lx 文案。
// 前端禁止再维护 L0～Lx OPTIONS；P4b Ensure 小包后可改 DefaultRoleNames。
type AgentPurpose struct {
	Value              string   `json:"value" description:"档位值 L0|L1|L2|L2r|Lt|L3|Ld|Lx"`
	Label              string   `json:"label" description:"产品名"`
	Description        string   `json:"description,omitempty" description:"说明"`
	Hint               string   `json:"hint,omitempty" description:"短提示"`
	Risk               string   `json:"risk" description:"授权提醒级 low|medium|high"`
	DefaultRoleNames   []string `json:"default_role_names" description:"默认绑定角色 name"`
	AllowExtraRoles    bool     `json:"allow_extra_roles" description:"是否允许再勾选其他空间角色"`
	AllowRun           bool     `json:"allow_run" description:"是否允许 *:run / 触发跑批类能力"`
	RequireTypeConfirm bool     `json:"require_type_confirm" description:"提交前须打字确认空间 code"`
	DefaultName        string   `json:"default_name,omitempty" description:"建议标识名"`
	DefaultDisplayName string   `json:"default_display_name,omitempty" description:"建议显示名"`
	Recommended        bool     `json:"recommended,omitempty" description:"是否推荐起步"`
	AdminOnly          bool     `json:"admin_only,omitempty" description:"仅系统管理员可绑定；不进空间 allowed_purposes"`
}

// AgentHardBanPermCodes 项目 AI SA 不得授予的能力（平台硬禁；与档位无关）。
// 真源已迁至 mcenter/permission；此处保持别名供 catalog 使用。
func AgentHardBanPermCodes() []string {
	return permission.AgentHardBanPermCodes()
}

// DefaultAgentPurposes 用途档位目录。
func DefaultAgentPurposes() []*AgentPurpose {
	return []*AgentPurpose{
		{
			Value:              "L0",
			Label:              "AI 只读",
			Description:        "默认推荐。MCP / OpenAPI 拉流水线、发布、门禁等只读语境；模型在 Cursor / Copilot / Codex 等客户端。",
			Hint:               "一键开通",
			Risk:               "low",
			DefaultRoleNames:   []string{role.ROLE_AI_READER},
			AllowExtraRoles:    false,
			AllowRun:           false,
			RequireTypeConfirm: false,
			DefaultName:        "project-agent",
			DefaultDisplayName: "项目智能体（只读）",
			Recommended:        true,
		},
		{
			Value:              "L1",
			Label:              "AI 知识写手",
			Description:        "只读 + 运维知识写（内置角色 ai_knowledge_writer）。",
			Hint:               "L1 小包",
			Risk:               "medium",
			DefaultRoleNames:   []string{role.ROLE_AI_KNOWLEDGE_WRITER},
			AllowExtraRoles:    false,
			AllowRun:           false,
			RequireTypeConfirm: false,
			DefaultName:        "ai-knowledge-writer",
			DefaultDisplayName: "智能体 · 知识写手",
		},
		{
			Value:              "L2",
			Label:              "AI 研发助手（定义）",
			Description:        "应用/流水线/Job 定义写；不含跑批与 Secret（内置 ai_dev_definer）。",
			Hint:               "不含 run",
			Risk:               "medium",
			DefaultRoleNames:   []string{role.ROLE_AI_DEV_DEFINER},
			AllowExtraRoles:    false,
			AllowRun:           false,
			RequireTypeConfirm: true,
			DefaultName:        "ai-dev-assistant",
			DefaultDisplayName: "智能体 · 研发定义",
		},
		{
			Value:              "L2r",
			Label:              "AI 研发助手 + 可跑",
			Description:        "定义写 + 触发跑批；仍无 Secret（内置 ai_dev_runner）。",
			Hint:               "显式开跑",
			Risk:               "medium",
			DefaultRoleNames:   []string{role.ROLE_AI_DEV_RUNNER},
			AllowExtraRoles:    false,
			AllowRun:           true,
			RequireTypeConfirm: true,
			DefaultName:        "ai-dev-runner",
			DefaultDisplayName: "智能体 · 研发可跑",
		},
		{
			Value:              "Lt",
			Label:              "AI 测试助手",
			Description:        "测试向只读 + 可触发跑批核验；无发布/流量写、无 Secret（内置 ai_tester）。",
			Hint:               "核验跑批",
			Risk:               "medium",
			DefaultRoleNames:   []string{role.ROLE_AI_TESTER},
			AllowExtraRoles:    false,
			AllowRun:           true,
			RequireTypeConfirm: true,
			DefaultName:        "ai-tester",
			DefaultDisplayName: "智能体 · 测试",
		},
		{
			Value:              "L3",
			Label:              "AI 运维助手",
			Description:        "发布/部署/实例/网关/流量写子集；无 Secret / 自管 SA / chat（内置 ai_ops）。勿整包 biz_ops。",
			Hint:               "高危",
			Risk:               "high",
			DefaultRoleNames:   []string{role.ROLE_AI_OPS},
			AllowExtraRoles:    false,
			AllowRun:           true,
			RequireTypeConfirm: true,
			DefaultName:        "ai-ops-assistant",
			DefaultDisplayName: "智能体 · 运维",
		},
		{
			Value:              "Ld",
			Label:              "AI Debug",
			Description:        "平台 Debug。仅系统管理员可绑。CI+CD 写包全开；未标 OpenAPI 的非硬禁路由可调；注入环境/设施只读。仍禁止 Secret / 自管 SA / 页内 chat。高危写仍走审批票。",
			Hint:               "仅超管",
			Risk:               "high",
			DefaultRoleNames:   []string{role.ROLE_AI_DEBUG},
			AllowExtraRoles:    false,
			AllowRun:           true,
			RequireTypeConfirm: true,
			DefaultName:        "ai-debug",
			DefaultDisplayName: "智能体 · Debug",
			AdminOnly:          true,
		},
		{
			Value:              "Lx",
			Label:              "自定义",
			Description:        "任意组合空间角色（仍受平台硬禁过滤）。提交前看 Diff 与风险确认。",
			Hint:               "精细勾选",
			Risk:               "medium",
			DefaultRoleNames:   []string{role.ROLE_AI_READER},
			AllowExtraRoles:    true,
			AllowRun:           true,
			RequireTypeConfirm: true,
			DefaultName:        "ai-custom",
			DefaultDisplayName: "智能体 · 自定义",
		},
	}
}
