package main

import (
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"os/exec"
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

func collect(workspace, reportPath string) (covMetrics, string, error) {
	if p := strings.TrimSpace(reportPath); p != "" {
		return readCoverageFile(p, "parsed report_path")
	}
	ws := strings.TrimSpace(workspace)
	if ws == "" {
		ws = "/workspace"
	}
	if err := requireCargoProject(ws); err != nil {
		return covMetrics{}, "", err
	}
	if p, err := findCoverageXML(ws); err == nil {
		return readCoverageFile(p, "auto-discovered "+p)
	}
	out := filepath.Join(ws, "cobertura.xml")
	fmt.Printf("[rust_coverage] cargo llvm-cov --cobertura --output-path %s\n", out)
	cmd := exec.Command("cargo", "llvm-cov", "--cobertura", "--output-path", out)
	cmd.Dir = ws
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		fmt.Printf("[rust_coverage] llvm-cov failed (%v); treat as line_rate=0\n", err)
		return covMetrics{}, "ran cargo llvm-cov (no data)", nil
	}
	return readCoverageFile(out, "ran cargo llvm-cov")
}

func readCoverageFile(p, hint string) (covMetrics, string, error) {
	f, err := os.Open(p)
	if err != nil {
		return covMetrics{}, "", err
	}
	defer f.Close()
	m, err := parseCoverageXML(f)
	return m, hint, err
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
				m.Hits.SetHit(path, line.Number, line.Hits > 0)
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
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0
	}
	return f
}

func requireCargoProject(workspace string) error {
	for _, name := range []string{"Cargo.toml", "Cargo.toml.orig"} {
		if st, err := os.Stat(filepath.Join(workspace, name)); err == nil && !st.IsDir() {
			return nil
		}
	}
	return fmt.Errorf("no Cargo.toml under %s", workspace)
}

func findCoverageXML(workspace string) (string, error) {
	for _, p := range []string{
		filepath.Join(workspace, "cobertura.xml"),
		filepath.Join(workspace, "coverage.xml"),
	} {
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			return p, nil
		}
	}
	return "", fmt.Errorf("coverage xml not found under %s", workspace)
}

func (m covMetrics) summary() string {
	return fmt.Sprintf("coverage line_rate=%.4f branch_rate=%.4f diff_rate=%.4f", m.LineRate, m.BranchRate, m.DiffRate)
}

func (m covMetrics) extra() map[string]any {
	return map[string]any{"line_rate": m.LineRate, "branch_rate": m.BranchRate, "diff_rate": m.DiffRate}
}
