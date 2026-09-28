package main

import (
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type unitMetrics struct {
	Total, Passed, Failed, Skipped int
	PassRate                       float64
	DurationMs                     int64
}

type junitSuite struct {
	Tests    int     `xml:"tests,attr"`
	Failures int     `xml:"failures,attr"`
	Errors   int     `xml:"errors,attr"`
	Skipped  int     `xml:"skipped,attr"`
	Time     float64 `xml:"time,attr"`
}

type junitSuites struct {
	Suites   []junitSuite `xml:"testsuite"`
	Tests    int          `xml:"tests,attr"`
	Failures int          `xml:"failures,attr"`
	Errors   int          `xml:"errors,attr"`
	Skipped  int          `xml:"skipped,attr"`
	Time     float64      `xml:"time,attr"`
}

func parseJUnitXML(r io.Reader) (unitMetrics, error) {
	raw, err := io.ReadAll(r)
	if err != nil {
		return unitMetrics{}, err
	}
	trimmed := strings.TrimSpace(string(raw))
	if strings.Contains(trimmed, "<testsuites") {
		var suites junitSuites
		if err := xml.Unmarshal(raw, &suites); err != nil {
			return unitMetrics{}, fmt.Errorf("junit suites: %w", err)
		}
		m := unitMetrics{
			Total: suites.Tests, Failed: suites.Failures + suites.Errors,
			Skipped: suites.Skipped, DurationMs: int64(suites.Time * 1000),
		}
		if m.Total == 0 {
			for _, s := range suites.Suites {
				m.Total += s.Tests
				m.Failed += s.Failures + s.Errors
				m.Skipped += s.Skipped
				m.DurationMs += int64(s.Time * 1000)
			}
		}
		m.Passed = m.Total - m.Failed - m.Skipped
		if m.Passed < 0 {
			m.Passed = 0
		}
		m.PassRate = passRate(m.Passed, m.Total)
		return m, nil
	}
	var suite junitSuite
	if err := xml.Unmarshal(raw, &suite); err != nil {
		return unitMetrics{}, fmt.Errorf("junit: %w", err)
	}
	m := unitMetrics{
		Total: suite.Tests, Failed: suite.Failures + suite.Errors,
		Skipped: suite.Skipped, DurationMs: int64(suite.Time * 1000),
	}
	m.Passed = m.Total - m.Failed - m.Skipped
	if m.Passed < 0 {
		m.Passed = 0
	}
	m.PassRate = passRate(m.Passed, m.Total)
	return m, nil
}

func findJUnit(workspace string) (string, error) {
	for _, p := range []string{
		filepath.Join(workspace, "junit.xml"),
		filepath.Join(workspace, "build", "logs", "junit.xml"),
		filepath.Join(workspace, "reports", "junit.xml"),
	} {
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			return p, nil
		}
	}
	return "", fmt.Errorf("junit xml not found under %s", workspace)
}

func requirePhpProject(workspace string) error {
	for _, name := range []string{"composer.json", "phpunit.xml", "phpunit.xml.dist"} {
		if st, err := os.Stat(filepath.Join(workspace, name)); err == nil && !st.IsDir() {
			return nil
		}
	}
	return fmt.Errorf("no composer.json or phpunit.xml under %s", workspace)
}

func passRate(passed, total int) float64 {
	if total <= 0 {
		return 1.0
	}
	return float64(passed) / float64(total)
}

func (m unitMetrics) summary() string {
	return fmt.Sprintf("phpunit total=%d passed=%d failed=%d skipped=%d pass_rate=%.2f duration=%s",
		m.Total, m.Passed, m.Failed, m.Skipped, m.PassRate, time.Duration(m.DurationMs)*time.Millisecond)
}

func (m unitMetrics) status() string {
	if m.Failed > 0 {
		return "failed"
	}
	return "succeeded"
}

func (m unitMetrics) extra() map[string]any {
	return map[string]any{"total": m.Total, "passed": m.Passed, "failed": m.Failed, "skipped": m.Skipped, "pass_rate": m.PassRate, "duration_ms": m.DurationMs}
}
