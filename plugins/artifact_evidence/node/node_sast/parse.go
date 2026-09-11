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

type sevMetrics struct {
	Critical, High, Medium, Low, FindingsCount int
}

func parseSastReport(r io.Reader) (sevMetrics, error) {
	raw, err := io.ReadAll(r)
	if err != nil {
		return sevMetrics{}, err
	}
	trimmed := strings.TrimSpace(string(raw))
	// Semgrep: { "results": [ { "check_id"| "extra": ... } ] }
	if strings.Contains(trimmed, `"results"`) && (strings.Contains(trimmed, `"check_id"`) || strings.Contains(trimmed, `"extra"`)) {
		return parseSemgrepJSON(raw)
	}
	// ESLint JSON array
	return parseESLintSevJSON(raw)
}

func parseSemgrepJSON(raw []byte) (sevMetrics, error) {
	var report struct {
		Results []struct {
			Extra struct {
				Severity string `json:"severity"`
			} `json:"extra"`
		} `json:"results"`
	}
	if err := json.Unmarshal(raw, &report); err != nil {
		return sevMetrics{}, fmt.Errorf("semgrep json: %w", err)
	}
	var m sevMetrics
	for _, r := range report.Results {
		bumpSev(&m, r.Extra.Severity)
		m.FindingsCount++
	}
	return m, nil
}

func parseESLintSevJSON(raw []byte) (sevMetrics, error) {
	var files []struct {
		Messages []struct {
			Severity int    `json:"severity"`
			RuleID   string `json:"ruleId"`
		} `json:"messages"`
	}
	if err := json.Unmarshal(raw, &files); err != nil {
		return sevMetrics{}, fmt.Errorf("eslint/sast json: %w", err)
	}
	var m sevMetrics
	for _, f := range files {
		for _, msg := range f.Messages {
			switch msg.Severity {
			case 2:
				bumpSev(&m, "HIGH")
			default:
				bumpSev(&m, "MEDIUM")
			}
			m.FindingsCount++
		}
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

func findSastReport(workspace string) (string, error) {
	for _, p := range []string{
		filepath.Join(workspace, "semgrep.json"),
		filepath.Join(workspace, "reports", "semgrep.json"),
		filepath.Join(workspace, "eslint-security.json"),
	} {
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			return p, nil
		}
	}
	return "", fmt.Errorf("sast report not found under %s (set report_path)", workspace)
}

// runSemgrep 尝试用 npx/@semgrep 生成 JSON；失败返回空路径（调用方按 skipped 处理）。
func runSemgrep(workspace string) (string, error) {
	_ = ensureNpmInstall(workspace) // best-effort；semgrep 经 npx 也可跑
	out := filepath.Join(os.TempDir(), "semgrep.json")
	fmt.Printf("[node_sast] npx --yes semgrep --config=auto --json -o %s .\n", out)
	cmd := exec.Command("npx", "--yes", "semgrep", "--config=auto", "--json", "-o", out, ".")
	cmd.Dir = workspace
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	_ = cmd.Run()
	if st, err := os.Stat(out); err != nil || st.Size() == 0 {
		return "", fmt.Errorf("semgrep report not produced")
	}
	return out, nil
}

func (m sevMetrics) summary() string {
	return fmt.Sprintf("sast findings=%d critical=%d high=%d medium=%d low=%d", m.FindingsCount, m.Critical, m.High, m.Medium, m.Low)
}
func (m sevMetrics) extra() map[string]any {
	return map[string]any{"critical": m.Critical, "high": m.High, "medium": m.Medium, "low": m.Low, "findings_count": m.FindingsCount}
}
