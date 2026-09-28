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
		cfg.Tool = "semgrep"
	}
	if err := cfg.ValidateBase(); err != nil {
		fatal(err)
	}
	m, hint, err := collect(cfg.Workspace, cfg.ReportPath)
	status, summary, extra := "error", "", m.extra()
	if err != nil {
		// 无预置报告且无法现场跑 semgrep：记 skipped（模板默认 continue，避免流水线红灯）。
		status, summary = "skipped", truncate(err.Error(), 480)
		payload := cfg.BasePayload("sast", status, summary, extra)
		productPath := ""
		if p, werr := common.WriteSastProductReport(common.SastProductReport{
			Tool: cfg.Tool, RepoURL: cfg.RepoURL, GitSHA: cfg.GitSHA, GitRef: cfg.GitRef,
		}); werr == nil {
			productPath = p
		}
		common.AttachReport(cfg, &payload, productPath, cfg.ReportPath)
		_ = common.PostEvidence(cfg, payload)
		_ = common.WriteOutputEnv(outputKV(cfg, status, summary))
		fmt.Printf("[node_sast] skipped: %s\n", summary)
		return
	}
	status, summary = "succeeded", m.summary()
	if hint != "" {
		fmt.Printf("[node_sast] %s\n", hint)
	}
	payload := cfg.BasePayload("sast", status, summary, extra)
	productPath := ""
	if p, err := common.WriteSastProductReport(common.SastProductReport{
		Tool: cfg.Tool, RepoURL: cfg.RepoURL, GitSHA: cfg.GitSHA, GitRef: cfg.GitRef,
		Critical: m.Critical, High: m.High, Medium: m.Medium, Low: m.Low,
		Findings: m.Findings,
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

func collect(workspace, reportPath string) (sevMetrics, string, error) {
	path, hint := strings.TrimSpace(reportPath), "parsed report_path"
	ws := strings.TrimSpace(workspace)
	if ws == "" {
		ws = "/workspace"
	}
	if path == "" {
		if p, err := findSastReport(ws); err == nil {
			path, hint = p, "auto-discovered "+p
		} else if p, err := runSemgrep(ws); err == nil {
			path, hint = p, "ran semgrep"
		} else {
			return sevMetrics{}, "", fmt.Errorf("sast report not found under %s (set report_path or provide semgrep)", ws)
		}
	}
	f, err := os.Open(path)
	if err != nil {
		return sevMetrics{}, "", err
	}
	defer f.Close()
	m, err := parseSastReport(f)
	return m, hint, err
}

func outputKV(cfg common.ReportConfig, status, summary string) map[string]string {
	return map[string]string{"status": status, "kind": "sast", "tool": cfg.Tool, "digest": cfg.Digest, "dry_run": fmt.Sprintf("%v", cfg.DryRun), "summary": summary}
}
func truncate(s string, n int) string {
	if len(s) <= n { return s }
	return s[:n]
}
func fatal(err error) { fmt.Fprintf(os.Stderr, "[error] %v\n", err); os.Exit(1) }
