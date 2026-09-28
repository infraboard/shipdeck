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
		cfg.Tool = "pip_audit"
	}
	if err := cfg.ValidateBase(); err != nil {
		fatal(err)
	}
	m, hint, err := collect(cfg.Workspace, cfg.ReportPath)
	status, summary, extra := "error", "", m.extra()
	if err != nil {
		summary = truncate(err.Error(), 480)
		_ = common.PostEvidence(cfg, cfg.BasePayload("sca", status, summary, extra))
		_ = common.WriteOutputEnv(outputKV(cfg, status, summary))
		fatal(err)
	}
	status, summary = "succeeded", m.summary()
	if hint != "" {
		fmt.Printf("[python_sca] %s\n", hint)
	}
	payload := cfg.BasePayload("sca", status, summary, extra)
	productPath := ""
	if p, err := common.WriteScaProductReport(common.ScaProductReport{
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

func collect(workspace, reportPath string) (scaMetrics, string, error) {
	path, hint := strings.TrimSpace(reportPath), "parsed report_path"
	ws := strings.TrimSpace(workspace)
	if ws == "" {
		ws = "/workspace"
	}
	if path == "" {
		if p, err := findPipAuditReport(ws); err == nil {
			path, hint = p, "auto-discovered "+p
		} else {
			out, err := runPipAudit(ws)
			if err != nil {
				return scaMetrics{}, "", err
			}
			path, hint = out, "ran pip-audit"
		}
	}
	f, err := os.Open(path)
	if err != nil {
		return scaMetrics{}, "", err
	}
	defer f.Close()
	m, err := parsePipAuditJSON(f)
	return m, hint, err
}

func outputKV(cfg common.ReportConfig, status, summary string) map[string]string {
	return map[string]string{"status": status, "kind": "sca", "tool": cfg.Tool, "digest": cfg.Digest, "dry_run": fmt.Sprintf("%v", cfg.DryRun), "summary": summary}
}
func truncate(s string, n int) string {
	if len(s) <= n { return s }
	return s[:n]
}
func fatal(err error) { fmt.Fprintf(os.Stderr, "[error] %v\n", err); os.Exit(1) }
