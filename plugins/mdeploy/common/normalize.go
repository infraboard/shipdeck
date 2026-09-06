package common

import "strings"

// NormalizeServerURL 将可能带 API 前缀的地址还原为平台根地址。
func NormalizeServerURL(raw string) string {
	base := strings.TrimRight(strings.TrimSpace(raw), "/")
	if base == "" {
		return ""
	}
	if strings.HasSuffix(base, APIPrefix) {
		return strings.TrimSuffix(base, APIPrefix)
	}
	if idx := strings.Index(base, "/api/devops-server/"); idx > 0 {
		return strings.TrimRight(base[:idx], "/")
	}
	return base
}
