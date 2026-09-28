package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/infraboard/shipdeck/plugins/artifact_evidence/common"
)

func main() {
	cfg := common.LoadReportConfigFromEnv()
	if cfg.Tool == "" {
		cfg.Tool = "checkstyle"
	}
	if err := cfg.ValidateBase(); err != nil {
		fatal(err)
	}

	m, hint, err := collectCQ(cfg.Workspace, cfg.ReportPath)
	status := "error"
	summary := ""
	extra := m.extra()
	if err != nil {
		// 工程未产出 Checkstyle 报告：记 skipped（模板默认 continue）。
		status = "skipped"
		summary = truncate(err.Error(), 480)
		payload := cfg.BasePayload("code_quality", status, summary, extra)
		_ = common.PostEvidence(cfg, payload)
		_ = common.WriteOutputEnv(outputKV(cfg, status, summary))
		fmt.Printf("[java_code_quality] skipped: %s\n", summary)
		return
	}
	status = "succeeded"
	summary = m.summary()
	if hint != "" {
		fmt.Printf("[java_code_quality] %s\n", hint)
	}
	payload := cfg.BasePayload("code_quality", status, summary, extra)
	productPath := ""
	if p, err := common.WriteCodeQualityProductReport(common.CQProductReport{
		Tool: cfg.Tool, RepoURL: cfg.RepoURL, GitSHA: cfg.GitSHA, GitRef: cfg.GitRef,
		Score: m.Score, Rating: m.Rating, GateStatus: m.GateStatus, SmellCount: m.SmellCount,
	}); err == nil {
		productPath = p
	}
	common.AttachReport(cfg, &payload, productPath, cfg.ReportPath, common.PathFromCollectHint(hint))
	if err := common.PostEvidence(cfg, payload); err != nil {
		fatal(err)
	}
	if err := common.WriteOutputEnv(outputKV(cfg, status, summary)); err != nil {
		fatal(err)
	}
}

func collectCQ(workspace, reportPath string) (cqMetrics, string, error) {
	path := strings.TrimSpace(reportPath)
	hint := "parsed report_path"
	if path == "" {
		ws := strings.TrimSpace(workspace)
		if ws == "" {
			ws = "/workspace"
		}
		var err error
		path, err = findCheckstyleXML(ws)
		if err != nil {
			return cqMetrics{}, "", err
		}
		hint = "auto-discovered " + path
	}
	f, err := os.Open(path)
	if err != nil {
		return cqMetrics{}, "", err
	}
	defer f.Close()
	m, err := parseCheckstyleXML(f)
	return m, hint, err
}

func outputKV(cfg common.ReportConfig, status, summary string) map[string]string {
	return map[string]string{
		"status":  status,
		"kind":    "code_quality",
		"tool":    cfg.Tool,
		"digest":  cfg.Digest,
		"dry_run": fmt.Sprintf("%v", cfg.DryRun),
		"summary": summary,
	}
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}

func fatal(err error) {
	fmt.Fprintf(os.Stderr, "[error] %v\n", err)
	os.Exit(1)
}
