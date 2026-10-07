package deploycontrol

// SCOPE_TYPE 策略 / 窗口作用域
type SCOPE_TYPE string

func (s SCOPE_TYPE) String() string { return string(s) }

const (
	SCOPE_ENVIRONMENT SCOPE_TYPE = "environment"
	SCOPE_ENV_TYPE    SCOPE_TYPE = "env_type"
	SCOPE_NAMESPACE   SCOPE_TYPE = "namespace"
	SCOPE_GLOBAL      SCOPE_TYPE = "global"
)

// DIRECT_DEPLOY 是否允许单元页直发
type DIRECT_DEPLOY string

func (d DIRECT_DEPLOY) String() string { return string(d) }

const (
	DIRECT_DEPLOY_ALLOW DIRECT_DEPLOY = "allow"
	DIRECT_DEPLOY_DENY  DIRECT_DEPLOY = "deny"
)

// WINDOW_KIND 窗口类型
type WINDOW_KIND string

func (k WINDOW_KIND) String() string { return string(k) }

const (
	WINDOW_KIND_DENY  WINDOW_KIND = "deny"
	WINDOW_KIND_ALLOW WINDOW_KIND = "allow"
)

// DEPLOY_SOURCE 部署来源
type DEPLOY_SOURCE string

func (s DEPLOY_SOURCE) String() string { return string(s) }

const (
	DEPLOY_SOURCE_DIRECT    DEPLOY_SOURCE = "direct"
	DEPLOY_SOURCE_BLUEPRINT DEPLOY_SOURCE = "blueprint"
	// DEPLOY_SOURCE_SYSTEM_COMPONENT 平台**系统组件安装**触发的部署 ✓。
	//
	// 为什么必须是独立来源（真实缺口 ✓）：系统组件是**平台自身基础设施** ✓，
	// 不是业务应用发布 ✗ ⇒ 不应受"该环境禁止应用直发"的策略约束 ✗。
	// 此前组件安装未设置来源 ⇒ 被当成 direct ⇒ 在 deny 环境**装不上任何组件** ✗
	//（真实踩到：安装集群内 agent 时被 DIRECT_DEPLOY_DENIED 挡住 ✓）。
	DEPLOY_SOURCE_SYSTEM_COMPONENT    DEPLOY_SOURCE = "system_component"
	DEPLOY_SOURCE_APPLICATION_RELEASE DEPLOY_SOURCE = "application_release"
	DEPLOY_SOURCE_BREAKGLASS          DEPLOY_SOURCE = "breakglass"
	// DEPLOY_SOURCE_OPERATE 维护动作（扩缩 / 重启 / 停止）：只过窗口，不过直发与配置门禁
	DEPLOY_SOURCE_OPERATE DEPLOY_SOURCE = "operate"
	// DEPLOY_SOURCE_ROLLBACK 版本回滚：只过窗口，不过直发与配置门禁
	DEPLOY_SOURCE_ROLLBACK DEPLOY_SOURCE = "rollback"
)

func (s DEPLOY_SOURCE) SkipDeployPolicyGates() bool {
	return s == DEPLOY_SOURCE_OPERATE || s == DEPLOY_SOURCE_ROLLBACK
}

// EVALUATE_CODE 拦截码
type EVALUATE_CODE string

func (c EVALUATE_CODE) String() string { return string(c) }

const (
	CODE_WINDOW_DENIED              EVALUATE_CODE = "WINDOW_DENIED"
	CODE_OUTSIDE_CHANGE_WINDOW      EVALUATE_CODE = "OUTSIDE_CHANGE_WINDOW"
	CODE_STRATEGY_NOT_ALLOWED       EVALUATE_CODE = "STRATEGY_NOT_ALLOWED"
	CODE_CONFIG_NOT_PUBLISHED       EVALUATE_CODE = "CONFIG_NOT_PUBLISHED"
	CODE_DIRECT_DEPLOY_DENIED       EVALUATE_CODE = "DIRECT_DEPLOY_DENIED"
	CODE_BREAKGLASS_DISABLED        EVALUATE_CODE = "BREAKGLASS_DISABLED"
	CODE_BREAKGLASS_REASON_REQUIRED EVALUATE_CODE = "BREAKGLASS_REASON_REQUIRED"
)

// 审计事件常量
const (
	EventTypeBreakglass = "deploy_control.breakglass"
	ResourceKindControl = "deploy_control"
	DefaultTimezone     = "Asia/Shanghai"

	BreakglassMetaReviewedAt = "breakglass_reviewed_at"
	BreakglassMetaReviewedBy = "breakglass_reviewed_by"
	BreakglassMetaReviewNote = "breakglass_review_note"
)
