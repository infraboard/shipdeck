package pipeline

import (
	"errors"
	"strings"

	"github.com/infraboard/mcube/v2/exception"
)

const busyNotStartedPrefix = "流水线未启动："

// AnnotateBusyConflict 给并发闸门 409 加上「未启动」前缀，供 cron / webhook / 蓝图记录可读。
func AnnotateBusyConflict(err error) error {
	if err == nil || !exception.IsConflictError(err) {
		return err
	}
	msg := busyConflictMessage(err)
	if msg == "" || strings.Contains(msg, busyNotStartedPrefix) {
		return err
	}
	return exception.NewConflict("%s%s", busyNotStartedPrefix, msg)
}

func busyConflictMessage(err error) string {
	var api *exception.ApiException
	if errors.As(err, &api) && api != nil {
		return strings.TrimSpace(api.Message)
	}
	return strings.TrimSpace(err.Error())
}
