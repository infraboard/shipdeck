package main

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"strings"
)

// CQIssue 单条代码异味（file:line + 修复提示）。
type CQIssue struct {
	Linter   string `json:"linter"`
	Severity string `json:"severity,omitempty"`
	File     string `json:"file"`
	Line     int    `json:"line"`
	Column   int    `json:"column,omitempty"`
	Text     string `json:"text"`
	FixHint  string `json:"fix_hint"`
}

// LinterFixHint 按 linter 聚合。
type LinterFixHint struct {
	Linter      string   `json:"linter"`
	Count       int      `json:"count"`
	SampleFiles []string `json:"sample_files,omitempty"`
	FixHint     string   `json:"fix_hint"`
}

type cqMetrics struct {
	Score          float64
	Rating         string
	GateStatus     string
	SmellCount     int
	DuplicationPct float64
	Dimensions     map[string]any
	Issues         []CQIssue
	LinterFixes    []LinterFixHint
}

// parseGolangCIJSON 解析 golangci-lint --out-format=json。
func parseGolangCIJSON(r io.Reader) (cqMetrics, error) {
	var report struct {
		Issues []struct {
			FromLinter string `json:"FromLinter"`
			Severity   string `json:"Severity"`
			Text       string `json:"Text"`
			Pos        struct {
				Filename string `json:"Filename"`
				Offset   int    `json:"Offset"`
				Line     int    `json:"Line"`
				Column   int    `json:"Column"`
			} `json:"Pos"`
		} `json:"Issues"`
	}
	raw, err := io.ReadAll(r)
	if err != nil {
		return cqMetrics{}, err
	}
	if err := json.Unmarshal(raw, &report); err != nil {
		return cqMetrics{}, fmt.Errorf("golangci-lint json: %w", err)
	}

	byLinter := map[string]int{}
	filesByLinter := map[string][]string{}
	issues := make([]CQIssue, 0, len(report.Issues))
	for _, iss := range report.Issues {
		name := iss.FromLinter
		if name == "" {
			name = "unknown"
		}
		byLinter[name]++
		file := iss.Pos.Filename
		if file != "" {
			seen := false
			for _, f := range filesByLinter[name] {
				if f == file {
					seen = true
					break
				}
			}
			if !seen && len(filesByLinter[name]) < 5 {
				filesByLinter[name] = append(filesByLinter[name], file)
			}
		}
		sev := strings.ToUpper(strings.TrimSpace(iss.Severity))
		if sev == "" {
			sev = "WARNING"
		}
		issues = append(issues, CQIssue{
			Linter:   name,
			Severity: sev,
			File:     file,
			Line:     iss.Pos.Line,
			Column:   iss.Pos.Column,
			Text:     iss.Text,
			FixHint:  cqFixHint(name, file, iss.Pos.Line, iss.Text),
		})
	}
	fixes := make([]LinterFixHint, 0, len(byLinter))
	for name, cnt := range byLinter {
		fixes = append(fixes, LinterFixHint{
			Linter:      name,
			Count:       cnt,
			SampleFiles: filesByLinter[name],
			FixHint:     cqLinterHint(name),
		})
	}
	m := cqMetrics{
		SmellCount:  len(report.Issues),
		Dimensions:  map[string]any{"by_linter": byLinter},
		Issues:      issues,
		LinterFixes: fixes,
	}
	m.Score = math.Max(0, 100-float64(m.SmellCount))
	m.Rating = ratingForSmells(m.SmellCount)
	if m.SmellCount == 0 {
		m.GateStatus = "passed"
	} else {
		m.GateStatus = "failed"
	}
	return m, nil
}

func cqFixHint(linter, file string, line int, text string) string {
	loc := file
	if line > 0 {
		loc = fmt.Sprintf("%s:%d", file, line)
	}
	base := cqLinterHint(linter)
	if loc != "" {
		return fmt.Sprintf("%s · 位置 %s · %s", base, loc, truncateRunes(text, 120))
	}
	return base + " · " + truncateRunes(text, 160)
}

func cqLinterHint(linter string) string {
	switch strings.ToLower(strings.TrimSpace(linter)) {
	case "errcheck":
		return "处理或显式忽略错误返回值（`if err != nil` / `_ =` 需有注释理由）"
	case "staticcheck", "SA":
		return "按 staticcheck 提示改掉过时 API / 无用代码 / 错误用法"
	case "govet", "vet":
		return "按 go vet 提示修正可疑构造（printf、拷贝锁、unreachable 等）"
	case "unused", "U1000":
		return "删除未使用的变量/函数/导入，或补上真正调用"
	case "ineffassign":
		return "去掉无效赋值，或使用被赋值的变量"
	case "gofmt", "gofumpt", "goimports":
		return "运行 `gofmt -w` / `goimports -w` 格式化后提交"
	case "misspell":
		return "修正拼写错误（注释/字符串/标识符）"
	case "revive", "golint":
		return "按风格规则改命名/导出注释/包注释"
	default:
		return fmt.Sprintf("按 %s 规则说明修改；本地 `golangci-lint run` 验证 smells 下降", linter)
	}
}

func truncateRunes(s string, n int) string {
	r := []rune(strings.TrimSpace(s))
	if len(r) <= n {
		return string(r)
	}
	return string(r[:n]) + "…"
}

func ratingForSmells(n int) string {
	switch {
	case n == 0:
		return "A"
	case n <= 5:
		return "B"
	case n <= 20:
		return "C"
	case n <= 50:
		return "D"
	default:
		return "E"
	}
}

func (m cqMetrics) summary() string {
	return fmt.Sprintf("code_quality smells=%d score=%.0f rating=%s gate=%s",
		m.SmellCount, m.Score, m.Rating, m.GateStatus)
}

func (m cqMetrics) extra() map[string]any {
	return map[string]any{
		"score":           m.Score,
		"rating":          m.Rating,
		"gate_status":     m.GateStatus,
		"smell_count":     m.SmellCount,
		"duplication_pct": m.DuplicationPct,
		"dimensions":      m.Dimensions,
	}
}
