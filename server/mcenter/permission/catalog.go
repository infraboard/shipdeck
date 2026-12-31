package permission

import (
	"strings"

	"github.com/infraboard/shipdeck/server/mcenter/role"
)

// Spec 能力点定义（启动 Ensure）。
type Spec struct {
	Code        string
	Domain      string
	Resource    string
	Action      string
	AccessMode  string
	Scope       string
	DisplayName string
	Description string
	Sensitive   bool
	// AgentRisk 授权提醒级：low|medium|high（空=按 access_mode/sensitive 推断）
	AgentRisk string
	// ApplyRole 缺权引导时推荐申请的角色 name（空=不引导预填）
	ApplyRole string
	// ApplyReason 申请单理由预填（空则用「需要」+ DisplayName）
	ApplyReason string
}

func spec(code, domain, resource, action, mode, scope, name string, sensitive bool) Spec {
	return Spec{
		Code: code, Domain: domain, Resource: resource, Action: action,
		AccessMode: mode, Scope: scope, DisplayName: name, Sensitive: sensitive,
	}
}

func withApply(s Spec, applyRole, reason string) Spec {
	s.ApplyRole = applyRole
	s.ApplyReason = reason
	return s
}

func withDesc(s Spec, desc string) Spec {
	s.Description = desc
	return s
}

func withAgentRisk(s Spec, risk string) Spec {
	s.AgentRisk = risk
	return s
}

// ResolveAgentRisk 返回有效风险级（显式优先，否则推断）。
func ResolveAgentRisk(s Spec) string {
	if s.AgentRisk != "" {
		return s.AgentRisk
	}
	if s.Sensitive || s.Code == PermAll {
		return "high"
	}
	switch {
	case strings.Contains(s.Code, "traffic"),
		strings.Contains(s.Code, "gateway"),
		s.Code == PermMdeployReleaseWrite,
		s.Code == PermMdeployInstanceOpsExecute,
		strings.Contains(s.Code, "secret"):
		return "high"
	case s.AccessMode == ACCESS_WRITE || s.Action == "manage" || s.Action == "run" || s.Action == "execute" || s.Action == "write":
		return "medium"
	default:
		return "low"
	}
}

// BuiltinPermissions 平台能力目录。
func BuiltinPermissions() []Spec {
	g, n := SCOPE_GLOBAL, SCOPE_NAMESPACE
	r, w := ACCESS_READ, ACCESS_WRITE
	return []Spec{
		spec(PermAll, "*", "*", "*", w, g, "全部权限", true),

		withApply(spec(PermMcenterRoleManage, "mcenter", "role", "manage", w, g, "角色管理", true), role.ROLE_ADMIN, "需要角色管理能力"),
		withApply(spec(PermMcenterPolicyManage, "mcenter", "policy", "manage", w, g, "全局策略管理", true), role.ROLE_ADMIN, "需要授权策略管理能力"),
		withApply(spec(PermMcenterUserManage, "mcenter", "user", "manage", w, g, "用户管理", true), role.ROLE_ADMIN, "需要用户管理能力"),
		withApply(spec(PermMcenterNamespaceManage, "mcenter", "namespace", "manage", w, g, "空间管理", false), role.ROLE_ADMIN, "需要管理项目空间"),
		withApply(spec(PermMcenterNamespaceMemberManage, "mcenter", "namespace", "member_manage", w, n, "空间成员管理", false), role.ROLE_NS_ADMIN, "需要空间管理员委托治理成员"),
		withApply(spec(PermMcenterServiceAccountManage, "mcenter", "service_account", "manage", w, n, "服务账号管理", false), role.ROLE_NS_ADMIN, "需要管理本空间服务账号"),
		spec(PermMcenterEndpointRead, "mcenter", "endpoint", "read", r, g, "查看 API 目录", false),
		spec(PermMcenterPermissionRead, "mcenter", "permission", "read", r, g, "查看能力目录", false),
		spec(PermMcenterProfileRead, "mcenter", "profile", "read", r, g, "查看个人资料", false),
		spec(PermMcenterProfileWrite, "mcenter", "profile", "write", w, g, "修改个人资料", false),
		spec(PermMcenterTokenCredentialManage, "mcenter", "token_credential", "manage", w, g, "管理个人凭证", false),
		spec(PermMcenterSysconfigManage, "mcenter", "sysconfig", "manage", w, g, "系统配置", true),
		spec(PermMcenterFavoriteManage, "mcenter", "favorite", "manage", w, g, "管理收藏", false),
		withApply(spec(PermMcenterAccessRequestCreate, "mcenter", "access_request", "create", w, g, "申请权限", false), role.ROLE_MEMBER, "需要提交权限申请"),
		withApply(spec(PermMcenterAccessRequestReview, "mcenter", "access_request", "review", w, n, "审批权限申请", false), role.ROLE_NS_ADMIN, "需要审批本空间权限申请"),

		spec(PermUISettingsView, "ui", "settings", "view", r, g, "设置菜单", false),
		spec(PermUIAuthzMe, "ui", "authz", "me", r, g, "查看我的权限", false),

		withDesc(spec(PermFlowPipelineRead, "flow", "pipeline", "read", r, n, "查看流水线", false),
			"读取本空间流水线定义与运行状态；适合 CI 查询构建结果。"),
		withApply(withDesc(spec(PermFlowPipelineRun, "flow", "pipeline", "run", w, n, "运行流水线", false),
			"触发流水线运行（写操作）；CI 自动触发构建时需要。"), role.ROLE_BIZ_DEV, "需要流水线运行能力"),
		withApply(withDesc(spec(PermFlowPipelineManage, "flow", "pipeline", "manage", w, n, "管理流水线", false),
			"创建/修改/删除流水线配置。"), role.ROLE_BIZ_DEV, "需要管理流水线模板"),
		withDesc(spec(PermFlowJobRead, "flow", "job", "read", r, n, "查看 Job", false),
			"读取 Job/插件元数据。"),
		withApply(spec(PermFlowJobManage, "flow", "job", "manage", w, n, "管理 Job", false), role.ROLE_BIZ_DEV, "需要上架/管理插件"),
		withDesc(spec(PermFlowTaskRead, "flow", "task", "read", r, n, "查看任务", false),
			"读取流水线任务执行记录与状态。"),
		spec(PermFlowSecretRead, "flow", "secret", "read", r, n, "查看密钥元数据", false),
		withApply(spec(PermFlowSecretManage, "flow", "secret", "manage", w, n, "管理密钥", false), role.ROLE_BIZ_DEV, "需要管理交付密钥"),
		withApply(withDesc(spec(PermFlowSecretProvisionPlatformCI, "flow", "secret", "provision_platform_ci", w, n, "开通平台 CI 凭据", false),
			"为本空间创建托管平台 CI 引用（devops_api_token / registry）；与 secret:manage 野建引用正交，不隐含于 pipeline:run。"),
			role.ROLE_BIZ_DEV, "需要开通平台 CI 托管引用"),
		withDesc(spec(PermFlowTemplateRead, "flow", "template", "read", r, n, "查看流水线模板", false),
			"读取流水线模板列表与详情。"),
		withApply(withDesc(spec(PermFlowTemplateFork, "flow", "template", "fork", w, n, "Fork 平台模板", false),
			"将平台标准模板 Fork 到当前空间（冻结快照）；与 pipeline:run / template:manage 正交，不隐含。"),
			role.ROLE_BIZ_DEV, "需要从平台货架派生可定制模板"),
		withApply(spec(PermFlowTemplateManage, "flow", "template", "manage", w, n, "管理流水线模板", false), role.ROLE_BIZ_DEV, "需要管理流水线模板"),
		withDesc(spec(PermFlowApplicationRead, "flow", "application", "read", r, n, "查看应用", false),
			"读取应用与服务清单；制品关联查询常用。"),
		withApply(spec(PermFlowApplicationManage, "flow", "application", "manage", w, n, "管理应用", false), role.ROLE_BIZ_DEV, "需要管理应用"),
		withDesc(spec(PermFlowArtifactRead, "flow", "artifact", "read", r, n, "查看制品", false),
			"读取应用制品/版本信息；发布前校验制品时需要。"),
		withApply(spec(PermFlowArtifactManage, "flow", "artifact", "manage", w, n, "管理制品", false), role.ROLE_BIZ_DEV, "需要登记/管理制品"),
		spec(PermFlowBlueprintRead, "flow", "blueprint", "read", r, n, "查看变更蓝图", false),
		spec(PermFlowBlueprintManage, "flow", "blueprint", "manage", w, n, "管理变更蓝图", false),
		spec(PermFlowCrontabRead, "flow", "crontab", "read", r, n, "查看定时任务", false),
		withApply(spec(PermFlowCrontabManage, "flow", "crontab", "manage", w, n, "管理定时任务", false), role.ROLE_BIZ_DEV, "需要管理定时任务"),
		spec(PermFlowTriggerRead, "flow", "trigger", "read", r, n, "查看触发器", false),
		withApply(spec(PermFlowTriggerManage, "flow", "trigger", "manage", w, n, "管理触发器", false), role.ROLE_BIZ_DEV, "需要管理 Webhook 触发策略"),
		withDesc(spec(PermFlowEventRead, "flow", "event", "read", r, n, "查看事件", false),
			"读取交付事件流；审计与同步脚本可用。"),
		withDesc(spec(PermFlowTaskLogRead, "flow", "task_log", "read", r, n, "查看任务日志", false),
			"拉取任务执行日志；失败排查、CI 回传日志时需要。"),
		spec(PermFlowAgentRead, "flow", "agent", "read", r, g, "查看 Agent", false),
		withApply(spec(PermFlowAgentManage, "flow", "agent", "manage", w, g, "管理 Agent", false), role.ROLE_PLATFORM_OPS, "需要管理执行 Agent"),

		withDesc(spec(PermMdeployReleaseRead, "mdeploy", "release", "read", r, n, "查看发布", false),
			"读取发布计划/会话状态；只读同步发布进度。"),
		withApply(withDesc(spec(PermMdeployReleaseWrite, "mdeploy", "release", "write", w, n, "执行发布", false),
			"创建或推进发布会话（写操作）。"), role.ROLE_BIZ_OPS, "需要创建/推进发布会话"),
		withDesc(spec(PermMdeployDeployRead, "mdeploy", "deploy", "read", r, n, "查看部署单元", false),
			"读取部署单元、配置与实例摘要。"),
		withDesc(spec(PermMdeployArtifactExposureRead, "mdeploy", "artifact_exposure", "read", r, n, "查看制品运行时暴露面", false),
			"读取制品在环境、部署单元、运行实例上的暴露面；包含入口与实例敏感信息。"),
		withApply(withDesc(spec(PermMdeployDeployWrite, "mdeploy", "deploy", "write", w, n, "管理部署单元", false),
			"管理部署单元与快速部署等写操作。不含版本回滚。"), role.ROLE_BIZ_OPS, "需要管理部署单元与快速部署"),
		withAgentRisk(withApply(withDesc(spec(PermMdeployDeployRollback, "mdeploy", "deploy", "rollback", w, n, "回滚部署单元版本", true),
			"把部署单元回到某次已成功落地的制品与配置快照。不含在 deploy:write / release:write。"), role.ROLE_BIZ_OPS, "需要执行版本回滚"), "high"),
		spec(PermMdeployInstanceOpsRead, "mdeploy", "instance_ops", "read", r, n, "查看实例运维动作", false),
		withApply(spec(PermMdeployInstanceOpsExecute, "mdeploy", "instance_ops", "execute", w, n, "执行实例运维动作", false), role.ROLE_BIZ_OPS, "需要执行实例运维动作"),
		spec(PermMdeployGatewayRead, "mdeploy", "gateway", "read", r, n, "查看网关", false),
		withApply(spec(PermMdeployGatewayManage, "mdeploy", "gateway", "manage", w, n, "管理网关", false), role.ROLE_BIZ_OPS, "需要管理网关"),
		spec(PermMdeployTrafficRead, "mdeploy", "traffic", "read", r, n, "查看流量", false),
		spec(PermMdeployTrafficWrite, "mdeploy", "traffic", "write", w, n, "调整流量", false),
		withDesc(spec(PermMdeployDiscoveryRead, "mdeploy", "discovery", "read", r, n, "查看服务发现", false),
			"读取服务发现/注册信息。"),

		spec(PermCmdbEnvRead, "cmdb", "env", "read", r, g, "查看环境", false),
		withApply(spec(PermCmdbEnvManage, "cmdb", "env", "manage", w, g, "管理环境", false), role.ROLE_PLATFORM_OPS, "需要管理部署环境"),
		spec(PermCmdbFacilityRead, "cmdb", "facility", "read", r, g, "查看设施", false),
		withApply(spec(PermCmdbFacilityManage, "cmdb", "facility", "manage", w, g, "管理设施", false), role.ROLE_PLATFORM_OPS, "需要管理公共设施"),
		spec(PermCmdbResourceRead, "cmdb", "resource", "read", r, g, "查看资源", false),
		withApply(spec(PermCmdbResourceManage, "cmdb", "resource", "manage", w, g, "管理资源", false), role.ROLE_PLATFORM_OPS, "需要管理云资源分配"),
		spec(PermCmdbDomainRead, "cmdb", "domain", "read", r, g, "查看域名/DNS", false),
		withApply(spec(PermCmdbDomainManage, "cmdb", "domain", "manage", w, g, "管理域名/DNS", false), role.ROLE_PLATFORM_OPS, "需要纳管 Zone 与解析同步"),

		withDesc(spec(PermAiAssistantRead, "ai", "assistant", "read", r, n, "查看 AI 上下文", false),
			"组装 Context Pack / 读取 AI catalog；可供空间 API Key（外部 IDE / MCP）。"),
		withDesc(spec(PermAiAssistantChat, "ai", "assistant", "chat", w, n, "使用页内 AI 助手", false),
			"调用页内 /assistant/chat；仅用户会话，不对 API Key 开放。"),
		withDesc(spec(PermAiKnowledgeManage, "ai", "knowledge", "manage", w, n, "管理空间 Runbook", false),
			"空间知识 / Runbook 条目增删改。"),
		withDesc(spec(PermAiResourceManage, "ai", "resource", "manage", w, n, "管理空间 AI 规范覆盖", false),
			"覆盖本项目 AI 规范 / 提问手册；不能改角色基线。不对默认 AI Key 开放。"),
		withDesc(spec(PermAiQuotaManage, "ai", "quota", "manage", w, n, "管理空间 LLM 配额", false),
			"覆盖空间页内 LLM rpm/日 token/并发；不对 API Key 开放。"),
		withDesc(spec(PermAiBaselineManage, "ai", "baseline", "manage", w, g, "管理平台作业规范基线", false),
			"改角色基线正文与平台技能；不对 API Key、空间管理员开放。仅全局管理员。"),
	}
}

// BuiltinRolePermissions 内置角色 → 能力码（启动同步，锁定）。
// 方案 1：全局角色只绑 scope=global；空间角色只绑 scope=namespace（见 AUTHZ_DESIGN §4.1 / §12.2）。
func BuiltinRolePermissions() map[string][]string {
	return map[string][]string{
		role.ROLE_ADMIN: {PermAll},

		// 全局访客：仅个人面 + 可申请
		role.ROLE_GUEST: {
			PermMcenterProfileRead, PermUIAuthzMe,
			PermMcenterAccessRequestCreate,
		},

		// 全局普通用户：个人面 + 平台资产目录只读；不含空间业务（flow/mdeploy）
		role.ROLE_USER: {
			PermMcenterProfileRead, PermMcenterProfileWrite,
			PermMcenterTokenCredentialManage, PermMcenterFavoriteManage,
			PermMcenterAccessRequestCreate, PermUIAuthzMe,
			PermCmdbEnvRead, PermCmdbFacilityRead, PermCmdbResourceRead, PermCmdbDomainRead,
		},

		// 全局平台运维：仅平台面（cmdb/agent/sysconfig）
		role.ROLE_PLATFORM_OPS: {
			PermMcenterProfileRead, PermMcenterProfileWrite, PermUIAuthzMe,
			PermMcenterTokenCredentialManage, PermMcenterFavoriteManage,
			PermMcenterAccessRequestCreate,
			PermCmdbEnvRead, PermCmdbEnvManage,
			PermCmdbFacilityRead, PermCmdbFacilityManage,
			PermCmdbResourceRead, PermCmdbResourceManage,
			PermCmdbDomainRead, PermCmdbDomainManage,
			PermMcenterEndpointRead, PermMcenterPermissionRead,
			PermMcenterSysconfigManage,
			PermFlowAgentRead, PermFlowAgentManage,
			PermUISettingsView,
		},

		// 空间基础成员：本空间只读浏览（加入空间默认角色）
		role.ROLE_MEMBER: {
			PermFlowPipelineRead, PermFlowTaskRead, PermFlowTaskLogRead,
			PermFlowApplicationRead, PermFlowArtifactRead,
			PermFlowTemplateRead, PermFlowEventRead,
			PermMdeployReleaseRead, PermMdeployDeployRead, PermMdeployArtifactExposureRead, PermMdeployDiscoveryRead,
			PermAiAssistantRead, PermAiAssistantChat,
		},

		// 空间管理员：治理委托（非 Owner）；不含发布/网关写
		role.ROLE_NS_ADMIN: {
			PermFlowPipelineRead, PermFlowTaskRead, PermFlowTaskLogRead,
			PermFlowApplicationRead, PermFlowArtifactRead,
			PermFlowTemplateRead, PermFlowTemplateFork, PermFlowEventRead,
			PermFlowSecretProvisionPlatformCI,
			PermMdeployReleaseRead, PermMdeployDeployRead, PermMdeployArtifactExposureRead, PermMdeployDiscoveryRead,
			PermMdeployDeployRollback,
			PermMcenterNamespaceMemberManage, PermMcenterServiceAccountManage,
			PermMcenterAccessRequestReview,
			PermAiAssistantRead, PermAiAssistantChat, PermAiKnowledgeManage, PermAiResourceManage, PermAiQuotaManage,
		},

		role.ROLE_BIZ_DEV: {
			PermFlowPipelineRead, PermFlowPipelineRun, PermFlowPipelineManage,
			PermFlowJobRead, PermFlowJobManage, PermFlowTaskRead, PermFlowTaskLogRead,
			PermFlowSecretRead, PermFlowSecretManage, PermFlowSecretProvisionPlatformCI,
			PermFlowTemplateRead, PermFlowTemplateFork, PermFlowTemplateManage,
			PermFlowApplicationRead, PermFlowApplicationManage,
			PermFlowArtifactRead, PermFlowArtifactManage,
			PermFlowBlueprintRead, PermFlowBlueprintManage,
			PermFlowCrontabRead, PermFlowCrontabManage,
			PermFlowTriggerRead, PermFlowTriggerManage, PermFlowEventRead,
			PermMdeployDeployRead, PermMdeployArtifactExposureRead, PermMdeployReleaseRead, PermMdeployInstanceOpsRead,
			PermAiAssistantRead, PermAiAssistantChat, PermAiKnowledgeManage, PermAiResourceManage, PermAiQuotaManage,
		},

		role.ROLE_BIZ_OPS: {
			PermFlowPipelineRead, PermFlowPipelineRun, PermFlowTaskRead, PermFlowTaskLogRead,
			PermFlowSecretRead, PermFlowTemplateRead, PermFlowApplicationRead,
			PermFlowArtifactRead, PermFlowBlueprintRead, PermFlowEventRead,
			PermMdeployReleaseRead, PermMdeployReleaseWrite,
			PermMdeployDeployRead, PermMdeployArtifactExposureRead, PermMdeployDeployWrite, PermMdeployDeployRollback,
			PermMdeployInstanceOpsRead, PermMdeployInstanceOpsExecute,
			PermMdeployGatewayRead, PermMdeployGatewayManage,
			PermMdeployTrafficRead, PermMdeployTrafficWrite, PermMdeployDiscoveryRead,
			// 兼容：运维仍可管成员；专职委托请用 ns_admin
			PermMcenterNamespaceMemberManage, PermMcenterServiceAccountManage,
			PermMcenterAccessRequestReview,
			PermAiAssistantRead, PermAiAssistantChat, PermAiKnowledgeManage, PermAiResourceManage, PermAiQuotaManage,
		},

		role.ROLE_BIZ_TEST: {
			PermFlowPipelineRead, PermFlowPipelineRun, PermFlowTaskRead, PermFlowTaskLogRead,
			PermFlowJobRead, PermFlowTemplateRead, PermFlowApplicationRead,
			PermFlowArtifactRead, PermFlowBlueprintRead, PermFlowEventRead,
			PermMdeployReleaseRead, PermMdeployDeployRead, PermMdeployArtifactExposureRead, PermMdeployDiscoveryRead, PermMdeployInstanceOpsRead,
			PermAiAssistantRead, PermAiAssistantChat,
		},

		// 外部 AI/MCP：只读子集；无 secret；无 chat（模型在客户端）
		// cmdb.*:read 为全局能力，不进空间角色包（resolve_facility 需另行授权或平台运维 Key）
		role.ROLE_AI_READER: {
			PermFlowPipelineRead, PermFlowTaskRead, PermFlowTaskLogRead,
			PermFlowJobRead, PermFlowApplicationRead, PermFlowArtifactRead,
			PermFlowTemplateRead, PermFlowEventRead,
			PermMdeployReleaseRead, PermMdeployDeployRead, PermMdeployArtifactExposureRead, PermMdeployDiscoveryRead,
			PermAiAssistantRead,
		},

		// P4b：L1 知识写手
		role.ROLE_AI_KNOWLEDGE_WRITER: {
			PermFlowPipelineRead, PermFlowTaskRead, PermFlowTaskLogRead,
			PermFlowJobRead, PermFlowApplicationRead, PermFlowArtifactRead,
			PermFlowTemplateRead, PermFlowEventRead,
			PermMdeployReleaseRead, PermMdeployDeployRead, PermMdeployArtifactExposureRead, PermMdeployDiscoveryRead,
			PermAiAssistantRead, PermAiKnowledgeManage,
		},

		// P4b：L2 研发定义（无 run / 无 Secret）
		role.ROLE_AI_DEV_DEFINER: {
			PermFlowPipelineRead, PermFlowPipelineManage,
			PermFlowJobRead, PermFlowJobManage, PermFlowTaskRead, PermFlowTaskLogRead,
			PermFlowTemplateRead, PermFlowTemplateFork, PermFlowTemplateManage,
			PermFlowApplicationRead, PermFlowApplicationManage,
			PermFlowArtifactRead, PermFlowArtifactManage,
			PermFlowBlueprintRead, PermFlowBlueprintManage,
			PermFlowCrontabRead, PermFlowCrontabManage,
			PermFlowTriggerRead, PermFlowTriggerManage, PermFlowEventRead,
			PermMdeployDeployRead, PermMdeployArtifactExposureRead, PermMdeployReleaseRead, PermMdeployInstanceOpsRead,
			PermAiAssistantRead, PermAiKnowledgeManage,
		},

		// P4b：L2r 定义 + 跑批（仍无 Secret）
		role.ROLE_AI_DEV_RUNNER: {
			PermFlowPipelineRead, PermFlowPipelineRun, PermFlowPipelineManage,
			PermFlowJobRead, PermFlowJobManage, PermFlowTaskRead, PermFlowTaskLogRead,
			PermFlowTemplateRead, PermFlowTemplateFork, PermFlowTemplateManage,
			PermFlowApplicationRead, PermFlowApplicationManage,
			PermFlowArtifactRead, PermFlowArtifactManage,
			PermFlowBlueprintRead, PermFlowBlueprintManage,
			PermFlowCrontabRead, PermFlowCrontabManage,
			PermFlowTriggerRead, PermFlowTriggerManage, PermFlowEventRead,
			PermMdeployDeployRead, PermMdeployArtifactExposureRead, PermMdeployReleaseRead, PermMdeployInstanceOpsRead,
			PermAiAssistantRead, PermAiKnowledgeManage,
		},

		// Lt：测试助手（对标 biz_test 去硬禁：无 chat / Secret；可跑批核验，无发布写）
		role.ROLE_AI_TESTER: {
			PermFlowPipelineRead, PermFlowPipelineRun, PermFlowTaskRead, PermFlowTaskLogRead,
			PermFlowJobRead, PermFlowTemplateRead, PermFlowApplicationRead,
			PermFlowArtifactRead, PermFlowBlueprintRead, PermFlowEventRead,
			PermMdeployReleaseRead, PermMdeployDeployRead, PermMdeployArtifactExposureRead, PermMdeployDiscoveryRead, PermMdeployInstanceOpsRead,
			PermAiAssistantRead,
		},

		// L3：运维助手（对标 biz_ops 去硬禁：无 Secret / SA / 成员治理 / chat；含发布与流量写）
		role.ROLE_AI_OPS: {
			PermFlowPipelineRead, PermFlowPipelineRun, PermFlowTaskRead, PermFlowTaskLogRead,
			PermFlowTemplateRead, PermFlowApplicationRead,
			PermFlowArtifactRead, PermFlowBlueprintRead, PermFlowEventRead,
			PermMdeployReleaseRead, PermMdeployReleaseWrite,
			PermMdeployDeployRead, PermMdeployArtifactExposureRead, PermMdeployDeployWrite, PermMdeployDeployRollback,
			PermMdeployInstanceOpsRead, PermMdeployInstanceOpsExecute,
			PermMdeployGatewayRead, PermMdeployGatewayManage,
			PermMdeployTrafficRead, PermMdeployTrafficWrite, PermMdeployDiscoveryRead,
			PermAiAssistantRead, PermAiKnowledgeManage,
		},

		// Ld：平台 Debug（L2r ∪ L3；cmdb.*:read 见 AgentDebugExtraPerms 运行时注入，不进本包）
		role.ROLE_AI_DEBUG: {
			PermFlowPipelineRead, PermFlowPipelineRun, PermFlowPipelineManage,
			PermFlowJobRead, PermFlowJobManage, PermFlowTaskRead, PermFlowTaskLogRead,
			PermFlowTemplateRead, PermFlowTemplateFork, PermFlowTemplateManage,
			PermFlowApplicationRead, PermFlowApplicationManage,
			PermFlowArtifactRead, PermFlowArtifactManage,
			PermFlowBlueprintRead, PermFlowBlueprintManage,
			PermFlowCrontabRead, PermFlowCrontabManage,
			PermFlowTriggerRead, PermFlowTriggerManage, PermFlowEventRead,
			PermMdeployReleaseRead, PermMdeployReleaseWrite,
			PermMdeployDeployRead, PermMdeployArtifactExposureRead, PermMdeployDeployWrite, PermMdeployDeployRollback,
			PermMdeployInstanceOpsRead, PermMdeployInstanceOpsExecute,
			PermMdeployGatewayRead, PermMdeployGatewayManage,
			PermMdeployTrafficRead, PermMdeployTrafficWrite, PermMdeployDiscoveryRead,
			PermAiAssistantRead, PermAiKnowledgeManage,
		},
	}
}
