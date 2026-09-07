package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

type covMetrics struct {
	LineRate   float64
	BranchRate float64
	DiffRate   float64
}

func parseCoverageSummary(r io.Reader) (covMetrics, error) {
	raw, err := io.ReadAll(r)
	if err != nil {
		return covMetrics{}, err
	}
	var report struct {
		Total struct {
			Lines    pctField `json:"lines"`
			Branches pctField `json:"branches"`
		} `json:"total"`
	}
	if err := json.Unmarshal(raw, &report); err != nil {
		return covMetrics{}, fmt.Errorf("istanbul coverage-summary: %w", err)
	}
	return covMetrics{
		LineRate:   report.Total.Lines.rate(),
		BranchRate: report.Total.Branches.rate(),
	}, nil
}

type pctField struct {
	Pct float64 `json:"pct"`
}

func (p pctField) rate() float64 {
	if p.Pct > 1 {
		return p.Pct / 100.0
	}
	return p.Pct
}

func findCoverageSummary(workspace string) (string, error) {
	candidates := []string{
		filepath.Join(workspace, "coverage", "coverage-summary.json"),
		filepath.Join(workspace, "coverage-summary.json"),
	}
	for _, p := range candidates {
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			return p, nil
		}
	}
	return "", fmt.Errorf("coverage-summary.json not found under %s", workspace)
}

func (m covMetrics) summary() string {
	return fmt.Sprintf("coverage line_rate=%.4f branch_rate=%.4f diff_rate=%.4f", m.LineRate, m.BranchRate, m.DiffRate)
}
func (m covMetrics) extra() map[string]any {
	return map[string]any{"line_rate": m.LineRate, "branch_rate": m.BranchRate, "diff_rate": m.DiffRate}
}
