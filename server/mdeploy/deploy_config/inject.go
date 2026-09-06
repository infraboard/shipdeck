package deployconfig

import (
	"encoding/base64"
	"fmt"
	"sort"
	"strings"
)

// PipelineInjectParams 把生效配置压成流水线可消费的 params（native 投递约定）。
// 约定键：
//   - env.<KEY>           环境变量
//   - file.<path>         文件内容（utf-8 或 base64，见 file_encoding）
//   - file_encoding       utf8 | base64 | mixed
//   - config_env_json     全部 env 的紧凑提示（key 列表）
//   - config_file_paths   文件路径列表（逗号分隔）
func (e *EffectiveConfig) PipelineInjectParams() map[string]any {
	out := map[string]any{
		"file_encoding": "utf8",
	}
	if e == nil {
		return out
	}

	envKeys := make([]string, 0, len(e.Env))
	for k, v := range e.Env {
		key := strings.TrimSpace(k)
		if key == "" {
			continue
		}
		out["env."+key] = v
		envKeys = append(envKeys, key)
	}
	sort.Strings(envKeys)
	out["config_env_json"] = strings.Join(envKeys, ",")

	paths := make([]string, 0, len(e.Files))
	needB64 := false
	for path, blob := range e.Files {
		p := strings.TrimSpace(path)
		if p == "" || blob == nil {
			continue
		}
		paths = append(paths, p)
		content := blob.Content
		if len(content) == 0 && blob.ContentText != "" {
			content = []byte(blob.ContentText)
		}
		if isMostlyText(content) {
			out["file."+p] = string(content)
		} else {
			needB64 = true
			out["file."+p] = base64.StdEncoding.EncodeToString(content)
		}
		if mode := strings.TrimSpace(blob.FileMode); mode != "" {
			out["file_mode."+p] = mode
		}
	}
	sort.Strings(paths)
	out["config_file_paths"] = strings.Join(paths, ",")
	if needB64 {
		out["file_encoding"] = "mixed"
	}
	if len(e.SecretEnvKeys) > 0 {
		keys := append([]string{}, e.SecretEnvKeys...)
		sort.Strings(keys)
		out["secret_env_keys"] = strings.Join(keys, ",")
	}
	return out
}

func isMostlyText(b []byte) bool {
	if len(b) == 0 {
		return true
	}
	sample := b
	if len(sample) > 512 {
		sample = sample[:512]
	}
	for _, c := range sample {
		if c == 0 {
			return false
		}
		if c < 9 || (c > 13 && c < 32) {
			return false
		}
	}
	return true
}

// FormatRevision 辅助写入流水线参数
func FormatRevision(rev *uint64) string {
	if rev == nil {
		return ""
	}
	return fmt.Sprintf("%d", *rev)
}

// FormatReleaseNo 辅助写入流水线参数
func FormatReleaseNo(n *uint64) string {
	return FormatRevision(n)
}
