package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

type sevMetrics struct {
	Critical, High, Medium, Low, FindingsCount int
}

func parseBanditJSON(r io.Reader) (sevMetrics, error) {
	raw, err := io.ReadAll(r)
	if err != nil {
		return sevMetrics{}, err
	}
	var report struct {
		Results []struct {
			IssueSeverity string `json:"issue_severity"`
		} `json:"results"`
	}
	if err := json.Unmarshal(raw, &report); err != nil {
		return sevMetrics{}, fmt.Errorf("bandit json: %w", err)
	}
	var m sevMetrics
	for _, iss := range report.Results {
		bumpSev(&m, iss.IssueSeverity)
		m.FindingsCount++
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
	default:
		m.Low++
	}
}

func findBanditReport(workspace string) (string, error) {
	for _, p := range []string{
		filepath.Join(workspace, "bandit.json"),
		filepath.Join(workspace, "reports", "bandit.json"),
	} {
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			return p, nil
		}
	}
	return "", fmt.Errorf("bandit.json not found under %s", workspace)
}

func (m sevMetrics) summary() string {
	return fmt.Sprintf("sast findings=%d critical=%d high=%d medium=%d low=%d", m.FindingsCount, m.Critical, m.High, m.Medium, m.Low)
}
func (m sevMetrics) extra() map[string]any {
	return map[string]any{"critical": m.Critical, "high": m.High, "medium": m.Medium, "low": m.Low, "findings_count": m.FindingsCount}
}
