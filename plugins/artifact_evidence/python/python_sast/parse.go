package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/infraboard/shipdeck/plugins/artifact_evidence/common"
)

type sevMetrics struct {
	Critical, High, Medium, Low, FindingsCount int
	Findings                                   []common.SastFinding
}

func parseBanditJSON(r io.Reader) (sevMetrics, error) {
	raw, err := io.ReadAll(r)
	if err != nil {
		return sevMetrics{}, err
	}
	var report struct {
		Results []struct {
			Code            string `json:"code"`
			Filename        string `json:"filename"`
			IssueConfidence string `json:"issue_confidence"`
			IssueSeverity   string `json:"issue_severity"`
			IssueText       string `json:"issue_text"`
			LineNumber      int    `json:"line_number"`
			TestID          string `json:"test_id"`
			TestName        string `json:"test_name"`
			MoreInfo        string `json:"more_info"`
		} `json:"results"`
	}
	if err := json.Unmarshal(raw, &report); err != nil {
		return sevMetrics{}, fmt.Errorf("bandit json: %w", err)
	}
	var m sevMetrics
	for _, iss := range report.Results {
		sev := strings.ToUpper(strings.TrimSpace(iss.IssueSeverity))
		if sev == "" {
			sev = "MEDIUM"
		}
		bumpSev(&m, sev)
		m.FindingsCount++
		rule := strings.TrimSpace(iss.TestID)
		if rule == "" {
			rule = strings.TrimSpace(iss.TestName)
		}
		title := strings.TrimSpace(iss.IssueText)
		if title == "" {
			title = strings.TrimSpace(iss.TestName)
		}
		file := strings.TrimSpace(iss.Filename)
		hint := "按 Bandit 规则修复"
		if rule != "" {
			hint = "修复 " + rule
		}
		if file != "" {
			hint += " @ " + file
			if iss.LineNumber > 0 {
				hint += fmt.Sprintf(":%d", iss.LineNumber)
			}
		}
		if u := strings.TrimSpace(iss.MoreInfo); u != "" {
			hint += "；参考 " + u
		}
		code := strings.TrimSpace(iss.Code)
		if len(code) > 400 {
			code = code[:400] + "…"
		}
		m.Findings = append(m.Findings, common.SastFinding{
			Severity:   sev,
			Confidence: strings.TrimSpace(iss.IssueConfidence),
			RuleID:     rule,
			Title:      title,
			File:       file,
			Line:       iss.LineNumber,
			Code:       code,
			FixHint:    hint,
		})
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
