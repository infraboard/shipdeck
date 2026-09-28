package main

import (
	"encoding/json"
	"fmt"
	"html"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/infraboard/shipdeck/plugins/artifact_evidence/common"
)

// CQProductReport 代码质量产品报告。
type CQProductReport struct {
	Tool        string          `json:"tool"`
	RepoURL     string          `json:"repo_url,omitempty"`
	RepoSubPath string          `json:"repo_subpath,omitempty"`
	GitSHA      string          `json:"git_sha,omitempty"`
	GitRef      string          `json:"git_ref,omitempty"`
	Score       float64         `json:"score"`
	Rating      string          `json:"rating"`
	GateStatus  string          `json:"gate_status"`
	SmellCount  int             `json:"smell_count"`
	Issues      []CQIssue       `json:"issues"`
	LinterFixes []LinterFixHint `json:"linter_fixes"`
	Hint        string          `json:"hint"`
}

func buildCQProductReport(cfg common.ReportConfig, m cqMetrics) CQProductReport {
	issues := append([]CQIssue(nil), m.Issues...)
	for i := range issues {
		rel := common.ToRepoRelativePath(issues[i].File, cfg.Workspace)
		rel = common.JoinRepoSubPath(rel, cfg.RepoSubPath)
		if rel != "" {
			issues[i].File = rel
			issues[i].FixHint = cqFixHint(issues[i].Linter, rel, issues[i].Line, issues[i].Text)
		}
	}
	sort.SliceStable(issues, func(i, j int) bool {
		if issues[i].Linter != issues[j].Linter {
			return issues[i].Linter < issues[j].Linter
		}
		if issues[i].File != issues[j].File {
			return issues[i].File < issues[j].File
		}
		return issues[i].Line < issues[j].Line
	})
	fixes := append([]LinterFixHint(nil), m.LinterFixes...)
	sort.SliceStable(fixes, func(i, j int) bool {
		if fixes[i].Count != fixes[j].Count {
			return fixes[i].Count > fixes[j].Count
		}
		return fixes[i].Linter < fixes[j].Linter
	})
	hint := "无异味。保持 golangci-lint 干净；改代码后本地跑 lint，确认 smells 仍为 0。"
	if m.SmellCount > 0 {
		hint = "优先按 linter_fixes 修高频规则，再逐条 file:line；修完重跑，确认 smells↓ / score↑ / gate=passed。"
	}
	return CQProductReport{
		Tool:        cfg.Tool,
		RepoURL:     cfg.RepoURL,
		RepoSubPath: cfg.RepoSubPath,
		GitSHA:      cfg.GitSHA,
		GitRef:      cfg.GitRef,
		Score:       m.Score,
		Rating:      m.Rating,
		GateStatus:  m.GateStatus,
		SmellCount:  m.SmellCount,
		Issues:      issues,
		LinterFixes: fixes,
		Hint:        hint,
	}
}

// WriteCQProductReport 写 HTML + 内嵌 JSON。
func WriteCQProductReport(rep CQProductReport) (string, error) {
	dir := os.TempDir()
	htmlPath := filepath.Join(dir, "code_quality_report.html")
	raw, err := json.Marshal(rep)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	b.WriteString(`<!DOCTYPE html>
<html lang="zh-CN"><head><meta charset="utf-8"/>
<title>代码质量 · 异味明细</title>
<style>
body{font-family:ui-sans-serif,system-ui,sans-serif;margin:24px;color:#1d2129;background:#f7f8fa}
h1{font-size:20px;margin:0 0 8px}
.meta{color:#86909c;font-size:13px;margin-bottom:16px}
.cards{display:flex;gap:12px;flex-wrap:wrap;margin-bottom:16px}
.card{background:#fff;border:1px solid #e5e6eb;padding:12px 16px;min-width:88px}
.card b{display:block;font-size:22px;font-variant-numeric:tabular-nums}
.hint{background:#fff;border:1px solid #e5e6eb;padding:12px;margin-bottom:16px;font-size:13px}
table{width:100%;border-collapse:collapse;background:#fff;border:1px solid #e5e6eb;font-size:13px}
th,td{padding:8px 10px;border-bottom:1px solid #e5e6eb;text-align:left;vertical-align:top}
th{background:#fafafa;color:#4e5969;font-weight:600}
code{font-family:ui-monospace,Menlo,monospace;font-size:12px}
.fix{color:#0e42d2}
a{color:#722ED1}
</style></head><body>
`)
	fmt.Fprintf(&b, "<h1>代码质量 · 异味明细</h1>\n")
	ref := common.PickBrowseRef(rep.GitSHA, rep.GitRef)
	fmt.Fprintf(&b, `<p class="meta">工具 <code>%s</code> · rating=%s · gate=%s</p>`,
		html.EscapeString(rep.Tool), html.EscapeString(rep.Rating), html.EscapeString(rep.GateStatus))
	b.WriteString(`<div class="cards">`)
	fmt.Fprintf(&b, `<div class="card"><span>异味</span><b>%d</b></div>`, rep.SmellCount)
	fmt.Fprintf(&b, `<div class="card"><span>得分</span><b>%.0f</b></div>`, rep.Score)
	fmt.Fprintf(&b, `<div class="card"><span>等级</span><b>%s</b></div>`, html.EscapeString(rep.Rating))
	b.WriteString(`</div>`)
	fmt.Fprintf(&b, `<div class="hint">%s</div>`, html.EscapeString(rep.Hint))

	b.WriteString(`<h2 style="font-size:16px">规则修复建议（先修这些）</h2>`)
	b.WriteString(`<table><thead><tr><th>Linter</th><th>次数</th><th>示例文件</th><th>怎么修</th></tr></thead><tbody>`)
	if len(rep.LinterFixes) == 0 {
		b.WriteString(`<tr><td colspan="4">无异味</td></tr>`)
	}
	for _, f := range rep.LinterFixes {
		fmt.Fprintf(&b, `<tr><td><code>%s</code></td><td>%d</td><td><code>%s</code></td><td class="fix">%s</td></tr>`,
			html.EscapeString(f.Linter), f.Count,
			html.EscapeString(strings.Join(f.SampleFiles, ", ")),
			html.EscapeString(f.FixHint),
		)
	}
	b.WriteString(`</tbody></table>`)

	b.WriteString(`<h2 style="font-size:16px;margin-top:24px">问题清单</h2>`)
	b.WriteString(`<table><thead><tr><th>Linter</th><th>位置</th><th>说明 / 怎么修</th></tr></thead><tbody>`)
	show := rep.Issues
	const maxRows = 200
	if len(show) > maxRows {
		show = show[:maxRows]
	}
	if len(show) == 0 {
		b.WriteString(`<tr><td colspan="3">无异味</td></tr>`)
	}
	for _, iss := range show {
		locLabel := iss.File
		if iss.Line > 0 {
			locLabel = fmt.Sprintf("%s:%d", iss.File, iss.Line)
		}
		locHTML := "<code>" + html.EscapeString(locLabel) + "</code>"
		if href := common.BuildSourceBrowseURLWithSub(rep.RepoURL, ref, iss.File, "", iss.Line); href != "" {
			locHTML = fmt.Sprintf(`<a href="%s" target="_blank" rel="noopener"><code>%s</code></a>`, html.EscapeString(href), html.EscapeString(locLabel))
		}
		fmt.Fprintf(&b, `<tr><td><code>%s</code></td><td>%s</td><td class="fix">%s</td></tr>`,
			html.EscapeString(iss.Linter), locHTML, html.EscapeString(iss.FixHint),
		)
	}
	b.WriteString(`</tbody></table>`)
	b.WriteString("\n<script type=\"application/json\" id=\"code-quality-data\">")
	b.Write(raw)
	b.WriteString("</script>\n</body></html>\n")
	if err := os.WriteFile(htmlPath, []byte(b.String()), 0o644); err != nil {
		return "", err
	}
	return htmlPath, nil
}
