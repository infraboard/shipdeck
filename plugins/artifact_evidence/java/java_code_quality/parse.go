package main

import (
	"encoding/xml"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"strings"
)

type cqMetrics struct {
	Score          float64
	Rating         string
	GateStatus     string
	SmellCount     int
	DuplicationPct float64
	Dimensions     map[string]any
}

type checkstyleDoc struct {
	Files []struct {
		Name   string `xml:"name,attr"`
		Errors []struct {
			Severity string `xml:"severity,attr"`
			Source   string `xml:"source,attr"`
		} `xml:"error"`
	} `xml:"file"`
}

func parseCheckstyleXML(r io.Reader) (cqMetrics, error) {
	raw, err := io.ReadAll(r)
	if err != nil {
		return cqMetrics{}, err
	}
	var doc checkstyleDoc
	if err := xml.Unmarshal(raw, &doc); err != nil {
		return cqMetrics{}, fmt.Errorf("checkstyle xml: %w", err)
	}
	bySource := map[string]int{}
	bySev := map[string]int{}
	count := 0
	for _, f := range doc.Files {
		for _, e := range f.Errors {
			count++
			src := e.Source
			if src == "" {
				src = "unknown"
			}
			bySource[src]++
			sev := strings.ToLower(strings.TrimSpace(e.Severity))
			if sev == "" {
				sev = "warning"
			}
			bySev[sev]++
		}
	}
	m := cqMetrics{
		SmellCount: count,
		Dimensions: map[string]any{
			"by_source":   bySource,
			"by_severity": bySev,
		},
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

func findCheckstyleXML(workspace string) (string, error) {
	candidates := []string{
		filepath.Join(workspace, "target", "checkstyle-result.xml"),
		filepath.Join(workspace, "build", "reports", "checkstyle", "main.xml"),
	}
	for _, p := range candidates {
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			return p, nil
		}
	}
	var found string
	_ = filepath.Walk(workspace, func(path string, info os.FileInfo, err error) error {
		if err != nil || info == nil || info.IsDir() || found != "" {
			return nil
		}
		if strings.EqualFold(info.Name(), "checkstyle-result.xml") {
			found = path
		}
		return nil
	})
	if found == "" {
		return "", fmt.Errorf("checkstyle-result.xml not found under %s (set report_path or run Checkstyle in build)", workspace)
	}
	return found, nil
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
