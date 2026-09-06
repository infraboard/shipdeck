package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

type scaMetrics struct {
	Critical       int
	High           int
	Medium         int
	Low            int
	ComponentCount int
}

// parseGovulncheckJSON 解析 govulncheck -json 流式输出。
func parseGovulncheckJSON(r io.Reader) (scaMetrics, error) {
	sevByOSV := map[string]string{}
	components := map[string]struct{}{}
	findingOSVs := map[string]struct{}{}

	sc := bufio.NewScanner(r)
	buf := make([]byte, 0, 64*1024)
	sc.Buffer(buf, 8*1024*1024)

	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		var msg map[string]json.RawMessage
		if err := json.Unmarshal([]byte(line), &msg); err != nil {
			continue
		}
		if raw, ok := firstKey(msg, "OSV", "osv"); ok {
			var osv struct {
				ID               string `json:"id" description:"资源 Id"`
				DatabaseSpecific struct {
					Severity string `json:"severity"`
				} `json:"database_specific"`
				Severity string `json:"severity"`
			}
			if err := json.Unmarshal(raw, &osv); err != nil {
				continue
			}
			sev := osv.DatabaseSpecific.Severity
			if sev == "" {
				sev = osv.Severity
			}
			if sev == "" {
				sev = "MEDIUM"
			}
			if osv.ID != "" {
				sevByOSV[osv.ID] = sev
			}
		}
		if raw, ok := firstKey(msg, "Finding", "finding"); ok {
			var finding struct {
				OSV   string `json:"osv"`
				Trace []struct {
					Module string `json:"module"`
				} `json:"trace"`
			}
			if err := json.Unmarshal(raw, &finding); err != nil {
				continue
			}
			if finding.OSV != "" {
				findingOSVs[finding.OSV] = struct{}{}
			}
			for _, t := range finding.Trace {
				if t.Module != "" {
					components[t.Module] = struct{}{}
				}
			}
		}
	}
	if err := sc.Err(); err != nil {
		return scaMetrics{}, err
	}

	var m scaMetrics
	m.ComponentCount = len(components)
	for id := range findingOSVs {
		sev := sevByOSV[id]
		if sev == "" {
			sev = "MEDIUM"
		}
		bumpSCA(&m, sev)
	}
	return m, nil
}

func firstKey(m map[string]json.RawMessage, keys ...string) (json.RawMessage, bool) {
	for _, k := range keys {
		if v, ok := m[k]; ok {
			return v, true
		}
	}
	return nil, false
}

func bumpSCA(m *scaMetrics, severity string) {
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

func (m scaMetrics) summary() string {
	return fmt.Sprintf("sca vulns=%d critical=%d high=%d medium=%d low=%d components=%d",
		m.Critical+m.High+m.Medium+m.Low, m.Critical, m.High, m.Medium, m.Low, m.ComponentCount)
}

func (m scaMetrics) extra() map[string]any {
	return map[string]any{
		"critical":        m.Critical,
		"high":            m.High,
		"medium":          m.Medium,
		"low":             m.Low,
		"component_count": m.ComponentCount,
	}
}
