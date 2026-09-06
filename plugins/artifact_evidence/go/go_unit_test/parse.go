package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"
)

// unitMetrics 与平台 unit_test 证据字段对齐。
type unitMetrics struct {
	Total      int
	Passed     int
	Failed     int
	Skipped    int
	PassRate   float64
	DurationMs int64
}

type goTestEvent struct {
	Action  string  `json:"Action"`
	Package string  `json:"Package"`
	Test    string  `json:"Test"`
	Elapsed float64 `json:"Elapsed"`
}

// parseGoTestJSON 解析 `go test -json` 的 NDJSON。
func parseGoTestJSON(r io.Reader) (unitMetrics, error) {
	var m unitMetrics
	sc := bufio.NewScanner(r)
	// 单行可能较长（输出日志），放宽 buffer
	buf := make([]byte, 0, 64*1024)
	sc.Buffer(buf, 4*1024*1024)

	var maxElapsed float64
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		var ev goTestEvent
		if err := json.Unmarshal([]byte(line), &ev); err != nil {
			// 跳过非 JSON 噪声行
			continue
		}
		if ev.Test == "" {
			if ev.Elapsed > maxElapsed {
				maxElapsed = ev.Elapsed
			}
			continue
		}
		switch strings.ToLower(ev.Action) {
		case "pass":
			m.Passed++
			m.Total++
		case "fail":
			m.Failed++
			m.Total++
		case "skip":
			m.Skipped++
			m.Total++
		}
		if ev.Elapsed > 0 {
			m.DurationMs += int64(ev.Elapsed * 1000)
		}
	}
	if err := sc.Err(); err != nil {
		return m, err
	}
	if m.DurationMs == 0 && maxElapsed > 0 {
		m.DurationMs = int64(maxElapsed * 1000)
	}
	m.PassRate = passRate(m.Passed, m.Total)
	return m, nil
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
		"total":       m.Total,
		"passed":      m.Passed,
		"failed":      m.Failed,
		"skipped":     m.Skipped,
		"pass_rate":   m.PassRate,
		"duration_ms": m.DurationMs,
	}
}
