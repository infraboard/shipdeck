package role

const (
	ROLE_ADMIN = "admin"
	ROLE_USER  = "user"
	ROLE_GUEST = "guest"

	// ROLE_API 历史：Metadata(RequiredAPI) 标记开放接口；P5 起改用 OpenAPI(true)。
	// 不参与用户 Policy 授权。兼容期内 middleware 仍识别此标记。
	ROLE_API = "api"

	// 空间内业务角色（SCOPE_NAMESPACE）
	ROLE_MEMBER   = "member"   // 空间基础成员（加入空间默认）
	ROLE_NS_ADMIN = "ns_admin" // 空间管理员：治理委托（成员/审批/服务账号），非 Owner
	ROLE_BIZ_DEV  = "biz_dev"  // 业务开发
	ROLE_BIZ_OPS  = "biz_ops"  // 业务运维
	ROLE_BIZ_TEST = "biz_test" // 业务测试
	// ROLE_AI_READER 外部 AI/MCP/告警入站专用只读子集（非人类日常角色）
	ROLE_AI_READER = "ai_reader"
	// ROLE_AI_KNOWLEDGE_WRITER L1：只读 + 运维知识写（P4b）
	ROLE_AI_KNOWLEDGE_WRITER = "ai_knowledge_writer"
	// ROLE_AI_DEV_DEFINER L2：研发定义写，不含 run / Secret（P4b）
	ROLE_AI_DEV_DEFINER = "ai_dev_definer"
	// ROLE_AI_DEV_RUNNER L2r：L2 + pipeline/job run（仍无 Secret）（P4b）
	ROLE_AI_DEV_RUNNER = "ai_dev_runner"
	// ROLE_AI_TESTER Lt：测试向只读 + 可触发跑批核验；无 Secret / 无发布写
	ROLE_AI_TESTER = "ai_tester"
	// ROLE_AI_OPS L3：运维写子集（发布/部署/流量/实例）；无 Secret / 无自管 SA / 无 chat
	ROLE_AI_OPS = "ai_ops"
	// ROLE_AI_DEBUG Ld：平台 Debug。CI+CD 写包 + 运行时注入环境/设施只读；仅系统管理员可绑定。
	ROLE_AI_DEBUG = "ai_debug"

	// 全局角色（SCOPE_GLOBAL）
	// platform_ops = Platform Ops（平台运维）：负责环境、公共设施与资源目录等平台侧运维
	ROLE_PLATFORM_OPS = "platform_ops"

	// SCOPE_GLOBAL 全局角色，授权时 Namespace 固定为 *
	SCOPE_GLOBAL = "global"
	// SCOPE_NAMESPACE 空间角色，授权时必须绑定具体 Namespace
	SCOPE_NAMESPACE = "namespace"

	LabelBuiltin = "builtin"
)

// BuiltinRoleSpec 内置角色定义（启动时 Ensure）。
type BuiltinRoleSpec struct {
	Name        string
	DisplayName string
	Description string
	Scope       string
}

// BuiltinRoles 返回平台内置角色清单。
func BuiltinRoles() []BuiltinRoleSpec {
	return []BuiltinRoleSpec{
		{
			Name:        ROLE_ADMIN,
			DisplayName: "系统管理员",
			Description: "全局超级管理员，可管理用户、角色、策略与全部空间",
			Scope:       SCOPE_GLOBAL,
		},
		{
			Name:        ROLE_USER,
			DisplayName: "普通用户",
			Description: "全局基础身份：个人中心（资料/令牌/申请）；不含任何空间业务能力，需加入空间并绑定空间角色",
			Scope:       SCOPE_GLOBAL,
		},
		{
			Name:        ROLE_GUEST,
			DisplayName: "访客",
			Description: "全局最小身份：仅查看我的权限并可提交申请；无空间业务能力",
			Scope:       SCOPE_GLOBAL,
		},
		{
			Name:        ROLE_PLATFORM_OPS,
			DisplayName: "平台运维",
			Description: "全局平台运维（Platform Ops）：环境/设施/资源目录/Agent/系统配置，不绑定单一业务空间",
			Scope:       SCOPE_GLOBAL,
		},
		{
			Name:        ROLE_MEMBER,
			DisplayName: "空间成员",
			Description: "空间内基础成员：只读浏览本空间交付/运维资源；加入空间时的默认角色",
			Scope:       SCOPE_NAMESPACE,
		},
		{
			Name:        ROLE_NS_ADMIN,
			DisplayName: "空间管理员",
			Description: "空间治理委托：管理成员、审批权限申请、管理服务账号；不能转让负责人或删除空间",
			Scope:       SCOPE_NAMESPACE,
		},
		{
			Name:        ROLE_BIZ_DEV,
			DisplayName: "业务开发",
			Description: "空间内业务开发：应用/流水线开发与调试",
			Scope:       SCOPE_NAMESPACE,
		},
		{
			Name:        ROLE_BIZ_OPS,
			DisplayName: "业务运维",
			Description: "空间内业务运维：本空间发布、运行与日常运维（亦可叠加空间管理员做治理）",
			Scope:       SCOPE_NAMESPACE,
		},
		{
			Name:        ROLE_BIZ_TEST,
			DisplayName: "业务测试",
			Description: "空间内业务测试：测试环境验证与质量相关操作",
			Scope:       SCOPE_NAMESPACE,
		},
		{
			Name:        ROLE_AI_READER,
			DisplayName: "AI 只读",
			Description: "L0 推荐。MCP / OpenAPI 拉流水线、发布、门禁等只读语境；模型在 Cursor / Copilot / Codex 等客户端。勿绑给人类日常账号。",
			Scope:       SCOPE_NAMESPACE,
		},
		{
			Name:        ROLE_AI_KNOWLEDGE_WRITER,
			DisplayName: "AI 知识写手",
			Description: "L1。在只读基础上可写运维知识；无 Secret、无跑批（内置包含 ai_reader 能力）。",
			Scope:       SCOPE_NAMESPACE,
		},
		{
			Name:        ROLE_AI_DEV_DEFINER,
			DisplayName: "AI 研发定义",
			Description: "L2。应用 / 流水线 / Job 定义写；不含跑批与 Secret。",
			Scope:       SCOPE_NAMESPACE,
		},
		{
			Name:        ROLE_AI_DEV_RUNNER,
			DisplayName: "AI 研发可跑",
			Description: "L2r。定义写 + 触发跑批；仍无 Secret。高危写 API 仍可能走执行审批。",
			Scope:       SCOPE_NAMESPACE,
		},
		{
			Name:        ROLE_AI_TESTER,
			DisplayName: "AI 测试助手",
			Description: "Lt。测试向：流水线/任务/制品只读 + 可触发跑批核验；无 Secret、无发布/流量写、无 chat。",
			Scope:       SCOPE_NAMESPACE,
		},
		{
			Name:        ROLE_AI_OPS,
			DisplayName: "AI 运维助手",
			Description: "L3 高危。发布/部署/实例/网关/流量写子集；无 Secret、无自管 SA、无成员治理、无 chat。项目方自担。",
			Scope:       SCOPE_NAMESPACE,
		},
		{
			Name:        ROLE_AI_DEBUG,
			DisplayName: "AI Debug",
			Description: "Ld 平台 Debug。仅系统管理员可绑定。CI+CD 写包全开（仍无 Secret / 自管 SA / chat）；未标 OpenAPI 的非硬禁路由在 Debug 模式下可调；环境/设施目录只读运行时注入。",
			Scope:       SCOPE_NAMESPACE,
		},
	}
}

// IsBuiltinRoleName 是否为内置角色标识。
func IsBuiltinRoleName(name string) bool {
	switch name {
	case ROLE_ADMIN, ROLE_USER, ROLE_GUEST, ROLE_PLATFORM_OPS,
		ROLE_MEMBER, ROLE_NS_ADMIN, ROLE_BIZ_DEV, ROLE_BIZ_OPS, ROLE_BIZ_TEST,
		ROLE_AI_READER, ROLE_AI_KNOWLEDGE_WRITER, ROLE_AI_DEV_DEFINER, ROLE_AI_DEV_RUNNER,
		ROLE_AI_TESTER, ROLE_AI_OPS, ROLE_AI_DEBUG:
		return true
	default:
		return false
	}
}

// NamespaceRoleSortKey 空间角色展示序：成员 → 管理员 → 开发/运维/测试 → AI → 其它。
func NamespaceRoleSortKey(name string) int {
	switch name {
	case ROLE_MEMBER:
		return 10
	case ROLE_NS_ADMIN:
		return 20
	case ROLE_BIZ_DEV:
		return 30
	case ROLE_BIZ_OPS:
		return 40
	case ROLE_BIZ_TEST:
		return 50
	case ROLE_AI_READER:
		return 60
	case ROLE_AI_KNOWLEDGE_WRITER:
		return 61
	case ROLE_AI_DEV_DEFINER:
		return 62
	case ROLE_AI_DEV_RUNNER:
		return 63
	case ROLE_AI_TESTER:
		return 64
	case ROLE_AI_OPS:
		return 65
	case ROLE_AI_DEBUG:
		return 66
	default:
		return 100
	}
}

// IsAPIAccessMarker 是否为「对 API Token 开放」路由标记（非用户授权角色）。
func IsAPIAccessMarker(name string) bool {
	return name == ROLE_API
}
