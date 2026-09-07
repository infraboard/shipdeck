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
	Total      int
	Passed     int
	Failed     int
	Skipped    int
	PassRate   float64
	DurationMs int64
}

type surefireSuite struct {
	Name     string  `xml:"name,attr"`
	Tests    int     `xml:"tests,attr"`
	Failures int     `xml:"failures,attr"`
	Errors   int     `xml:"errors,attr"`
	Skipped  int     `xml:"skipped,attr"`
	Time     float64 `xml:"time,attr"`
}

// parseSurefireXML 解析单个 TEST-*.xml 或多个文件聚合。
func parseSurefireXML(r io.Reader) (unitMetrics, error) {
	var suite surefireSuite
	dec := xml.NewDecoder(r)
	if err := dec.Decode(&suite); err != nil {
		return unitMetrics{}, fmt.Errorf("surefire xml: %w", err)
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

func parseSurefireDir(dir string) (unitMetrics, error) {
	var files []string
	_ = filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil || info == nil || info.IsDir() {
			return nil
		}
		base := info.Name()
		if strings.HasPrefix(base, "TEST-") && strings.HasSuffix(base, ".xml") {
			files = append(files, path)
		}
		return nil
	})
	if len(files) == 0 {
		return unitMetrics{}, fmt.Errorf("no Surefire TEST-*.xml under %s", dir)
	}
	var agg unitMetrics
	for _, f := range files {
		raw, err := os.Open(f)
		if err != nil {
			return agg, err
		}
		m, err := parseSurefireXML(raw)
		raw.Close()
		if err != nil {
			return agg, fmt.Errorf("%s: %w", f, err)
		}
		agg.Total += m.Total
		agg.Passed += m.Passed
		agg.Failed += m.Failed
		agg.Skipped += m.Skipped
		agg.DurationMs += m.DurationMs
	}
	agg.PassRate = passRate(agg.Passed, agg.Total)
	return agg, nil
}

func passRate(passed, total int) float64 {
	if total <= 0 {
		return 1.0
	}
	return float64(passed) / float64(total)
}

func (m unitMetrics) summary() string {
	return fmt.Sprintf("surefire total=%d passed=%d failed=%d skipped=%d pass_rate=%.2f duration=%s",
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
		"total":       m.Total,
		"passed":      m.Passed,
		"failed":      m.Failed,
		"skipped":     m.Skipped,
		"pass_rate":   m.PassRate,
		"duration_ms": m.DurationMs,
	}
}
