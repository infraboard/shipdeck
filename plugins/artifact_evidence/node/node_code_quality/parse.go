package main

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"strings"

	"github.com/infraboard/shipdeck/plugins/artifact_evidence/common"
)

type cqMetrics struct {
	Score          float64
	Rating         string
	GateStatus     string
	SmellCount     int
	DuplicationPct float64
	Dimensions     map[string]any
	Issues         []common.CQIssue
}

func parseESLintJSON(r io.Reader) (cqMetrics, error) {
	raw, err := io.ReadAll(r)
	if err != nil {
		return cqMetrics{}, err
	}
	var files []struct {
		FilePath string `json:"filePath"`
		Messages []struct {
			RuleID   string `json:"ruleId"`
			Severity int    `json:"severity"`
			Message  string `json:"message"`
			Line     int    `json:"line"`
			Column   int    `json:"column"`
		} `json:"messages"`
	}
	if err := json.Unmarshal(raw, &files); err != nil {
		return cqMetrics{}, fmt.Errorf("eslint json: %w", err)
	}
	byRule := map[string]int{}
	count := 0
	var issues []common.CQIssue
	for _, f := range files {
		file := strings.TrimSpace(f.FilePath)
		for _, m := range f.Messages {
			count++
			rule := m.RuleID
			if rule == "" {
				rule = "unknown"
			}
			byRule[rule]++
			sev := "warning"
			if m.Severity == 2 {
				sev = "error"
			}
			hint := "修复 ESLint 规则 " + rule
			if file != "" {
				hint += " @ " + file
				if m.Line > 0 {
					hint += fmt.Sprintf(":%d", m.Line)
				}
			}
			issues = append(issues, common.CQIssue{
				Severity: sev,
				Linter:   "eslint",
				Rule:     rule,
				File:     file,
				Line:     m.Line,
				Text:     strings.TrimSpace(m.Message),
				FixHint:  hint,
			})
		}
	}
	out := cqMetrics{
		SmellCount: count,
		Dimensions: map[string]any{"by_rule": byRule},
		Issues:     issues,
	}
	out.Score = math.Max(0, 100-float64(count))
	out.Rating = ratingForSmells(count)
	if count == 0 {
		out.GateStatus = "passed"
	} else {
		out.GateStatus = "failed"
	}
	return out, nil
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

func findESLintReport(workspace string) (string, error) {
	for _, p := range []string{
		filepath.Join(workspace, "eslint-report.json"),
		filepath.Join(workspace, "reports", "eslint.json"),
	} {
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			return p, nil
		}
	}
	return "", fmt.Errorf("eslint report not found under %s", workspace)
}

func (m cqMetrics) summary() string {
	return fmt.Sprintf("code_quality smells=%d score=%.0f rating=%s gate=%s", m.SmellCount, m.Score, m.Rating, m.GateStatus)
}
func (m cqMetrics) extra() map[string]any {
	return map[string]any{
		"score": m.Score, "rating": m.Rating, "gate_status": m.GateStatus,
		"smell_count": m.SmellCount, "duplication_pct": m.DuplicationPct, "dimensions": m.Dimensions,
	}
}

var _ = strings.TrimSpace
