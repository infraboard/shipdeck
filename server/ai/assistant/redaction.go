package assistant

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

var secretLinePattern = regexp.MustCompile(`(?i)((?:token|password|secret|api[_-]?key|kubeconfig)\s*[=:]\s*)\S+|(\bBearer\s+)\S+`)

// TruncateAndRedactLog 截断日志（优先保留尾部）并掩码敏感片段。
func TruncateAndRedactLog(raw string, maxChars int) (out string, truncated bool) {
	if maxChars <= 0 {
		maxChars = DefaultTaskLogMaxChars
	}
	s := strings.ReplaceAll(raw, "\r\n", "\n")
	lines := strings.Split(s, "\n")
	for i, line := range lines {
		lines[i] = secretLinePattern.ReplaceAllStringFunc(line, func(m string) string {
			lower := strings.ToLower(m)
			if strings.Contains(lower, "bearer") {
				return "Bearer ***"
			}
			parts := strings.SplitN(m, "=", 2)
			if len(parts) == 2 {
				return parts[0] + "=***"
			}
			parts = strings.SplitN(m, ":", 2)
			if len(parts) == 2 {
				return parts[0] + ":***"
			}
			return "***"
		})
	}
	joined := strings.Join(lines, "\n")
	if utf8.RuneCountInString(joined) <= maxChars {
		return joined, false
	}
	runes := []rune(joined)
	return string(runes[len(runes)-maxChars:]), true
}
