package common

import (
	"encoding/json"
	"fmt"
	"html"
	"os"
	"path/filepath"
)

// CoverageReportUploads 各语言覆盖率插件共用的两份报告。
// 增量 name=diff、sort=0（优先看）；全量 name=full、sort=1。base_ref 为空时增量路径为空，全量仍写。
func CoverageReportUploads(workspace string, hits LineHits, lineRate float64, setDiff func(float64)) ([]ReportUpload, map[string]any) {
	full := BuildFullCoverage(workspace, hits, lineRate)
	res, diffPath := ApplyDiffCoverage(workspace, hits)
	if res.OK && setDiff != nil {
		setDiff(res.Rate)
	}
	fullPath := ""
	if path, err := WriteFullCoverageReport(full); err != nil {
		fmt.Fprintf(os.Stderr, "[coverage] write full report: %v\n", err)
	} else {
		fullPath = path
		fmt.Printf("[coverage] full report: %s files=%d\n", path, len(full.Files))
	}
	if diffPath != "" {
		fmt.Printf("[coverage] diff report: %s status=%s rate=%.4f\n", diffPath, res.Status, res.Rate)
	}
	return []ReportUpload{
		{Name: "diff", Title: "增量覆盖", Sort: 0, Path: diffPath},
		{Name: "full", Title: "全量覆盖", Sort: 1, Path: fullPath},
	}, DiffMetricsExtras(res)
}

// WriteFullCoverageReport 只写全量覆盖 HTML。增量报告由 WriteDiffCoverageReport 另写一份。
func WriteFullCoverageReport(full FullCoverageResult) (string, error) {
	fullRaw, err := json.Marshal(full)
	if err != nil {
		return "", err
	}
	path := filepath.Join(os.TempDir(), "full_coverage_report.html")
	var b []byte
	b = append(b, []byte(coverageBundleHead)...)
	b = append(b, []byte("<h1>全量覆盖率</h1>\n")...)
	b = fmt.Appendf(b, `<p class="sub">可度量行 %d，已覆盖 %d，未覆盖 %d，行覆盖 %.1f%%</p>`,
		full.Instrumented, full.Covered, full.Uncovered, full.LineRate*100)
	b = append(b, renderCoverageFiles(full.Files)...)
	b = append(b, []byte(`<script type="application/json" id="full-coverage-data">`)...)
	b = append(b, fullRaw...)
	b = append(b, []byte(`</script>`+"\n</body></html>\n")...)
	if err := os.WriteFile(path, b, 0o644); err != nil {
		return "", err
	}
	return path, nil
}

func renderCoverageFiles(files []DiffFileDetail) []byte {
	if len(files) == 0 {
		return []byte(`<p class="sub">没有可展示的文件。</p>`)
	}
	var b []byte
	for _, f := range files {
		miss := len(f.UncoveredLines)
		cov := len(f.CoveredLines)
		b = fmt.Appendf(b, `<section class="file"><div class="file-head"><code>%s</code><span>已覆盖 %d · 未覆盖 %d</span></div>`,
			html.EscapeString(f.Path), cov, miss)
		if len(f.Lines) == 0 {
			b = append(b, []byte(`<p class="sub">无源码行</p></section>`)...)
			continue
		}
		b = append(b, []byte(`<pre class="lines">`)...)
		for _, ln := range f.Lines {
			cls := ln.Status
			if cls == "" {
				cls = "context"
			}
			text := ln.Text
			if ln.Line == 0 {
				b = append(b, []byte(`<span class="gap">…</span>`+"\n")...)
				continue
			}
			b = fmt.Appendf(b, `<span class="%s">%4d %s</span>`+"\n", cls, ln.Line, html.EscapeString(text))
		}
		b = append(b, []byte(`</pre></section>`)...)
	}
	return b
}

const coverageBundleHead = `<!DOCTYPE html>
<html lang="zh-CN"><head><meta charset="utf-8"/>
<title>覆盖率报告</title>
<style>
body{font-family:ui-sans-serif,system-ui,sans-serif;margin:24px;color:#1d2129;background:#f7f8fa}
h1{font-size:20px;margin:0 0 8px}
h2{font-size:16px;margin:28px 0 8px}
.sub{color:#86909c;font-size:13px}
.file{background:#fff;border:1px solid #e5e6eb;margin:12px 0}
.file-head{display:flex;justify-content:space-between;gap:12px;padding:10px 12px;background:#fafafa;border-bottom:1px solid #e5e6eb;font-size:13px}
.lines{margin:0;padding:8px 0;overflow:auto;font:12px/1.45 ui-monospace,Menlo,monospace}
.lines span{display:block;padding:0 12px;white-space:pre}
.covered{background:#e8ffea}
.missed{background:#ffece8}
.context{color:#4e5969}
.gap{color:#86909c;padding:0 12px}
</style></head><body>
`
