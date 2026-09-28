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

// RuleFixHint 按规则聚合的修复建议。
type RuleFixHint struct {
	RuleID      string   `json:"rule_id"`
	SeverityMax string   `json:"severity_max"`
	Count       int      `json:"count"`
	SampleFiles []string `json:"sample_files,omitempty"`
	FixHint     string   `json:"fix_hint"`
	Title       string   `json:"title,omitempty"`
}

// SastProductReport 产品 HTML / AI 清单内嵌 JSON。
type SastProductReport struct {
	Tool        string         `json:"tool"`
	RepoURL     string         `json:"repo_url,omitempty"`
	RepoSubPath string         `json:"repo_subpath,omitempty"`
	GitSHA      string         `json:"git_sha,omitempty"`
	GitRef      string         `json:"git_ref,omitempty"`
	Critical    int            `json:"critical"`
	High        int            `json:"high"`
	Medium      int            `json:"medium"`
	Low         int            `json:"low"`
	Findings    []SastFinding  `json:"findings"`
	RuleFixes   []RuleFixHint  `json:"rule_fixes"`
	Hint        string         `json:"hint"`
}

func severityRank(s string) int {
	switch strings.ToUpper(strings.TrimSpace(s)) {
	case "CRITICAL":
		return 0
	case "HIGH":
		return 1
	case "MEDIUM":
		return 2
	default:
		return 3
	}
}

func buildSastProductReport(tool string, m sevMetrics, cfg common.ReportConfig) SastProductReport {
	findings := append([]SastFinding(nil), m.Findings...)
	for i := range findings {
		rel := common.ToRepoRelativePath(findings[i].File, cfg.Workspace)
		rel = common.JoinRepoSubPath(rel, cfg.RepoSubPath)
		if rel != "" {
			findings[i].File = rel
		}
		// 刷新 fix_hint 中的定位（已用相对路径更易读）
		if findings[i].RuleID != "" && findings[i].File != "" {
			findings[i].FixHint = sastFixHint(findings[i].RuleID, findings[i].File, findings[i].Line, findings[i].Title)
		}
	}
	sort.SliceStable(findings, func(i, j int) bool {
		ri, rj := severityRank(findings[i].Severity), severityRank(findings[j].Severity)
		if ri != rj {
			return ri < rj
		}
		if findings[i].RuleID != findings[j].RuleID {
			return findings[i].RuleID < findings[j].RuleID
		}
		if findings[i].File != findings[j].File {
			return findings[i].File < findings[j].File
		}
		return findings[i].Line < findings[j].Line
	})
	hint := "优先按 rule_fixes 修高频规则；制品页「查看 SAST 明细」点位置跳转仓库源码；AI 用 list_sast_findings"
	if strings.TrimSpace(cfg.RepoURL) == "" {
		hint += "（未注入 repo_url/git_url 时，抽屉会用应用仓库地址拼链接）"
	}
	return SastProductReport{
		Tool:        firstNonEmpty(tool, "gosec"),
		RepoURL:     strings.TrimSpace(cfg.RepoURL),
		RepoSubPath: strings.Trim(strings.TrimSpace(cfg.RepoSubPath), "/"),
		GitSHA:      strings.TrimSpace(cfg.GitSHA),
		GitRef:      strings.TrimSpace(cfg.GitRef),
		Critical:    m.Critical,
		High:        m.High,
		Medium:      m.Medium,
		Low:         m.Low,
		Findings:    findings,
		RuleFixes:   aggregateRuleFixes(findings),
		Hint:        hint,
	}
}

func aggregateRuleFixes(findings []SastFinding) []RuleFixHint {
	type acc struct {
		hint RuleFixHint
		rank int
		seen map[string]struct{}
	}
	by := map[string]*acc{}
	order := []string{}
	for _, f := range findings {
		key := f.RuleID
		if key == "" {
			key = f.File + ":" + strconvItoa(f.Line)
		}
		a, ok := by[key]
		if !ok {
			a = &acc{
				hint: RuleFixHint{
					RuleID:      f.RuleID,
					SeverityMax: f.Severity,
					Title:       f.Title,
					FixHint:     f.FixHint,
					SampleFiles: nil,
				},
				rank: severityRank(f.Severity),
				seen: map[string]struct{}{},
			}
			by[key] = a
			order = append(order, key)
		}
		a.hint.Count++
		if severityRank(f.Severity) < a.rank {
			a.rank = severityRank(f.Severity)
			a.hint.SeverityMax = f.Severity
			a.hint.FixHint = f.FixHint
			a.hint.Title = f.Title
		}
		if f.File != "" {
			if _, exists := a.seen[f.File]; !exists && len(a.hint.SampleFiles) < 5 {
				a.seen[f.File] = struct{}{}
				a.hint.SampleFiles = append(a.hint.SampleFiles, f.File)
			}
		}
	}
	out := make([]RuleFixHint, 0, len(order))
	for _, k := range order {
		out = append(out, by[k].hint)
	}
	sort.SliceStable(out, func(i, j int) bool {
		ri, rj := severityRank(out[i].SeverityMax), severityRank(out[j].SeverityMax)
		if ri != rj {
			return ri < rj
		}
		if out[i].Count != out[j].Count {
			return out[i].Count > out[j].Count
		}
		return out[i].RuleID < out[j].RuleID
	})
	return out
}

func strconvItoa(n int) string {
	return fmt.Sprintf("%d", n)
}

func firstNonEmpty(ss ...string) string {
	for _, s := range ss {
		if strings.TrimSpace(s) != "" {
			return strings.TrimSpace(s)
		}
	}
	return ""
}

func shortRef(ref string) string {
	ref = strings.TrimSpace(ref)
	if len(ref) > 12 && isHexish(ref) {
		return ref[:7]
	}
	return ref
}

func isHexish(s string) bool {
	for _, c := range s {
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') && (c < 'A' || c > 'F') {
			return false
		}
	}
	return true
}

// WriteSastProductReport 写 HTML（主）+ JSON；返回 HTML 路径供上传。
func WriteSastProductReport(rep SastProductReport) (string, error) {
	dir := os.TempDir()
	htmlPath := filepath.Join(dir, "sast_report.html")
	jsonPath := filepath.Join(dir, "sast_report.json")
	raw, err := json.Marshal(rep)
	if err != nil {
		return "", err
	}
	if err := os.WriteFile(jsonPath, raw, 0o644); err != nil {
		return "", err
	}

	var b strings.Builder
	b.WriteString(`<!DOCTYPE html>
<html lang="zh-CN"><head><meta charset="utf-8"/>
<title>SAST · 问题明细</title>
<style>
body{font-family:ui-sans-serif,system-ui,sans-serif;margin:24px;color:#1d2129;background:#f7f8fa}
h1{font-size:20px;margin:0 0 8px}
.meta{color:#86909c;font-size:13px;margin-bottom:16px}
.cards{display:flex;gap:12px;flex-wrap:wrap;margin-bottom:16px}
.card{background:#fff;border:1px solid #e5e6eb;padding:12px 16px;min-width:88px}
.card b{display:block;font-size:22px;font-variant-numeric:tabular-nums}
.card.crit b{color:#f53f3f}.card.high b{color:#ff7d00}
.hint{background:#fff;border:1px solid #e5e6eb;padding:12px;margin-bottom:16px;font-size:13px}
table{width:100%;border-collapse:collapse;background:#fff;border:1px solid #e5e6eb;font-size:13px}
th,td{padding:8px 10px;border-bottom:1px solid #e5e6eb;text-align:left;vertical-align:top}
th{background:#fafafa;color:#4e5969;font-weight:600}
.sev{font-weight:600;font-size:12px}
.sev.CRITICAL{color:#f53f3f}.sev.HIGH{color:#ff7d00}.sev.MEDIUM{color:#f7ba1e}.sev.LOW{color:#86909c}
code{font-family:ui-monospace,Menlo,monospace;font-size:12px}
.fix{color:#0e42d2}
a{color:#722ED1}
</style></head><body>
`)
	fmt.Fprintf(&b, "<h1>SAST · 问题明细</h1>\n")
	ref := common.PickBrowseRef(rep.GitSHA, rep.GitRef)
	metaExtra := ""
	if rep.RepoURL != "" && ref != "" {
		if tree := common.BuildSourceBrowseURL(rep.RepoURL, ref, "", 0); tree != "" {
			metaExtra = fmt.Sprintf(` · <a href="%s" target="_blank" rel="noopener">打开仓库 @ %s</a>`, html.EscapeString(tree), html.EscapeString(shortRef(ref)))
		}
	}
	fmt.Fprintf(&b, `<p class="meta">工具 <code>%s</code> · 优先按规则聚合修复，再逐条 file:line 验收%s</p>`, html.EscapeString(rep.Tool), metaExtra)
	b.WriteString(`<div class="cards">`)
	fmt.Fprintf(&b, `<div class="card crit"><span>严重</span><b>%d</b></div>`, rep.Critical)
	fmt.Fprintf(&b, `<div class="card high"><span>高危</span><b>%d</b></div>`, rep.High)
	fmt.Fprintf(&b, `<div class="card"><span>中危</span><b>%d</b></div>`, rep.Medium)
	fmt.Fprintf(&b, `<div class="card"><span>低危</span><b>%d</b></div>`, rep.Low)
	b.WriteString(`</div>`)
	fmt.Fprintf(&b, `<div class="hint">%s</div>`, html.EscapeString(rep.Hint))

	b.WriteString(`<h2 style="font-size:16px">规则修复建议（先修这些）</h2>`)
	b.WriteString(`<table><thead><tr><th>严重度</th><th>规则</th><th>次数</th><th>示例文件</th><th>怎么修</th></tr></thead><tbody>`)
	if len(rep.RuleFixes) == 0 {
		b.WriteString(`<tr><td colspan="5">无问题</td></tr>`)
	}
	for _, r := range rep.RuleFixes {
		fmt.Fprintf(&b, `<tr><td class="sev %s">%s</td><td><code>%s</code></td><td>%d</td><td><code>%s</code></td><td class="fix">%s</td></tr>`,
			html.EscapeString(r.SeverityMax),
			html.EscapeString(r.SeverityMax),
			html.EscapeString(r.RuleID),
			r.Count,
			html.EscapeString(strings.Join(r.SampleFiles, ", ")),
			html.EscapeString(r.FixHint),
		)
	}
	b.WriteString(`</tbody></table>`)

	b.WriteString(`<h2 style="font-size:16px;margin-top:24px">问题清单</h2>`)
	b.WriteString(`<table><thead><tr><th>严重度</th><th>规则</th><th>位置</th><th>说明 / 怎么修</th></tr></thead><tbody>`)
	show := rep.Findings
	const maxRows = 200
	truncated := false
	if len(show) > maxRows {
		show = show[:maxRows]
		truncated = true
	}
	if len(show) == 0 {
		b.WriteString(`<tr><td colspan="4">无问题</td></tr>`)
	}
	for _, f := range show {
		locLabel := f.File
		if f.Line > 0 {
			locLabel = fmt.Sprintf("%s:%d", f.File, f.Line)
		}
		locHTML := "<code>" + html.EscapeString(locLabel) + "</code>"
		if href := common.BuildSourceBrowseURLWithSub(rep.RepoURL, ref, f.File, "", f.Line); href != "" {
			locHTML = fmt.Sprintf(`<a href="%s" target="_blank" rel="noopener"><code>%s</code></a>`, html.EscapeString(href), html.EscapeString(locLabel))
		}
		desc := f.FixHint
		if f.Title != "" && f.Title != f.FixHint {
			desc = f.Title + " · " + f.FixHint
		}
		cwe := ""
		if f.CWE != "" {
			if f.CWEURL != "" {
				cwe = fmt.Sprintf(` · <a href="%s" target="_blank" rel="noopener">CWE-%s</a>`, html.EscapeString(f.CWEURL), html.EscapeString(f.CWE))
			} else {
				cwe = " · CWE-" + html.EscapeString(f.CWE)
			}
		}
		fmt.Fprintf(&b, `<tr><td class="sev %s">%s</td><td><code>%s</code></td><td>%s%s</td><td>%s</td></tr>`,
			html.EscapeString(f.Severity),
			html.EscapeString(f.Severity),
			html.EscapeString(f.RuleID),
			locHTML,
			cwe,
			html.EscapeString(desc),
		)
	}
	b.WriteString(`</tbody></table>`)
	if truncated {
		fmt.Fprintf(&b, `<p class="meta">清单已截断至 %d 条；完整数据见内嵌 JSON / list_sast_findings</p>`, maxRows)
	}

	b.WriteString("\n<script type=\"application/json\" id=\"sast-findings-data\">")
	b.Write(raw)
	b.WriteString("</script>\n")
	b.WriteString("\n<!-- AI digest\n```json\n")
	digest := map[string]any{
		"tool":       rep.Tool,
		"critical":   rep.Critical,
		"high":       rep.High,
		"rule_fixes": rep.RuleFixes,
		"top_findings": func() []SastFinding {
			if len(rep.Findings) > 40 {
				return rep.Findings[:40]
			}
			return rep.Findings
		}(),
	}
	dj, _ := json.MarshalIndent(digest, "", "  ")
	b.Write(dj)
	b.WriteString("\n```\n-->\n</body></html>\n")

	if err := os.WriteFile(htmlPath, []byte(b.String()), 0o644); err != nil {
		return "", err
	}
	return htmlPath, nil
}
