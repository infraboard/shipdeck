package assistant

import (
	"regexp"
	"strconv"
	"strings"
	"time"
)

var (
	reKVService = regexp.MustCompile(`(?i)\b(?:service_id|service)\s*[=:：]\s*([A-Za-z0-9._\-]+)`)
	reKVEnv     = regexp.MustCompile(`(?i)\b(?:environment_id|environment|env)\s*[=:：]\s*([A-Za-z0-9._\-]+)`)
	reKVAlert   = regexp.MustCompile(`(?i)\b(?:external_alert_id|alert_id|alert)\s*[=:：]\s*([A-Za-z0-9._\-]+)`)
	reWindowH   = regexp.MustCompile(`(?i)(?:最近|past|last)?\s*(\d+)\s*(?:h|小时|hour)`)
	reRFC3339   = regexp.MustCompile(`\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(?:Z|[+-]\d{2}:?\d{2})`)
)

// ApplyChatOpsTextParse 从 text 补全结构化字段（不覆盖已有非空值）。
func ApplyChatOpsTextParse(in *ChatOpsRequest) []string {
	notes := []string{}
	if in == nil {
		return notes
	}
	text := strings.TrimSpace(in.Text)
	if text == "" {
		return notes
	}
	if in.ServiceID == "" {
		if m := reKVService.FindStringSubmatch(text); len(m) > 1 {
			in.ServiceID = m[1]
			notes = append(notes, "从 text 解析 service_id")
		}
	}
	if in.EnvironmentID == "" {
		if m := reKVEnv.FindStringSubmatch(text); len(m) > 1 {
			in.EnvironmentID = m[1]
			notes = append(notes, "从 text 解析 environment_id")
		}
	}
	if in.ExternalAlertID == "" {
		if m := reKVAlert.FindStringSubmatch(text); len(m) > 1 {
			in.ExternalAlertID = m[1]
			notes = append(notes, "从 text 解析 external_alert_id")
		}
	}
	if in.WindowEnd == "" {
		if ts := reRFC3339.FindString(text); ts != "" {
			in.WindowEnd = ts
			notes = append(notes, "从 text 解析 window_end")
		}
	}
	if in.WindowStart == "" && in.WindowEnd != "" {
		if m := reWindowH.FindStringSubmatch(text); len(m) > 1 {
			hours, err := strconv.Atoi(m[1])
			if err == nil && hours > 0 && hours <= 24 {
				end, err := time.Parse(time.RFC3339, in.WindowEnd)
				if err != nil {
					end, err = time.Parse(time.RFC3339Nano, in.WindowEnd)
				}
				if err == nil {
					in.WindowStart = end.Add(-time.Duration(hours) * time.Hour).Format(time.RFC3339)
					notes = append(notes, "从 text 解析时间窗")
				}
			}
		}
	}
	return notes
}

// ChatOpsHelpMarkdown 无法关联时的用法说明。
func ChatOpsHelpMarkdown() string {
	return strings.TrimSpace(`
## ChatOps（只读）

请提供 **service_id** 与/或 **environment_id**，或在 text 中写：

`+"`service_id=svc-xxx environment_id=env-yyy 最近2小时有什么发布`"+`

将返回时间窗内疑似发布会话摘要与 **UI 深链**（可贴进工单）。  
不代执行放量/回滚；不调用页内 `+"/assistant/chat"+`。
`) + "\n"
}
