package main

import (
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/infraboard/shipdeck/plugins/artifact_evidence/common"
)

type covMetrics struct {
	LineRate, BranchRate, DiffRate float64
	Hits                           common.LineHits
}

type cobertura struct {
	LineRate   string             `xml:"line-rate,attr"`
	BranchRate string             `xml:"branch-rate,attr"`
	Packages   []coberturaPackage `xml:"packages>package"`
	// 部分生成器把 package 直接挂在 root
	PackagesAlt []coberturaPackage `xml:"package"`
}

type coberturaPackage struct {
	Classes []coberturaClass `xml:"classes>class"`
}

type coberturaClass struct {
	Filename string          `xml:"filename,attr"`
	Lines    []coberturaLine `xml:"lines>line"`
}

type coberturaLine struct {
	Number int `xml:"number,attr"`
	Hits   int `xml:"hits,attr"`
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
	m := covMetrics{
		LineRate:   parseRate(doc.LineRate),
		BranchRate: parseRate(doc.BranchRate),
		Hits:       make(common.LineHits),
	}
	pkgs := doc.Packages
	if len(pkgs) == 0 {
		pkgs = doc.PackagesAlt
	}
	for _, pkg := range pkgs {
		for _, cls := range pkg.Classes {
			path := filepath.ToSlash(strings.TrimSpace(cls.Filename))
			if path == "" {
				continue
			}
			for _, line := range cls.Lines {
				if line.Number <= 0 {
					continue
				}
				covered := line.Hits > 0
				m.Hits.SetHit(path, line.Number, covered)
			}
		}
	}
	return m, nil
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
