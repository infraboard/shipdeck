package executionapproval

import "strings"

// SanitizeOriginPath 只接受站内相对路径，拒绝协议相对、外链和路径穿越。
func SanitizeOriginPath(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" || len(s) > 512 {
		return ""
	}
	if !strings.HasPrefix(s, "/") || strings.HasPrefix(s, "//") {
		return ""
	}
	if strings.Contains(s, "://") || strings.Contains(s, "..") {
		return ""
	}
	if strings.ContainsAny(s, "\\\r\n\t") {
		return ""
	}
	return s
}
