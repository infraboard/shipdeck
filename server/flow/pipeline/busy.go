package pipeline

import (
	"errors"
	"net/http"
	"strings"

	"github.com/infraboard/mcube/v2/exception"
)

const busyNotStartedPrefix = "流水线未启动："

// AnnotateBusyConflict 给准入闸 409/429 加上「未启动」前缀，供 cron / webhook / 蓝图记录可读。
func AnnotateBusyConflict(err error) error {
	if err == nil {
		return nil
	}
	msg := busyConflictMessage(err)
	if msg == "" || strings.Contains(msg, busyNotStartedPrefix) {
		return err
	}
	if !exception.IsConflictError(err) && !IsAdmissionQueueFullError(err) {
		return err
	}
	annotated := exception.NewConflict("%s%s", busyNotStartedPrefix, msg)
	if IsAdmissionQueueFullError(err) {
		return annotated.WithHttpCode(http.StatusTooManyRequests)
	}
	return annotated
}

// NewAdmissionQueueFull 准入等待已满（HTTP 429）。
func NewAdmissionQueueFull(format string, a ...interface{}) error {
	return exception.NewConflict(format, a...).WithHttpCode(http.StatusTooManyRequests)
}

// IsAdmissionQueueFullError 是否为 queue_full（含经 Annotate 后的形态）。
func IsAdmissionQueueFullError(err error) bool {
	if err == nil {
		return false
	}
	var api *exception.ApiException
	if errors.As(err, &api) && api != nil {
		if api.GetHttpCode() == http.StatusTooManyRequests {
			return true
		}
		return strings.Contains(api.Message, CodeAdmissionQueueFull) || strings.Contains(api.Error(), CodeAdmissionQueueFull)
	}
	return strings.Contains(err.Error(), CodeAdmissionQueueFull)
}

func busyConflictMessage(err error) string {
	var api *exception.ApiException
	if errors.As(err, &api) && api != nil {
		return strings.TrimSpace(api.Message)
	}
	return strings.TrimSpace(err.Error())
}
