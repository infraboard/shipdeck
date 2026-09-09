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

// DiffFileDetail 单文件增量覆盖明细（供报告与 AI 摘录）。
type DiffFileDetail struct {
	Path            string `json:"path"`
	CoveredLines    []int  `json:"covered_lines"`
	UncoveredLines  []int  `json:"uncovered_lines"`
	NonCodeChanged  int    `json:"non_code_changed"` // 改动行但不在覆盖报告中（注释/空行等）
	MatchedReportAs string `json:"matched_report_as,omitempty"`
}

// DiffResult 增量覆盖分析结果。
type DiffResult struct {
	BaseRef    string           `json:"base_ref"`
	CompareRef string           `json:"compare_ref"`
	Rate       float64          `json:"diff_rate"`
	OK         bool             `json:"ok"`
	Total      int              `json:"instrumented_changed"`
	Covered    int              `json:"covered_changed"`
	Uncovered  int              `json:"uncovered_changed"`
	Files      []DiffFileDetail `json:"files"`
	Method     string           `json:"method"`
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
	res := DiffResult{BaseRef: in.BaseRef, CompareRef: orHEAD(in.CompareRef)}
	if strings.TrimSpace(in.BaseRef) == "" {
		return res, ""
	}
	changed, err := GitChangedLines(in)
	if err != nil {
		fmt.Fprintf(os.Stderr, "[diff_rate] skip: %v\n", err)
		return res, ""
	}
	analyzed := AnalyzeDiffCoverage(changed, hits)
	analyzed.BaseRef = in.BaseRef
	analyzed.CompareRef = orHEAD(in.CompareRef)
	if !analyzed.OK {
		fmt.Fprintf(os.Stderr, "[diff_rate] no overlapping instrumented changed lines (base_ref=%s)\n", in.BaseRef)
		// 仍写报告便于印证「为何为 0」
		path, werr := WriteDiffCoverageReport(analyzed)
		if werr != nil {
			fmt.Fprintf(os.Stderr, "[diff_rate] write report: %v\n", werr)
			return analyzed, ""
		}
		return analyzed, path
	}
	fmt.Printf("[diff_rate] base_ref=%s compare_ref=%s rate=%.4f uncovered=%d/%d\n",
		analyzed.BaseRef, analyzed.CompareRef, analyzed.Rate, analyzed.Uncovered, analyzed.Total)
	path, werr := WriteDiffCoverageReport(analyzed)
	if werr != nil {
		fmt.Fprintf(os.Stderr, "[diff_rate] write report: %v\n", werr)
		return analyzed, ""
	}
	return analyzed, path
}

func orHEAD(s string) string {
	if strings.TrimSpace(s) == "" {
		return "HEAD"
	}
	return s
}

