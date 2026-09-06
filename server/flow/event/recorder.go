package event

import (
	"context"

	"github.com/infraboard/mcube/v2/ioc/config/log"
)

// Record 同步写入一条事件。审计失败只打日志，不向上抛，避免拖垮主流程。
func Record(ctx context.Context, spec *EventSpec) {
	if spec == nil {
		return
	}
	if _, err := GetService().AddEventSync(ctx, spec); err != nil {
		log.Sub(APP_NAME).Warn().Err(err).
			Str("type", spec.Type).
			Str("resource_kind", spec.ResourceKind).
			Str("resource_name", spec.ResourceName).
			Msg("record event failed")
	}
}
