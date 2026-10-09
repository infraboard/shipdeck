package agent

import (
	"errors"
	"fmt"
)

// 稳定错误码（与 DISPATCH_DESIGN §10 一致；S1 先落地注册/会话相关）。
const (
	CodeInvNotFound               = "INV_NOT_FOUND"
	CodeInvKeyMismatch            = "INV_KEY_MISMATCH"
	CodeInvDisabled               = "INV_DISABLED"
	CodeProtoTooOld               = "PROTO_TOO_OLD"
	CodeProtoUnsupported          = "PROTO_UNSUPPORTED"
	CodePresenceNoSession         = "PRESENCE_NO_SESSION"
	CodePresenceUnavailable       = "PRESENCE_UNAVAILABLE"
	CodeDispatchStaleNode         = "DISPATCH_STALE_NODE"
	CodeDispatchWriteFail         = "DISPATCH_WRITE_FAIL"
	CodeDispatchAckTimeout        = "DISPATCH_ACK_TIMEOUT"
	CodeDispatchUnsealedForbidden = "DISPATCH_UNSEALED_FORBIDDEN"
	CodeDispatchNoSession         = "DISPATCH_NO_SESSION"
	CodeDispatchNSMismatch        = "DISPATCH_NS_MISMATCH"
	CodeGWDraining                = "GW_DRAINING"
	CodeScheduleOccupancyFull     = "SCHEDULE_OCCUPANCY_FULL"
	CodeScheduleNoCandidate       = "SCHEDULE_NO_CANDIDATE"
	CodeScheduleWaitTimeout       = "SCHEDULE_WAIT_TIMEOUT"
	CodePlatformQuotaExceeded     = "PLATFORM_QUOTA_EXCEEDED"
	CodeEnvPaused                 = "ENV_PAUSED"
	CodeQueueFull                 = "QUEUE_FULL"
	CodeAgentOccupancyReject      = "AGENT_OCCUPANCY_REJECT"
	CodeAgentDraining             = "AGENT_DRAINING"
	CodeConfirmTimeout            = "CONFIRM_TIMEOUT"
	CodeTaskExecTimeout           = "TASK_EXEC_TIMEOUT"
	CodeAgentOfflineActive        = "AGENT_OFFLINE_ACTIVE"
	CodeAgentExecLost             = "AGENT_EXEC_LOST"
	CodeAgentDeleted              = "AGENT_DELETED"
	CodeAgentStaleResult          = "AGENT_STALE_RESULT"
	CodeCancelRequested           = "CANCEL_REQUESTED"
	CodeCancelForce               = "CANCEL_FORCE"
	CodeCancelGraceExpired        = "CANCEL_GRACE_EXPIRED"
)

// CodedError 带稳定码的错误，供 UI / 日志 / 告警同一份。
type Error struct {
	Code string
	Msg  string
}

func (e *Error) Error() string {
	if e == nil {
		return ""
	}
	if e.Msg == "" {
		return e.Code
	}
	return e.Code + ": " + e.Msg
}

func (e *Error) Is(target error) bool {
	var t *Error
	if !errors.As(target, &t) {
		return false
	}
	return e != nil && t != nil && e.Code == t.Code
}

func NewError(code, msg string) *Error {
	return &Error{Code: code, Msg: msg}
}

func NewErrorf(code, format string, args ...any) *Error {
	return &Error{Code: code, Msg: fmt.Sprintf(format, args...)}
}

func CodeOf(err error) string {
	var e *Error
	if errors.As(err, &e) && e != nil {
		return e.Code
	}
	return ""
}
