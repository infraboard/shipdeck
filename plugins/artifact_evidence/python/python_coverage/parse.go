package main

import (
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type covMetrics struct {
	LineRate, BranchRate, DiffRate float64
}

type cobertura struct {
	LineRate   string `xml:"line-rate,attr"`
	BranchRate string `xml:"branch-rate,attr"`
}

func parseCoverageXML(r io.Reader) (covMetrics, error) {
	raw, err := io.ReadAll(r)
	if err != nil {
		return covMetrics{}, err
	}
	var doc cobertura
	if err := xml.Unmarshal(raw, &doc); err != nil {
		return covMetrics{}, fmt.Errorf("coverage xml: %w", err)
	}
	return covMetrics{LineRate: parseRate(doc.LineRate), BranchRate: parseRate(doc.BranchRate)}, nil
}

func parseRate(s string) float64 {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0
	}
	if v > 1 {
		return v / 100.0
	}
	return v
}

func findCoverageXML(workspace string) (string, error) {
	for _, p := range []string{
		filepath.Join(workspace, "coverage.xml"),
		filepath.Join(workspace, "cobertura.xml"),
		filepath.Join(workspace, "reports", "coverage.xml"),
	} {
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			return p, nil
		}
	}
	return "", fmt.Errorf("coverage.xml not found under %s", workspace)
}

func (m covMetrics) summary() string {
	return fmt.Sprintf("coverage line_rate=%.4f branch_rate=%.4f diff_rate=%.4f", m.LineRate, m.BranchRate, m.DiffRate)
}
func (m covMetrics) extra() map[string]any {
	return map[string]any{"line_rate": m.LineRate, "branch_rate": m.BranchRate, "diff_rate": m.DiffRate}
}
