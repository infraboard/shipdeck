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

func parseRuffJSON(r io.Reader) (cqMetrics, error) {
	raw, err := io.ReadAll(r)
	if err != nil {
		return cqMetrics{}, err
	}
	var issuesRaw []struct {
		Code     string `json:"code"`
		Message  string `json:"message"`
		Filename string `json:"filename"`
		Location struct {
			Row int `json:"row"`
			Col int `json:"column"`
		} `json:"location"`
	}
	if err := json.Unmarshal(raw, &issuesRaw); err != nil {
		return cqMetrics{}, fmt.Errorf("ruff json: %w", err)
	}
	byCode := map[string]int{}
	var issues []common.CQIssue
	for _, iss := range issuesRaw {
		code := iss.Code
		if code == "" {
			code = "unknown"
		}
		byCode[code]++
		file := strings.TrimSpace(iss.Filename)
		line := iss.Location.Row
		hint := "修复 Ruff 规则 " + code
		if file != "" {
			hint += " @ " + file
			if line > 0 {
				hint += fmt.Sprintf(":%d", line)
			}
		}
		issues = append(issues, common.CQIssue{
			Linter:  "ruff",
			Rule:    code,
			File:    file,
			Line:    line,
			Text:    strings.TrimSpace(iss.Message),
			FixHint: hint,
		})
	}
	m := cqMetrics{SmellCount: len(issuesRaw), Dimensions: map[string]any{"by_code": byCode}, Issues: issues}
	m.Score = math.Max(0, 100-float64(m.SmellCount))
	m.Rating = ratingForSmells(m.SmellCount)
	if m.SmellCount == 0 {
		m.GateStatus = "passed"
	} else {
		m.GateStatus = "failed"
	}
	return m, nil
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

func findRuffReport(workspace string) (string, error) {
	for _, p := range []string{
		filepath.Join(workspace, "ruff.json"),
		filepath.Join(workspace, "reports", "ruff.json"),
	} {
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			return p, nil
		}
	}
	return "", fmt.Errorf("ruff report not found under %s", workspace)
}

func (m cqMetrics) summary() string {
	return fmt.Sprintf("code_quality smells=%d score=%.0f rating=%s gate=%s", m.SmellCount, m.Score, m.Rating, m.GateStatus)
}
func (m cqMetrics) extra() map[string]any {
	return map[string]any{"score": m.Score, "rating": m.Rating, "gate_status": m.GateStatus, "smell_count": m.SmellCount, "duplication_pct": m.DuplicationPct, "dimensions": m.Dimensions}
}

var _ = strings.TrimSpace
