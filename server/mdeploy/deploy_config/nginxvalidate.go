package deployconfig

import (
	"fmt"
	"strings"
)

// ValidateNginxConfig 基础 Nginx 配置语法校验（大括号配对、指令分号）
func ValidateNginxConfig(content string) error {
	raw := strings.TrimSpace(content)
	if raw == "" {
		return fmt.Errorf("配置不能为空")
	}
	lines := strings.Split(raw, "\n")
	depth := 0
	for i, line := range lines {
		lineNo := i + 1
		stripped := stripNginxComment(line)
		stripped = strings.TrimSpace(stripped)
		if stripped == "" {
			continue
		}
		if !nginxQuotesBalanced(stripped) {
			return fmt.Errorf("第 %d 行：引号未闭合", lineNo)
		}
		for _, ch := range stripped {
			switch ch {
			case '{':
				depth++
			case '}':
				depth--
				if depth < 0 {
					return fmt.Errorf("第 %d 行：多余的 '}'", lineNo)
				}
			}
		}
		if strings.Contains(stripped, "{") {
			continue
		}
		if isNginxBraceOnlyLine(stripped) {
			continue
		}
		if nginxLineNeedsSemicolon(stripped) && !strings.HasSuffix(stripped, ";") {
			return fmt.Errorf("第 %d 行：指令须以分号结尾", lineNo)
		}
	}
	if depth > 0 {
		return fmt.Errorf("大括号未闭合（缺少 %d 个 '}'）", depth)
	}
	if depth < 0 {
		return fmt.Errorf("大括号不匹配")
	}
	return nil
}

func stripNginxComment(line string) string {
	inSingle := false
	inDouble := false
	for i := 0; i < len(line); i++ {
		ch := line[i]
		switch ch {
		case '\'':
			if !inDouble {
				inSingle = !inSingle
			}
		case '"':
			if !inSingle {
				inDouble = !inDouble
			}
		case '#':
			if !inSingle && !inDouble {
				return line[:i]
			}
		}
	}
	return line
}

func nginxQuotesBalanced(line string) bool {
	inSingle := false
	inDouble := false
	for i := 0; i < len(line); i++ {
		ch := line[i]
		if ch == '\'' && !inDouble {
			inSingle = !inSingle
			continue
		}
		if ch == '"' && !inSingle {
			inDouble = !inDouble
		}
	}
	return !inSingle && !inDouble
}

func isNginxBraceOnlyLine(line string) bool {
	stripped := strings.TrimSpace(line)
	if stripped == "" {
		return false
	}
	for _, ch := range stripped {
		if ch != '}' && ch != ';' && ch != ' ' && ch != '\t' {
			return false
		}
	}
	return strings.Contains(stripped, "}")
}

func nginxLineNeedsSemicolon(line string) bool {
	if strings.Contains(line, "{") {
		return false
	}
	if isNginxBraceOnlyLine(line) {
		return false
	}
	return true
}
