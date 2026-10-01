package common

import (
	"path/filepath"
	"sort"
)

// FullCoverageResult 全量行覆盖，供报告与「查看全量覆盖」抽屉解析。
type FullCoverageResult struct {
	LineRate     float64          `json:"line_rate"`
	Instrumented int              `json:"instrumented"`
	Covered      int              `json:"covered"`
	Uncovered    int              `json:"uncovered"`
	Files        []DiffFileDetail `json:"files"`
}

// BuildFullCoverage 把 coverprofile 行命中展开成可浏览的文件清单，并带上源码色条。
func BuildFullCoverage(workspace string, hits LineHits, lineRate float64) FullCoverageResult {
	out := FullCoverageResult{LineRate: lineRate, Files: []DiffFileDetail{}}
	if len(hits) == 0 {
		return out
	}
	paths := make([]string, 0, len(hits))
	for p := range hits {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	files := make([]DiffFileDetail, 0, len(paths))
	for _, p := range paths {
		lines := hits[p]
		if len(lines) == 0 {
			continue
		}
		detail := DiffFileDetail{Path: filepath.ToSlash(p)}
		nums := make([]int, 0, len(lines))
		for ln := range lines {
			nums = append(nums, ln)
		}
		sort.Ints(nums)
		for _, ln := range nums {
			out.Instrumented++
			if lines[ln] {
				out.Covered++
				detail.CoveredLines = append(detail.CoveredLines, ln)
			} else {
				out.Uncovered++
				detail.UncoveredLines = append(detail.UncoveredLines, ln)
			}
		}
		files = append(files, detail)
	}
	sort.SliceStable(files, func(i, j int) bool {
		mi, mj := len(files[i].UncoveredLines), len(files[j].UncoveredLines)
		if mi != mj {
			return mi > mj
		}
		return files[i].Path < files[j].Path
	})
	tmp := DiffResult{Files: files}
	AttachSourceSnippets(workspace, &tmp)
	out.Files = tmp.Files
	if out.Instrumented > 0 && lineRate == 0 && out.Covered > 0 {
		out.LineRate = float64(out.Covered) / float64(out.Instrumented)
	}
	return out
}
