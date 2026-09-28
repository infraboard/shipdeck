package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/infraboard/shipdeck/plugins/artifact_evidence/common"
)

func main() {
	cfg := common.LoadReportConfigFromEnv()
	if cfg.Tool == "" {
		cfg.Tool = "phpstan"
	}
	if err := cfg.ValidateBase(); err != nil {
		fatal(err)
	}
	m, hint, err := collect(cfg.Workspace, cfg.ReportPath)
	status, summary, extra := "succeeded", "no phpstan; skipped scan", m.extra()
	if err != nil {
		if strings.Contains(err.Error(), "phpstan not available") {
			fmt.Printf("[php_sast] %v\n", err)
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
			return
		}
		status = "error"
		summary = truncate(err.Error(), 480)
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
		fatal(err)
	}
	status, summary = "succeeded", m.summary()
	if hint != "" {
		fmt.Printf("[php_sast] %s\n", hint)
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
	if p := strings.TrimSpace(reportPath); p != "" {
		f, err := os.Open(p)
		if err != nil {
			return sevMetrics{}, "", err
		}
		defer f.Close()
		m, err := parsePHPStanJSON(f)
		return m, "parsed report_path", err
	}
	ws := strings.TrimSpace(workspace)
	if ws == "" {
		ws = "/workspace"
	}
	bin := phpstanBin(ws)
	if bin == "" {
		return sevMetrics{}, "", fmt.Errorf("phpstan not available")
	}
	out, hint, err := runPHPStan(ws, bin)
	if err != nil {
		return sevMetrics{}, "", err
	}
	f, err := os.Open(out)
	if err != nil {
		return sevMetrics{}, "", err
	}
	defer f.Close()
	m, err := parsePHPStanJSON(f)
	return m, hint, err
}

func phpstanBin(ws string) string {
	if v := strings.TrimSpace(os.Getenv("phpstan_bin")); v != "" {
		return v
	}
	local := filepath.Join(ws, "vendor", "bin", "phpstan")
	if st, err := os.Stat(local); err == nil && !st.IsDir() {
		return local
	}
	if _, err := execLookPath("phpstan"); err == nil {
		return "phpstan"
	}
	return ""
}

func outputKV(cfg common.ReportConfig, status, summary string) map[string]string {
	return map[string]string{"status": status, "kind": "sast", "tool": cfg.Tool, "digest": cfg.Digest, "dry_run": fmt.Sprintf("%v", cfg.DryRun), "summary": summary}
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
