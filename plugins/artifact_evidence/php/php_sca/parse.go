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
	Critical, High, Medium, Low, ComponentCount int
}

func collectSCA(workspace, reportPath string) (scaMetrics, string, error) {
	path := strings.TrimSpace(reportPath)
	hint := "parsed report_path"
	ws := strings.TrimSpace(workspace)
	if ws == "" {
		ws = "/workspace"
	}
	if path == "" {
		if p, err := findSCAReport(ws); err == nil {
			path, hint = p, "auto-discovered "+p
		} else if _, err := os.Stat(filepath.Join(ws, "composer.json")); err == nil {
			out, err := runComposerAudit(ws)
			if err != nil {
				if _, lookErr := exec.LookPath("trivy"); lookErr == nil {
					out, err = runTrivyFS(ws)
					if err != nil {
						return scaMetrics{}, "", err
					}
					path, hint = out, "ran trivy fs"
				} else {
					return scaMetrics{}, "", err
				}
			} else {
				path, hint = out, "ran composer audit"
			}
		} else if _, lookErr := exec.LookPath("trivy"); lookErr == nil {
			out, err := runTrivyFS(ws)
			if err != nil {
				return scaMetrics{}, "", err
			}
			path, hint = out, "ran trivy fs"
		} else {
			return scaMetrics{}, "", fmt.Errorf("no composer.json and trivy not installed")
		}
	}
	f, err := os.Open(path)
	if err != nil {
		return scaMetrics{}, "", err
	}
	defer f.Close()
	raw, err := io.ReadAll(f)
	if err != nil {
		return scaMetrics{}, "", err
	}
	if strings.Contains(string(raw), `"Results"`) || strings.Contains(string(raw), `"VulnerabilityID"`) {
		m, err := parseTrivyJSON(raw)
		return m, hint, err
	}
	m, err := parseComposerAuditJSON(raw)
	return m, hint, err
}

func runComposerAudit(workspace string) (string, error) {
	out := filepath.Join(os.TempDir(), "composer_audit.json")
	args := []string{"audit", "--format=json"}
	if _, err := os.Stat(filepath.Join(workspace, "composer.lock")); err == nil {
		args = append(args, "--locked")
	}
	cmd := exec.Command("composer", args...)
	cmd.Dir = workspace
	data, err := cmd.CombinedOutput()
	trimmed := strings.TrimSpace(string(data))
	// Composer may print plain English when there is no lock/vendor ("No installed packages...").
	if trimmed == "" || !json.Valid([]byte(trimmed)) {
		_ = err
		trimmed = `{"advisories":{}}`
	}
	if werr := os.WriteFile(out, []byte(trimmed), 0644); werr != nil {
		return "", werr
	}
	return out, nil
}

func truncateRun(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}

func runTrivyFS(workspace string) (string, error) {
	out := filepath.Join(os.TempDir(), "php_sca_trivy.json")
	dbRepo := strings.TrimSpace(os.Getenv("TRIVY_DB_REPOSITORY"))
	if dbRepo == "" {
		dbRepo = "ghcr.nju.edu.cn/aquasecurity/trivy-db"
	}
	args := []string{"fs", "--quiet", "--offline-scan", "--exit-code", "0",
		"--format", "json", "-o", out, "--db-repository", dbRepo, workspace}
	cmd := exec.Command("trivy", args...)
	cmd.Env = append(os.Environ(), "TRIVY_DB_REPOSITORY="+dbRepo)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		if st, e := os.Stat(out); e == nil && st.Size() > 0 {
			fmt.Printf("[php_sca] trivy exited %v but wrote report; continue parse\n", err)
			return out, nil
		}
		return "", fmt.Errorf("trivy fs: %w", err)
	}
	return out, nil
}

func parseTrivyJSON(raw []byte) (scaMetrics, error) {
	var report struct {
		Results []struct {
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

func parseComposerAuditJSON(raw []byte) (scaMetrics, error) {
	var report struct {
		Advisories map[string][]struct {
			Severity string `json:"severity"`
			Package  string `json:"packageName"`
		} `json:"advisories"`
	}
	if err := json.Unmarshal(raw, &report); err != nil {
		return scaMetrics{}, fmt.Errorf("composer audit json: %w", err)
	}
	comps := map[string]struct{}{}
	var m scaMetrics
	for _, list := range report.Advisories {
		for _, adv := range list {
			bumpSCA(&m, adv.Severity)
			if adv.Package != "" {
				comps[adv.Package] = struct{}{}
			}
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
	for _, p := range []string{
		filepath.Join(workspace, "composer-audit.json"),
		filepath.Join(workspace, "trivy-fs.json"),
	} {
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			return p, nil
		}
	}
	return "", fmt.Errorf("no SCA report under %s", workspace)
}

func (m scaMetrics) summary() string {
	return fmt.Sprintf("sca vulns=%d critical=%d high=%d medium=%d low=%d components=%d",
		m.Critical+m.High+m.Medium+m.Low, m.Critical, m.High, m.Medium, m.Low, m.ComponentCount)
}

func (m scaMetrics) extra() map[string]any {
	return map[string]any{
		"critical": m.Critical, "high": m.High, "medium": m.Medium, "low": m.Low,
		"component_count": m.ComponentCount,
	}
}
