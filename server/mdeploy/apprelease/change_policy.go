package apprelease

import (
	"context"
	"regexp"
	"strings"

	spacereleasepolicy "github.com/infraboard/shipdeck/server/mdeploy/space_release_policy"

	"github.com/infraboard/mcube/v2/exception"
)

// ExtraKeyAllowedChangeRefPatterns 兼容旧 extras。
const ExtraKeyAllowedChangeRefPatterns = spacereleasepolicy.ExtraKeyAllowedChangeRefPatterns

// NormalizeChangeKind 空值回落 code；非法值报错。
func NormalizeChangeKind(k *CHANGE_KIND) error {
	if k == nil {
		return nil
	}
	v := CHANGE_KIND(strings.TrimSpace(string(*k)))
	switch v {
	case "", CHANGE_KIND_CODE:
		*k = CHANGE_KIND_CODE
		return nil
	case CHANGE_KIND_CONFIG_ONLY, CHANGE_KIND_MIXED:
		*k = v
		return nil
	default:
		return exception.NewBadRequest("change_kind must be code|config_only|mixed")
	}
}

// ParseChangeRefPatterns 解析正则列表（每行一条）；跳过空行；非法正则报错。
func ParseChangeRefPatterns(raw string) ([]*regexp.Regexp, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}
	parts := strings.Split(raw, "\n")
	out := make([]*regexp.Regexp, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(strings.TrimSuffix(p, "\r"))
		if p == "" {
			continue
		}
		re, err := regexp.Compile(p)
		if err != nil {
			return nil, exception.NewBadRequest("invalid change_ref pattern %q: %v", p, err)
		}
		out = append(out, re)
	}
	return out, nil
}

// ParseChangeRefPatternList 从字符串切片编译。
func ParseChangeRefPatternList(patterns []string) ([]*regexp.Regexp, error) {
	if len(patterns) == 0 {
		return nil, nil
	}
	out := make([]*regexp.Regexp, 0, len(patterns))
	for _, p := range patterns {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		re, err := regexp.Compile(p)
		if err != nil {
			return nil, exception.NewBadRequest("invalid change_ref pattern %q: %v", p, err)
		}
		out = append(out, re)
	}
	return out, nil
}

// AllowedChangeRefPatternsFromExtras 读取空间配置的 change_ref 模式（兼容）。
func AllowedChangeRefPatternsFromExtras(extras map[string]string) ([]*regexp.Regexp, error) {
	if extras == nil {
		return nil, nil
	}
	return ParseChangeRefPatterns(extras[ExtraKeyAllowedChangeRefPatterns])
}

// ResolveAllowedChangeRefPatterns 优先空间发版策略表。
func ResolveAllowedChangeRefPatterns(ctx context.Context, nsCode string) ([]*regexp.Regexp, error) {
	p := loadSpaceReleasePolicy(ctx, nsCode)
	return ParseChangeRefPatternList(p.AllowedChangeRefPatterns)
}

// ValidateChangeRefAgainstPatterns 非空 ref 须命中任一模式；patterns 空则放行。
func ValidateChangeRefAgainstPatterns(changeRef string, patterns []*regexp.Regexp, requireNonEmpty bool) error {
	ref := strings.TrimSpace(changeRef)
	if len(patterns) == 0 {
		return nil
	}
	if ref == "" {
		if requireNonEmpty {
			return exception.NewBadRequest("change_ref is required by namespace policy (allowed_change_ref_patterns)")
		}
		return nil
	}
	for _, re := range patterns {
		if re != nil && re.MatchString(ref) {
			return nil
		}
	}
	return exception.NewBadRequest("change_ref %q does not match namespace allowed_change_ref_patterns", ref)
}

// ValidateConfigOnlyMembers config_only 要求至少一个成员带 config_release_no。
func ValidateConfigOnlyMembers(kind CHANGE_KIND, members []ReleaseMember) error {
	if kind != CHANGE_KIND_CONFIG_ONLY {
		return nil
	}
	for _, m := range members {
		if m.ConfigReleaseNo != nil {
			return nil
		}
	}
	return exception.NewBadRequest("config_only release requires at least one member with config_release_no")
}
