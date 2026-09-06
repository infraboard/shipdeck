package main

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
)

type cqMetrics struct {
	Score          float64
	Rating         string
	GateStatus     string
	SmellCount     int
	DuplicationPct float64
	Dimensions     map[string]any
}

// parseGolangCIJSON 解析 golangci-lint --out-format=json。
func parseGolangCIJSON(r io.Reader) (cqMetrics, error) {
	var report struct {
		Issues []struct {
			FromLinter string `json:"FromLinter"`
			Severity   string `json:"Severity"`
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
	for _, iss := range report.Issues {
		name := iss.FromLinter
		if name == "" {
			name = "unknown"
		}
		byLinter[name]++
	}
	m := cqMetrics{
		SmellCount: len(report.Issues),
		Dimensions: map[string]any{"by_linter": byLinter},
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
