package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/infraboard/shipdeck/plugins/artifact_evidence/common"
)

type sevMetrics struct {
	Critical, High, Medium, Low, FindingsCount int
	Findings                                   []common.SastFinding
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
			CheckID string `json:"check_id"`
			Path    string `json:"path"`
			Start   struct {
				Line   int `json:"line"`
				Col    int `json:"col"`
				Offset int `json:"offset"`
			} `json:"start"`
			Extra struct {
				Severity string `json:"severity"`
				Message  string `json:"message"`
				Metadata struct {
					CWE  any    `json:"cwe"`
					OWASP any   `json:"owasp"`
					Category string `json:"category"`
				} `json:"metadata"`
			} `json:"extra"`
		} `json:"results"`
	}
	if err := json.Unmarshal(raw, &report); err != nil {
		return sevMetrics{}, fmt.Errorf("semgrep json: %w", err)
	}
	var m sevMetrics
	for _, r := range report.Results {
		sev := normalizeSemgrepSev(r.Extra.Severity)
		bumpSev(&m, sev)
		m.FindingsCount++
		rule := strings.TrimSpace(r.CheckID)
		title := strings.TrimSpace(r.Extra.Message)
		if title == "" {
			title = rule
		}
		file := strings.TrimSpace(r.Path)
		line := r.Start.Line
		hint := "按 Semgrep 规则修复"
		if rule != "" {
			hint = "修复规则 " + rule
		}
		if file != "" {
			hint += " @ " + file
			if line > 0 {
				hint += fmt.Sprintf(":%d", line)
			}
		}
		m.Findings = append(m.Findings, common.SastFinding{
			Severity: sev,
			RuleID:   rule,
			Title:    title,
			File:     file,
			Line:     line,
			Column:   r.Start.Col,
			CWE:      stringifyAny(r.Extra.Metadata.CWE),
			FixHint:  hint,
		})
	}
	return m, nil
}

func normalizeSemgrepSev(s string) string {
	switch strings.ToUpper(strings.TrimSpace(s)) {
	case "ERROR", "HIGH":
		return "HIGH"
	case "WARNING", "WARN", "MEDIUM":
		return "MEDIUM"
	case "CRITICAL", "CRIT":
		return "CRITICAL"
	case "INFO", "LOW":
		return "LOW"
	default:
		return "MEDIUM"
	}
}

func stringifyAny(v any) string {
	switch t := v.(type) {
	case nil:
		return ""
	case string:
		return strings.TrimSpace(t)
	case []any:
		parts := make([]string, 0, len(t))
		for _, x := range t {
			if s := stringifyAny(x); s != "" {
				parts = append(parts, s)
			}
		}
		return strings.Join(parts, ",")
	default:
		return strings.TrimSpace(fmt.Sprint(t))
	}
}

func parseESLintSevJSON(raw []byte) (sevMetrics, error) {
	var files []struct {
		FilePath string `json:"filePath"`
		Messages []struct {
			Severity int    `json:"severity"`
			RuleID   string `json:"ruleId"`
			Message  string `json:"message"`
			Line     int    `json:"line"`
			Column   int    `json:"column"`
		} `json:"messages"`
	}
	if err := json.Unmarshal(raw, &files); err != nil {
		return sevMetrics{}, fmt.Errorf("eslint/sast json: %w", err)
	}
	var m sevMetrics
	for _, f := range files {
		file := strings.TrimSpace(f.FilePath)
		for _, msg := range f.Messages {
			sev := "MEDIUM"
			if msg.Severity == 2 {
				sev = "HIGH"
			}
			bumpSev(&m, sev)
			m.FindingsCount++
			rule := strings.TrimSpace(msg.RuleID)
			title := strings.TrimSpace(msg.Message)
			if title == "" {
				title = rule
			}
			hint := "按 ESLint 安全规则修复"
			if rule != "" {
				hint = "修复 " + rule
			}
			if file != "" {
				hint += " @ " + file
				if msg.Line > 0 {
					hint += fmt.Sprintf(":%d", msg.Line)
				}
			}
			m.Findings = append(m.Findings, common.SastFinding{
				Severity: sev,
				RuleID:   rule,
				Title:    title,
				File:     file,
				Line:     msg.Line,
				Column:   msg.Column,
				FixHint:  hint,
			})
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
