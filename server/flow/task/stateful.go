package task

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"strconv"
	"strings"
	"time"
)

// 平台保留退出码（插件 API，见 STATEFUL_STEP_DESIGN.md）。
const (
	ExitSuccess    = 0
	ExitFailure    = 1
	ExitRetry      = 2
	ExitDeferred   = 42
	ExitSkip       = 43
	ExitManualGate = 44
)

// Completion 平台侧对一次脚本结束的语义。
type Completion string

const (
	CompletionSuccess    Completion = "success"
	CompletionFailure    Completion = "failure"
	CompletionRetry      Completion = "retry"
	CompletionDeferred   Completion = "deferred"
	CompletionSkip       Completion = "skip"
	CompletionManualGate Completion = "manual_gate"
)

// InterpretExitCode 将退出码映射为平台 completion。
func InterpretExitCode(code int) Completion {
	switch code {
	case ExitSuccess:
		return CompletionSuccess
	case ExitRetry:
		return CompletionRetry
	case ExitDeferred:
		return CompletionDeferred
	case ExitSkip:
		return CompletionSkip
	case ExitManualGate:
		return CompletionManualGate
	default:
		return CompletionFailure
	}
}

const (
	StatusExtraWakeAfterSec   = "wake_after_sec"
	StatusExtraProgress       = "progress"
	StatusExtraPhase          = "phase"
	StatusExtraLogMode        = "log_mode"
	StatusExtraAttempt        = "attempt"
	StatusExtraWakeReason     = "wake_reason"
	StatusExtraAuditReason    = "audit_reason"
	StatusExtraAuditBy        = "audit_approved_by"
	StatusExtraMaxWaitSec     = "max_wait_sec"
	StatusExtraAuditTimeout   = "audit_timeout_sec"
	StatusExtraCallbackToken  = "callback_token"
	StatusExtraOnWaitTimeout  = "on_wait_timeout"
	StatusExtraFirstWaitingAt = "first_waiting_at"
	StatusExtraEscalationAt   = "escalation_at"
	StatusExtraEscalationKind = "escalation_kind"
	StatusExtraEscalationMsg  = "escalation_msg"

	OutputKeyWakeAfterSec  = "_wake_after_sec"
	OutputKeyProgress      = "_progress"
	OutputKeyPhase         = "_phase"
	OutputKeyLogMode       = "_log_mode"
	OutputKeyCallbackToken = "_callback_token"
	InputKeyState          = "_state"
	InputKeyPhase          = "_phase"
	InputKeyAttempt        = "_attempt"
	InputKeyWakeReason     = "_wake_reason"
	InputKeyCallbackToken  = "_callback_token"

	// 等待超时动作（行业默认 fail，对齐 Step Functions / Temporal timeout → fail）
	OnWaitTimeoutFail = "fail"
	OnWaitTimeoutWake = "wake"

	AuditReasonFailureReview = "failure_review"
	AuditReasonManualGate    = "manual_gate"
)

func clearEscalationExtras(extras map[string]string) {
	if extras == nil {
		return
	}
	delete(extras, StatusExtraEscalationAt)
	delete(extras, StatusExtraEscalationKind)
	delete(extras, StatusExtraEscalationMsg)
}

// DefaultPollIntervalSec 未指定 _wake_after_sec 时的默认间隔。
const DefaultPollIntervalSec = 300

// MergeTaskStateFromOutput 将本轮 output 合并进 task_state（覆盖同名键）。
func (t *Task) MergeTaskStateFromOutput(output map[string]string) {
	if t == nil {
		return
	}
	t.InitEmbeddedFields()
	if t.TaskState == nil {
		t.TaskState = map[string]string{}
	}
	for k, v := range output {
		key := strings.TrimSpace(k)
		if key == "" {
			continue
		}
		t.TaskState[key] = v
	}
}

// SetWakeAtFromOutput 从 output._wake_after_sec、StatusExtras 或默认间隔计算 wake_at。
func (t *Task) SetWakeAtFromOutput(output map[string]string, defaultSec int) {
	if t == nil {
		return
	}
	t.InitEmbeddedFields()
	sec := defaultSec
	if sec <= 0 {
		sec = DefaultPollIntervalSec
	}
	if raw := strings.TrimSpace(t.StatusExtras[StatusExtraWakeAfterSec]); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n > 0 {
			sec = n
		}
	}
	if output != nil {
		if raw := strings.TrimSpace(output[OutputKeyWakeAfterSec]); raw != "" {
			if n, err := strconv.Atoi(raw); err == nil && n > 0 {
				sec = n
			}
		}
	}
	wake := time.Now().Add(time.Duration(sec) * time.Second)
	t.WakeAt = &wake
	t.StatusExtras[StatusExtraWakeAfterSec] = strconv.Itoa(sec)
	if output != nil {
		if p := strings.TrimSpace(output[OutputKeyProgress]); p != "" {
			t.StatusExtras[StatusExtraProgress] = p
		}
		if p := strings.TrimSpace(output[OutputKeyPhase]); p != "" {
			t.StatusExtras[StatusExtraPhase] = p
		}
	}
}

// EnsureCallbackToken 签发 Step Functions 风格 task token（首次 Run 即注入，供插件登记 webhook）。
func (t *Task) EnsureCallbackToken() string {
	if t == nil {
		return ""
	}
	t.InitEmbeddedFields()
	tok := strings.TrimSpace(t.CallbackToken)
	if tok == "" {
		tok = strings.TrimSpace(t.StatusExtras[StatusExtraCallbackToken])
	}
	if tok == "" {
		var b [16]byte
		if _, err := rand.Read(b[:]); err != nil {
			tok = hex.EncodeToString([]byte(time.Now().Format("20060102150405.000000000")))
		} else {
			tok = hex.EncodeToString(b[:])
		}
	}
	t.CallbackToken = tok
	t.StatusExtras[StatusExtraCallbackToken] = tok
	return tok
}

// InjectCallbackTokenIntoInput 将 callback token 写入运行入参（插件可读）。
func (t *Task) InjectCallbackTokenIntoInput() {
	if t == nil {
		return
	}
	tok := t.EnsureCallbackToken()
	if t.InputParams == nil {
		t.InputParams = map[string]string{}
	}
	t.InputParams[InputKeyCallbackToken] = tok
}

// MarkWaiting deferred 结束：等待中 + 持久化 state + wake_at。
func (t *Task) MarkWaiting(message string, output map[string]string) {
	if t == nil {
		return
	}
	t.InitEmbeddedFields()
	now := time.Now()
	t.Status = STATUS_WAITING
	t.Message = message
	t.EndAt = &now
	t.UpdateAt = &now
	if strings.TrimSpace(t.StatusExtras[StatusExtraFirstWaitingAt]) == "" {
		t.StatusExtras[StatusExtraFirstWaitingAt] = now.Format(time.RFC3339Nano)
		clearEscalationExtras(t.StatusExtras) // 新一轮累计等待，允许再次超时前告警
	}
	t.MergeTaskStateFromOutput(output)
	if output != nil {
		if t.Output == nil {
			t.Output = map[string]string{}
		}
		for k, v := range output {
			t.Output[k] = v
		}
	}
	tok := t.EnsureCallbackToken()
	if t.Output == nil {
		t.Output = map[string]string{}
	}
	t.Output[OutputKeyCallbackToken] = tok
	t.SetWakeAtFromOutput(output, DefaultPollIntervalSec)
	t.IncAttempt()
	if output != nil {
		if mode := strings.TrimSpace(output[OutputKeyLogMode]); mode != "" {
			t.StatusExtras[StatusExtraLogMode] = mode
		}
		if action := strings.TrimSpace(output["_on_wait_timeout"]); action != "" {
			t.StatusExtras[StatusExtraOnWaitTimeout] = strings.ToLower(action)
		}
	}
}

// OnWaitTimeoutAction 等待超时动作：fail（默认）| wake。
func (t *Task) OnWaitTimeoutAction() string {
	if t == nil {
		return OnWaitTimeoutFail
	}
	t.InitEmbeddedFields()
	action := strings.ToLower(strings.TrimSpace(t.StatusExtras[StatusExtraOnWaitTimeout]))
	if action == OnWaitTimeoutWake {
		return OnWaitTimeoutWake
	}
	return OnWaitTimeoutFail
}

// AuditReasonLabel 人审原因中文（产品化文案）。
func AuditReasonLabel(reason string) string {
	switch strings.TrimSpace(reason) {
	case AuditReasonManualGate:
		return "人工门禁"
	case AuditReasonFailureReview:
		return "失败待审"
	default:
		if reason == "" {
			return "待人工审核"
		}
		return reason
	}
}

// MarkPendingAudit 失败暂停或主动门禁。
func (t *Task) MarkPendingAudit(message, reason string) {
	if t == nil {
		return
	}
	t.InitEmbeddedFields()
	now := time.Now()
	t.Status = STATUS_PENDING_AUDIT
	t.Message = message
	t.EndAt = &now
	t.UpdateAt = &now
	t.WakeAt = nil
	clearEscalationExtras(t.StatusExtras) // 进入待审是新驻留期
	delete(t.StatusExtras, StatusExtraFirstWaitingAt)
	if reason != "" {
		t.StatusExtras[StatusExtraAuditReason] = reason
	}
}

func (t *Task) IncAttempt() {
	if t == nil {
		return
	}
	t.InitEmbeddedFields()
	n, _ := strconv.Atoi(strings.TrimSpace(t.StatusExtras[StatusExtraAttempt]))
	if n < 0 {
		n = 0
	}
	t.StatusExtras[StatusExtraAttempt] = strconv.Itoa(n + 1)
}

func (t *Task) Attempt() int {
	if t == nil {
		return 0
	}
	t.InitEmbeddedFields()
	n, _ := strconv.Atoi(strings.TrimSpace(t.StatusExtras[StatusExtraAttempt]))
	if n < 0 {
		return 0
	}
	return n
}

// InjectStateIntoInput Resume 前将 task_state 注入 input（供插件读取）。
func (t *Task) InjectStateIntoInput(wakeReason string) {
	if t == nil {
		return
	}
	t.InitEmbeddedFields()
	if t.InputParams == nil {
		t.InputParams = map[string]string{}
	}
	// 从模板还原，避免上次注入污染
	if len(t.InputParamsTemplate) > 0 {
		base := map[string]string{}
		for k, v := range t.InputParamsTemplate {
			base[k] = v
		}
		t.InputParams = base
	}
	for k, v := range t.TaskState {
		if strings.HasPrefix(k, "_") {
			continue
		}
		// 不覆盖模板已有键（除非模板为空）
		if _, exists := t.InputParams[k]; !exists {
			t.InputParams[k] = v
		}
	}
	// 序列化整包 state（简单 key=value 拼接供脚本解析；也写入各键）
	if len(t.TaskState) > 0 {
		parts := make([]string, 0, len(t.TaskState))
		for k, v := range t.TaskState {
			parts = append(parts, k+"="+v)
		}
		t.InputParams[InputKeyState] = strings.Join(parts, "\n")
	}
	if phase := strings.TrimSpace(t.TaskState[OutputKeyPhase]); phase == "" {
		phase = strings.TrimSpace(t.StatusExtras[StatusExtraPhase])
		if phase != "" {
			t.InputParams[InputKeyPhase] = phase
		}
	} else {
		t.InputParams[InputKeyPhase] = phase
	}
	t.InputParams[InputKeyAttempt] = strconv.Itoa(t.Attempt())
	if wakeReason != "" {
		t.InputParams[InputKeyWakeReason] = wakeReason
		t.StatusExtras[StatusExtraWakeReason] = wakeReason
	}
	t.InjectCallbackTokenIntoInput()
}

// ClearStatefulFields 显式 Rerun 时清空状态机（与 Resume 区分）。
func (t *Task) ClearStatefulFields() {
	if t == nil {
		return
	}
	t.ClearTaskStateBlobs(context.Background())
	t.TaskState = map[string]string{}
	t.WakeAt = nil
	t.CallbackToken = ""
	t.InitEmbeddedFields()
	delete(t.StatusExtras, StatusExtraAttempt)
	delete(t.StatusExtras, StatusExtraProgress)
	delete(t.StatusExtras, StatusExtraPhase)
	delete(t.StatusExtras, StatusExtraWakeAfterSec)
	delete(t.StatusExtras, StatusExtraWakeReason)
	delete(t.StatusExtras, StatusExtraAuditReason)
	delete(t.StatusExtras, StatusExtraCallbackToken)
	delete(t.StatusExtras, StatusExtraOnWaitTimeout)
	delete(t.StatusExtras, StatusExtraStateArtifact)
	delete(t.StatusExtras, StatusExtraFirstWaitingAt)
	clearEscalationExtras(t.StatusExtras)
}
