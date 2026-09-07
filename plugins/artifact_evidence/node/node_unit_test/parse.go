package main

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type unitMetrics struct {
	Total      int
	Passed     int
	Failed     int
	Skipped    int
	PassRate   float64
	DurationMs int64
}

type jestReport struct {
	NumTotalTests   int `json:"numTotalTests"`
	NumPassedTests  int `json:"numPassedTests"`
	NumFailedTests  int `json:"numFailedTests"`
	NumPendingTests int `json:"numPendingTests"`
	NumTodoTests    int `json:"numTodoTests"`
	StartTime       int64 `json:"startTime"`
	TestResults     []struct {
		EndTime   int64 `json:"endTime"`
		StartTime int64 `json:"startTime"`
	} `json:"testResults"`
}

type junitSuite struct {
	Tests    int     `xml:"tests,attr"`
	Failures int     `xml:"failures,attr"`
	Errors   int     `xml:"errors,attr"`
	Skipped  int     `xml:"skipped,attr"`
	Time     float64 `xml:"time,attr"`
}

func parseUnitReport(r io.Reader) (unitMetrics, error) {
	raw, err := io.ReadAll(r)
	if err != nil {
		return unitMetrics{}, err
	}
	trimmed := strings.TrimSpace(string(raw))
	if strings.HasPrefix(trimmed, "<") {
		return parseJUnitXML(raw)
	}
	return parseJestJSON(raw)
}

func parseJestJSON(raw []byte) (unitMetrics, error) {
	var report jestReport
	if err := json.Unmarshal(raw, &report); err != nil {
		return unitMetrics{}, fmt.Errorf("jest json: %w", err)
	}
	m := unitMetrics{
		Total:   report.NumTotalTests,
		Passed:  report.NumPassedTests,
		Failed:  report.NumFailedTests,
		Skipped: report.NumPendingTests + report.NumTodoTests,
	}
	var dur int64
	for _, tr := range report.TestResults {
		if tr.EndTime > tr.StartTime {
			dur += tr.EndTime - tr.StartTime
		}
	}
	m.DurationMs = dur
	m.PassRate = passRate(m.Passed, m.Total)
	return m, nil
}

func parseJUnitXML(raw []byte) (unitMetrics, error) {
	var suite junitSuite
	if err := xml.Unmarshal(raw, &suite); err != nil {
		return unitMetrics{}, fmt.Errorf("junit xml: %w", err)
	}
	m := unitMetrics{
		Total:      suite.Tests,
		Failed:     suite.Failures + suite.Errors,
		Skipped:    suite.Skipped,
		DurationMs: int64(suite.Time * 1000),
	}
	m.Passed = m.Total - m.Failed - m.Skipped
	if m.Passed < 0 {
		m.Passed = 0
	}
	m.PassRate = passRate(m.Passed, m.Total)
	return m, nil
}

func findJestReport(workspace string) (string, error) {
	candidates := []string{
		filepath.Join(workspace, "jest-results.json"),
		filepath.Join(workspace, "test-results.json"),
		filepath.Join(workspace, "reports", "jest.json"),
	}
	for _, p := range candidates {
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			return p, nil
		}
	}
	return "", fmt.Errorf("jest/junit report not found under %s", workspace)
}

func passRate(passed, total int) float64 {
	if total <= 0 {
		return 1.0
	}
	return float64(passed) / float64(total)
}

func (m unitMetrics) summary() string {
	return fmt.Sprintf("tests total=%d passed=%d failed=%d skipped=%d pass_rate=%.2f duration=%s",
		m.Total, m.Passed, m.Failed, m.Skipped, m.PassRate, time.Duration(m.DurationMs)*time.Millisecond)
}

func (m unitMetrics) status() string {
	if m.Failed > 0 {
		return "failed"
	}
	return "succeeded"
}

func (m unitMetrics) extra() map[string]any {
	return map[string]any{
		"total": m.Total, "passed": m.Passed, "failed": m.Failed,
		"skipped": m.Skipped, "pass_rate": m.PassRate, "duration_ms": m.DurationMs,
	}
}
