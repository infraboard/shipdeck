package main

import (
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/infraboard/shipdeck/plugins/artifact_evidence/common"
)

// covMetrics 与平台 coverage 证据字段对齐。
type covMetrics struct {
	LineRate   float64
	BranchRate float64
	DiffRate   float64
	Hits       common.LineHits
}

type jacocoReport struct {
	Counters []jacocoCounter `xml:"counter"`
	Packages []jacocoPackage `xml:"package"`
}

type jacocoPackage struct {
	Name        string            `xml:"name,attr"`
	SourceFiles []jacocoSourceFile `xml:"sourcefile"`
}

type jacocoSourceFile struct {
	Name  string       `xml:"name,attr"`
	Lines []jacocoLine `xml:"line"`
}

type jacocoLine struct {
	Nr int `xml:"nr,attr"`
	Mi int `xml:"mi,attr"`
	Ci int `xml:"ci,attr"`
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
	m.Hits = make(common.LineHits)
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
	for _, pkg := range report.Packages {
		pkgPath := strings.ReplaceAll(pkg.Name, ".", "/")
		for _, sf := range pkg.SourceFiles {
			rel := sf.Name
			if pkgPath != "" {
				rel = pkgPath + "/" + sf.Name
			}
			// 常见源码根前缀，便于与 git 路径后缀匹配
			candidates := []string{
				rel,
				"src/main/java/" + rel,
				"src/test/java/" + rel,
			}
			for _, line := range sf.Lines {
				if line.Nr <= 0 {
					continue
				}
				covered := line.Ci > 0
				for _, key := range candidates {
					m.Hits.SetHit(key, line.Nr, covered)
				}
			}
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
