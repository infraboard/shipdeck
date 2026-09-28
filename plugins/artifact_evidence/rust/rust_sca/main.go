package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/infraboard/shipdeck/plugins/artifact_evidence/common"
)

func main() {
	cfg := common.LoadReportConfigFromEnv()
	if cfg.Tool == "" {
		cfg.Tool = "trivy_fs"
	}
	if err := cfg.ValidateBase(); err != nil {
		fatal(err)
	}

	m, hint, err := collectSCA(cfg.Workspace, cfg.ReportPath)
	status := "error"
	summary := ""
	extra := m.extra()
	if err != nil {
		summary = truncate(err.Error(), 480)
		payload := cfg.BasePayload("sca", status, summary, extra)
		productPath := ""
		if p, werr := common.WriteScaProductReport(common.ScaProductReport{
			Tool: cfg.Tool, RepoURL: cfg.RepoURL, GitSHA: cfg.GitSHA, GitRef: cfg.GitRef,
			Critical: m.Critical, High: m.High, Medium: m.Medium, Low: m.Low,
		}); werr == nil {
			productPath = p
		}
		common.AttachReport(cfg, &payload, productPath, cfg.ReportPath)
		_ = common.PostEvidence(cfg, payload)
		_ = common.WriteOutputEnv(outputKV(cfg, status, summary))
		fatal(err)
	}
	status = "succeeded"
	summary = m.summary()
	if hint != "" {
		fmt.Printf("[rust_sca] %s\n", hint)
	}
	payload := cfg.BasePayload("sca", status, summary, extra)
	productPath := ""
	if p, err := common.WriteScaProductReport(common.ScaProductReport{
		Tool: cfg.Tool, RepoURL: cfg.RepoURL, GitSHA: cfg.GitSHA, GitRef: cfg.GitRef,
		Critical: m.Critical, High: m.High, Medium: m.Medium, Low: m.Low,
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

func collectSCA(workspace, reportPath string) (scaMetrics, string, error) {
	path := strings.TrimSpace(reportPath)
	hint := "parsed report_path"
	ws := strings.TrimSpace(workspace)
	if ws == "" {
		ws = "/workspace"
	}
	if path == "" {
		if p, err := findSCAReport(ws); err == nil {
			path = p
			hint = "auto-discovered " + path
		} else if _, lookErr := exec.LookPath("trivy"); lookErr == nil {
			out, err := runTrivyFS(ws)
			if err != nil {
				return scaMetrics{}, "", err
			}
			path = out
			hint = "ran trivy fs"
		} else {
			return scaMetrics{}, "", err
		}
	}
	f, err := os.Open(path)
	if err != nil {
		return scaMetrics{}, "", err
	}
	defer f.Close()
	m, err := parseSCAReport(f)
	return m, hint, err
}

func outputKV(cfg common.ReportConfig, status, summary string) map[string]string {
	return map[string]string{
		"status":  status,
		"kind":    "sca",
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
