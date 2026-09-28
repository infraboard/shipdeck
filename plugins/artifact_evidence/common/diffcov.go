package common

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// LineHits 文件 → 行号 → 是否被覆盖（仅含可度量行）。
type LineHits map[string]map[int]bool

// ChangedLines 文件 → 相对 base 新增/改动的行号集合（unified diff 的 + 行）。
type ChangedLines map[string]map[int]struct{}

// DiffCovInput 增量覆盖率入参（环境变量 base_ref / compare_ref）。
type DiffCovInput struct {
	Workspace  string
	BaseRef    string // 空则不算增量
	CompareRef string // 空则 HEAD
}

// LoadDiffCovInputFromEnv 读 base_ref / compare_ref。
func LoadDiffCovInputFromEnv() DiffCovInput {
	return DiffCovInput{
		BaseRef:    strings.TrimSpace(os.Getenv("base_ref")),
		CompareRef: strings.TrimSpace(os.Getenv("compare_ref")),
	}
}

// ComputeDiffRate 对「出现在覆盖报告中的改动行」求 covered/total；无基线或无交集返回 0,false。
func ComputeDiffRate(changed ChangedLines, hits LineHits) (rate float64, ok bool) {
	res := AnalyzeDiffCoverage(changed, hits)
	return res.Rate, res.OK
}

// DiffLineView 单行视图：对齐 IDE 覆盖条（gutter + 源码），供报告与抽屉渲染。
type DiffLineView struct {
	Line   int    `json:"line"`
	Status string `json:"status"` // covered | missed | context
	Text   string `json:"text"`
}

// DiffFileDetail 单文件增量覆盖明细（供报告与 AI 摘录）。
type DiffFileDetail struct {
	Path            string         `json:"path"`
	CoveredLines    []int          `json:"covered_lines"`
	UncoveredLines  []int          `json:"uncovered_lines"`
	NonCodeChanged  int            `json:"non_code_changed"` // 改动行但不在覆盖报告中（注释/空行等）
	MatchedReportAs string         `json:"matched_report_as,omitempty"`
	Lines           []DiffLineView `json:"lines,omitempty"` // 含上下文源码行；旧报告可能缺失
}

// DiffStatus 增量覆盖可信状态（写入 metrics.diff_status；勿把「未测到」当成 diff_rate=0 已达标）。
const (
	DiffStatusOK        = "ok"         // 有可度量改动行，diff_rate 可信
	DiffStatusNoBase    = "no_base"    // 未配置 base_ref
	DiffStatusGitError  = "git_error"  // git diff 失败（浅克隆/缺 ref 等）
	DiffStatusNoOverlap = "no_overlap" // 有基线但无可度量改动行交集
)

// DiffResult 增量覆盖分析结果。
type DiffResult struct {
	BaseRef    string           `json:"base_ref"`
	CompareRef string           `json:"compare_ref"`
	Rate       float64          `json:"diff_rate"`
	OK         bool             `json:"ok"`
	Status     string           `json:"diff_status,omitempty"` // ok|no_base|git_error|no_overlap
	Message    string           `json:"diff_message,omitempty"`
	Total      int              `json:"instrumented_changed"`
	Covered    int              `json:"covered_changed"`
	Uncovered  int              `json:"uncovered_changed"`
	Files      []DiffFileDetail `json:"files"`
	Method     string           `json:"method"`
}

// DiffMetricsExtras 写入证据 metrics（门禁 / 抽屉共用）。
func DiffMetricsExtras(res DiffResult) map[string]any {
	st := strings.TrimSpace(res.Status)
	if st == "" {
		if res.OK {
			st = DiffStatusOK
		} else if strings.TrimSpace(res.BaseRef) == "" {
			st = DiffStatusNoBase
		} else {
			st = DiffStatusNoOverlap
		}
	}
	out := map[string]any{
		"diff_status":       st,
		"diff_instrumented": res.Total,
		"diff_covered":      res.Covered,
		"diff_uncovered":    res.Uncovered,
	}
	if res.BaseRef != "" {
		out["base_ref"] = res.BaseRef
		out["compare_ref"] = res.CompareRef
	}
	if msg := strings.TrimSpace(res.Message); msg != "" {
		out["diff_message"] = msg
	}
	return out
}

// AnalyzeDiffCoverage 按文件展开改动行 ∩ 可度量行。
func AnalyzeDiffCoverage(changed ChangedLines, hits LineHits) DiffResult {
	res := DiffResult{
		Method: "patch_line = git(+) ∩ coverage(instrumented); rate = covered/instrumented",
	}
	if len(changed) == 0 || len(hits) == 0 {
		return res
	}
	paths := make([]string, 0, len(changed))
	for p := range changed {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	for _, file := range paths {
		lines := changed[file]
		hitFile := MatchHitsFile(hits, file)
		detail := DiffFileDetail{Path: file}
		if hitFile == nil {
			detail.NonCodeChanged = len(lines)
			res.Files = append(res.Files, detail)
			continue
		}
		detail.MatchedReportAs = matchHitsKey(hits, file)
		lineNums := make([]int, 0, len(lines))
		for ln := range lines {
			lineNums = append(lineNums, ln)
		}
		sort.Ints(lineNums)
		for _, ln := range lineNums {
			coveredFlag, present := hitFile[ln]
			if !present {
				detail.NonCodeChanged++
				continue
			}
			res.Total++
			if coveredFlag {
				res.Covered++
				detail.CoveredLines = append(detail.CoveredLines, ln)
			} else {
				res.Uncovered++
				detail.UncoveredLines = append(detail.UncoveredLines, ln)
			}
		}
		res.Files = append(res.Files, detail)
	}
	if res.Total > 0 {
		res.Rate = float64(res.Covered) / float64(res.Total)
		res.OK = true
	}
	return res
}

func matchHitsKey(hits LineHits, gitPath string) string {
	gitPath = filepath.ToSlash(strings.TrimPrefix(gitPath, "./"))
	if _, ok := hits[gitPath]; ok {
		return gitPath
	}
	m := MatchHitsFile(hits, gitPath)
	if m == nil {
		return ""
	}
	base := filepath.Base(gitPath)
	best := ""
	bestLen := -1
	for k, hm := range hits {
		if sameHitsMap(hm, m) {
			kk := filepath.ToSlash(k)
			if kk == gitPath || strings.HasSuffix(kk, "/"+gitPath) || strings.HasSuffix(gitPath, "/"+kk) || filepath.Base(kk) == base {
				if len(kk) > bestLen {
					best, bestLen = kk, len(kk)
				}
			}
		}
	}
	return best
}

func sameHitsMap(a, b map[int]bool) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}
	return true
}

// MatchHitsFile 按路径后缀匹配覆盖报告中的文件键。
func MatchHitsFile(hits LineHits, gitPath string) map[int]bool {
	gitPath = filepath.ToSlash(strings.TrimPrefix(gitPath, "./"))
	if m, ok := hits[gitPath]; ok {
		return m
	}
	base := filepath.Base(gitPath)
	var best map[int]bool
	bestLen := -1
	for k, m := range hits {
		kk := filepath.ToSlash(k)
		if kk == gitPath || strings.HasSuffix(kk, "/"+gitPath) || strings.HasSuffix(gitPath, "/"+kk) {
			if len(kk) > bestLen {
				best, bestLen = m, len(kk)
			}
			continue
		}
		if filepath.Base(kk) == base && (strings.HasSuffix(kk, "/"+base) || kk == base) {
			// 弱匹配：仅 basename 相同且路径一端以另一端结尾
			if strings.HasSuffix(kk, gitPath) || strings.HasSuffix(gitPath, kk) || strings.Contains(kk, "/"+gitPath) || strings.Contains(gitPath, "/"+kk) {
				if len(kk) > bestLen {
					best, bestLen = m, len(kk)
				}
			}
		}
	}
	if best != nil {
		return best
	}
	// 最后尝试：同 basename 唯一时采用
	var unique map[int]bool
	n := 0
	for k, m := range hits {
		if filepath.Base(k) == base {
			unique = m
			n++
		}
	}
	if n == 1 {
		return unique
	}
	return nil
}

// GitChangedLines 执行 git diff base...compare，解析新增行。
func GitChangedLines(in DiffCovInput) (ChangedLines, error) {
	base := strings.TrimSpace(in.BaseRef)
	if base == "" {
		return nil, nil
	}
	compare := strings.TrimSpace(in.CompareRef)
	if compare == "" {
		compare = "HEAD"
	}
	ws := strings.TrimSpace(in.Workspace)
	if ws == "" {
		ws = "."
	}
	rangeSpec := base + "..." + compare
	cmd := exec.Command("git", "diff", "-U0", "--no-color", "--diff-filter=ACMR", rangeSpec)
	cmd.Dir = ws
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git diff %s: %w; stderr=%s", rangeSpec, err, strings.TrimSpace(stderr.String()))
	}
	return ParseUnifiedDiffAddedLines(bytes.NewReader(out))
}

// ParseUnifiedDiffAddedLines 解析 unified diff，收集 +++ 文件中 + 行对应的新文件行号。
func ParseUnifiedDiffAddedLines(r io.Reader) (ChangedLines, error) {
	out := make(ChangedLines)
	sc := bufio.NewScanner(r)
	// 大 diff 行可能很长
	buf := make([]byte, 0, 64*1024)
	sc.Buffer(buf, 4*1024*1024)

	var curFile string
	var newLine int
	inHunk := false

	for sc.Scan() {
		line := sc.Text()
		switch {
		case strings.HasPrefix(line, "+++ "):
			curFile = strings.TrimSpace(strings.TrimPrefix(line, "+++ "))
			if after, ok := strings.CutPrefix(curFile, "b/"); ok {
				curFile = after
			}
			if curFile == "/dev/null" {
				curFile = ""
			}
			inHunk = false
		case strings.HasPrefix(line, "@@ "):
			// @@ -a,b +c,d @@
			plus := strings.Index(line, "+")
			if plus < 0 || curFile == "" {
				inHunk = false
				continue
			}
			rest := line[plus+1:]
			end := strings.IndexAny(rest, " ,")
			if end < 0 {
				inHunk = false
				continue
			}
			startStr := rest[:end]
			n, err := strconv.Atoi(startStr)
			if err != nil {
				inHunk = false
				continue
			}
			newLine = n
			inHunk = true
		case !inHunk || curFile == "":
			continue
		case strings.HasPrefix(line, "+"):
			if strings.HasPrefix(line, "+++") {
				continue
			}
			if out[curFile] == nil {
				out[curFile] = make(map[int]struct{})
			}
			out[curFile][newLine] = struct{}{}
			newLine++
		case strings.HasPrefix(line, "-"):
			// 删除行不推进新文件行号
			continue
		default:
			// 上下文行（-U0 时几乎没有）仍推进
			if !strings.HasPrefix(line, "\\") {
				newLine++
			}
		}
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

// SetHit 写入一行覆盖状态（多次则以 OR 合并为已覆盖）。
func (h LineHits) SetHit(file string, line int, covered bool) {
	file = filepath.ToSlash(file)
	if h[file] == nil {
		h[file] = make(map[int]bool)
	}
	if covered {
		h[file][line] = true
	} else if _, ok := h[file][line]; !ok {
		h[file][line] = false
	}
}

// ApplyDiffRate 有 base_ref 时计算并写入；失败只打日志，不阻断全量覆盖率。
// 兼容旧调用；需要报告请用 ApplyDiffCoverage。
func ApplyDiffRate(workspace string, hits LineHits, set func(rate float64)) {
	res, _ := ApplyDiffCoverage(workspace, hits)
	if res.OK {
		set(res.Rate)
	}
}

// ApplyDiffCoverage 计算增量覆盖并写 IDE 风格 HTML 报告；返回结果与报告路径（可能为空）。
func ApplyDiffCoverage(workspace string, hits LineHits) (DiffResult, string) {
	in := LoadDiffCovInputFromEnv()
	in.Workspace = workspace
	res := DiffResult{BaseRef: in.BaseRef, CompareRef: orHEAD(in.CompareRef), Status: DiffStatusNoBase}
	if strings.TrimSpace(in.BaseRef) == "" {
		res.Message = "未配置 base_ref，跳过增量覆盖"
		return res, ""
	}
	changed, err := GitChangedLines(in)
	if err != nil {
		res.Status = DiffStatusGitError
		res.Message = err.Error()
		fmt.Fprintf(os.Stderr, "[diff_rate] skip: %v\n", err)
		return res, ""
	}
	analyzed := AnalyzeDiffCoverage(changed, hits)
	analyzed.BaseRef = in.BaseRef
	analyzed.CompareRef = orHEAD(in.CompareRef)
	AttachSourceSnippets(workspace, &analyzed)
	if !analyzed.OK {
		analyzed.Status = DiffStatusNoOverlap
		analyzed.Message = fmt.Sprintf("基线 %s 与覆盖报告无重叠可度量改动行（浅克隆/无代码改动/未插桩时常见）", in.BaseRef)
		fmt.Fprintf(os.Stderr, "[diff_rate] no overlapping instrumented changed lines (base_ref=%s)\n", in.BaseRef)
		// 仍写报告便于印证「为何为 0」
		path, werr := WriteDiffCoverageReport(analyzed)
		if werr != nil {
			fmt.Fprintf(os.Stderr, "[diff_rate] write report: %v\n", werr)
			return analyzed, ""
		}
		return analyzed, path
	}
	analyzed.Status = DiffStatusOK
	fmt.Printf("[diff_rate] base_ref=%s compare_ref=%s rate=%.4f uncovered=%d/%d status=%s\n",
		analyzed.BaseRef, analyzed.CompareRef, analyzed.Rate, analyzed.Uncovered, analyzed.Total, analyzed.Status)
	path, werr := WriteDiffCoverageReport(analyzed)
	if werr != nil {
		fmt.Fprintf(os.Stderr, "[diff_rate] write report: %v\n", werr)
		return analyzed, ""
	}
	return analyzed, path
}

const (
	diffSnippetContext = 2
	diffSnippetMaxLine = 240 // 单行源码截断，避免报告过大
)

// AttachSourceSnippets 从工作区读源码，填充 IDE 风格行视图（覆盖行 ± 少量上下文）。
func AttachSourceSnippets(workspace string, res *DiffResult) {
	if res == nil {
		return
	}
	ws := strings.TrimSpace(workspace)
	if ws == "" {
		ws = "."
	}
	for i := range res.Files {
		attachFileSnippets(ws, &res.Files[i])
	}
}

func attachFileSnippets(workspace string, f *DiffFileDetail) {
	if f == nil {
		return
	}
	statusByLine := map[int]string{}
	for _, ln := range f.CoveredLines {
		statusByLine[ln] = "covered"
	}
	for _, ln := range f.UncoveredLines {
		statusByLine[ln] = "missed"
	}
	if len(statusByLine) == 0 {
		return
	}
	focus := make([]int, 0, len(statusByLine))
	for ln := range statusByLine {
		focus = append(focus, ln)
	}
	sort.Ints(focus)

	want := map[int]struct{}{}
	for _, ln := range focus {
		for i := ln - diffSnippetContext; i <= ln+diffSnippetContext; i++ {
			if i > 0 {
				want[i] = struct{}{}
			}
		}
	}
	lineNums := make([]int, 0, len(want))
	for ln := range want {
		lineNums = append(lineNums, ln)
	}
	sort.Ints(lineNums)

	abs, err := resolveSourceFile(workspace, f.Path)
	var texts map[int]string
	if err != nil {
		fmt.Fprintf(os.Stderr, "[diff_rate] read source %s: %v\n", f.Path, err)
		texts = map[int]string{}
	} else {
		texts, err = readFileLines(abs, lineNums)
		if err != nil {
			fmt.Fprintf(os.Stderr, "[diff_rate] read source %s: %v\n", abs, err)
			texts = map[int]string{}
		}
	}

	f.Lines = make([]DiffLineView, 0, len(lineNums))
	prev := 0
	for _, ln := range lineNums {
		if prev > 0 && ln > prev+1 {
			f.Lines = append(f.Lines, DiffLineView{Line: 0, Status: "gap", Text: ""})
		}
		st := statusByLine[ln]
		if st == "" {
			st = "context"
		}
		text := texts[ln]
		if len(text) > diffSnippetMaxLine {
			text = text[:diffSnippetMaxLine] + "…"
		}
		f.Lines = append(f.Lines, DiffLineView{Line: ln, Status: st, Text: text})
		prev = ln
	}
}

func readFileLines(path string, want []int) (map[int]string, error) {
	out := make(map[int]string, len(want))
	if len(want) == 0 {
		return out, nil
	}
	f, err := os.Open(path)
	if err != nil {
		return out, err
	}
	defer f.Close()

	need := make(map[int]struct{}, len(want))
	maxWant := 0
	for _, ln := range want {
		need[ln] = struct{}{}
		if ln > maxWant {
			maxWant = ln
		}
	}

	sc := bufio.NewScanner(f)
	buf := make([]byte, 0, 64*1024)
	sc.Buffer(buf, 2*1024*1024)
	n := 0
	for sc.Scan() {
		n++
		if _, ok := need[n]; ok {
			out[n] = sc.Text()
			delete(need, n)
			if len(need) == 0 {
				break
			}
		}
		if n > maxWant {
			break
		}
	}
	return out, sc.Err()
}

// resolveSourceFile 将 git diff 相对路径落到工作区真实文件。
// 常见情况：Job workspace 已是模块目录（…/demo-gateway），而 diff 路径仍带仓库前缀（demo-gateway/routing.go）。
func resolveSourceFile(workspace, rel string) (string, error) {
	rel = filepath.ToSlash(strings.TrimPrefix(strings.TrimSpace(rel), "./"))
	if rel == "" {
		return "", fmt.Errorf("empty path")
	}
	ws := strings.TrimSpace(workspace)
	if ws == "" {
		ws = "."
	}

	var candidates []string
	add := func(p string) {
		if p == "" {
			return
		}
		candidates = append(candidates, p)
	}
	add(filepath.Join(ws, filepath.FromSlash(rel)))
	add(filepath.Join(ws, filepath.Base(rel)))

	// 去掉与 workspace 末级目录同名的前缀：demo-gateway/foo.go @ …/demo-gateway → foo.go
	base := filepath.Base(ws)
	if base != "" && base != "." && base != string(filepath.Separator) {
		prefix := base + "/"
		if strings.HasPrefix(rel, prefix) {
			add(filepath.Join(ws, filepath.FromSlash(strings.TrimPrefix(rel, prefix))))
		}
	}

	// 向上找：workspace 在子目录时，diff 路径相对仓库根
	dir := ws
	for i := 0; i < 8; i++ {
		add(filepath.Join(dir, filepath.FromSlash(rel)))
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}

	seen := map[string]struct{}{}
	for _, c := range candidates {
		c = filepath.Clean(c)
		if _, ok := seen[c]; ok {
			continue
		}
		seen[c] = struct{}{}
		st, err := os.Stat(c)
		if err == nil && !st.IsDir() {
			return c, nil
		}
	}
	return "", fmt.Errorf("open %s: not found under %s", rel, ws)
}

func orHEAD(s string) string {
	if strings.TrimSpace(s) == "" {
		return "HEAD"
	}
	return s
}

