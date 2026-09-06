package deployconfig

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/BurntSushi/toml"
	"gopkg.in/yaml.v3"
)

// IsMergeableFileFormat 同路径多块合并时支持的格式。
func IsMergeableFileFormat(f FILE_FORMAT) bool {
	switch f {
	case FILE_FORMAT_JSON, FILE_FORMAT_YAML, FILE_FORMAT_TOML, FILE_FORMAT_PROPERTIES:
		return true
	default:
		return false
	}
}

// DefaultMountMergeMode 同路径后续块未指定策略时的默认行为。
func DefaultMountMergeMode(format FILE_FORMAT) MOUNT_MERGE_MODE {
	if IsMergeableFileFormat(format) {
		return MOUNT_MERGE_MODE_MERGE
	}
	return MOUNT_MERGE_MODE_OVERWRITE
}

// MergeFileContent 按格式深度合并两段文本（后者覆盖同名字段）。
func MergeFileContent(format FILE_FORMAT, base, overlay string) (string, error) {
	switch format {
	case FILE_FORMAT_JSON:
		return mergeJSON(base, overlay)
	case FILE_FORMAT_YAML:
		return mergeYAML(base, overlay)
	case FILE_FORMAT_TOML:
		return mergeTOML(base, overlay)
	case FILE_FORMAT_PROPERTIES:
		return mergeProperties(base, overlay)
	default:
		return "", fmt.Errorf("format %s does not support merge", format)
	}
}

func mergeJSON(base, overlay string) (string, error) {
	var b, o any
	if err := json.Unmarshal([]byte(strings.TrimSpace(base)), &b); err != nil {
		return "", fmt.Errorf("parse base json: %w", err)
	}
	if err := json.Unmarshal([]byte(strings.TrimSpace(overlay)), &o); err != nil {
		return "", fmt.Errorf("parse overlay json: %w", err)
	}
	merged := deepMergeValue(b, o)
	out, err := json.MarshalIndent(merged, "", "  ")
	if err != nil {
		return "", err
	}
	return string(out) + "\n", nil
}

func mergeYAML(base, overlay string) (string, error) {
	var b, o any
	if err := yaml.Unmarshal([]byte(base), &b); err != nil {
		return "", fmt.Errorf("parse base yaml: %w", err)
	}
	if err := yaml.Unmarshal([]byte(overlay), &o); err != nil {
		return "", fmt.Errorf("parse overlay yaml: %w", err)
	}
	merged := deepMergeValue(b, o)
	out, err := yaml.Marshal(merged)
	if err != nil {
		return "", err
	}
	return string(out), nil
}

func mergeTOML(base, overlay string) (string, error) {
	var b, o map[string]any
	if _, err := toml.Decode(base, &b); err != nil {
		return "", fmt.Errorf("parse base toml: %w", err)
	}
	if _, err := toml.Decode(overlay, &o); err != nil {
		return "", fmt.Errorf("parse overlay toml: %w", err)
	}
	if b == nil {
		b = map[string]any{}
	}
	deepMergeMap(b, o)
	var buf strings.Builder
	if err := toml.NewEncoder(&buf).Encode(b); err != nil {
		return "", err
	}
	return buf.String(), nil
}

func mergeProperties(base, overlay string) (string, error) {
	merged := parseProperties(base)
	for k, v := range parseProperties(overlay) {
		merged[k] = v
	}
	var lines []string
	for k, v := range merged {
		lines = append(lines, k+"="+v)
	}
	// 稳定输出
	if len(lines) == 0 {
		return "", nil
	}
	// sort for determinism
	sortStrings(lines)
	return strings.Join(lines, "\n") + "\n", nil
}

func sortStrings(ss []string) {
	for i := 0; i < len(ss); i++ {
		for j := i + 1; j < len(ss); j++ {
			if ss[j] < ss[i] {
				ss[i], ss[j] = ss[j], ss[i]
			}
		}
	}
}

func parseProperties(s string) map[string]string {
	out := map[string]string{}
	for _, line := range strings.Split(s, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "!") {
			continue
		}
		idx := strings.IndexAny(line, "=:")
		if idx <= 0 {
			continue
		}
		key := strings.TrimSpace(line[:idx])
		val := strings.TrimSpace(line[idx+1:])
		if key != "" {
			out[key] = val
		}
	}
	return out
}

func deepMergeValue(base, overlay any) any {
	bm, okB := base.(map[string]any)
	om, okO := overlay.(map[string]any)
	if okB && okO {
		deepMergeMap(bm, om)
		return bm
	}
	return overlay
}

func deepMergeMap(dst, src map[string]any) {
	for k, v := range src {
		if cur, ok := dst[k]; ok {
			if cm, ok := cur.(map[string]any); ok {
				if vm, ok := v.(map[string]any); ok {
					deepMergeMap(cm, vm)
					continue
				}
			}
		}
		dst[k] = v
	}
}
