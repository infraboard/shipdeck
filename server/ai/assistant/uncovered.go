package assistant

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"sort"
	"strings"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/shipdeck/server/artifact/artifact"
)

// ListUncoveredLinesRequest 结构化未覆盖行清单（供 AI 补测，不靠 HTML 截断）。
type ListUncoveredLinesRequest struct {
	EvidenceID string `json:"evidence_id"`
	Namespace  string `json:"namespace,omitempty"`
	Limit      int    `json:"limit,omitempty" description:"最多返回多少个未覆盖行，默认 80，上限 400"`
	MaxFiles   int    `json:"max_files,omitempty" description:"最多返回多少个文件，默认 40，上限 200"`
}

func (r *ListUncoveredLinesRequest) Normalize() {
	if r == nil {
		return
	}
	r.EvidenceID = strings.TrimSpace(r.EvidenceID)
	r.Namespace = strings.TrimSpace(r.Namespace)
	if r.Limit <= 0 {
		r.Limit = 80
	}
	if r.Limit > 400 {
		r.Limit = 400
	}
	if r.MaxFiles <= 0 {
		r.MaxFiles = 40
	}
	if r.MaxFiles > 200 {
		r.MaxFiles = 200
	}
}

func (r *ListUncoveredLinesRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("request is required")
	}
	r.Normalize()
	if r.EvidenceID == "" {
		return fmt.Errorf("evidence_id is required")
	}
	return nil
}

// UncoveredFileLines 单文件未覆盖行。
type UncoveredFileLines struct {
	Path           string `json:"path"`
	UncoveredLines []int  `json:"uncovered_lines"`
	CoveredCount   int    `json:"covered_count,omitempty"`
	UncoveredCount int    `json:"uncovered_count"`
	// SampleTexts 未覆盖行源码摘录（若报告内嵌 snippets）。
	SampleTexts []UncoveredLineSample `json:"sample_texts,omitempty"`
}

// UncoveredLineSample 单行源码摘录。
type UncoveredLineSample struct {
	Line int    `json:"line"`
	Text string `json:"text"`
}

// ListUncoveredLinesResponse AI 可直接消费的补测清单。
type ListUncoveredLinesResponse struct {
	EvidenceID       string               `json:"evidence_id"`
	HasReport        bool                 `json:"has_report"`
	DiffRate         *float64             `json:"diff_rate,omitempty"`
	BaseRef          string               `json:"base_ref,omitempty"`
	CompareRef       string               `json:"compare_ref,omitempty"`
	UncoveredChanged int                  `json:"uncovered_changed"`
	Files            []UncoveredFileLines `json:"files"`
	Truncated        bool                 `json:"truncated"`
	Hint             string               `json:"hint,omitempty"`
	ReportURI        string               `json:"report_uri,omitempty"`
}

var diffCoverageScriptRe = regexp.MustCompile(`(?is)<script[^>]*id=["']diff-coverage-data["'][^>]*>([\s\S]*?)</script>`)

// FetchUncoveredLines 从增量覆盖报告解析结构化未覆盖清单。
func FetchUncoveredLines(ctx context.Context, in *ListUncoveredLinesRequest) (*ListUncoveredLinesResponse, error) {
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("%s", err.Error())
	}
	body, _, _, meta, err := artifact.GetService().OpenEvidenceReportNamed(ctx, in.EvidenceID, "diff")
	if exception.IsNotFoundError(err) {
		if body != nil {
			_ = body.Close()
			body = nil
		}
		body, _, _, meta, err = artifact.GetService().OpenEvidenceReport(ctx, in.EvidenceID)
	}
	if err != nil {
		if exception.IsNotFoundError(err) && strings.TrimSpace(meta.Id) != "" {
			return &ListUncoveredLinesResponse{
				EvidenceID: in.EvidenceID,
				HasReport:  false,
				ReportURI:  artifact.StableEvidenceReportPath(in.EvidenceID),
				Hint:       "该证据无报告（需 base_ref + 对象存储后重新上报 coverage）",
			}, nil
		}
		return nil, err
	}
	defer body.Close()

	if ns := strings.TrimSpace(in.Namespace); ns != "" {
		metaNS := strings.TrimSpace(meta.Namespace)
		if metaNS == "" && strings.TrimSpace(meta.ArtifactId) != "" {
			if art, aerr := artifact.GetService().DescribeArtifact(ctx, artifact.NewDescribeArtifactRequest(meta.ArtifactId)); aerr == nil && art != nil {
				metaNS = strings.TrimSpace(art.Namespace)
			}
		}
		if metaNS != "" && metaNS != ns {
			return nil, exception.NewNotFound("evidence %s not found", in.EvidenceID)
		}
	}

	raw, readErr := io.ReadAll(io.LimitReader(body, 8<<20)) // 8MiB 上限
	if readErr != nil {
		return nil, exception.NewInternalServerError("read evidence report: %s", readErr.Error())
	}
	parsed, ok := parseDiffCoveragePayload(string(raw))
	if !ok {
		return &ListUncoveredLinesResponse{
			EvidenceID: in.EvidenceID,
			HasReport:  true,
			ReportURI:  firstNonEmpty(strings.TrimSpace(meta.ReportURI), artifact.StableEvidenceReportPath(in.EvidenceID)),
			Hint:       "报告中未找到 diff-coverage-data；请确认是增量覆盖 HTML/JSON",
		}, nil
	}

	out := &ListUncoveredLinesResponse{
		EvidenceID: in.EvidenceID,
		HasReport:  true,
		BaseRef:    strMap(parsed, "base_ref", "BaseRef"),
		CompareRef: strMap(parsed, "compare_ref", "CompareRef"),
		ReportURI:  firstNonEmpty(strings.TrimSpace(meta.ReportURI), artifact.StableEvidenceReportPath(in.EvidenceID)),
		Hint:       "按 uncovered_count 降序补测；打开制品页「查看增量覆盖」验收红行变绿",
	}
	if v, ok := floatMap(parsed, "diff_rate", "Rate"); ok {
		out.DiffRate = &v
	}
	if n, ok := intMap(parsed, "uncovered_changed", "Uncovered"); ok {
		out.UncoveredChanged = n
	}

	filesRaw, _ := parsed["files"].([]any)
	if filesRaw == nil {
		if fr, ok := parsed["Files"].([]any); ok {
			filesRaw = fr
		}
	}
	type fileAcc struct {
		path      string
		covered   []int
		uncovered []int
		samples   []UncoveredLineSample
	}
	var acc []fileAcc
	for _, item := range filesRaw {
		fm, ok := item.(map[string]any)
		if !ok {
			continue
		}
		path := strMap(fm, "path", "Path")
		cov := intSliceMap(fm, "covered_lines", "CoveredLines")
		miss := intSliceMap(fm, "uncovered_lines", "UncoveredLines")
		if len(miss) == 0 {
			continue
		}
		samples := sampleMissedTexts(fm, miss, 5)
		acc = append(acc, fileAcc{path: path, covered: cov, uncovered: miss, samples: samples})
	}
	sort.SliceStable(acc, func(i, j int) bool {
		if len(acc[i].uncovered) != len(acc[j].uncovered) {
			return len(acc[i].uncovered) > len(acc[j].uncovered)
		}
		return acc[i].path < acc[j].path
	})

	remainLines := in.Limit
	truncated := false
	for _, f := range acc {
		if len(out.Files) >= in.MaxFiles || remainLines <= 0 {
			truncated = true
			break
		}
		lines := f.uncovered
		if len(lines) > remainLines {
			lines = lines[:remainLines]
			truncated = true
		}
		out.Files = append(out.Files, UncoveredFileLines{
			Path:           f.path,
			UncoveredLines: lines,
			CoveredCount:   len(f.covered),
			UncoveredCount: len(f.uncovered),
			SampleTexts:    f.samples,
		})
		remainLines -= len(lines)
	}
	out.Truncated = truncated
	return out, nil
}

func parseDiffCoveragePayload(text string) (map[string]any, bool) {
	if m := diffCoverageScriptRe.FindStringSubmatch(text); len(m) > 1 {
		var obj map[string]any
		if err := json.Unmarshal([]byte(strings.TrimSpace(m[1])), &obj); err == nil && obj != nil {
			return obj, true
		}
	}
	var obj map[string]any
	if err := json.Unmarshal([]byte(strings.TrimSpace(text)), &obj); err == nil && obj != nil {
		if _, ok := obj["files"]; ok {
			return obj, true
		}
		if _, ok := obj["Files"]; ok {
			return obj, true
		}
		if _, ok := obj["diff_rate"]; ok {
			return obj, true
		}
	}
	return nil, false
}

func sampleMissedTexts(fm map[string]any, miss []int, n int) []UncoveredLineSample {
	raw, _ := fm["lines"].([]any)
	if raw == nil {
		raw, _ = fm["Lines"].([]any)
	}
	if len(raw) == 0 || n <= 0 {
		return nil
	}
	want := map[int]struct{}{}
	for i, ln := range miss {
		if i >= n {
			break
		}
		want[ln] = struct{}{}
	}
	var out []UncoveredLineSample
	for _, item := range raw {
		row, ok := item.(map[string]any)
		if !ok {
			continue
		}
		st := strings.ToLower(strMap(row, "status", "Status"))
		if st != "missed" && st != "uncovered" {
			continue
		}
		ln, ok := intMap(row, "line", "Line")
		if !ok {
			continue
		}
		if _, hit := want[ln]; !hit {
			continue
		}
		text := strMap(row, "text", "Text")
		if text == "" {
			continue
		}
		out = append(out, UncoveredLineSample{Line: ln, Text: text})
		if len(out) >= n {
			break
		}
	}
	return out
}

func strMap(m map[string]any, keys ...string) string {
	for _, k := range keys {
		if v, ok := m[k]; ok && v != nil {
			if s, ok := v.(string); ok {
				return strings.TrimSpace(s)
			}
			return strings.TrimSpace(fmt.Sprint(v))
		}
	}
	return ""
}

func floatMap(m map[string]any, keys ...string) (float64, bool) {
	for _, k := range keys {
		v, ok := m[k]
		if !ok || v == nil {
			continue
		}
		switch n := v.(type) {
		case float64:
			return n, true
		case float32:
			return float64(n), true
		case int:
			return float64(n), true
		case json.Number:
			f, err := n.Float64()
			return f, err == nil
		default:
			var f float64
			_, err := fmt.Sscanf(fmt.Sprint(n), "%f", &f)
			return f, err == nil
		}
	}
	return 0, false
}

func intMap(m map[string]any, keys ...string) (int, bool) {
	for _, k := range keys {
		v, ok := m[k]
		if !ok || v == nil {
			continue
		}
		switch n := v.(type) {
		case int:
			return n, true
		case int32:
			return int(n), true
		case int64:
			return int(n), true
		case float64:
			return int(n), true
		default:
			var i int
			_, err := fmt.Sscanf(fmt.Sprint(n), "%d", &i)
			return i, err == nil
		}
	}
	return 0, false
}

func intSliceMap(m map[string]any, keys ...string) []int {
	for _, k := range keys {
		v, ok := m[k]
		if !ok || v == nil {
			continue
		}
		arr, ok := v.([]any)
		if !ok {
			continue
		}
		out := make([]int, 0, len(arr))
		for _, item := range arr {
			switch n := item.(type) {
			case float64:
				out = append(out, int(n))
			case int:
				out = append(out, n)
			case json.Number:
				i, err := n.Int64()
				if err == nil {
					out = append(out, int(i))
				}
			default:
				var i int
				if _, err := fmt.Sscanf(fmt.Sprint(n), "%d", &i); err == nil {
					out = append(out, i)
				}
			}
		}
		return out
	}
	return nil
}
