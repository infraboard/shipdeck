package gateway

import (
	"encoding/json"
	"fmt"
	"strings"
)

// ExtractUserCenterMembers 从成员列表 JSON 里取出某个字段的值。
// 接受数组，或 items / data / members / list。字符串元素直接当作成员。
// 空列表是成功的空缓存，不是失败。
func ExtractUserCenterMembers(raw []byte, field string) ([]string, error) {
	field = strings.TrimSpace(field)
	if field == "" {
		return nil, fmt.Errorf("用户中心字段不能为空")
	}
	var body any
	if err := json.Unmarshal(raw, &body); err != nil {
		return nil, err
	}
	list, ok := userCenterList(body)
	if !ok {
		return nil, fmt.Errorf("用户中心返回里没有成员列表")
	}
	seen := map[string]struct{}{}
	var out []string
	for _, item := range list {
		value := userCenterValue(item, field)
		if value == "" {
			continue
		}
		if _, dup := seen[value]; dup {
			continue
		}
		seen[value] = struct{}{}
		out = append(out, value)
	}
	if out == nil {
		out = []string{}
	}
	return out, nil
}

func userCenterList(body any) ([]any, bool) {
	switch typed := body.(type) {
	case []any:
		return typed, true
	case map[string]any:
		for _, key := range []string{"items", "data", "members", "list"} {
			if list, ok := typed[key].([]any); ok {
				return list, true
			}
		}
	}
	return nil, false
}

func userCenterValue(item any, field string) string {
	switch typed := item.(type) {
	case string:
		return strings.TrimSpace(typed)
	case map[string]any:
		switch value := typed[field].(type) {
		case string:
			return strings.TrimSpace(value)
		case float64:
			return strings.TrimSpace(fmt.Sprintf("%.0f", value))
		}
	}
	return ""
}

// MatchUserCenterStamp 请求头的值和规则值、已缓存的成员列表都重合才盖标。
// members 为空或没有这份缓存时不盖标。不在请求路径上访问用户中心。
func MatchUserCenterStamp(route, field, headerValue string, members []string, rules []AdmitRule) (string, bool) {
	field = stringsTrim(field)
	headerValue = stringsTrim(headerValue)
	if field == "" || headerValue == "" || !containsValue(members, headerValue) {
		return "", false
	}
	bestPri := -1
	tag := ""
	for _, rule := range rules {
		if rule.Desired == AdmitDesiredDelete || rule.Mode != AdmitModeUserCenter {
			continue
		}
		if rule.RouteId != route || rule.Key != field {
			continue
		}
		if !containsValue(rule.Values, headerValue) {
			continue
		}
		if rule.Priority > bestPri {
			bestPri = rule.Priority
			tag = rule.ReleaseTag
		}
	}
	if tag == "" {
		return "", false
	}
	return tag, true
}
