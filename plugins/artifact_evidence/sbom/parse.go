package main

import (
	"encoding/json"
	"fmt"
	"html"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type SbomComponent struct {
	Name    string `json:"name"`
	Version string `json:"version,omitempty"`
	Type    string `json:"type,omitempty"`
	PURL    string `json:"purl,omitempty"`
}

type sbomMetrics struct {
	Format         string
	ComponentCount int
	Components     []SbomComponent
	TargetImage    string
}

func parseSbomJSON(r io.Reader, hintFormat string) (sbomMetrics, error) {
	raw, err := io.ReadAll(r)
	if err != nil {
		return sbomMetrics{}, err
	}
	hint := strings.ToLower(strings.TrimSpace(hintFormat))

	var cdx struct {
		BOMFormat   string `json:"bomFormat"`
		SpecVersion string `json:"specVersion"`
		Components  []struct {
			Type    string `json:"type"`
			Name    string `json:"name"`
			Version string `json:"version"`
			PURL    string `json:"purl"`
		} `json:"components"`
	}
	if err := json.Unmarshal(raw, &cdx); err == nil && (strings.EqualFold(cdx.BOMFormat, "CycloneDX") || len(cdx.Components) > 0 && cdx.SpecVersion != "") {
		comps := make([]SbomComponent, 0, len(cdx.Components))
		for _, c := range cdx.Components {
			comps = append(comps, SbomComponent{Name: c.Name, Version: c.Version, Type: c.Type, PURL: c.PURL})
		}
		sort.SliceStable(comps, func(i, j int) bool {
			if comps[i].Name != comps[j].Name {
				return comps[i].Name < comps[j].Name
			}
			return comps[i].Version < comps[j].Version
		})
		return sbomMetrics{Format: "cyclonedx", ComponentCount: len(comps), Components: comps}, nil
	}

	var spdx struct {
		SPDXVersion string `json:"spdxVersion"`
		Packages    []struct {
			Name             string `json:"name"`
			VersionInfo      string `json:"versionInfo"`
			DownloadLocation string `json:"downloadLocation"`
		} `json:"packages"`
	}
	if err := json.Unmarshal(raw, &spdx); err == nil && (spdx.SPDXVersion != "" || len(spdx.Packages) > 0) {
		comps := make([]SbomComponent, 0, len(spdx.Packages))
		for _, p := range spdx.Packages {
			comps = append(comps, SbomComponent{Name: p.Name, Version: p.VersionInfo, Type: "library"})
		}
		return sbomMetrics{Format: "spdx", ComponentCount: len(comps), Components: comps}, nil
	}

	if hint == "cyclonedx" || hint == "spdx" {
		return sbomMetrics{}, fmt.Errorf("unable to parse as %s", hint)
	}
	return sbomMetrics{}, fmt.Errorf("unrecognized SBOM JSON (expect CycloneDX or SPDX)")
}

func (m sbomMetrics) summary() string {
	return fmt.Sprintf("%s components=%d", m.Format, m.ComponentCount)
}

func (m sbomMetrics) extra() map[string]any {
	return map[string]any{
		"format":          m.Format,
		"component_count": m.ComponentCount,
	}
}

// SbomProductReport 组件清单产品报告。
type SbomProductReport struct {
	Tool           string          `json:"tool"`
	Format         string          `json:"format"`
	TargetImage    string          `json:"target_image,omitempty"`
	ComponentCount int             `json:"component_count"`
	Components     []SbomComponent `json:"components"`
	Hint           string          `json:"hint"`
}

func buildSbomProductReport(tool string, m sbomMetrics) SbomProductReport {
	comps := m.Components
	const max = 500
	if len(comps) > max {
		comps = comps[:max]
	}
	return SbomProductReport{
		Tool:           tool,
		Format:         m.Format,
		TargetImage:    m.TargetImage,
		ComponentCount: m.ComponentCount,
		Components:     comps,
		Hint:           "对照 SCA / 镜像扫描：有漏洞的组件在此核对版本；升级依赖后重跑，确认组件版本变化且漏洞数下降。",
	}
}

func WriteSbomProductReport(rep SbomProductReport) (string, error) {
	dir := os.TempDir()
	htmlPath := filepath.Join(dir, "sbom_report.html")
	raw, err := json.Marshal(rep)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	b.WriteString(`<!DOCTYPE html>
<html lang="zh-CN"><head><meta charset="utf-8"/>
<title>SBOM · 组件清单</title>
<style>
body{font-family:ui-sans-serif,system-ui,sans-serif;margin:24px;color:#1d2129;background:#f7f8fa}
h1{font-size:20px;margin:0 0 8px}
.meta{color:#86909c;font-size:13px;margin-bottom:16px}
.hint{background:#fff;border:1px solid #e5e6eb;padding:12px;margin-bottom:16px;font-size:13px}
table{width:100%;border-collapse:collapse;background:#fff;border:1px solid #e5e6eb;font-size:13px}
th,td{padding:8px 10px;border-bottom:1px solid #e5e6eb;text-align:left}
th{background:#fafafa;color:#4e5969;font-weight:600}
code{font-family:ui-monospace,Menlo,monospace;font-size:12px}
</style></head><body>
`)
	fmt.Fprintf(&b, "<h1>SBOM · 组件清单</h1>\n")
	fmt.Fprintf(&b, `<p class="meta">格式 <code>%s</code> · 组件数 <b>%d</b>`, html.EscapeString(rep.Format), rep.ComponentCount)
	if rep.TargetImage != "" {
		fmt.Fprintf(&b, ` · 镜像 <code>%s</code>`, html.EscapeString(rep.TargetImage))
	}
	b.WriteString(`</p>`)
	fmt.Fprintf(&b, `<div class="hint">%s</div>`, html.EscapeString(rep.Hint))
	b.WriteString(`<table><thead><tr><th>名称</th><th>版本</th><th>类型</th><th>PURL</th></tr></thead><tbody>`)
	if len(rep.Components) == 0 {
		b.WriteString(`<tr><td colspan="4">无组件</td></tr>`)
	}
	for _, c := range rep.Components {
		fmt.Fprintf(&b, `<tr><td><code>%s</code></td><td><code>%s</code></td><td>%s</td><td><code>%s</code></td></tr>`,
			html.EscapeString(c.Name), html.EscapeString(c.Version), html.EscapeString(c.Type), html.EscapeString(c.PURL))
	}
	b.WriteString(`</tbody></table>`)
	b.WriteString("\n<script type=\"application/json\" id=\"sbom-data\">")
	b.Write(raw)
	b.WriteString("</script>\n</body></html>\n")
	if err := os.WriteFile(htmlPath, []byte(b.String()), 0o644); err != nil {
		return "", err
	}
	return htmlPath, nil
}
