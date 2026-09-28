package main

import (
	"encoding/json"
	"fmt"
	"html"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// ImageFinding 单条可指导修复的漏洞（产品抽屉 / AI 清单）。
type ImageFinding struct {
	Severity         string `json:"severity"`
	VulnerabilityID  string `json:"vulnerability_id"`
	Title            string `json:"title,omitempty"`
	PkgName          string `json:"pkg_name"`
	InstalledVersion string `json:"installed_version,omitempty"`
	FixedVersion     string `json:"fixed_version,omitempty"`
	PrimaryURL       string `json:"primary_url,omitempty"`
	Target           string `json:"target,omitempty"`
	FixHint          string `json:"fix_hint"`
}

// ImageScanProductReport 内嵌 JSON + HTML 产品报告。
type ImageScanProductReport struct {
	TargetImage string         `json:"target_image"`
	Critical    int            `json:"critical"`
	High        int            `json:"high"`
	Medium      int            `json:"medium"`
	Low         int            `json:"low"`
	Findings    []ImageFinding `json:"findings"`
	// PackageFixes 按包聚合的升级建议（优先修这些）。
	PackageFixes []PackageFixHint `json:"package_fixes"`
	Hint         string           `json:"hint"`
}

// PackageFixHint 同一包的合并修复建议。
type PackageFixHint struct {
	PkgName          string   `json:"pkg_name"`
	InstalledVersion string   `json:"installed_version,omitempty"`
	FixedVersion     string   `json:"fixed_version,omitempty"`
	SeverityMax      string   `json:"severity_max"`
	VulnCount        int      `json:"vuln_count"`
	VulnerabilityIDs []string `json:"vulnerability_ids"`
	FixHint          string   `json:"fix_hint"`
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

func fixHintFor(pkg, installed, fixed string) string {
	pkg = strings.TrimSpace(pkg)
	fixed = strings.TrimSpace(fixed)
	installed = strings.TrimSpace(installed)
	if fixed != "" {
		if pkg != "" {
			return fmt.Sprintf("升级 %s：%s → %s（重建镜像）", pkg, orDash(installed), fixed)
		}
		return fmt.Sprintf("升级至 %s（重建镜像）", fixed)
	}
	if pkg != "" {
		return fmt.Sprintf("%s 暂无官方修复版本：考虑换更安全基础镜像 / 去掉该包 / 加例外并跟踪", pkg)
	}
	return "暂无修复版本：考虑换基础镜像或缓解措施"
}

func orDash(s string) string {
	if strings.TrimSpace(s) == "" {
		return "—"
	}
	return s
}

func buildProductReport(m imgMetrics, findings []ImageFinding) ImageScanProductReport {
	sort.SliceStable(findings, func(i, j int) bool {
		ri, rj := severityRank(findings[i].Severity), severityRank(findings[j].Severity)
		if ri != rj {
			return ri < rj
		}
		if findings[i].PkgName != findings[j].PkgName {
			return findings[i].PkgName < findings[j].PkgName
		}
		return findings[i].VulnerabilityID < findings[j].VulnerabilityID
	})
	for i := range findings {
		findings[i].FixHint = fixHintFor(findings[i].PkgName, findings[i].InstalledVersion, findings[i].FixedVersion)
	}
	return ImageScanProductReport{
		TargetImage:  m.TargetImage,
		Critical:     m.Critical,
		High:         m.High,
		Medium:       m.Medium,
		Low:          m.Low,
		Findings:     findings,
		PackageFixes: aggregatePackageFixes(findings),
		Hint:         "优先按 package_fixes 升级/换基镜像；制品页「查看漏洞明细」验收；AI 用 list_image_findings",
	}
}

func aggregatePackageFixes(findings []ImageFinding) []PackageFixHint {
	type acc struct {
		hint PackageFixHint
		rank int
	}
	by := map[string]*acc{}
	order := []string{}
	for _, f := range findings {
		key := f.PkgName
		if key == "" {
			key = f.VulnerabilityID
		}
		a, ok := by[key]
		if !ok {
			a = &acc{
				hint: PackageFixHint{
					PkgName:          f.PkgName,
					InstalledVersion: f.InstalledVersion,
					FixedVersion:     f.FixedVersion,
					SeverityMax:      f.Severity,
					VulnerabilityIDs: []string{},
				},
				rank: severityRank(f.Severity),
			}
			by[key] = a
			order = append(order, key)
		}
		a.hint.VulnCount++
		a.hint.VulnerabilityIDs = append(a.hint.VulnerabilityIDs, f.VulnerabilityID)
		if severityRank(f.Severity) < a.rank {
			a.rank = severityRank(f.Severity)
			a.hint.SeverityMax = f.Severity
		}
		// 取「看起来更高」的修复版本：有 fixed 优先；多个时保留第一个非空后更新为更长/不同的也 OK（简化）
		if a.hint.FixedVersion == "" && f.FixedVersion != "" {
			a.hint.FixedVersion = f.FixedVersion
		}
		if a.hint.InstalledVersion == "" && f.InstalledVersion != "" {
			a.hint.InstalledVersion = f.InstalledVersion
		}
	}
	out := make([]PackageFixHint, 0, len(order))
	for _, k := range order {
		a := by[k]
		a.hint.FixHint = fixHintFor(a.hint.PkgName, a.hint.InstalledVersion, a.hint.FixedVersion)
		// 截断 CVE 列表避免爆炸
		if len(a.hint.VulnerabilityIDs) > 12 {
			a.hint.VulnerabilityIDs = a.hint.VulnerabilityIDs[:12]
		}
		out = append(out, a.hint)
	}
	sort.SliceStable(out, func(i, j int) bool {
		ri, rj := severityRank(out[i].SeverityMax), severityRank(out[j].SeverityMax)
		if ri != rj {
			return ri < rj
		}
		if out[i].VulnCount != out[j].VulnCount {
			return out[i].VulnCount > out[j].VulnCount
		}
		return out[i].PkgName < out[j].PkgName
	})
	return out
}

// WriteImageScanProductReport 写 HTML（主）+ 同目录 JSON；返回 HTML 路径供上传。
func WriteImageScanProductReport(rep ImageScanProductReport) (string, error) {
	dir := os.TempDir()
	htmlPath := filepath.Join(dir, "image_scan_report.html")
	jsonPath := filepath.Join(dir, "image_scan_report.json")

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
<title>镜像扫描 · 漏洞明细</title>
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
	fmt.Fprintf(&b, "<h1>镜像扫描 · 漏洞明细</h1>\n")
	fmt.Fprintf(&b, `<p class="meta">目标 <code>%s</code> · 优先按「包升级建议」修复后重建镜像</p>`, html.EscapeString(rep.TargetImage))
	b.WriteString(`<div class="cards">`)
	fmt.Fprintf(&b, `<div class="card crit"><span>严重</span><b>%d</b></div>`, rep.Critical)
	fmt.Fprintf(&b, `<div class="card high"><span>高危</span><b>%d</b></div>`, rep.High)
	fmt.Fprintf(&b, `<div class="card"><span>中危</span><b>%d</b></div>`, rep.Medium)
	fmt.Fprintf(&b, `<div class="card"><span>低危</span><b>%d</b></div>`, rep.Low)
	b.WriteString(`</div>`)
	fmt.Fprintf(&b, `<div class="hint">%s</div>`, html.EscapeString(rep.Hint))

	b.WriteString(`<h2 style="font-size:16px">包升级建议（先修这些）</h2>`)
	b.WriteString(`<table><thead><tr><th>严重度</th><th>包</th><th>当前</th><th>建议升级到</th><th>漏洞数</th><th>怎么修</th></tr></thead><tbody>`)
	if len(rep.PackageFixes) == 0 {
		b.WriteString(`<tr><td colspan="6">无漏洞</td></tr>`)
	}
	for _, p := range rep.PackageFixes {
		fmt.Fprintf(&b, `<tr><td class="sev %s">%s</td><td><code>%s</code></td><td><code>%s</code></td><td><code>%s</code></td><td>%d</td><td class="fix">%s</td></tr>`,
			html.EscapeString(strings.ToUpper(p.SeverityMax)),
			html.EscapeString(strings.ToUpper(p.SeverityMax)),
			html.EscapeString(p.PkgName),
			html.EscapeString(orDash(p.InstalledVersion)),
			html.EscapeString(orDash(p.FixedVersion)),
			p.VulnCount,
			html.EscapeString(p.FixHint),
		)
	}
	b.WriteString(`</tbody></table>`)

	b.WriteString(`<h2 style="font-size:16px;margin-top:24px">漏洞清单</h2>`)
	b.WriteString(`<table><thead><tr><th>严重度</th><th>CVE</th><th>包</th><th>当前→修复</th><th>说明</th></tr></thead><tbody>`)
	show := rep.Findings
	const maxRows = 200
	truncated := false
	if len(show) > maxRows {
		show = show[:maxRows]
		truncated = true
	}
	if len(show) == 0 {
		b.WriteString(`<tr><td colspan="5">无漏洞</td></tr>`)
	}
	for _, f := range show {
		cve := f.VulnerabilityID
		if f.PrimaryURL != "" {
			cve = fmt.Sprintf(`<a href="%s" target="_blank" rel="noopener">%s</a>`, html.EscapeString(f.PrimaryURL), html.EscapeString(f.VulnerabilityID))
		} else {
			cve = html.EscapeString(f.VulnerabilityID)
		}
		ver := html.EscapeString(orDash(f.InstalledVersion)) + " → " + html.EscapeString(orDash(f.FixedVersion))
		title := f.Title
		if title == "" {
			title = f.FixHint
		}
		fmt.Fprintf(&b, `<tr><td class="sev %s">%s</td><td>%s</td><td><code>%s</code></td><td><code>%s</code></td><td>%s</td></tr>`,
			html.EscapeString(strings.ToUpper(f.Severity)),
			html.EscapeString(strings.ToUpper(f.Severity)),
			cve,
			html.EscapeString(f.PkgName),
			ver,
			html.EscapeString(title),
		)
	}
	b.WriteString(`</tbody></table>`)
	if truncated {
		fmt.Fprintf(&b, `<p class="meta">清单已截断至 %d 条；完整数据见内嵌 JSON / list_image_findings</p>`, maxRows)
	}

	b.WriteString("\n<script type=\"application/json\" id=\"image-scan-data\">")
	b.Write(raw)
	b.WriteString("</script>\n")
	b.WriteString("\n<!-- AI digest\n```json\n")
	// compact digest for excerpt fallback
	digest := map[string]any{
		"target_image":  rep.TargetImage,
		"critical":      rep.Critical,
		"high":          rep.High,
		"package_fixes": rep.PackageFixes,
		"top_findings":  firstNFindings(rep.Findings, 40),
	}
	dj, _ := json.MarshalIndent(digest, "", "  ")
	b.Write(dj)
	b.WriteString("\n```\n-->\n</body></html>\n")

	if err := os.WriteFile(htmlPath, []byte(b.String()), 0o644); err != nil {
		return "", err
	}
	return htmlPath, nil
}

func firstNFindings(in []ImageFinding, n int) []ImageFinding {
	if len(in) <= n {
		return in
	}
	return in[:n]
}
