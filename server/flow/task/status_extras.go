package task

import "strings"

// durableStatusExtraKeys Agent 回写时必须保留的平台配置/观测键（Job 物化 + 跨轮次）。
var durableStatusExtraKeys = []string{
	StatusExtraRetryCount,
	StatusExtraMaxRetry,
	StatusExtraAttempt,
	StatusExtraWakeAfterSec,
	StatusExtraAuditTimeout,
	StatusExtraMaxWaitSec,
	StatusExtraCallbackToken,
	StatusExtraOnWaitTimeout,
	StatusExtraLogMode,
	StatusExtraStateArtifact,
	StatusExtraFirstWaitingAt,
	StatusExtraEscalationAt,
	StatusExtraEscalationKind,
	StatusExtraEscalationMsg,
	StatusExtraPhase,
	StatusExtraProgress,
	StatusExtraDispatchTrace,
}

func isDurableStatusExtra(key string) bool {
	for _, k := range durableStatusExtraKeys {
		if k == key {
			return true
		}
	}
	return false
}

func cloneStringMap(in map[string]string) map[string]string {
	if len(in) == 0 {
		return nil
	}
	out := make(map[string]string, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

// MergeDurableStatusExtras 将 prev 中的 durable 键并入当前 StatusExtras；
// reported 非空值覆盖同名键（允许本轮显式更新）。
func (t *Task) MergeDurableStatusExtras(prev map[string]string) {
	if t == nil {
		return
	}
	t.InitEmbeddedFields()
	merged := make(map[string]string)
	for k, v := range prev {
		if isDurableStatusExtra(k) && strings.TrimSpace(v) != "" {
			merged[k] = v
		}
	}
	for k, v := range t.StatusExtras {
		if strings.TrimSpace(v) == "" {
			continue
		}
		if k == StatusExtraDispatchTrace {
			merged[k] = MergeDispatchTraceJSON(merged[k], v)
			continue
		}
		merged[k] = v
	}
	t.StatusExtras = merged
}

// ApplyReportedTaskStatus 应用 Agent/系统上报的 TaskStatus，保留 durable extras / task_state / callback_token。
func (t *Task) ApplyReportedTaskStatus(reported TaskStatus) {
	if t == nil {
		return
	}
	prevExtras := cloneStringMap(t.StatusExtras)
	prevState := t.TaskState
	prevToken := strings.TrimSpace(t.CallbackToken)
	t.TaskStatus = reported
	t.InitEmbeddedFields()
	t.MergeDurableStatusExtras(prevExtras)
	if len(prevState) > 0 && len(t.TaskState) == 0 {
		t.TaskState = prevState
	} else if len(prevState) > 0 {
		// reported 可能带空 map；合并：先 prev 再本轮 output（MarkWaiting 会再 Merge）
		base := cloneStringMap(prevState)
		for k, v := range t.TaskState {
			base[k] = v
		}
		t.TaskState = base
	}
	if prevToken != "" && strings.TrimSpace(t.CallbackToken) == "" {
		t.CallbackToken = prevToken
	}
	if tok := strings.TrimSpace(t.StatusExtras[StatusExtraCallbackToken]); tok != "" && t.CallbackToken == "" {
		t.CallbackToken = tok
	}
	if t.CallbackToken != "" {
		t.StatusExtras[StatusExtraCallbackToken] = t.CallbackToken
	}
}
