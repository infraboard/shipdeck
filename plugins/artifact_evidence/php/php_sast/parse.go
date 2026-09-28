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

func runPHPStan(workspace, bin string) (string, string, error) {
	out := filepath.Join(os.TempDir(), "phpstan.json")
	fmt.Printf("[php_sast] %s analyse --error-format=json\n", bin)
	cmd := exec.Command(bin, "analyse", "--error-format=json")
	cmd.Dir = workspace
	raw, err := cmd.CombinedOutput()
	if werr := os.WriteFile(out, raw, 0644); werr != nil {
		return "", "", werr
	}
	if err != nil {
		fmt.Printf("[php_sast] phpstan exited %v; parse partial output\n", err)
	}
	return out, "ran phpstan", nil
}

func execLookPath(name string) (string, error) {
	return exec.LookPath(name)
}

func parsePHPStanJSON(r io.Reader) (sevMetrics, error) {
	raw, err := io.ReadAll(r)
	if err != nil {
		return sevMetrics{}, err
	}
	trim := strings.TrimSpace(string(raw))
	if trim == "" || trim == "{}" {
		return sevMetrics{}, nil
	}
	var report struct {
		Files []struct {
			Messages []struct {
				Message string `json:"message"`
				Line    int    `json:"line"`
				Identifier string `json:"identifier"`
			} `json:"messages"`
			Path string `json:"path"`
		} `json:"files"`
	}
	if err := json.Unmarshal(raw, &report); err != nil {
		return sevMetrics{}, fmt.Errorf("phpstan json: %w", err)
	}
	var m sevMetrics
	for _, f := range report.Files {
		for _, msg := range f.Messages {
			bumpSev(&m, "MEDIUM")
			m.FindingsCount++
			rule := strings.TrimSpace(msg.Identifier)
			if rule == "" {
				rule = "phpstan"
			}
			m.Findings = append(m.Findings, common.SastFinding{
				RuleID: rule, Severity: "MEDIUM", File: f.Path, Line: msg.Line,
				Title: msg.Message, FixHint: "fix phpstan " + rule,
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

func (m sevMetrics) summary() string {
	return fmt.Sprintf("sast findings=%d critical=%d high=%d medium=%d low=%d",
		m.FindingsCount, m.Critical, m.High, m.Medium, m.Low)
}

func (m sevMetrics) extra() map[string]any {
	return map[string]any{
		"critical": m.Critical, "high": m.High, "medium": m.Medium, "low": m.Low,
		"findings_count": m.FindingsCount,
	}
}
