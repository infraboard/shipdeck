package agent

import (
	"errors"
	"net/http"

	"github.com/infraboard/mcube/v2/exception"
)

// HTTPStatusOf 把 §10 稳定码映射为 HTTP。mcube Failed 只认 *ApiException，
// 否则一律 500，Drain / 无候选会被误报成 Internal Server Error。
func HTTPStatusOf(code string) int {
	switch code {
	case CodeInvNotFound:
		return http.StatusNotFound
	case CodeInvKeyMismatch:
		return http.StatusUnauthorized
	case CodeProtoTooOld, CodeProtoUnsupported:
		return http.StatusBadRequest
	case CodeDispatchUnsealedForbidden:
		return http.StatusForbidden
	case CodeQueueFull:
		return http.StatusTooManyRequests
	case CodePresenceUnavailable, CodeGWDraining:
		return http.StatusServiceUnavailable
	case CodeDispatchWriteFail:
		return http.StatusBadGateway
	case CodeDispatchAckTimeout:
		return http.StatusGatewayTimeout
	case CodeInvDisabled, CodePresenceNoSession, CodeDispatchStaleNode,
		CodeDispatchNoSession, CodeDispatchNSMismatch,
		CodeScheduleOccupancyFull, CodeScheduleNoCandidate, CodeScheduleWaitTimeout,
		CodeEnvPaused, CodeAgentOccupancyReject, CodeAgentDraining,
		CodeConfirmTimeout, CodeTaskExecTimeout, CodeAgentOfflineActive, CodeAgentExecLost,
		CodeAgentDeleted, CodeAgentStaleResult,
		CodeCancelRequested, CodeCancelForce, CodeCancelGraceExpired:
		return http.StatusConflict
	default:
		return http.StatusInternalServerError
	}
}

// AsAPIException 把 *Error 转成 mcube *ApiException（Reason=稳定码）。
// 其它错误原样返回。
func AsAPIException(err error) error {
	if err == nil {
		return nil
	}
	var api *exception.ApiException
	if errors.As(err, &api) && api != nil {
		return api
	}
	var e *Error
	if errors.As(err, &e) && e != nil {
		msg := e.Msg
		if msg == "" {
			msg = e.Code
		}
		return exception.NewApiException(HTTPStatusOf(e.Code), e.Code).WithMessage(msg)
	}
	return err
}
