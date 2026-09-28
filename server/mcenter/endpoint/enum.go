package endpoint

type ACCESS_MODE uint8

const (
	ACCESS_MODE_READ = iota
	ACCESS_MODE_READ_WRITE
)

const (
	META_REQUIRED_AUTH_KEY      = "required_auth"
	META_REQUIRED_CODE_KEY      = "required_code"
	META_REQUIRED_PERM_KEY      = "required_perm"
	META_REQUIRED_ROLE_KEY      = "required_role"
	META_REQUIRED_AUDIT_KEY     = "required_audit"
	META_REQUIRED_NAMESPACE_KEY = "required_namespace"
	META_RESOURCE_KEY           = "resource"
	META_ACTION_KEY             = "action"
	// META_PERM_KEY 能力码（string），如 mcenter.role:manage
	META_PERM_KEY = "perm"
	// META_OPEN_TO_API_KEY 是否对 API Key 开放
	META_OPEN_TO_API_KEY = "open_to_api_key"
	// META_REQUIRED_APPROVAL_KEY 调用须执行审批（pending → 人批 → 执行）
	META_REQUIRED_APPROVAL_KEY = "required_approval"
	// META_APPROVAL_ACTIONS_KEY 同一路由按 JSON action 子集拦截（逗号分隔）
	META_APPROVAL_ACTIONS_KEY = "approval_actions"
)
