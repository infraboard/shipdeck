package trigger

import (
	"path"
	"strings"
)

// MatchPolicy 判断策略是否匹配规范化事件（调用方已按 Namespace/Provider 过滤列表）。
func MatchPolicy(pol *Policy, ev *ExtractedEvent) bool {
	if pol == nil || ev == nil || !pol.EnabledValue() {
		return false
	}
	if pol.EventProvider != "" && pol.EventProvider != ev.Provider {
		return false
	}
	if strings.TrimSpace(string(pol.EventType)) != "" && pol.EventType != ev.EventType {
		return false
	}
	if len(pol.SubEventTypes) > 0 {
		ok := false
		for _, se := range pol.SubEventTypes {
			if se == ev.SubEvent {
				ok = true
				break
			}
		}
		if !ok {
			return false
		}
	}
	appIDs := NormalizedPolicyAppIDs(pol.AppIds)
	if len(appIDs) > 0 {
		appID := strings.TrimSpace(ev.AppId)
		found := false
		for _, id := range appIDs {
			if id == appID {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	if len(pol.BranchPatterns) > 0 {
		branch := strings.TrimSpace(ev.Branch)
		if branch == "" {
			branch = strings.TrimSpace(ev.MRSourceBranch)
		}
		if !matchAnyGlob(pol.BranchPatterns, branch) {
			return false
		}
	}
	if len(pol.TagPatterns) > 0 {
		if !matchAnyGlob(pol.TagPatterns, strings.TrimSpace(ev.Tag)) {
			return false
		}
	}
	return true
}

func matchAnyGlob(patterns []string, value string) bool {
	if value == "" {
		return false
	}
	for _, p := range patterns {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		if p == "*" || p == value {
			return true
		}
		ok, err := path.Match(p, value)
		if err == nil && ok {
			return true
		}
	}
	return false
}

// SelectFirstMatchedPolicy 返回第一条匹配策略。
func SelectFirstMatchedPolicy(policies []*Policy, ev *ExtractedEvent) *Policy {
	for _, p := range policies {
		if MatchPolicy(p, ev) {
			return p
		}
	}
	return nil
}
