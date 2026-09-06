package task

import "strings"

// ON_FAILURE_POLICY 步骤失败后的传播策略（Job 默认，节点可覆盖）。
type ON_FAILURE_POLICY string

func (p ON_FAILURE_POLICY) String() string { return string(p) }

const (
	ON_FAILURE_BLOCK    ON_FAILURE_POLICY = "block"
	ON_FAILURE_CONTINUE ON_FAILURE_POLICY = "continue"
	ON_FAILURE_PAUSE    ON_FAILURE_POLICY = "pause"
)

// NormalizeOnFailurePolicy 归一化；未知回落 block。
func NormalizeOnFailurePolicy(p ON_FAILURE_POLICY) ON_FAILURE_POLICY {
	switch ON_FAILURE_POLICY(strings.ToLower(strings.TrimSpace(string(p)))) {
	case ON_FAILURE_CONTINUE:
		return ON_FAILURE_CONTINUE
	case ON_FAILURE_PAUSE:
		return ON_FAILURE_PAUSE
	default:
		return ON_FAILURE_BLOCK
	}
}

// EffectiveOnFailurePolicy 节点策略优先；空则看 IgnoreError 兼容；再默认 block。
func (t *Task) EffectiveOnFailurePolicy() ON_FAILURE_POLICY {
	if t == nil {
		return ON_FAILURE_BLOCK
	}
	if p := strings.TrimSpace(string(t.OnFailurePolicy)); p != "" {
		return NormalizeOnFailurePolicy(ON_FAILURE_POLICY(p))
	}
	if t.IgnoreError != nil && *t.IgnoreError {
		return ON_FAILURE_CONTINUE
	}
	return ON_FAILURE_BLOCK
}

// ShouldContinueOnFailure 等同历史 ignore_error。
func (t *Task) ShouldContinueOnFailure() bool {
	return t.EffectiveOnFailurePolicy() == ON_FAILURE_CONTINUE
}

// ShouldPauseOnFailure 失败后进入待审核。
func (t *Task) ShouldPauseOnFailure() bool {
	return t.EffectiveOnFailurePolicy() == ON_FAILURE_PAUSE
}
