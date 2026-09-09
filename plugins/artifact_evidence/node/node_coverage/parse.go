package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/infraboard/shipdeck/plugins/artifact_evidence/common"
)

type covMetrics struct {
	LineRate   float64
	BranchRate float64
	DiffRate   float64
	Hits       common.LineHits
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
		Hits:       make(common.LineHits),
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

// istanbulFile 解析 coverage-final.json 单文件块（statementMap + s → 行命中）。
type istanbulFile struct {
	Path         string `json:"path"`
	StatementMap map[string]struct {
		Start struct {
			Line int `json:"line"`
		} `json:"start"`
		End struct {
			Line int `json:"line"`
		} `json:"end"`
	} `json:"statementMap"`
	S map[string]int `json:"s"`
}

func parseIstanbulFinal(r io.Reader) (common.LineHits, error) {
	raw, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	var root map[string]istanbulFile
	if err := json.Unmarshal(raw, &root); err != nil {
		return nil, fmt.Errorf("istanbul coverage-final: %w", err)
	}
	hits := make(common.LineHits)
	for key, f := range root {
		path := strings.TrimSpace(f.Path)
		if path == "" {
			path = key
		}
		path = filepath.ToSlash(path)
		for id, loc := range f.StatementMap {
			start, end := loc.Start.Line, loc.End.Line
			if start <= 0 {
				continue
			}
			if end < start {
				end = start
			}
			covered := f.S[id] > 0
			for ln := start; ln <= end; ln++ {
				hits.SetHit(path, ln, covered)
			}
		}
	}
	return hits, nil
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

func findCoverageFinal(workspace, nearSummary string) string {
	cands := []string{
		filepath.Join(workspace, "coverage", "coverage-final.json"),
		filepath.Join(workspace, "coverage-final.json"),
	}
	if nearSummary != "" {
		cands = append([]string{filepath.Join(filepath.Dir(nearSummary), "coverage-final.json")}, cands...)
	}
	for _, p := range cands {
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			return p
		}
	}
	return ""
}

func attachIstanbulHits(m *covMetrics, workspace, summaryPath string) {
	final := findCoverageFinal(workspace, summaryPath)
	if final == "" {
		return
	}
	f, err := os.Open(final)
	if err != nil {
		return
	}
	defer f.Close()
	hits, err := parseIstanbulFinal(f)
	if err != nil {
		fmt.Fprintf(os.Stderr, "[node_coverage] coverage-final parse skip: %v\n", err)
		return
	}
	m.Hits = hits
	fmt.Printf("[node_coverage] loaded line hits from %s\n", final)
}

func (m covMetrics) summary() string {
	return fmt.Sprintf("coverage line_rate=%.4f branch_rate=%.4f diff_rate=%.4f", m.LineRate, m.BranchRate, m.DiffRate)
}
func (m covMetrics) extra() map[string]any {
	return map[string]any{"line_rate": m.LineRate, "branch_rate": m.BranchRate, "diff_rate": m.DiffRate}
}
