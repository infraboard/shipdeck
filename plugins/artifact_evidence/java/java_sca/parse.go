package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type scaMetrics struct {
	Critical       int
	High           int
	Medium         int
	Low            int
	ComponentCount int
}

func parseSCAReport(r io.Reader) (scaMetrics, error) {
	raw, err := io.ReadAll(r)
	if err != nil {
		return scaMetrics{}, err
	}
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" {
		return scaMetrics{}, fmt.Errorf("empty sca report")
	}
	// Trivy: Results[].Vulnerabilities
	if strings.Contains(trimmed, `"Results"`) || strings.Contains(trimmed, `"VulnerabilityID"`) {
		return parseTrivyJSON(raw)
	}
	// OWASP Dependency-Check
	if strings.Contains(trimmed, `"dependencies"`) || strings.Contains(trimmed, `"dependencyName"`) {
		return parseOWASPJSON(raw)
	}
	// 尝试 Trivy 再 OWASP
	if m, err := parseTrivyJSON(raw); err == nil {
		return m, nil
	}
	return parseOWASPJSON(raw)
}

func parseTrivyJSON(raw []byte) (scaMetrics, error) {
	var report struct {
		Results []struct {
			Target          string `json:"Target"`
			Vulnerabilities []struct {
				Severity string `json:"Severity"`
				PkgName  string `json:"PkgName"`
			} `json:"Vulnerabilities"`
		} `json:"Results"`
	}
	if err := json.Unmarshal(raw, &report); err != nil {
		return scaMetrics{}, fmt.Errorf("trivy json: %w", err)
	}
	comps := map[string]struct{}{}
	var m scaMetrics
	for _, res := range report.Results {
		for _, v := range res.Vulnerabilities {
			bumpSCA(&m, v.Severity)
			if v.PkgName != "" {
				comps[v.PkgName] = struct{}{}
			}
		}
	}
	m.ComponentCount = len(comps)
	return m, nil
}

func parseOWASPJSON(raw []byte) (scaMetrics, error) {
	var report struct {
		Dependencies []struct {
			FileName        string `json:"fileName"`
			Vulnerabilities []struct {
				Severity string `json:"severity"`
			} `json:"vulnerabilities"`
		} `json:"dependencies"`
	}
	if err := json.Unmarshal(raw, &report); err != nil {
		return scaMetrics{}, fmt.Errorf("owasp dependency-check json: %w", err)
	}
	comps := map[string]struct{}{}
	var m scaMetrics
	for _, d := range report.Dependencies {
		if d.FileName != "" {
			comps[d.FileName] = struct{}{}
		}
		for _, v := range d.Vulnerabilities {
			bumpSCA(&m, v.Severity)
		}
	}
	m.ComponentCount = len(comps)
	return m, nil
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

func findSCAReport(workspace string) (string, error) {
	candidates := []string{
		filepath.Join(workspace, "target", "dependency-check-report.json"),
		filepath.Join(workspace, "trivy-fs.json"),
	}
	for _, p := range candidates {
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			return p, nil
		}
	}
	return "", fmt.Errorf("no SCA report under %s (set report_path or install trivy in image)", workspace)
}

func runTrivyFS(workspace string) (string, error) {
	out := filepath.Join(os.TempDir(), "java_sca_trivy.json")
	// --offline-scan：避免在线解析 Maven POM（Central 429 / 无网时直接 FATAL）。
	// --exit-code 0：漏洞数不作为进程失败（由证据 metrics 表达）。
	cmd := exec.Command("trivy", "fs", "--quiet", "--offline-scan", "--exit-code", "0",
		"--format", "json", "-o", out, workspace)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		if st, e := os.Stat(out); e == nil && st.Size() > 0 {
			fmt.Printf("[java_sca] trivy exited %v but wrote report; continue parse\n", err)
			return out, nil
		}
		return "", fmt.Errorf("trivy fs: %w", err)
	}
	return out, nil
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
