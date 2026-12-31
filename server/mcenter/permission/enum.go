package permission

const (
	// SCOPE_GLOBAL 全局能力
	SCOPE_GLOBAL = "global"
	// SCOPE_NAMESPACE 空间能力
	SCOPE_NAMESPACE = "namespace"

	ACCESS_READ  = "read"
	ACCESS_WRITE = "write"

	// PermAll 超管通配（仅内置 admin）
	PermAll = "*"
)

// 能力码（与 AUTHZ_DESIGN 对齐，可持续扩展）
const (
	PermMcenterRoleManage            = "mcenter.role:manage"
	PermMcenterPolicyManage          = "mcenter.policy:manage"
	PermMcenterUserManage            = "mcenter.user:manage"
	PermMcenterNamespaceManage       = "mcenter.namespace:manage"
	PermMcenterNamespaceMemberManage = "mcenter.namespace:member_manage"
	PermMcenterServiceAccountManage  = "mcenter.service_account:manage"
	PermMcenterEndpointRead          = "mcenter.endpoint:read"
	PermMcenterPermissionRead        = "mcenter.permission:read"
	PermMcenterProfileRead           = "mcenter.profile:read"
	PermMcenterProfileWrite          = "mcenter.profile:write"
	PermMcenterTokenCredentialManage = "mcenter.token_credential:manage"
	PermMcenterSysconfigManage       = "mcenter.sysconfig:manage"
	PermMcenterFavoriteManage        = "mcenter.favorite:manage"
	PermMcenterAccessRequestCreate   = "mcenter.access_request:create"
	PermMcenterAccessRequestReview   = "mcenter.access_request:review"

	PermUISettingsView = "ui.settings:view"
	PermUIAuthzMe      = "ui.authz:me"

	PermFlowPipelineRead   = "flow.pipeline:read"
	PermFlowPipelineRun    = "flow.pipeline:run"
	PermFlowPipelineManage = "flow.pipeline:manage"
	PermFlowJobRead        = "flow.job:read"
	PermFlowJobManage      = "flow.job:manage"
	PermFlowTaskRead       = "flow.task:read"
	PermFlowSecretRead     = "flow.secret:read"
	PermFlowSecretManage   = "flow.secret:manage"
	// PermFlowSecretProvisionPlatformCI 开通托管平台 CI 引用（与 manage/run 正交）
	PermFlowSecretProvisionPlatformCI = "flow.secret:provision_platform_ci"
	PermFlowTemplateRead              = "flow.template:read"
	// PermFlowTemplateFork 从平台货架 Fork 到当前空间（与 run/read/manage 正交，不隐含）
	PermFlowTemplateFork      = "flow.template:fork"
	PermFlowTemplateManage    = "flow.template:manage"
	PermFlowApplicationRead   = "flow.application:read"
	PermFlowApplicationManage = "flow.application:manage"
	PermFlowArtifactRead      = "flow.artifact:read"
	PermFlowArtifactManage    = "flow.artifact:manage"
	PermFlowBlueprintRead     = "flow.blueprint:read"
	PermFlowBlueprintManage   = "flow.blueprint:manage"
	PermFlowCrontabRead       = "flow.crontab:read"
	PermFlowCrontabManage     = "flow.crontab:manage"
	PermFlowTriggerRead       = "flow.trigger:read"
	PermFlowTriggerManage     = "flow.trigger:manage"
	PermFlowEventRead         = "flow.event:read"
	PermFlowTaskLogRead       = "flow.task_log:read"
	PermFlowAgentRead         = "flow.agent:read"
	PermFlowAgentManage       = "flow.agent:manage"

	PermMdeployReleaseRead          = "mdeploy.release:read"
	PermMdeployReleaseWrite         = "mdeploy.release:write"
	PermMdeployDeployRead           = "mdeploy.deploy:read"
	PermMdeployArtifactExposureRead = "mdeploy.artifact_exposure:read"
	PermMdeployDeployWrite          = "mdeploy.deploy:write"
	PermMdeployDeployRollback       = "mdeploy.deploy:rollback"
	PermMdeployInstanceOpsRead      = "mdeploy.instance_ops:read"
	PermMdeployInstanceOpsExecute   = "mdeploy.instance_ops:execute"
	PermMdeployGatewayRead          = "mdeploy.gateway:read"
	PermMdeployGatewayManage        = "mdeploy.gateway:manage"
	PermMdeployTrafficRead          = "mdeploy.traffic:read"
	PermMdeployTrafficWrite         = "mdeploy.traffic:write"
	PermMdeployDiscoveryRead        = "mdeploy.discovery:read"

	PermCmdbEnvRead        = "cmdb.env:read"
	PermCmdbEnvManage      = "cmdb.env:manage"
	PermCmdbFacilityRead   = "cmdb.facility:read"
	PermCmdbFacilityManage = "cmdb.facility:manage"
	PermCmdbResourceRead   = "cmdb.resource:read"
	PermCmdbResourceManage = "cmdb.resource:manage"
	PermCmdbDomainRead     = "cmdb.domain:read"
	PermCmdbDomainManage   = "cmdb.domain:manage"

	PermAiAssistantRead   = "ai.assistant:read"
	PermAiAssistantChat   = "ai.assistant:chat"
	PermAiKnowledgeManage = "ai.knowledge:manage"
	PermAiResourceManage  = "ai.resource:manage"
	PermAiQuotaManage     = "ai.quota:manage"
	PermAiBaselineManage  = "ai.baseline:manage"
)
