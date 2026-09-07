package main

import (
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// covMetrics 与平台 coverage 证据字段对齐。
type covMetrics struct {
	LineRate   float64
	BranchRate float64
	DiffRate   float64
}

type jacocoReport struct {
	Counters []jacocoCounter `xml:"counter"`
}

type jacocoCounter struct {
	Type    string `xml:"type,attr"`
	Missed  int    `xml:"missed,attr"`
	Covered int    `xml:"covered,attr"`
}

func parseJacocoXML(r io.Reader) (covMetrics, error) {
	raw, err := io.ReadAll(r)
	if err != nil {
		return covMetrics{}, err
	}
	var report jacocoReport
	if err := xml.Unmarshal(raw, &report); err != nil {
		return covMetrics{}, fmt.Errorf("jacoco xml: %w", err)
	}
	var m covMetrics
	for _, c := range report.Counters {
		total := c.Missed + c.Covered
		if total <= 0 {
			continue
		}
		rate := float64(c.Covered) / float64(total)
		switch strings.ToUpper(c.Type) {
		case "LINE":
			m.LineRate = rate
		case "BRANCH":
			m.BranchRate = rate
		}
	}
	return m, nil
}

func findJacocoXML(workspace string) (string, error) {
	candidates := []string{
		filepath.Join(workspace, "target", "site", "jacoco", "jacoco.xml"),
		filepath.Join(workspace, "build", "reports", "jacoco", "test", "jacocoTestReport.xml"),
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
		base := strings.ToLower(info.Name())
		if base == "jacoco.xml" || base == "jacocotestreport.xml" {
			found = path
		}
		return nil
	})
	if found == "" {
		return "", fmt.Errorf("jacoco xml not found under %s", workspace)
	}
	return found, nil
}

func (m covMetrics) summary() string {
	return fmt.Sprintf("jacoco line_rate=%.4f branch_rate=%.4f diff_rate=%.4f",
		m.LineRate, m.BranchRate, m.DiffRate)
}

func (m covMetrics) extra() map[string]any {
	return map[string]any{
		"line_rate":   m.LineRate,
		"branch_rate": m.BranchRate,
		"diff_rate":   m.DiffRate,
	}
}
