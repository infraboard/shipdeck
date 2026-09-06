package trigger

import (
	"path"
	"sort"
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
	// 策略核心绑定服务（Application 仅作 Webhook 仓库解析）。
	svcIDs := NormalizedPolicyServiceIDs(pol.ServiceIds)
	if len(svcIDs) == 0 {
		return false
	}
	evSvc := strings.TrimSpace(ev.ServiceId)
	if evSvc == "" {
		return false
	}
	found := false
	for _, id := range svcIDs {
		if id == evSvc {
			found = true
			break
		}
	}
	if !found {
		return false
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
	if !matchChangedPaths(pol.PathPatterns, pol.PathIgnorePatterns, ev.ChangedPaths) {
		return false
	}
	return true
}

// matchChangedPaths 对齐 GitHub Actions paths / paths-ignore 语义（有变更列表时才生效）。
func matchChangedPaths(includes, ignores, changed []string) bool {
	includes = normalizeGlobList(includes)
	ignores = normalizeGlobList(ignores)
	if len(includes) == 0 && len(ignores) == 0 {
		return true
	}
	if len(changed) == 0 {
		// 事件未带文件列表（如多数 MR Hook）：不因 path 规则误杀
		return true
	}
	remaining := make([]string, 0, len(changed))
	for _, f := range changed {
		f = strings.TrimSpace(strings.TrimPrefix(f, "/"))
		if f == "" {
			continue
		}
		if len(ignores) > 0 && matchAnyPathGlob(ignores, f) {
			continue
		}
		remaining = append(remaining, f)
	}
	if len(remaining) == 0 {
		return false
	}
	if len(includes) == 0 {
		return true
	}
	for _, f := range remaining {
		if matchAnyPathGlob(includes, f) {
			return true
		}
	}
	return false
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

func matchAnyPathGlob(patterns []string, file string) bool {
	file = strings.TrimPrefix(strings.TrimSpace(file), "/")
	if file == "" {
		return false
	}
	for _, p := range patterns {
		if matchPathGlob(p, file) {
			return true
		}
	}
	return false
}

func matchPathGlob(pattern, file string) bool {
	pattern = strings.TrimSpace(strings.TrimPrefix(pattern, "/"))
	if pattern == "" {
		return false
	}
	if pattern == "*" || pattern == "**" || pattern == "**/*" {
		return true
	}
	if pattern == file {
		return true
	}
	// services/** 或 services/ → 前缀目录
	if strings.HasSuffix(pattern, "/**") {
		prefix := strings.TrimSuffix(pattern, "/**")
		return file == prefix || strings.HasPrefix(file, prefix+"/")
	}
	if strings.HasSuffix(pattern, "/") {
		return strings.HasPrefix(file, pattern) || file+"/" == pattern
	}
	ok, err := path.Match(pattern, file)
	if err == nil && ok {
		return true
	}
	// 仅匹配末段：*.go
	if strings.Contains(pattern, "*") && !strings.Contains(pattern, "/") {
		base := path.Base(file)
		ok, err = path.Match(pattern, base)
		return err == nil && ok
	}
	return false
}

func normalizeGlobList(in []string) []string {
	if len(in) == 0 {
		return nil
	}
	out := make([]string, 0, len(in))
	for _, p := range in {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

// SelectFirstMatchedPolicy 返回列表中第一条匹配策略（调用方应按 priority DESC 排序）。
func SelectFirstMatchedPolicy(policies []*Policy, ev *ExtractedEvent) *Policy {
	for _, p := range policies {
		if MatchPolicy(p, ev) {
			return p
		}
	}
	return nil
}

// SortPoliciesForMatch 高 priority 在前；同 priority 按创建时间升序（稳定先创建者）。
func SortPoliciesForMatch(policies []*Policy) {
	if len(policies) < 2 {
		return
	}
	sort.SliceStable(policies, func(i, j int) bool {
		return policyMatchLess(policies[i], policies[j])
	})
}

func policyMatchLess(a, b *Policy) bool {
	if a == nil {
		return false
	}
	if b == nil {
		return true
	}
	if a.Priority != b.Priority {
		return a.Priority > b.Priority
	}
	if a.CreateAt == nil {
		return false
	}
	if b.CreateAt == nil {
		return true
	}
	return a.CreateAt.Before(*b.CreateAt)
}
