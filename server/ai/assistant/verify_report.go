package assistant

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/shipdeck/server/artifact/artifact"
)

var secretAssign = regexp.MustCompile(`(?i)(password|secret|api_key)\s*=\s*\S+`)

// fillVerifyReport 只装入执行结论、有没有报告、以及这次插件任务。不解析报告正文。
func fillVerifyReport(ctx context.Context, pack *ContextPack, ref *ContextRef) error {
	ids := verifyEvidenceIDs(ref)
	if len(ids) == 0 {
		return exception.NewBadRequest("hints.evidence_ids is required for verify_report")
	}
	if ref != nil && strings.TrimSpace(ref.ResourceID) != "" {
		kind := ""
		if ref.ResourceKind != "" {
			kind = ref.ResourceKind
		}
		if kind == "application_release" {
			pack.Links["ui"] = "/develop/release-records/" + strings.TrimSpace(ref.ResourceID)
		} else if kind == "artifact" || kind == "" {
			pack.Links["ui"] = "/develop/artifacts/" + strings.TrimSpace(ref.ResourceID)
		}
	}

	var rows []artifact.MiscEvidence
	if err := datasource.DBFromCtx(ctx).Where("id IN ?", ids).Find(&rows).Error; err != nil {
		pack.Redaction.Partial = true
		pack.Notes = append(pack.Notes, "验证报告加载失败："+err.Error())
		return nil
	}
	byID := map[string]artifact.MiscEvidence{}
	for _, row := range rows {
		byID[row.Id] = row
	}

	items := make([]any, 0, len(ids))
	missing := 0
	for _, id := range ids {
		row, ok := byID[id]
		if !ok {
			missing++
			continue
		}
		payload := row.Payload
		if payload == nil {
			payload = map[string]any{}
		}
		taskID := strings.TrimSpace(row.PipelineTaskId)
		items = append(items, map[string]any{
			"id":               row.Id,
			"artifact_id":      row.ArtifactId,
			"service_id":       row.ServiceId,
			"status":           string(row.Status),
			"summary":          truncateRunes(redactVerifySecrets(row.Summary), 240),
			"target_url":       verifyText(payload["target_url"]),
			"pipeline_task_id": taskID,
			"has_report":       strings.TrimSpace(row.RawRef) != "" || strings.TrimSpace(row.ReportURI) != "",
			"report_format":    verifyText(payload["report_format"]),
			"report_name":      verifyText(payload["report_name"]),
		})
	}
	if missing > 0 {
		pack.Redaction.Partial = true
		pack.Notes = append(pack.Notes, fmt.Sprintf("%d 条证据编号没有找到记录", missing))
	}
	label := ""
	trackKey := ""
	if ref != nil && ref.Hints != nil {
		label = strings.TrimSpace(ref.Hints["track_label"])
		trackKey = strings.TrimSpace(ref.Hints["track_key"])
	}
	pack.Resources["verify_report"] = map[string]any{
		"track_key":   trackKey,
		"track_label": label,
		"items":       items,
	}
	return nil
}

func verifyEvidenceIDs(ref *ContextRef) []string {
	if ref == nil || ref.Hints == nil {
		return nil
	}
	raw := strings.TrimSpace(ref.Hints["evidence_ids"])
	if raw == "" {
		raw = strings.TrimSpace(ref.Hints["evidence_id"])
	}
	var ids []string
	seen := map[string]struct{}{}
	for _, part := range strings.FieldsFunc(raw, func(r rune) bool {
		return r == ',' || r == ' ' || r == '\n'
	}) {
		id := strings.TrimSpace(part)
		if id == "" {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		ids = append(ids, id)
		if len(ids) >= 16 {
			break
		}
	}
	return ids
}

func verifyText(v any) string {
	if v == nil {
		return ""
	}
	text := strings.TrimSpace(fmt.Sprint(v))
	if text == "<nil>" {
		return ""
	}
	return text
}

func redactVerifySecrets(s string) string {
	if strings.TrimSpace(s) == "" || s == "<nil>" {
		return ""
	}
	return secretAssign.ReplaceAllString(s, "$1=<redacted>")
}

// ExplainVerifyReport 只说明这次命令成功还是失败、有没有报告、过程在哪次插件任务。不解读报告正文。
func ExplainVerifyReport(pack *ContextPack, presetPrompt string) *RuleAnswer {
	ans := &RuleAnswer{
		Citations:        []Citation{},
		SuggestedActions: []SuggestedAction{},
	}
	if pack == nil {
		ans.Markdown = "无法组装验证报告。"
		return ans
	}
	uiPath := ""
	if pack.Links != nil {
		uiPath = pack.Links["ui"]
	}
	report, _ := pack.Resources["verify_report"].(map[string]any)
	label, _ := report["track_label"].(string)
	items, _ := report["items"].([]any)

	var b strings.Builder
	if strings.TrimSpace(presetPrompt) != "" {
		b.WriteString("**问题**：")
		b.WriteString(presetPrompt)
		b.WriteString("\n\n")
	}
	title := "验证报告"
	if strings.TrimSpace(label) != "" {
		title = label
	}
	b.WriteString("## ")
	b.WriteString(title)
	b.WriteString("\n\n")

	succeeded, failed := 0, 0
	var lines []string
	for _, raw := range items {
		item, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		target, _ := item["target_url"].(string)
		if target == "<nil>" {
			target = ""
		}
		id, _ := item["id"].(string)
		if id != "" {
			ans.Citations = append(ans.Citations, Citation{
				Kind:   "evidence",
				ID:     id,
				Label:  firstNonEmpty(target, id),
				UIPath: uiPath,
			})
		}
		status, _ := item["status"].(string)
		switch status {
		case "failed", "error":
			failed++
		case "succeeded":
			succeeded++
		}
		hasReport, _ := item["has_report"].(bool)
		reportNote := "这次没有报告"
		if hasReport {
			name, _ := item["report_name"].(string)
			format, _ := item["report_format"].(string)
			reportNote = "有报告"
			if strings.TrimSpace(name) != "" && name != "<nil>" {
				reportNote = "有报告 " + name
			}
			if strings.TrimSpace(format) != "" && format != "<nil>" {
				reportNote += "（" + format + "）"
			}
		}
		taskID, _ := item["pipeline_task_id"].(string)
		taskNote := "没有关联插件任务"
		if strings.TrimSpace(taskID) != "" && taskID != "<nil>" {
			taskNote = "过程在插件任务 " + taskID
		}
		summary, _ := item["summary"].(string)
		line := fmt.Sprintf("- %s：%s，%s。%s", firstNonEmpty(target, id), verifyStatusText(status), reportNote, taskNote)
		if text := strings.TrimSpace(summary); text != "" && text != "<nil>" {
			line += "。摘要：" + text
		}
		lines = append(lines, line)
	}

	b.WriteString(fmt.Sprintf("执行合计：成功 %d，失败 %d。结论来自命令退出码，不是报告里的列。\n\n", succeeded, failed))
	if len(lines) > 0 {
		limit := lines
		if len(limit) > 12 {
			limit = limit[:12]
		}
		b.WriteString(strings.Join(limit, "\n"))
		b.WriteString("\n\n")
	}
	b.WriteString("报告正文是套件自己留下的文件，平台不解析它的结构。命令和输出在插件任务的终端里。\n\n")
	if len(pack.Notes) > 0 {
		b.WriteString("### 加载说明\n\n")
		for _, note := range pack.Notes {
			b.WriteString("- ")
			b.WriteString(note)
			b.WriteString("\n")
		}
	}
	ans.Markdown = b.String()
	if uiPath != "" {
		ans.SuggestedActions = append(ans.SuggestedActions, SuggestedAction{
			ID:     "open_verify_report",
			Label:  "打开报告",
			UIPath: uiPath,
		})
	}
	return ans
}

func verifyStatusText(status string) string {
	switch status {
	case "succeeded":
		return "成功"
	case "failed", "error":
		return "失败"
	case "skipped":
		return "跳过"
	default:
		return "没有结论"
	}
}
