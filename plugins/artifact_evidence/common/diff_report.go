package common

import (
	"bufio"
	"encoding/json"
	"fmt"
	"html"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const maxUncoveredLinesListed = 400
const maxAutoOpenFiles = 3 // 大改动默认只展开少量有未覆盖的文件，避免百文件铺开源码

// WriteDiffCoverageReport 写 IDE 风格 HTML（主报告）+ 同目录 JSON。
// HTML：绿/红行号 gutter（对齐 Codecov / GitLab / IDE 覆盖条认知）；
// 文末纯文本 AI digest 供 get_report_excerpt 尾部截断；
// <script id="diff-coverage-data"> 供产品内抽屉解析。
func WriteDiffCoverageReport(res DiffResult) (string, error) {
	dir := os.TempDir()
	htmlPath := filepath.Join(dir, "diff_coverage_report.html")
	jsonPath := filepath.Join(dir, "diff_coverage_report.json")

	// 未覆盖多的文件靠前，供抽屉/HTML 同一顺序扫读
	res.Files = sortDiffFilesByMiss(res.Files)

	payload, err := json.MarshalIndent(res, "", "  ")
	if err != nil {
		return "", err
	}
	if err := os.WriteFile(jsonPath, payload, 0o644); err != nil {
		return "", err
	}

	f, err := os.Create(htmlPath)
	if err != nil {
		return "", err
	}
	defer f.Close()
	w := bufio.NewWriter(f)

	title := "增量代码覆盖率（Patch Coverage）"
	fmt.Fprintf(w, `<!DOCTYPE html>
<html lang="zh-CN">
<head>
<meta charset="utf-8"/>
<meta name="viewport" content="width=device-width, initial-scale=1"/>
<title>%s</title>
<style>
:root {
  --bg: #f7f8fa; --surface: #fff; --border: #e5e6eb; --text: #1d2129; --muted: #86909c;
  --covered: #00b42a; --covered-bg: #e8ffea; --covered-gutter: #00b42a;
  --missed: #f53f3f; --missed-bg: #ffece8; --missed-gutter: #f53f3f;
  --mono: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
}
* { box-sizing: border-box; }
body { margin: 0; font: 14px/1.5 -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, "PingFang SC", sans-serif;
  color: var(--text); background: var(--bg); }
.wrap { max-width: 960px; margin: 0 auto; padding: 24px 20px 48px; }
h1 { font-size: 20px; font-weight: 600; margin: 0 0 8px; }
.sub { color: var(--muted); font-size: 13px; margin-bottom: 20px; }
.card { background: var(--surface); border: 1px solid var(--border); border-radius: 0; padding: 16px 20px; margin-bottom: 16px; }
.kpi { display: flex; flex-wrap: wrap; gap: 20px; align-items: baseline; }
.kpi .rate { font-size: 32px; font-weight: 600; font-variant-numeric: tabular-nums; }
.kpi .rate.ok { color: var(--covered); }
.kpi .rate.bad { color: var(--missed); }
.meta { color: var(--muted); font-size: 12px; }
.legend { display: flex; gap: 16px; margin-top: 12px; font-size: 12px; color: var(--muted); }
.legend span::before { content: ""; display: inline-block; width: 8px; height: 14px; margin-right: 6px;
  vertical-align: -2px; border-radius: 0; }
.legend .c::before { background: var(--covered-gutter); }
.legend .m::before { background: var(--missed-gutter); }
.file { border: 1px solid var(--border); margin-bottom: 12px; background: var(--surface); }
.file-head { display: flex; justify-content: space-between; align-items: center; gap: 12px;
  padding: 10px 14px; border-bottom: 1px solid var(--border); background: #fafafa; cursor: pointer; }
.file-head:hover { background: #f2f3f5; }
.file-path { font-family: var(--mono); font-size: 13px; word-break: break-all; }
.file-stat { font-size: 12px; color: var(--muted); white-space: nowrap; font-variant-numeric: tabular-nums; }
.lines { font-family: var(--mono); font-size: 12px; overflow-x: auto; }
.line { display: grid; grid-template-columns: 10px 52px minmax(0, 1fr); align-items: stretch; min-height: 22px; }
.line .gutter { width: 10px; }
.line.covered .gutter { background: var(--covered-gutter); }
.line.missed .gutter { background: var(--missed-gutter); }
.line.covered { background: var(--covered-bg); }
.line.missed { background: var(--missed-bg); }
.line.context { background: var(--surface); }
.line.gap { background: #fafafa; color: var(--muted); }
.line .nr { text-align: right; padding: 2px 10px 2px 4px; color: var(--muted);
  border-right: 1px solid var(--border); font-variant-numeric: tabular-nums; user-select: none; }
.line .code { padding: 2px 12px; white-space: pre; overflow-wrap: normal; color: var(--text); }
.line.gap .code { font-style: italic; }
.hint { font-size: 12px; color: var(--muted); margin-top: 8px; }
pre.ai { margin-top: 24px; padding: 12px; background: #1d2129; color: #e5e6eb; font-size: 11px;
  overflow: auto; white-space: pre-wrap; border-radius: 0; }
</style>
</head>
<body>
<div class="wrap">
<h1>%s</h1>
<p class="sub">相对基线的改动行覆盖情况 · 绿 = 已测到 · 红 = 未测到（与 IDE / MR 覆盖标注同一认知）</p>
`, html.EscapeString(title), html.EscapeString(title))

	rateClass := "bad"
	if res.Rate >= 0.8 {
		rateClass = "ok"
	} else if res.Total == 0 {
		rateClass = ""
	}
	statusNote := ""
	if res.Status != "" && res.Status != DiffStatusOK {
		msg := res.Message
		if msg == "" {
			msg = res.Status
		}
		statusNote = fmt.Sprintf(`<p class="hint" style="color:#d46b08">增量状态 <code>%s</code>：%s（勿将下方 0%% 视为已达标）</p>`,
			html.EscapeString(res.Status), html.EscapeString(msg))
	}
	fmt.Fprintf(w, `<div class="card">
<div class="kpi">
  <div class="rate %s">%.0f%%</div>
  <div>
    <div><strong>增量覆盖率</strong> · diff_rate</div>
    <div class="meta">%d / %d 可度量改动行已覆盖 · 未覆盖 %d</div>
    <div class="meta">base <code>%s</code> → <code>%s</code></div>
  </div>
</div>
%s
<div class="legend"><span class="c">已覆盖（covered）</span><span class="m">未覆盖（missed）</span></div>
<p class="hint">%s</p>
</div>
`, rateClass, res.Rate*100, res.Covered, res.Total, res.Uncovered,
		html.EscapeString(res.BaseRef), html.EscapeString(res.CompareRef),
		statusNote,
		html.EscapeString(res.Method))

	fmt.Fprintf(w, `<div class="card"><strong>按文件</strong><p class="hint">先扫清单再展开：未覆盖多的文件靠前；默认只展开前 %d 个有未覆盖的文件（与 Codecov / MR 同一交互）</p>`, maxAutoOpenFiles)

	opened := 0
	files := res.Files

	for _, file := range files {
		if len(file.CoveredLines) == 0 && len(file.UncoveredLines) == 0 {
			continue
		}
		covN := len(file.CoveredLines)
		missN := len(file.UncoveredLines)
		total := covN + missN
		pct := 0.0
		if total > 0 {
			pct = float64(covN) / float64(total) * 100
		}
		id := "f-" + strings.Map(func(r rune) rune {
			if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
				return r
			}
			return '-'
		}, file.Path)
		openAttr := ""
		if missN > 0 && opened < maxAutoOpenFiles {
			openAttr = " open"
			opened++
		}
		fmt.Fprintf(w, `<div class="file">
<details%s>
<summary class="file-head">
  <span class="file-path">%s</span>
  <span class="file-stat">%.0f%% · %d 覆盖 / %d 未覆盖</span>
</summary>
<div class="lines" id="%s">
`, openAttr, html.EscapeString(file.Path), pct, covN, missN, html.EscapeString(id))

		rows := fileLineViews(file)
		listed := 0
		for _, r := range rows {
			if listed >= maxUncoveredLinesListed+200 {
				fmt.Fprintf(w, `<div class="line gap"><div class="gutter"></div><div class="nr">…</div><div class="code">其余行已省略</div></div>`)
				break
			}
			if r.Status == "gap" {
				fmt.Fprintf(w, `<div class="line gap"><div class="gutter"></div><div class="nr">…</div><div class="code"></div></div>
`)
				listed++
				continue
			}
			cls := r.Status
			if cls != "covered" && cls != "missed" {
				cls = "context"
			}
			nr := ""
			if r.Line > 0 {
				nr = fmt.Sprintf("%d", r.Line)
			}
			fmt.Fprintf(w, `<div class="line %s"><div class="gutter"></div><div class="nr">%s</div><div class="code">%s</div></div>
`, cls, nr, html.EscapeString(r.Text))
			listed++
		}
		fmt.Fprintf(w, `</div></details></div>`)
	}
	fmt.Fprintf(w, `</div>`)

	// Machine + AI tail
	fmt.Fprintf(w, `<script type="application/json" id="diff-coverage-data">%s</script>
`, string(payload))

	fmt.Fprintf(w, `<h2 style="font-size:14px;margin:24px 0 8px">待补测行（提升增量覆盖率）</h2>
`)
	anyUnc := false
	listed := 0
	for _, file := range res.Files {
		if len(file.UncoveredLines) == 0 {
			continue
		}
		anyUnc = true
		remain := maxUncoveredLinesListed - listed
		if remain <= 0 {
			fmt.Fprintf(w, `<p class="hint">…未覆盖行过多，已截断。</p>`)
			break
		}
		lines := file.UncoveredLines
		if len(lines) > remain {
			lines = lines[:remain]
		}
		fmt.Fprintf(w, `<p><code>%s</code><br/>%s</p>`,
			html.EscapeString(file.Path), html.EscapeString(formatLineRanges(lines)))
		listed += len(lines)
	}
	if !anyUnc {
		fmt.Fprintf(w, `<p class="hint">当前可度量改动行均已覆盖，或无可度量 diff 行。</p>`)
	}

	fmt.Fprintf(w, `
<pre class="ai" id="ai-digest">## AI digest
%s
</pre>
<p class="hint">制品页「查看增量覆盖」可交互浏览；助手 get_report_excerpt 优先读文末 digest。</p>
</div></body></html>
`, html.EscapeString(mustDiffAIDigestJSON(res)))

	if err := w.Flush(); err != nil {
		return htmlPath, err
	}
	return htmlPath, nil
}

func formatLineRanges(lines []int) string {
	if len(lines) == 0 {
		return "无"
	}
	var parts []string
	start, prev := lines[0], lines[0]
	flush := func() {
		if start == prev {
			parts = append(parts, fmt.Sprintf("L%d", start))
		} else {
			parts = append(parts, fmt.Sprintf("L%d–L%d", start, prev))
		}
	}
	for i := 1; i < len(lines); i++ {
		if lines[i] == prev+1 {
			prev = lines[i]
			continue
		}
		flush()
		start, prev = lines[i], lines[i]
	}
	flush()
	return strings.Join(parts, ", ")
}

func mustDiffAIDigestJSON(res DiffResult) string {
	type fileDigest struct {
		Path           string `json:"path"`
		UncoveredLines []int  `json:"uncovered_lines"`
	}
	type digest struct {
		DiffRate            float64      `json:"diff_rate"`
		DiffStatus          string       `json:"diff_status,omitempty"`
		DiffMessage         string       `json:"diff_message,omitempty"`
		InstrumentedChanged int          `json:"instrumented_changed"`
		CoveredChanged      int          `json:"covered_changed"`
		UncoveredChanged    int          `json:"uncovered_changed"`
		BaseRef             string       `json:"base_ref"`
		CompareRef          string       `json:"compare_ref"`
		UncoveredFiles      []fileDigest `json:"uncovered_files"`
		Hint                string       `json:"hint"`
	}
	hint := "为 uncovered_files 中的行补充测试以提高 diff_rate"
	if res.Status != "" && res.Status != DiffStatusOK {
		hint = "增量覆盖不可用或无可度量改动行：先确认 clone depth=0 与 base_ref，勿把 diff_rate=0 当成已达标"
	}
	d := digest{
		DiffRate:            res.Rate,
		DiffStatus:          res.Status,
		DiffMessage:         res.Message,
		InstrumentedChanged: res.Total,
		CoveredChanged:      res.Covered,
		UncoveredChanged:    res.Uncovered,
		BaseRef:             res.BaseRef,
		CompareRef:          res.CompareRef,
		Hint:                hint,
	}
	n := 0
	for _, f := range res.Files {
		if len(f.UncoveredLines) == 0 {
			continue
		}
		lines := f.UncoveredLines
		if len(lines) > 80 {
			lines = lines[:80]
		}
		d.UncoveredFiles = append(d.UncoveredFiles, fileDigest{Path: f.Path, UncoveredLines: lines})
		n += len(lines)
		if n >= maxUncoveredLinesListed {
			break
		}
	}
	b, err := json.MarshalIndent(d, "", "  ")
	if err != nil {
		return `{"error":"marshal"}`
	}
	return string(b)
}

func fileLineViews(file DiffFileDetail) []DiffLineView {
	if len(file.Lines) > 0 {
		return file.Lines
	}
	type row struct {
		line    int
		covered bool
	}
	var rows []row
	for _, ln := range file.CoveredLines {
		rows = append(rows, row{ln, true})
	}
	for _, ln := range file.UncoveredLines {
		rows = append(rows, row{ln, false})
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].line < rows[j].line })
	out := make([]DiffLineView, 0, len(rows))
	for _, r := range rows {
		st := "missed"
		if r.covered {
			st = "covered"
		}
		out = append(out, DiffLineView{Line: r.line, Status: st, Text: ""})
	}
	return out
}

func sortDiffFilesByMiss(in []DiffFileDetail) []DiffFileDetail {
	files := append([]DiffFileDetail(nil), in...)
	sort.SliceStable(files, func(i, j int) bool {
		mi, mj := len(files[i].UncoveredLines), len(files[j].UncoveredLines)
		if mi != mj {
			return mi > mj
		}
		ti := len(files[i].CoveredLines) + mi
		tj := len(files[j].CoveredLines) + mj
		if ti != tj {
			return ti > tj
		}
		return files[i].Path < files[j].Path
	})
	return files
}
