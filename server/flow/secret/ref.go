package secret

import (
	"fmt"
	"regexp"
	"strings"
)

// 标准语法：${secret:name} / ${secret:name.value} / ${secret:name.metadata.key}
var standardSecretRefRe = regexp.MustCompile(
	`\$\{secret:([a-z0-9_]+)(?:\.(value|metadata\.([a-zA-Z0-9_]+)))?\}`,
)

// 旧 Job 方言：${name.value} / ${name.metadata.key}
var legacySecretRefRe = regexp.MustCompile(
	`\$\{([a-z0-9_]+)\.(value|metadata\.([a-zA-Z0-9_]+))\}`,
)

// SecretRef 解析后的密钥引用。
type SecretRef struct {
	Name    string // secret_name
	Field   string // value | metadata.<key>；空视为 value
	MetaKey string // metadata 时的 key
	Raw     string
	Legacy  bool
}

// FieldPath 返回供 Resolve 使用的字段路径（value 或 metadata.x）。
func (r *SecretRef) FieldPath() string {
	if r == nil {
		return "value"
	}
	f := strings.TrimSpace(r.Field)
	if f == "" {
		return "value"
	}
	return f
}

// ParseSecretRef 解析单段完整引用（整串恰好一个占位符）。
func ParseSecretRef(s string) (*SecretRef, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil, fmt.Errorf("empty secret ref")
	}
	if m := standardSecretRefRe.FindStringSubmatch(s); len(m) >= 2 && m[0] == s {
		return buildRef(m[0], m[1], m[2], false), nil
	}
	if m := legacySecretRefRe.FindStringSubmatch(s); len(m) >= 3 && m[0] == s {
		return buildRef(m[0], m[1], m[2], true), nil
	}
	return nil, fmt.Errorf("invalid secret ref %q", s)
}

func buildRef(raw, name, field string, legacy bool) *SecretRef {
	field = strings.TrimSpace(field)
	ref := &SecretRef{
		Name:   strings.TrimSpace(name),
		Field:  field,
		Raw:    raw,
		Legacy: legacy,
	}
	if field == "" {
		ref.Field = "value"
	}
	if strings.HasPrefix(ref.Field, "metadata.") {
		ref.MetaKey = strings.TrimPrefix(ref.Field, "metadata.")
	}
	return ref
}

// FormatSecretRef 只生成标准语法。field 为空或 value → ${secret:name}；否则 ${secret:name.field}。
func FormatSecretRef(name, field string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return ""
	}
	field = strings.TrimSpace(field)
	if field == "" || field == "value" {
		return fmt.Sprintf("${secret:%s}", name)
	}
	return fmt.Sprintf("${secret:%s.%s}", name, field)
}

// ContainsSecretRef 判断字符串是否含标准或旧方言 Secret 引用。
func ContainsSecretRef(s string) bool {
	return standardSecretRefRe.MatchString(s) || legacySecretRefRe.MatchString(s)
}

// FindSecretRefs 找出字符串中所有 Secret 引用（先标准后旧方言，互不重叠优先标准）。
func FindSecretRefs(s string) []*SecretRef {
	if s == "" {
		return nil
	}
	var out []*SecretRef
	seen := map[string]struct{}{}
	add := func(re *regexp.Regexp, legacy bool) {
		for _, m := range re.FindAllStringSubmatch(s, -1) {
			if len(m) < 2 {
				continue
			}
			raw := m[0]
			if _, ok := seen[raw]; ok {
				continue
			}
			field := ""
			if len(m) >= 3 {
				field = m[2]
			}
			ref := buildRef(raw, m[1], field, legacy)
			seen[raw] = struct{}{}
			out = append(out, ref)
		}
	}
	add(standardSecretRefRe, false)
	add(legacySecretRefRe, true)
	return out
}

// ExtractSecretNames 从内容提取去重后的 secret_name。
func ExtractSecretNames(content string) []string {
	refs := FindSecretRefs(content)
	seen := map[string]struct{}{}
	var names []string
	for _, r := range refs {
		if r == nil || r.Name == "" {
			continue
		}
		if _, ok := seen[r.Name]; ok {
			continue
		}
		seen[r.Name] = struct{}{}
		names = append(names, r.Name)
	}
	return names
}

// ExpandSecretRefsInString 将字符串中的 Secret 引用替换为 resolve 返回值。
func ExpandSecretRefsInString(raw string, resolve func(ref *SecretRef) (string, error)) (string, error) {
	if raw == "" || !ContainsSecretRef(raw) {
		return raw, nil
	}
	var firstErr error
	replace := func(re *regexp.Regexp, legacy bool) {
		raw = re.ReplaceAllStringFunc(raw, func(m string) string {
			if firstErr != nil {
				return m
			}
			parts := re.FindStringSubmatch(m)
			if len(parts) < 2 {
				firstErr = fmt.Errorf("invalid secret ref %q", m)
				return m
			}
			field := ""
			if len(parts) >= 3 {
				field = parts[2]
			}
			ref := buildRef(m, parts[1], field, legacy)
			val, err := resolve(ref)
			if err != nil {
				firstErr = err
				return m
			}
			return val
		})
	}
	replace(standardSecretRefRe, false)
	if firstErr != nil {
		return "", firstErr
	}
	replace(legacySecretRefRe, true)
	if firstErr != nil {
		return "", firstErr
	}
	if ContainsSecretRef(raw) {
		return "", fmt.Errorf("无法解析的 Secret 引用: %s", truncateRef(raw, 120))
	}
	return raw, nil
}
