package main

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

type sevMetrics struct {
	Critical      int
	High          int
	Medium        int
	Low           int
	FindingsCount int
}

// parseGosecJSON 解析 gosec -fmt=json 输出。
func parseGosecJSON(r io.Reader) (sevMetrics, error) {
	var report struct {
		Issues []struct {
			Severity string `json:"severity"`
		} `json:"Issues"`
		Stats struct {
			Found int `json:"found"`
		} `json:"Stats"`
	}
	raw, err := io.ReadAll(r)
	if err != nil {
		return sevMetrics{}, err
	}
	if err := json.Unmarshal(raw, &report); err != nil {
		return sevMetrics{}, fmt.Errorf("gosec json: %w", err)
	}
	var m sevMetrics
	for _, iss := range report.Issues {
		bumpSev(&m, iss.Severity)
		m.FindingsCount++
	}
	if m.FindingsCount == 0 && report.Stats.Found > 0 {
		m.FindingsCount = report.Stats.Found
	}
	return m, nil
}

func bumpSev(m *sevMetrics, severity string) {
	switch strings.ToUpper(strings.TrimSpace(severity)) {
	case "CRITICAL", "CRIT":
		m.Critical++
	case "HIGH", "ERROR":
		m.High++
	case "MEDIUM", "MODERATE", "WARNING", "WARN":
		m.Medium++
	case "LOW", "INFO", "NOTE", "UNKNOWN", "":
		m.Low++
	default:
		m.Low++
	}
}

func (m sevMetrics) summary() string {
	return fmt.Sprintf("sast findings=%d critical=%d high=%d medium=%d low=%d",
		m.FindingsCount, m.Critical, m.High, m.Medium, m.Low)
}

func (m sevMetrics) extra() map[string]any {
	return map[string]any{
		"critical":       m.Critical,
		"high":           m.High,
		"medium":         m.Medium,
		"low":            m.Low,
		"findings_count": m.FindingsCount,
	}
}
