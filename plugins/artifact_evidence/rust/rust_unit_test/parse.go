package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"time"
)

type unitMetrics struct {
	Total, Passed, Failed, Skipped int
	PassRate                       float64
	DurationMs                     int64
}

var cargoResultRe = regexp.MustCompile(`test result: (\w+)\. (\d+) passed; (\d+) failed; (\d+) ignored`)

func parseCargoTestLog(r io.Reader) (unitMetrics, error) {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	var m unitMetrics
	found := false
	for sc.Scan() {
		line := sc.Text()
		if sub := cargoResultRe.FindStringSubmatch(line); len(sub) == 5 {
			found = true
			fmt.Sscanf(sub[2], "%d", &m.Passed)
			fmt.Sscanf(sub[3], "%d", &m.Failed)
			fmt.Sscanf(sub[4], "%d", &m.Skipped)
		}
	}
	if err := sc.Err(); err != nil {
		return unitMetrics{}, err
	}
	if !found {
		return unitMetrics{}, fmt.Errorf("cargo test summary not found in output")
	}
	m.Total = m.Passed + m.Failed + m.Skipped
	m.PassRate = passRate(m.Passed, m.Total)
	return m, nil
}

func requireCargoProject(workspace string) error {
	for _, name := range []string{"Cargo.toml", "Cargo.toml.orig"} {
		if st, err := os.Stat(filepath.Join(workspace, name)); err == nil && !st.IsDir() {
			return nil
		}
	}
	return fmt.Errorf("no Cargo.toml under %s", workspace)
}

func passRate(passed, total int) float64 {
	if total <= 0 {
		return 1.0
	}
	return float64(passed) / float64(total)
}

func (m unitMetrics) summary() string {
	return fmt.Sprintf("cargo test total=%d passed=%d failed=%d skipped=%d pass_rate=%.2f duration=%s",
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
