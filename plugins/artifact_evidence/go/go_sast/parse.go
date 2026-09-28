package main

import (
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"
)

type sevMetrics struct {
	Critical      int
	High          int
	Medium        int
	Low           int
	FindingsCount int
	Findings      []SastFinding
}

// SastFinding 单条可定位、可指导修复的 SAST 问题。
type SastFinding struct {
	Severity   string `json:"severity"`
	Confidence string `json:"confidence,omitempty"`
	RuleID     string `json:"rule_id"`
	Title      string `json:"title,omitempty"`
	File       string `json:"file"`
	Line       int    `json:"line"`
	Column     int    `json:"column,omitempty"`
	Code       string `json:"code,omitempty"`
	CWE        string `json:"cwe,omitempty"`
	CWEURL     string `json:"cwe_url,omitempty"`
	FixHint    string `json:"fix_hint"`
}

// parseGosecJSON 解析 gosec -fmt=json，产出计数 + finding 明细。
func parseGosecJSON(r io.Reader) (sevMetrics, error) {
	var report struct {
		Issues []struct {
			Severity   string `json:"severity"`
			Confidence string `json:"confidence"`
			RuleID     string `json:"rule_id"`
			Details    string `json:"details"`
			File       string `json:"file"`
			Code       string `json:"code"`
			Line       string `json:"line"`
			Column     string `json:"column"`
			Cwe        struct {
				ID  string `json:"id"`
				URL string `json:"url"`
			} `json:"cwe"`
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
		sev := normalizeSev(iss.Severity)
		bumpSev(&m, sev)
		m.FindingsCount++
		line, _ := strconv.Atoi(strings.TrimSpace(iss.Line))
		col, _ := strconv.Atoi(strings.TrimSpace(iss.Column))
		rule := strings.TrimSpace(iss.RuleID)
		file := strings.TrimSpace(iss.File)
		details := strings.TrimSpace(iss.Details)
		m.Findings = append(m.Findings, SastFinding{
			Severity:   sev,
			Confidence: strings.ToUpper(strings.TrimSpace(iss.Confidence)),
			RuleID:     rule,
			Title:      details,
			File:       file,
			Line:       line,
			Column:     col,
			Code:       truncateCode(iss.Code, 240),
			CWE:        strings.TrimSpace(iss.Cwe.ID),
			CWEURL:     strings.TrimSpace(iss.Cwe.URL),
			FixHint:    sastFixHint(rule, file, line, details),
		})
	}
	if m.FindingsCount == 0 && report.Stats.Found > 0 {
		m.FindingsCount = report.Stats.Found
	}
	return m, nil
}

func normalizeSev(severity string) string {
	switch strings.ToUpper(strings.TrimSpace(severity)) {
	case "CRITICAL", "CRIT":
		return "CRITICAL"
	case "HIGH", "ERROR":
		return "HIGH"
	case "MEDIUM", "MODERATE", "WARNING", "WARN":
		return "MEDIUM"
	case "LOW", "INFO", "NOTE", "UNKNOWN", "":
		return "LOW"
	default:
		return "LOW"
	}
}

func bumpSev(m *sevMetrics, severity string) {
	switch severity {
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

func truncateCode(s string, n int) string {
	s = strings.TrimSpace(s)
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}

func sastFixHint(rule, file string, line int, details string) string {
	loc := file
	if line > 0 {
		loc = fmt.Sprintf("%s:%d", file, line)
	}
	rule = strings.TrimSpace(rule)
	details = strings.TrimSpace(details)
	switch {
	case strings.HasPrefix(rule, "G104"):
		return fmt.Sprintf("在 %s 检查并处理 error 返回值（规则 %s）", orDash(loc), rule)
	case strings.HasPrefix(rule, "G101"):
		return fmt.Sprintf("在 %s 移除硬编码凭据 / 改用密钥注入（规则 %s）", orDash(loc), rule)
	case strings.HasPrefix(rule, "G304"), strings.HasPrefix(rule, "G301"), strings.HasPrefix(rule, "G302"):
		return fmt.Sprintf("在 %s 校验路径/权限，避免不安全文件操作（规则 %s）", orDash(loc), rule)
	case strings.HasPrefix(rule, "G201"), strings.HasPrefix(rule, "G202"):
		return fmt.Sprintf("在 %s 使用参数化查询，避免 SQL 拼接（规则 %s）", orDash(loc), rule)
	case rule != "" && loc != "":
		if details != "" {
			return fmt.Sprintf("在 %s 按 %s 修复：%s", loc, rule, truncateCode(details, 120))
		}
		return fmt.Sprintf("在 %s 按 gosec 规则 %s 修复", loc, rule)
	case details != "":
		return truncateCode(details, 160)
	default:
		return "打开源码定位行，按规则说明修复后重跑 go_sast"
	}
}

func orDash(s string) string {
	if strings.TrimSpace(s) == "" {
		return "—"
	}
	return s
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
