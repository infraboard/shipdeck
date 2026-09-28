package pipeline

import "strings"

// STATUS 流水线运行状态。
type STATUS string

func (s STATUS) String() string { return string(s) }

func (s STATUS) IsComplete() bool {
	return s == STATUS_SUCCESS || s == STATUS_FAILED || s == STATUS_CANCELED
}

const (
	STATUS_PENDDING STATUS = "pending"
	STATUS_RUNNING  STATUS = "running"
	STATUS_SUCCESS  STATUS = "success"
	STATUS_FAILED   STATUS = "failed"
	STATUS_CANCELED STATUS = "canceled"
)

// TRIGGER_SOURCE 流水线运行触发来源。
type TRIGGER_SOURCE string

func (s TRIGGER_SOURCE) String() string { return string(s) }

const (
	TRIGGER_SOURCE_MANUAL    TRIGGER_SOURCE = "manual"
	TRIGGER_SOURCE_CRON      TRIGGER_SOURCE = "cron"
	TRIGGER_SOURCE_WEBHOOK   TRIGGER_SOURCE = "webhook"
	TRIGGER_SOURCE_DEPLOY    TRIGGER_SOURCE = "deploy"
	TRIGGER_SOURCE_BLUEPRINT TRIGGER_SOURCE = "blueprint"
	TRIGGER_SOURCE_API       TRIGGER_SOURCE = "api"
)

// NormalizeTriggerSource 归一化触发来源，未知值回落 manual。
func NormalizeTriggerSource(s TRIGGER_SOURCE) TRIGGER_SOURCE {
	switch s {
	case TRIGGER_SOURCE_CRON, TRIGGER_SOURCE_WEBHOOK, TRIGGER_SOURCE_DEPLOY,
		TRIGGER_SOURCE_BLUEPRINT, TRIGGER_SOURCE_API:
		return s
	default:
		return TRIGGER_SOURCE_MANUAL
	}
}

// WORKSPACE_AFFINITY Pipeline / Step 共享目录亲和策略（见 WORKSPACE_AFFINITY_DESIGN.md）。
type WORKSPACE_AFFINITY string

func (s WORKSPACE_AFFINITY) String() string { return string(s) }

const (
	WORKSPACE_AFFINITY_NONE     WORKSPACE_AFFINITY = "none"
	WORKSPACE_AFFINITY_PIPELINE WORKSPACE_AFFINITY = "pipeline"
	// same_as:<node> 为自由字符串前缀，不单列为常量。
	WorkspaceAffinitySameAsPrefix = "same_as:"
)

// NormalizeWorkspaceAffinity 归一化运行级亲和；空/未知 → none。
// Step 级允许 same_as:<node>，请用 NormalizeStepWorkspaceAffinity。
func NormalizeWorkspaceAffinity(s WORKSPACE_AFFINITY) WORKSPACE_AFFINITY {
	switch WORKSPACE_AFFINITY(strings.TrimSpace(string(s))) {
	case WORKSPACE_AFFINITY_PIPELINE:
		return WORKSPACE_AFFINITY_PIPELINE
	default:
		return WORKSPACE_AFFINITY_NONE
	}
}

// NormalizeStepWorkspaceAffinity 归一化步骤亲和：none|pipeline|same_as:X|空。
func NormalizeStepWorkspaceAffinity(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	lower := strings.ToLower(s)
	switch lower {
	case string(WORKSPACE_AFFINITY_NONE), string(WORKSPACE_AFFINITY_PIPELINE):
		return lower
	}
	if strings.HasPrefix(lower, WorkspaceAffinitySameAsPrefix) {
		node := strings.TrimSpace(s[len(WorkspaceAffinitySameAsPrefix):])
		if node == "" {
			return string(WORKSPACE_AFFINITY_NONE)
		}
		return WorkspaceAffinitySameAsPrefix + node
	}
	return s
}

// WORKSPACE_GC Pipeline SharedDir 回收策略（Phase 2 执行；Phase 1 仅落库）。
type WORKSPACE_GC string

func (s WORKSPACE_GC) String() string { return string(s) }

const (
	WORKSPACE_GC_ON_SUCCESS  WORKSPACE_GC = "on_success"
	WORKSPACE_GC_ON_TERMINAL WORKSPACE_GC = "on_terminal"
	WORKSPACE_GC_RETAIN      WORKSPACE_GC = "retain"
)

// NormalizeWorkspaceGC 归一化 GC 策略；空/未知 → on_success。
func NormalizeWorkspaceGC(s WORKSPACE_GC) WORKSPACE_GC {
	switch WORKSPACE_GC(strings.TrimSpace(string(s))) {
	case WORKSPACE_GC_ON_TERMINAL:
		return WORKSPACE_GC_ON_TERMINAL
	case WORKSPACE_GC_RETAIN:
		return WORKSPACE_GC_RETAIN
	default:
		return WORKSPACE_GC_ON_SUCCESS
	}
}

// WORKSPACE_BACKEND Pipeline SharedDir 存储后端。
type WORKSPACE_BACKEND string

func (s WORKSPACE_BACKEND) String() string { return string(s) }

const (
	WORKSPACE_BACKEND_LOCAL          WORKSPACE_BACKEND = "local"
	WORKSPACE_BACKEND_OBJECT_STORAGE WORKSPACE_BACKEND = "object_storage"
)

// NormalizeWorkspaceBackend 归一化后端；空/未知 → local。
func NormalizeWorkspaceBackend(s WORKSPACE_BACKEND) WORKSPACE_BACKEND {
	switch WORKSPACE_BACKEND(strings.TrimSpace(string(s))) {
	case WORKSPACE_BACKEND_OBJECT_STORAGE:
		return WORKSPACE_BACKEND_OBJECT_STORAGE
	default:
		return WORKSPACE_BACKEND_LOCAL
	}
}

// SoftWorkspaceAffinity 外置对象存储下亲和仅为性能偏好，可降级换机。
func SoftWorkspaceAffinity(p *PipelineTask) bool {
	return p != nil && NormalizeWorkspaceBackend(p.WorkspaceBackend) == WORKSPACE_BACKEND_OBJECT_STORAGE
}

// ADMISSION_STATE 流水线准入状态（见 ADMISSION_DESIGN.md）。
type ADMISSION_STATE string

func (s ADMISSION_STATE) String() string { return string(s) }

const (
	ADMISSION_STATE_NONE          ADMISSION_STATE = "none"          // 未参与互斥（allow/无 key）或终态清空
	ADMISSION_STATE_WAITING       ADMISSION_STATE = "waiting"       // 等资源组
	ADMISSION_STATE_MATERIALIZING ADMISSION_STATE = "materializing" // 已获锁、正在落 DAG（算持锁）
	ADMISSION_STATE_ACQUIRED      ADMISSION_STATE = "acquired"      // 已获锁且步骤已落库
)

func NormalizeAdmissionState(s ADMISSION_STATE) ADMISSION_STATE {
	switch ADMISSION_STATE(strings.TrimSpace(string(s))) {
	case ADMISSION_STATE_WAITING:
		return ADMISSION_STATE_WAITING
	case ADMISSION_STATE_MATERIALIZING:
		return ADMISSION_STATE_MATERIALIZING
	case ADMISSION_STATE_ACQUIRED:
		return ADMISSION_STATE_ACQUIRED
	default:
		return ADMISSION_STATE_NONE
	}
}

// IsAdmissionHolding 是否算持锁（阻挡同 key 新获锁 / Kick 晋升）。
func IsAdmissionHolding(s ADMISSION_STATE) bool {
	switch NormalizeAdmissionState(s) {
	case ADMISSION_STATE_ACQUIRED, ADMISSION_STATE_MATERIALIZING:
		return true
	case ADMISSION_STATE_WAITING:
		return false
	default:
		// none / 空：兼容历史持锁行
		return true
	}
}

// LOCK_SCOPE 准入锁作用域。
type LOCK_SCOPE string

func (s LOCK_SCOPE) String() string { return string(s) }

const (
	LOCK_SCOPE_TEMPLATE     LOCK_SCOPE = "template"
	LOCK_SCOPE_GROUP        LOCK_SCOPE = "group"
	LOCK_SCOPE_TEMPLATE_APP LOCK_SCOPE = "template_app"
)

func NormalizeLockScope(s LOCK_SCOPE) LOCK_SCOPE {
	switch LOCK_SCOPE(strings.TrimSpace(string(s))) {
	case LOCK_SCOPE_GROUP:
		return LOCK_SCOPE_GROUP
	case LOCK_SCOPE_TEMPLATE_APP:
		return LOCK_SCOPE_TEMPLATE_APP
	default:
		return LOCK_SCOPE_TEMPLATE
	}
}

// OVERLAP_POLICY 撞锁策略。
type OVERLAP_POLICY string

func (s OVERLAP_POLICY) String() string { return string(s) }

const (
	OVERLAP_FORBID  OVERLAP_POLICY = "forbid"
	OVERLAP_QUEUE   OVERLAP_POLICY = "queue"
	OVERLAP_ALLOW   OVERLAP_POLICY = "allow"
	OVERLAP_REPLACE OVERLAP_POLICY = "replace"
)

func NormalizeOverlapPolicy(s OVERLAP_POLICY) OVERLAP_POLICY {
	switch OVERLAP_POLICY(strings.TrimSpace(string(s))) {
	case OVERLAP_QUEUE:
		return OVERLAP_QUEUE
	case OVERLAP_ALLOW:
		return OVERLAP_ALLOW
	case OVERLAP_REPLACE:
		return OVERLAP_REPLACE
	default:
		return OVERLAP_FORBID
	}
}

// COALESCE_POLICY 准入等待合并策略。
type COALESCE_POLICY string

func (s COALESCE_POLICY) String() string { return string(s) }

const (
	COALESCE_NONE             COALESCE_POLICY = "none"
	COALESCE_SAME_FINGERPRINT COALESCE_POLICY = "same_fingerprint"
	COALESCE_KEEP_LATEST      COALESCE_POLICY = "keep_latest"
)

func NormalizeCoalescePolicy(s COALESCE_POLICY) COALESCE_POLICY {
	switch COALESCE_POLICY(strings.TrimSpace(string(s))) {
	case COALESCE_SAME_FINGERPRINT:
		return COALESCE_SAME_FINGERPRINT
	case COALESCE_KEEP_LATEST:
		return COALESCE_KEEP_LATEST
	default:
		return COALESCE_NONE
	}
}

// 稳定错误码（文案前缀，便于触发侧/观测识别）。
const (
	CodeAdmissionBusy        = "ADMISSION_BUSY"
	CodeAdmissionQueueFull   = "ADMISSION_QUEUE_FULL"
	CodeAdmissionWaitTimeout = "ADMISSION_WAIT_TIMEOUT"
	CodeAdmissionCoalesced   = "ADMISSION_COALESCED"
	CodeAdmissionReplaced    = "ADMISSION_REPLACED"
	CodeAdmissionEmptyDAG    = "ADMISSION_EMPTY_DAG"
)
