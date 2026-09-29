package assistant

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/shipdeck/server/flow/artifact"
)

var secretAssign = regexp.MustCompile(`(?i)(password|secret|api_key)\s*=\s*\S+`)

// fillVerifyReport 按证据编号装入用例和执行日志。日志里的明文凭据先打码。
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
			"summary":          row.Summary,
			"target_url":       verifyText(payload["target_url"]),
			"pipeline_task_id": taskID,
			"cases":            normalizeVerifyCases(payload["cases"]),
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

func normalizeVerifyCases(raw any) []map[string]any {
	list, ok := raw.([]any)
	if !ok {
		return nil
	}
	out := make([]map[string]any, 0, len(list))
	for _, item := range list {
		m, ok := item.(map[string]any)
		if !ok {
			continue
		}
		detail := verifyText(m["detail"])
		out = append(out, map[string]any{
			"name":       verifyText(m["name"]),
			"method":     verifyText(m["method"]),
			"url":        verifyText(m["url"]),
			"expect":     verifyText(m["expect"]),
			"actual":     verifyText(m["actual"]),
			"passed":     verifyPassed(m["passed"]),
			"elapsed_ms": m["elapsed_ms"],
			"detail":     truncateRunes(redactVerifySecrets(detail), 400),
		})
	}
	return out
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

func verifyPassed(v any) bool {
	switch p := v.(type) {
	case bool:
		return p
	case float64:
		return p == 1
	case string:
		return p == "1" || strings.EqualFold(p, "true")
	default:
		return false
	}
}

func redactVerifySecrets(s string) string {
	if strings.TrimSpace(s) == "" || s == "<nil>" {
		return ""
	}
	return secretAssign.ReplaceAllString(s, "$1=<redacted>")
}

// ExplainVerifyReport 用用例结果和日志说明哪条没过、日志里看到什么、该改哪里。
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

	passed, failed := 0, 0
	var failedLines []string
	var passedLines []string
	for _, raw := range items {
		item, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		cases, _ := item["cases"].([]map[string]any)
		if cases == nil {
			if list, ok := item["cases"].([]any); ok {
				for _, one := range list {
					if m, ok := one.(map[string]any); ok {
						cases = append(cases, m)
					}
				}
			}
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
		if len(cases) == 0 {
			summary, _ := item["summary"].(string)
			passedLines = append(passedLines, fmt.Sprintf("- %s：%s", firstNonEmpty(target, id), firstNonEmpty(summary, "没有用例明细")))
			continue
		}
		for _, c := range cases {
			okCase := verifyPassed(c["passed"])
			method, _ := c["method"].(string)
			url, _ := c["url"].(string)
			if url == "<nil>" {
				url = ""
			}
			actual, _ := c["actual"].(string)
			expect, _ := c["expect"].(string)
			detail, _ := c["detail"].(string)
			name, _ := c["name"].(string)
			line := fmt.Sprintf("- **%s** `%s %s`，实际 %s", firstNonEmpty(name, "请求"), method, url, actual)
			if okCase {
				passed++
				passedLines = append(passedLines, line)
				continue
			}
			failed++
			var block strings.Builder
			block.WriteString(line)
			block.WriteString("\n")
			if strings.TrimSpace(expect) != "" && expect != "<nil>" {
				block.WriteString(fmt.Sprintf("  - 期望：%s\n", expect))
			}
			if strings.TrimSpace(detail) != "" && detail != "<nil>" {
				block.WriteString(fmt.Sprintf("  - 结果：%s\n", detail))
			}
			block.WriteString("  - 要改哪里：")
			block.WriteString(verifyFixHint(actual, detail, expect))
			block.WriteString("\n")
			failedLines = append(failedLines, block.String())
		}
	}

	b.WriteString(fmt.Sprintf("检查合计：通过 %d，失败 %d。\n\n", passed, failed))
	if failed > 0 {
		b.WriteString("### 没通过的检查\n\n")
		b.WriteString(strings.Join(failedLines, "\n"))
		b.WriteString("\n命令、响应头和正文在插件运行日志里。改完后重新运行这一轨。\n\n")
	} else if passed > 0 {
		b.WriteString("这一轨的检查都通过了。若要核对命令和响应是不是这次发布的服务，打开插件运行日志。对不上就改入口或套件命令，再重新运行。\n\n")
	} else {
		b.WriteString("这份报告没有用例明细。重新运行这一轨后，打开插件运行日志看命令和响应。\n\n")
	}
	if len(passedLines) > 0 {
		b.WriteString("### 已通过\n\n")
		limit := passedLines
		if len(limit) > 12 {
			limit = limit[:12]
		}
		b.WriteString(strings.Join(limit, "\n"))
		b.WriteString("\n\n")
	}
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

func verifyFixHint(actual, detail, expect string) string {
	blob := strings.ToLower(actual + " " + detail)
	switch {
	case strings.Contains(blob, "http 000") || strings.Contains(detail, "没有得到 HTTP"):
		return "入口没有打到这次发布的进程。看执行日志里的 curl 退出码和 stderr，核对网关路由以及该服务是否已经就绪。"
	case strings.Contains(blob, "404") || strings.Contains(blob, "405"):
		return "服务有响应，但路径或方法不对。对照日志里的 URL 和响应正文，改套件要打的地址，或改网关路由，让期望的接口返回成功。"
	case strings.Contains(detail, "明文凭据") || strings.Contains(blob, "password=") || strings.Contains(blob, "secret=") || strings.Contains(blob, "api_key="):
		return "响应里出现了明文凭据。从接口返回值或页面里去掉 password=、secret=、api_key= 这类字样，再重新跑安全轨。"
	case strings.Contains(detail, "没有「") || strings.Contains(detail, "没有\""):
		return "状态码符合期望，但正文缺少套件要求的内容。看日志里的 body，把缺失字段补上，或改套件断言。"
	case strings.Contains(blob, "500") || strings.Contains(blob, "502") || strings.Contains(blob, "503"):
		return "上游返回了错误状态。看日志里的响应正文，先修服务自己的报错，再重新运行。"
	default:
		if strings.TrimSpace(expect) != "" {
			return "实际结果和期望不一致。按执行日志里的命令、状态码和响应正文改到和期望一致，再重新运行这一轨。"
		}
		return "对照执行日志里的命令、状态码和响应正文，改到检查能通过，再重新运行这一轨。"
	}
}
