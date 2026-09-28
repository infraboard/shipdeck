package common

import (
	"encoding/json"
	"fmt"
	"html"
	"os"
	"path/filepath"
	"strings"
)

// UnitFailure 单测失败明细（跨语言产品报告 / UnitTestDrawer）。
type UnitFailure struct {
	Package string  `json:"package"`
	Test    string  `json:"test"`
	File    string  `json:"file,omitempty"`
	Line    int     `json:"line,omitempty"`
	Elapsed float64 `json:"elapsed_sec,omitempty"`
	Output  string  `json:"output,omitempty"`
	FixHint string  `json:"fix_hint"`
}

// UnitCase 单测用例一行（通过 / 失败 / 跳过），抽屉「用例明细」用。
type UnitCase struct {
	Package string  `json:"package"`
	Test    string  `json:"test"`
	Status  string  `json:"status"` // pass | fail | skip
	File    string  `json:"file,omitempty"`
	Line    int     `json:"line,omitempty"`
	Elapsed float64 `json:"elapsed_sec,omitempty"`
	Output  string  `json:"output,omitempty"`
	FixHint string  `json:"fix_hint,omitempty"`
}

// UnitProductReport 单测产品报告：#unit-test-data。
type UnitProductReport struct {
	Tool       string        `json:"tool"`
	RepoURL    string        `json:"repo_url,omitempty"`
	GitSHA     string        `json:"git_sha,omitempty"`
	GitRef     string        `json:"git_ref,omitempty"`
	Total      int           `json:"total"`
	Passed     int           `json:"passed"`
	Failed     int           `json:"failed"`
	Skipped    int           `json:"skipped"`
	PassRate   float64       `json:"pass_rate"`
	DurationMs int64         `json:"duration_ms"`
	Failures   []UnitFailure `json:"failures"`
	Cases      []UnitCase    `json:"cases,omitempty"` // 含通过用例；旧报告可能为空
	Hint       string        `json:"hint"`
}

// WriteUnitProductReport 写 HTML（内嵌 JSON）供上传与抽屉解析。
func WriteUnitProductReport(rep UnitProductReport) (string, error) {
	if strings.TrimSpace(rep.Hint) == "" {
		if rep.Failed > 0 {
			rep.Hint = "优先修失败用例：本地复现 → 修断言/逻辑 → 再跑流水线，确认 failed 降为 0。"
		} else {
			rep.Hint = "全部通过。下方「通过」列表可核对跑过哪些用例；改代码后本地重跑再推送。"
		}
	}
	dir := os.TempDir()
	htmlPath := filepath.Join(dir, "unit_test_report.html")
	raw, err := json.Marshal(rep)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	b.WriteString(`<!DOCTYPE html>
<html lang="zh-CN"><head><meta charset="utf-8"/>
<title>单元测试 · 用例明细</title>
<style>
body{font-family:ui-sans-serif,system-ui,sans-serif;margin:24px;color:#1d2129;background:#f7f8fa}
h1{font-size:20px;margin:0 0 8px}
h2{font-size:16px;margin:20px 0 8px}
.meta{color:#86909c;font-size:13px;margin-bottom:16px}
.cards{display:flex;gap:12px;flex-wrap:wrap;margin-bottom:16px}
.card{background:#fff;border:1px solid #e5e6eb;padding:12px 16px;min-width:88px}
.card b{display:block;font-size:22px;font-variant-numeric:tabular-nums}
.card.fail b{color:#f53f3f}.card.ok b{color:#00b42a}
.hint{background:#fff;border:1px solid #e5e6eb;padding:12px;margin-bottom:16px;font-size:13px}
table{width:100%;border-collapse:collapse;background:#fff;border:1px solid #e5e6eb;font-size:13px;margin-bottom:16px}
th,td{padding:8px 10px;border-bottom:1px solid #e5e6eb;text-align:left;vertical-align:top}
th{background:#fafafa;color:#4e5969;font-weight:600}
code{font-family:ui-monospace,Menlo,monospace;font-size:12px}
.fix{color:#0e42d2}
.tag{display:inline-block;padding:0 6px;font-size:12px;border:1px solid #e5e6eb}
.tag.pass{color:#00b42a;border-color:#b7f0c4}.tag.fail{color:#f53f3f;border-color:#fdcdc5}.tag.skip{color:#86909c}
pre{white-space:pre-wrap;background:#fafafa;border:1px solid #e5e6eb;padding:8px;font-size:12px;max-height:160px;overflow:auto}
</style></head><body>
`)
	fmt.Fprintf(&b, "<h1>单元测试 · 用例明细</h1>\n")
	fmt.Fprintf(&b, `<p class="meta">工具 <code>%s</code> · pass_rate=%.0f%%</p>`,
		html.EscapeString(rep.Tool), rep.PassRate*100)
	b.WriteString(`<div class="cards">`)
	fmt.Fprintf(&b, `<div class="card"><span>总计</span><b>%d</b></div>`, rep.Total)
	fmt.Fprintf(&b, `<div class="card ok"><span>通过</span><b>%d</b></div>`, rep.Passed)
	fmt.Fprintf(&b, `<div class="card fail"><span>失败</span><b>%d</b></div>`, rep.Failed)
	fmt.Fprintf(&b, `<div class="card"><span>跳过</span><b>%d</b></div>`, rep.Skipped)
	b.WriteString(`</div>`)
	fmt.Fprintf(&b, `<div class="hint">%s</div>`, html.EscapeString(rep.Hint))

	b.WriteString(`<h2>失败用例</h2>`)
	b.WriteString(`<table><thead><tr><th>包</th><th>用例</th><th>怎么修</th><th>输出摘录</th></tr></thead><tbody>`)
	if len(rep.Failures) == 0 {
		b.WriteString(`<tr><td colspan="4">无失败用例</td></tr>`)
	}
	for _, f := range rep.Failures {
		fmt.Fprintf(&b, `<tr><td><code>%s</code></td><td><code>%s</code></td><td class="fix">%s</td><td><pre>%s</pre></td></tr>`,
			html.EscapeString(f.Package),
			html.EscapeString(f.Test),
			html.EscapeString(f.FixHint),
			html.EscapeString(f.Output),
		)
	}
	b.WriteString(`</tbody></table>`)

	passed := filterUnitCases(rep.Cases, "pass")
	skipped := filterUnitCases(rep.Cases, "skip")
	b.WriteString(`<h2>通过用例</h2>`)
	b.WriteString(`<table><thead><tr><th>状态</th><th>包</th><th>用例</th><th>耗时</th></tr></thead><tbody>`)
	if len(passed) == 0 {
		if rep.Passed > 0 {
			b.WriteString(`<tr><td colspan="4">报告未包含通过用例名单（旧版插件）；请升级 go_unit_test 后重跑</td></tr>`)
		} else {
			b.WriteString(`<tr><td colspan="4">无通过用例</td></tr>`)
		}
	}
	for _, c := range passed {
		fmt.Fprintf(&b, `<tr><td><span class="tag pass">通过</span></td><td><code>%s</code></td><td><code>%s</code></td><td>%s</td></tr>`,
			html.EscapeString(c.Package),
			html.EscapeString(c.Test),
			html.EscapeString(formatElapsed(c.Elapsed)),
		)
	}
	b.WriteString(`</tbody></table>`)

	if len(skipped) > 0 || rep.Skipped > 0 {
		b.WriteString(`<h2>跳过用例</h2>`)
		b.WriteString(`<table><thead><tr><th>状态</th><th>包</th><th>用例</th></tr></thead><tbody>`)
		if len(skipped) == 0 {
			b.WriteString(`<tr><td colspan="3">有跳过计数但无名单（旧报告）</td></tr>`)
		}
		for _, c := range skipped {
			fmt.Fprintf(&b, `<tr><td><span class="tag skip">跳过</span></td><td><code>%s</code></td><td><code>%s</code></td></tr>`,
				html.EscapeString(c.Package),
				html.EscapeString(c.Test),
			)
		}
		b.WriteString(`</tbody></table>`)
	}

	b.WriteString("\n<script type=\"application/json\" id=\"unit-test-data\">")
	b.Write(raw)
	b.WriteString("</script>\n</body></html>\n")
	if err := os.WriteFile(htmlPath, []byte(b.String()), 0o644); err != nil {
		return "", err
	}
	return htmlPath, nil
}

func filterUnitCases(cases []UnitCase, status string) []UnitCase {
	out := make([]UnitCase, 0)
	for _, c := range cases {
		if strings.EqualFold(c.Status, status) {
			out = append(out, c)
		}
	}
	return out
}

func formatElapsed(sec float64) string {
	if sec <= 0 {
		return "—"
	}
	if sec < 0.001 {
		return "<1ms"
	}
	if sec < 1 {
		return fmt.Sprintf("%.0fms", sec*1000)
	}
	return fmt.Sprintf("%.2fs", sec)
}

// SastFinding 跨语言 SAST 明细（SastFindingsDrawer / #sast-findings-data）。
type SastFinding struct {
	Severity   string `json:"severity"`
	Confidence string `json:"confidence,omitempty"`
	RuleID     string `json:"rule_id"`
	Title      string `json:"title,omitempty"`
	File       string `json:"file"`
	Line       int    `json:"line"`
	Column     int    `json:"column,omitempty"`
	Code       string `json:"code,omitempty"`
	CWE        string `json:"cwe,omitempty"`
	CWEURL     string `json:"cwe_url,omitempty"`
	FixHint    string `json:"fix_hint"`
}

// SastRuleFix 按规则聚合。
type SastRuleFix struct {
	RuleID      string   `json:"rule_id"`
	SeverityMax string   `json:"severity_max"`
	Count       int      `json:"count"`
	SampleFiles []string `json:"sample_files,omitempty"`
	FixHint     string   `json:"fix_hint"`
	Title       string   `json:"title,omitempty"`
}

// SastProductReport SAST 产品报告。
type SastProductReport struct {
	Tool        string        `json:"tool"`
	RepoURL     string        `json:"repo_url,omitempty"`
	RepoSubPath string        `json:"repo_subpath,omitempty"`
	GitSHA      string        `json:"git_sha,omitempty"`
	GitRef      string        `json:"git_ref,omitempty"`
	Critical    int           `json:"critical"`
	High        int           `json:"high"`
	Medium      int           `json:"medium"`
	Low         int           `json:"low"`
	Findings    []SastFinding `json:"findings"`
	RuleFixes   []SastRuleFix `json:"rule_fixes"`
	Hint        string        `json:"hint"`
}

// WriteSastProductReport 写 HTML + #sast-findings-data。
func WriteSastProductReport(rep SastProductReport) (string, error) {
	if strings.TrimSpace(rep.Hint) == "" {
		rep.Hint = "优先按 rule_fixes / findings 的 file:line 修复；制品页「查看 SAST 明细」可跳转源码。"
	}
	if len(rep.RuleFixes) == 0 && len(rep.Findings) > 0 {
		rep.RuleFixes = AggregateSastRuleFixes(rep.Findings)
	}
	dir := os.TempDir()
	htmlPath := filepath.Join(dir, "sast_report.html")
	raw, err := json.Marshal(rep)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	b.WriteString(`<!DOCTYPE html>
<html lang="zh-CN"><head><meta charset="utf-8"/>
<title>SAST · 安全发现</title>
<style>
body{font-family:ui-sans-serif,system-ui,sans-serif;margin:24px;color:#1d2129;background:#f7f8fa}
h1{font-size:20px;margin:0 0 8px}.meta{color:#86909c;font-size:13px;margin-bottom:16px}
.cards{display:flex;gap:12px;flex-wrap:wrap;margin-bottom:16px}
.card{background:#fff;border:1px solid #e5e6eb;padding:12px 16px;min-width:72px}
.card b{display:block;font-size:20px;font-variant-numeric:tabular-nums}
.hint{background:#fff;border:1px solid #e5e6eb;padding:12px;margin-bottom:16px;font-size:13px}
table{width:100%;border-collapse:collapse;background:#fff;border:1px solid #e5e6eb;font-size:13px}
th,td{padding:8px 10px;border-bottom:1px solid #e5e6eb;text-align:left;vertical-align:top}
th{background:#fafafa;color:#4e5969}
code{font-family:ui-monospace,Menlo,monospace;font-size:12px}
</style></head><body>
`)
	fmt.Fprintf(&b, "<h1>SAST · 安全发现</h1>\n")
	fmt.Fprintf(&b, `<p class="meta">工具 <code>%s</code> · 共 %d 条</p>`,
		html.EscapeString(rep.Tool), len(rep.Findings))
	b.WriteString(`<div class="cards">`)
	fmt.Fprintf(&b, `<div class="card"><span>Critical</span><b>%d</b></div>`, rep.Critical)
	fmt.Fprintf(&b, `<div class="card"><span>High</span><b>%d</b></div>`, rep.High)
	fmt.Fprintf(&b, `<div class="card"><span>Medium</span><b>%d</b></div>`, rep.Medium)
	fmt.Fprintf(&b, `<div class="card"><span>Low</span><b>%d</b></div>`, rep.Low)
	b.WriteString(`</div>`)
	fmt.Fprintf(&b, `<div class="hint">%s</div>`, html.EscapeString(rep.Hint))
	b.WriteString(`<h2 style="font-size:16px">Findings</h2><table><thead><tr><th>级别</th><th>规则</th><th>位置</th><th>建议</th></tr></thead><tbody>`)
	if len(rep.Findings) == 0 {
		b.WriteString(`<tr><td colspan="4">无明细（仅有计数时请查看原始报告附件）</td></tr>`)
	}
	for _, f := range rep.Findings {
		loc := f.File
		if f.Line > 0 {
			loc = fmt.Sprintf("%s:%d", f.File, f.Line)
		}
		fmt.Fprintf(&b, `<tr><td>%s</td><td><code>%s</code></td><td><code>%s</code></td><td>%s</td></tr>`,
			html.EscapeString(f.Severity),
			html.EscapeString(f.RuleID),
			html.EscapeString(loc),
			html.EscapeString(f.FixHint),
		)
	}
	b.WriteString(`</tbody></table>`)
	b.WriteString("\n<script type=\"application/json\" id=\"sast-findings-data\">")
	b.Write(raw)
	b.WriteString("</script>\n</body></html>\n")
	if err := os.WriteFile(htmlPath, []byte(b.String()), 0o644); err != nil {
		return "", err
	}
	return htmlPath, nil
}

// AggregateSastRuleFixes 按 rule_id 聚合。
func AggregateSastRuleFixes(findings []SastFinding) []SastRuleFix {
	type acc struct {
		fix SastRuleFix
		seen map[string]struct{}
	}
	by := map[string]*acc{}
	order := []string{}
	for _, f := range findings {
		key := strings.TrimSpace(f.RuleID)
		if key == "" {
			key = f.File
		}
		a, ok := by[key]
		if !ok {
			a = &acc{
				fix: SastRuleFix{
					RuleID:      f.RuleID,
					SeverityMax: f.Severity,
					Title:       f.Title,
					FixHint:     f.FixHint,
				},
				seen: map[string]struct{}{},
			}
			by[key] = a
			order = append(order, key)
		}
		a.fix.Count++
		if f.File != "" {
			if _, exists := a.seen[f.File]; !exists && len(a.fix.SampleFiles) < 5 {
				a.seen[f.File] = struct{}{}
				a.fix.SampleFiles = append(a.fix.SampleFiles, f.File)
			}
		}
	}
	out := make([]SastRuleFix, 0, len(order))
	for _, k := range order {
		out = append(out, by[k].fix)
	}
	return out
}

// ScaFinding 跨语言 SCA 明细。
type ScaFinding struct {
	Severity         string `json:"severity"`
	Package          string `json:"package,omitempty"`
	Module           string `json:"module,omitempty"`
	InstalledVersion string `json:"installed_version,omitempty"`
	FixedVersion     string `json:"fixed_version,omitempty"`
	OSVID            string `json:"osv_id,omitempty"`
	Title            string `json:"title,omitempty"`
	File             string `json:"file,omitempty"`
	FixHint          string `json:"fix_hint"`
}

// ScaProductReport SCA 产品报告 #sca-findings-data。
type ScaProductReport struct {
	Tool     string       `json:"tool"`
	RepoURL  string       `json:"repo_url,omitempty"`
	GitSHA   string       `json:"git_sha,omitempty"`
	GitRef   string       `json:"git_ref,omitempty"`
	Critical int          `json:"critical"`
	High     int          `json:"high"`
	Medium   int          `json:"medium"`
	Low      int          `json:"low"`
	Findings []ScaFinding `json:"findings"`
	Hint     string       `json:"hint"`
}

// WriteScaProductReport 写 SCA 产品 HTML。
func WriteScaProductReport(rep ScaProductReport) (string, error) {
	if strings.TrimSpace(rep.Hint) == "" {
		rep.Hint = "按 severity 升级依赖或替换组件；制品页「查看 SCA 明细」可看包版本与建议。"
	}
	dir := os.TempDir()
	htmlPath := filepath.Join(dir, "sca_report.html")
	raw, err := json.Marshal(rep)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	b.WriteString(`<!DOCTYPE html><html lang="zh-CN"><head><meta charset="utf-8"/><title>SCA · 依赖漏洞</title>
<style>body{font-family:ui-sans-serif,system-ui,sans-serif;margin:24px;color:#1d2129;background:#f7f8fa}
.cards{display:flex;gap:12px;flex-wrap:wrap;margin:12px 0}.card{background:#fff;border:1px solid #e5e6eb;padding:12px 16px}
table{width:100%;border-collapse:collapse;background:#fff;border:1px solid #e5e6eb;font-size:13px}
th,td{padding:8px;border-bottom:1px solid #e5e6eb;text-align:left}code{font-size:12px}</style></head><body>`)
	fmt.Fprintf(&b, "<h1>SCA · 依赖漏洞</h1><p>工具 <code>%s</code></p>", html.EscapeString(rep.Tool))
	fmt.Fprintf(&b, `<div class="cards"><div class="card">C %d</div><div class="card">H %d</div><div class="card">M %d</div><div class="card">L %d</div></div>`,
		rep.Critical, rep.High, rep.Medium, rep.Low)
	fmt.Fprintf(&b, `<p>%s</p>`, html.EscapeString(rep.Hint))
	b.WriteString(`<table><thead><tr><th>级别</th><th>组件</th><th>建议</th></tr></thead><tbody>`)
	if len(rep.Findings) == 0 {
		b.WriteString(`<tr><td colspan="3">无明细</td></tr>`)
	}
	for _, f := range rep.Findings {
		pkg := f.Module
		if pkg == "" {
			pkg = f.Package
		}
		if f.InstalledVersion != "" {
			pkg += "@" + f.InstalledVersion
		}
		fmt.Fprintf(&b, `<tr><td>%s</td><td><code>%s</code></td><td>%s</td></tr>`,
			html.EscapeString(f.Severity), html.EscapeString(pkg), html.EscapeString(f.FixHint))
	}
	b.WriteString(`</tbody></table><script type="application/json" id="sca-findings-data">`)
	b.Write(raw)
	b.WriteString("</script></body></html>")
	if err := os.WriteFile(htmlPath, []byte(b.String()), 0o644); err != nil {
		return "", err
	}
	return htmlPath, nil
}

// CQIssue 代码质量问题。
type CQIssue struct {
	Severity string `json:"severity,omitempty"`
	Linter   string `json:"linter,omitempty"`
	Rule     string `json:"rule,omitempty"`
	File     string `json:"file"`
	Line     int    `json:"line"`
	Text     string `json:"text,omitempty"`
	FixHint  string `json:"fix_hint"`
}

// CQProductReport 代码质量 #code-quality-data。
type CQProductReport struct {
	Tool       string    `json:"tool"`
	RepoURL    string    `json:"repo_url,omitempty"`
	GitSHA     string    `json:"git_sha,omitempty"`
	GitRef     string    `json:"git_ref,omitempty"`
	Score      float64   `json:"score"`
	Rating     string    `json:"rating"`
	GateStatus string    `json:"gate_status"`
	SmellCount int       `json:"smell_count"`
	Issues     []CQIssue `json:"issues"`
	Hint       string    `json:"hint"`
}

// WriteCodeQualityProductReport 写代码质量产品 HTML。
func WriteCodeQualityProductReport(rep CQProductReport) (string, error) {
	if strings.TrimSpace(rep.Hint) == "" {
		rep.Hint = "按 issues 的 file:line 修复异味后重跑，确认 smells↓ / score↑。"
	}
	dir := os.TempDir()
	htmlPath := filepath.Join(dir, "code_quality_report.html")
	raw, err := json.Marshal(rep)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	b.WriteString(`<!DOCTYPE html><html lang="zh-CN"><head><meta charset="utf-8"/><title>代码质量</title>
<style>body{font-family:ui-sans-serif,system-ui,sans-serif;margin:24px;color:#1d2129;background:#f7f8fa}
table{width:100%;border-collapse:collapse;background:#fff;border:1px solid #e5e6eb;font-size:13px}
th,td{padding:8px;border-bottom:1px solid #e5e6eb;text-align:left}code{font-size:12px}</style></head><body>`)
	fmt.Fprintf(&b, "<h1>代码质量</h1><p>工具 <code>%s</code> · score=%.0f · rating=%s · smells=%d · gate=%s</p>",
		html.EscapeString(rep.Tool), rep.Score, html.EscapeString(rep.Rating), rep.SmellCount, html.EscapeString(rep.GateStatus))
	fmt.Fprintf(&b, `<p>%s</p>`, html.EscapeString(rep.Hint))
	b.WriteString(`<table><thead><tr><th>规则</th><th>位置</th><th>建议</th></tr></thead><tbody>`)
	if len(rep.Issues) == 0 {
		b.WriteString(`<tr><td colspan="3">无明细</td></tr>`)
	}
	for _, iss := range rep.Issues {
		loc := iss.File
		if iss.Line > 0 {
			loc = fmt.Sprintf("%s:%d", iss.File, iss.Line)
		}
		rule := iss.Rule
		if rule == "" {
			rule = iss.Linter
		}
		fmt.Fprintf(&b, `<tr><td><code>%s</code></td><td><code>%s</code></td><td>%s</td></tr>`,
			html.EscapeString(rule), html.EscapeString(loc), html.EscapeString(iss.FixHint))
	}
	b.WriteString(`</tbody></table><script type="application/json" id="code-quality-data">`)
	b.Write(raw)
	b.WriteString("</script></body></html>")
	if err := os.WriteFile(htmlPath, []byte(b.String()), 0o644); err != nil {
		return "", err
	}
	return htmlPath, nil
}
