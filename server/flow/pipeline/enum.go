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
