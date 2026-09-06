package trigger

import (
	"strings"

	"github.com/infraboard/mcube/v2/exception"
)

// MatchSupportedEvents 模板 supported_events 软收敛：
// - 声明为空：不约束（仅 Policy 生效）
// - 非空：事件须命中至少一条（provider 必选；event_type / sub_event 空表示通配）
func MatchSupportedEvents(decls []*SupportedEventDecl, provider EVENT_PROVIDER, eventType EVENT_TYPE, sub SUB_EVENT_TYPE) bool {
	if len(decls) == 0 {
		return true
	}
	for _, d := range decls {
		if d == nil {
			continue
		}
		if d.EventProvider != "" && d.EventProvider != provider {
			continue
		}
		if strings.TrimSpace(string(d.EventType)) != "" && d.EventType != eventType {
			continue
		}
		if strings.TrimSpace(string(d.SubEvent)) != "" && d.SubEvent != sub {
			continue
		}
		return true
	}
	return false
}

// SupportedEventDecl 与 template.OnEvent 同形，避免 trigger→template 循环依赖。
type SupportedEventDecl struct {
	EventProvider EVENT_PROVIDER
	EventType     EVENT_TYPE
	SubEvent      SUB_EVENT_TYPE
}

func RequireSupportedEvents(decls []*SupportedEventDecl, provider EVENT_PROVIDER, eventType EVENT_TYPE, sub SUB_EVENT_TYPE) error {
	if MatchSupportedEvents(decls, provider, eventType, sub) {
		return nil
	}
	return exception.NewBadRequest("event %s/%s/%s not in template supported_events", provider, eventType, sub)
}
