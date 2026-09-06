package extract

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/infraboard/shipdeck/server/flow/trigger"
)

// CustomExtractor body 即为 ExtractedEvent JSON。
type CustomExtractor struct{}

func (e *CustomExtractor) Provider() trigger.EVENT_PROVIDER {
	return trigger.EVENT_PROVIDER_CUSTOM
}

func (e *CustomExtractor) Extract(ctx context.Context, headers map[string][]string, body []byte) (*trigger.ExtractedEvent, error) {
	ev := &trigger.ExtractedEvent{}
	if err := json.Unmarshal(body, ev); err != nil {
		return nil, fmt.Errorf("custom event json: %w", err)
	}
	ev.Provider = trigger.EVENT_PROVIDER_CUSTOM
	if strings.TrimSpace(string(ev.EventType)) == "" {
		return nil, fmt.Errorf("event_type required")
	}
	if appName := headerFirst(headers, "X-App-Name"); appName != "" && ev.AppName == "" {
		ev.AppName = appName
	}
	if appID := headerFirst(headers, "X-App-Id"); appID != "" && ev.AppId == "" {
		ev.AppId = appID
	}
	ev.Raw = json.RawMessage(append([]byte(nil), body...))
	return ev, nil
}

func headerFirst(headers map[string][]string, key string) string {
	if headers == nil {
		return ""
	}
	if vs, ok := headers[key]; ok && len(vs) > 0 {
		return strings.TrimSpace(vs[0])
	}
	// 兼容大小写
	for k, vs := range headers {
		if strings.EqualFold(k, key) && len(vs) > 0 {
			return strings.TrimSpace(vs[0])
		}
	}
	return ""
}
