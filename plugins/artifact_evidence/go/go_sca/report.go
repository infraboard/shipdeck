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

// ModuleFixHint 按依赖模块聚合的升级建议。
type ModuleFixHint struct {
	Module           string   `json:"module"`
	InstalledVersion string   `json:"installed_version,omitempty"`
	FixedVersion     string   `json:"fixed_version,omitempty"`
	SeverityMax      string   `json:"severity_max"`
	VulnCount        int      `json:"vuln_count"`
	OSVIDs           []string `json:"osv_ids,omitempty"`
	FixHint          string   `json:"fix_hint"`
}

// ScaProductReport 产品 HTML / AI 清单内嵌 JSON。
type ScaProductReport struct {
	Tool         string          `json:"tool"`
	RepoURL      string          `json:"repo_url,omitempty"`
	RepoSubPath  string          `json:"repo_subpath,omitempty"`
	GitSHA       string          `json:"git_sha,omitempty"`
	GitRef       string          `json:"git_ref,omitempty"`
	Critical     int             `json:"critical"`
	High         int             `json:"high"`
	Medium       int             `json:"medium"`
	Low          int             `json:"low"`
	Findings     []ScaFinding    `json:"findings"`
	ModuleFixes  []ModuleFixHint `json:"module_fixes"`
	Hint         string          `json:"hint"`
}

func severityRankSCA(s string) int {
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

func buildScaProductReport(cfg common.ReportConfig, m scaMetrics) ScaProductReport {
	findings := append([]ScaFinding(nil), m.Findings...)
	for i := range findings {
		if findings[i].File != "" {
			rel := common.ToRepoRelativePath(findings[i].File, cfg.Workspace)
			rel = common.JoinRepoSubPath(rel, cfg.RepoSubPath)
			if rel != "" {
				findings[i].File = rel
				findings[i].FixHint = scaFixHint(
					findings[i].Module,
					findings[i].InstalledVersion,
					findings[i].FixedVersion,
					findings[i].OSVID,
					findings[i].File,
					findings[i].Line,
				)
			}
		}
	}
	sort.SliceStable(findings, func(i, j int) bool {
		ri, rj := severityRankSCA(findings[i].Severity), severityRankSCA(findings[j].Severity)
		if ri != rj {
			return ri < rj
		}
		if findings[i].Module != findings[j].Module {
			return findings[i].Module < findings[j].Module
		}
		return findings[i].OSVID < findings[j].OSVID
	})
	hint := "优先按 module_fixes 升级依赖；制品页「查看 SCA 明细」对照 OSV/调用点；AI 用 list_sca_findings"
	return ScaProductReport{
		Tool:        firstNonEmpty(cfg.Tool, "govulncheck"),
		RepoURL:     strings.TrimSpace(cfg.RepoURL),
		RepoSubPath: strings.Trim(strings.TrimSpace(cfg.RepoSubPath), "/"),
		GitSHA:      strings.TrimSpace(cfg.GitSHA),
		GitRef:      strings.TrimSpace(cfg.GitRef),
		Critical:    m.Critical,
		High:        m.High,
		Medium:      m.Medium,
		Low:         m.Low,
		Findings:    findings,
		ModuleFixes: aggregateModuleFixes(findings),
		Hint:        hint,
	}
}

func aggregateModuleFixes(findings []ScaFinding) []ModuleFixHint {
	type acc struct {
		hint ModuleFixHint
		rank int
		ids  map[string]struct{}
	}
	by := map[string]*acc{}
	order := []string{}
	for _, f := range findings {
		key := f.Module
		if key == "" {
			key = f.OSVID
		}
		a, ok := by[key]
		if !ok {
			a = &acc{
				hint: ModuleFixHint{
					Module:           f.Module,
					InstalledVersion: f.InstalledVersion,
					FixedVersion:     f.FixedVersion,
					SeverityMax:      f.Severity,
					FixHint:          f.FixHint,
				},
				rank: severityRankSCA(f.Severity),
				ids:  map[string]struct{}{},
			}
			by[key] = a
			order = append(order, key)
		}
		a.hint.VulnCount++
		if f.OSVID != "" {
			if _, exists := a.ids[f.OSVID]; !exists {
				a.ids[f.OSVID] = struct{}{}
				a.hint.OSVIDs = append(a.hint.OSVIDs, f.OSVID)
			}
		}
		if severityRankSCA(f.Severity) < a.rank {
			a.rank = severityRankSCA(f.Severity)
			a.hint.SeverityMax = f.Severity
			a.hint.FixHint = f.FixHint
		}
		// 取「更高」的修复版本字符串（简单：非空优先；多条时保留已有）
		if a.hint.FixedVersion == "" && f.FixedVersion != "" {
			a.hint.FixedVersion = f.FixedVersion
			a.hint.FixHint = f.FixHint
		}
		if a.hint.InstalledVersion == "" && f.InstalledVersion != "" {
			a.hint.InstalledVersion = f.InstalledVersion
		}
	}
	out := make([]ModuleFixHint, 0, len(order))
	for _, k := range order {
		out = append(out, by[k].hint)
	}
	sort.SliceStable(out, func(i, j int) bool {
		ri, rj := severityRankSCA(out[i].SeverityMax), severityRankSCA(out[j].SeverityMax)
		if ri != rj {
			return ri < rj
		}
		if out[i].VulnCount != out[j].VulnCount {
			return out[i].VulnCount > out[j].VulnCount
		}
		return out[i].Module < out[j].Module
	})
	return out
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

// WriteScaProductReport 写 HTML（主）+ JSON。
func WriteScaProductReport(rep ScaProductReport) (string, error) {
	dir := os.TempDir()
	htmlPath := filepath.Join(dir, "sca_report.html")
	jsonPath := filepath.Join(dir, "sca_report.json")
	raw, err := json.Marshal(rep)
	if err != nil {
		return "", err
	}
	if err := os.WriteFile(jsonPath, raw, 0o644); err != nil {
		return "", err
	}

	ref := common.PickBrowseRef(rep.GitSHA, rep.GitRef)
	var b strings.Builder
	b.WriteString(`<!DOCTYPE html>
<html lang="zh-CN"><head><meta charset="utf-8"/>
<title>SCA · 依赖漏洞明细</title>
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
	fmt.Fprintf(&b, "<h1>SCA · 依赖漏洞明细</h1>\n")
	metaExtra := ""
	if rep.RepoURL != "" && ref != "" {
		if tree := common.BuildSourceBrowseURLWithSub(rep.RepoURL, ref, "", rep.RepoSubPath, 0); tree != "" {
			metaExtra = fmt.Sprintf(` · <a href="%s" target="_blank" rel="noopener">打开仓库 @ %s</a>`, html.EscapeString(tree), html.EscapeString(shortRef(ref)))
		}
	}
	fmt.Fprintf(&b, `<p class="meta">工具 <code>%s</code> · 先按模块升级，再按 OSV / 调用点验收%s</p>`, html.EscapeString(rep.Tool), metaExtra)
	b.WriteString(`<div class="cards">`)
	fmt.Fprintf(&b, `<div class="card crit"><span>严重</span><b>%d</b></div>`, rep.Critical)
	fmt.Fprintf(&b, `<div class="card high"><span>高危</span><b>%d</b></div>`, rep.High)
	fmt.Fprintf(&b, `<div class="card"><span>中危</span><b>%d</b></div>`, rep.Medium)
	fmt.Fprintf(&b, `<div class="card"><span>低危</span><b>%d</b></div>`, rep.Low)
	b.WriteString(`</div>`)
	fmt.Fprintf(&b, `<div class="hint">%s</div>`, html.EscapeString(rep.Hint))

	b.WriteString(`<h2 style="font-size:16px">模块升级建议（先修这些）</h2>`)
	b.WriteString(`<table><thead><tr><th>严重度</th><th>模块</th><th>当前 → 修复</th><th>漏洞数</th><th>怎么修</th></tr></thead><tbody>`)
	if len(rep.ModuleFixes) == 0 {
		b.WriteString(`<tr><td colspan="5">无漏洞</td></tr>`)
	}
	for _, r := range rep.ModuleFixes {
		ver := html.EscapeString(r.InstalledVersion)
		if ver == "" {
			ver = "—"
		}
		fix := html.EscapeString(r.FixedVersion)
		if fix == "" {
			fix = "无修复版本"
		}
		fmt.Fprintf(&b, `<tr><td class="sev %s">%s</td><td><code>%s</code></td><td>%s → <strong>%s</strong></td><td>%d</td><td class="fix">%s</td></tr>`,
			html.EscapeString(r.SeverityMax),
			html.EscapeString(r.SeverityMax),
			html.EscapeString(r.Module),
			ver,
			fix,
			r.VulnCount,
			html.EscapeString(r.FixHint),
		)
	}
	b.WriteString(`</tbody></table>`)

	b.WriteString(`<h2 style="font-size:16px;margin-top:24px">漏洞清单</h2>`)
	b.WriteString(`<table><thead><tr><th>严重度</th><th>OSV</th><th>模块 / 位置</th><th>说明 / 怎么修</th></tr></thead><tbody>`)
	show := rep.Findings
	const maxRows = 200
	truncated := false
	if len(show) > maxRows {
		show = show[:maxRows]
		truncated = true
	}
	if len(show) == 0 {
		b.WriteString(`<tr><td colspan="4">无漏洞</td></tr>`)
	}
	for _, f := range show {
		osvHTML := "<code>" + html.EscapeString(f.OSVID) + "</code>"
		if f.PrimaryURL != "" {
			osvHTML = fmt.Sprintf(`<a href="%s" target="_blank" rel="noopener"><code>%s</code></a>`, html.EscapeString(f.PrimaryURL), html.EscapeString(f.OSVID))
		}
		loc := html.EscapeString(f.Module)
		if f.InstalledVersion != "" {
			loc += " @" + html.EscapeString(f.InstalledVersion)
		}
		if f.FixedVersion != "" {
			loc += " → " + html.EscapeString(f.FixedVersion)
		}
		if f.File != "" {
			locLabel := f.File
			if f.Line > 0 {
				locLabel = fmt.Sprintf("%s:%d", f.File, f.Line)
			}
			locHTML := "<code>" + html.EscapeString(locLabel) + "</code>"
			if href := common.BuildSourceBrowseURLWithSub(rep.RepoURL, ref, f.File, "", f.Line); href != "" {
				locHTML = fmt.Sprintf(`<a href="%s" target="_blank" rel="noopener"><code>%s</code></a>`, html.EscapeString(href), html.EscapeString(locLabel))
			}
			loc += "<br/>" + locHTML
		}
		desc := f.FixHint
		if f.Title != "" {
			desc = f.Title + " · " + f.FixHint
		}
		fmt.Fprintf(&b, `<tr><td class="sev %s">%s</td><td>%s</td><td>%s</td><td>%s</td></tr>`,
			html.EscapeString(f.Severity),
			html.EscapeString(f.Severity),
			osvHTML,
			loc,
			html.EscapeString(desc),
		)
	}
	b.WriteString(`</tbody></table>`)
	if truncated {
		fmt.Fprintf(&b, `<p class="meta">清单已截断至 %d 条；完整数据见内嵌 JSON / list_sca_findings</p>`, maxRows)
	}

	b.WriteString("\n<script type=\"application/json\" id=\"sca-findings-data\">")
	b.Write(raw)
	b.WriteString("</script>\n</body></html>\n")

	if err := os.WriteFile(htmlPath, []byte(b.String()), 0o644); err != nil {
		return "", err
	}
	return htmlPath, nil
}
