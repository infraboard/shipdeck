package main

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

type imgMetrics struct {
	Critical    int
	High        int
	Medium      int
	Low         int
	TargetImage string
	Findings    []ImageFinding
}

// parseTrivyJSON 解析 trivy image -f json，产出计数 + 可修 finding。
func parseTrivyJSON(r io.Reader) (imgMetrics, error) {
	var report struct {
		Results []struct {
			Target          string `json:"Target"`
			Vulnerabilities []struct {
				VulnerabilityID  string `json:"VulnerabilityID"`
				PkgName          string `json:"PkgName"`
				InstalledVersion string `json:"InstalledVersion"`
				FixedVersion     string `json:"FixedVersion"`
				Severity         string `json:"Severity"`
				Title            string `json:"Title"`
				PrimaryURL       string `json:"PrimaryURL"`
			} `json:"Vulnerabilities"`
		} `json:"Results"`
	}
	raw, err := io.ReadAll(r)
	if err != nil {
		return imgMetrics{}, err
	}
	if err := json.Unmarshal(raw, &report); err != nil {
		return imgMetrics{}, fmt.Errorf("trivy json: %w", err)
	}
	var m imgMetrics
	for _, res := range report.Results {
		for _, v := range res.Vulnerabilities {
			sev := strings.ToUpper(strings.TrimSpace(v.Severity))
			bumpImg(&m, sev)
			id := strings.TrimSpace(v.VulnerabilityID)
			if id == "" {
				continue
			}
			m.Findings = append(m.Findings, ImageFinding{
				Severity:         sev,
				VulnerabilityID:  id,
				Title:            strings.TrimSpace(v.Title),
				PkgName:          strings.TrimSpace(v.PkgName),
				InstalledVersion: strings.TrimSpace(v.InstalledVersion),
				FixedVersion:     strings.TrimSpace(v.FixedVersion),
				PrimaryURL:       strings.TrimSpace(v.PrimaryURL),
				Target:           strings.TrimSpace(res.Target),
			})
		}
	}
	return m, nil
}

func bumpImg(m *imgMetrics, severity string) {
	switch strings.ToUpper(strings.TrimSpace(severity)) {
	case "CRITICAL":
		m.Critical++
	case "HIGH":
		m.High++
	case "MEDIUM":
		m.Medium++
	default:
		m.Low++
	}
}

func (m imgMetrics) summary() string {
	return fmt.Sprintf("image_scan image=%s critical=%d high=%d medium=%d low=%d",
		m.TargetImage, m.Critical, m.High, m.Medium, m.Low)
}

func (m imgMetrics) extra() map[string]any {
	return map[string]any{
		"critical":     m.Critical,
		"high":         m.High,
		"medium":       m.Medium,
		"low":          m.Low,
		"target_image": m.TargetImage,
	}
}
