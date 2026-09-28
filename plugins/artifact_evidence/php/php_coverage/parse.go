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
	LineRate    string             `xml:"line-rate,attr"`
	BranchRate  string             `xml:"branch-rate,attr"`
	Packages    []coberturaPackage `xml:"packages>package"`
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
		return readCov(p, "parsed report_path")
	}
	ws := strings.TrimSpace(workspace)
	if ws == "" {
		ws = "/workspace"
	}
	if err := requirePhpProject(ws); err != nil {
		return covMetrics{}, "", err
	}
	if p, err := findCoverageXML(ws); err == nil {
		return readCov(p, "auto-discovered "+p)
	}
	clover := filepath.Join(ws, "clover.xml")
	bin := phpunitBin(ws)
	fmt.Printf("[php_coverage] %s --coverage-clover %s\n", bin, clover)
	cmd := exec.Command(bin, "--coverage-clover", clover)
	cmd.Dir = ws
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		fmt.Printf("[php_coverage] phpunit coverage failed (%v); line_rate=0\n", err)
		return covMetrics{}, "ran phpunit coverage (no data)", nil
	}
	if _, err := os.Stat(clover); err != nil {
		return covMetrics{}, "ran phpunit coverage (no xml)", nil
	}
	return readCov(clover, "ran phpunit --coverage-clover")
}

func readCov(p, hint string) (covMetrics, string, error) {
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
	if strings.Contains(string(raw), "<coverage") {
		return parseCloverXML(raw)
	}
	var doc cobertura
	if err := xml.Unmarshal(raw, &doc); err != nil {
		return covMetrics{}, fmt.Errorf("coverage xml: %w", err)
	}
	m := covMetrics{
		LineRate: parseRate(doc.LineRate), BranchRate: parseRate(doc.BranchRate),
		Hits: make(common.LineHits),
	}
	pkgs := doc.Packages
	if len(pkgs) == 0 {
		pkgs = doc.PackagesAlt
	}
	for _, pkg := range pkgs {
		for _, cls := range pkg.Classes {
			path := filepath.ToSlash(strings.TrimSpace(cls.Filename))
			for _, line := range cls.Lines {
				if line.Number > 0 {
					m.Hits.SetHit(path, line.Number, line.Hits > 0)
				}
			}
		}
	}
	return m, nil
}

type cloverDoc struct {
	Project struct {
		Files []struct {
			Name  string `xml:"name,attr"`
			Lines []struct {
				Num   int `xml:"num,attr"`
				Count int `xml:"count,attr"`
			} `xml:"line"`
		} `xml:"file"`
	} `xml:"project"`
}

func parseCloverXML(raw []byte) (covMetrics, error) {
	var doc cloverDoc
	if err := xml.Unmarshal(raw, &doc); err != nil {
		return covMetrics{}, fmt.Errorf("clover xml: %w", err)
	}
	m := covMetrics{Hits: make(common.LineHits)}
	var total, covered int
	for _, f := range doc.Project.Files {
		path := filepath.ToSlash(strings.TrimSpace(f.Name))
		for _, line := range f.Lines {
			if line.Num <= 0 {
				continue
			}
			total++
			hit := line.Count > 0
			if hit {
				covered++
			}
			m.Hits.SetHit(path, line.Num, hit)
		}
	}
	if total > 0 {
		m.LineRate = float64(covered) / float64(total)
	}
	return m, nil
}

func parseRate(s string) float64 {
	f, _ := strconv.ParseFloat(strings.TrimSpace(s), 64)
	return f
}

func findCoverageXML(workspace string) (string, error) {
	for _, p := range []string{
		filepath.Join(workspace, "clover.xml"),
		filepath.Join(workspace, "coverage.xml"),
	} {
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			return p, nil
		}
	}
	return "", fmt.Errorf("coverage xml not found")
}

func requirePhpProject(workspace string) error {
	for _, name := range []string{"composer.json", "phpunit.xml", "phpunit.xml.dist"} {
		if st, err := os.Stat(filepath.Join(workspace, name)); err == nil && !st.IsDir() {
			return nil
		}
	}
	return fmt.Errorf("no composer.json or phpunit.xml under %s", workspace)
}

func phpunitBin(ws string) string {
	if v := strings.TrimSpace(os.Getenv("phpunit_bin")); v != "" {
		return v
	}
	local := filepath.Join(ws, "vendor", "bin", "phpunit")
	if st, err := os.Stat(local); err == nil && !st.IsDir() {
		return local
	}
	return "phpunit"
}

func (m covMetrics) summary() string {
	return fmt.Sprintf("coverage line_rate=%.4f branch_rate=%.4f diff_rate=%.4f", m.LineRate, m.BranchRate, m.DiffRate)
}

func (m covMetrics) extra() map[string]any {
	return map[string]any{"line_rate": m.LineRate, "branch_rate": m.BranchRate, "diff_rate": m.DiffRate}
}
