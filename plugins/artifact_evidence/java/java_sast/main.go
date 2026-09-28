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
		cfg.Tool = "spotbugs"
	}
	if err := cfg.ValidateBase(); err != nil {
		fatal(err)
	}

	m, hint, err := collectSast(cfg.Workspace, cfg.ReportPath)
	status := "error"
	summary := ""
	extra := m.extra()
	if err != nil {
		// 工程未产出 SpotBugs 报告：记 skipped（模板默认 continue）。
		status = "skipped"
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
		fmt.Printf("[java_sast] skipped: %s\n", summary)
		return
	}
	status = "succeeded"
	summary = m.summary()
	if hint != "" {
		fmt.Printf("[java_sast] %s\n", hint)
	}
	payload := cfg.BasePayload("sast", status, summary, extra)
	productPath := ""
	if p, err := common.WriteSastProductReport(common.SastProductReport{
		Tool:     cfg.Tool,
		RepoURL:  cfg.RepoURL,
		GitSHA:   cfg.GitSHA,
		GitRef:   cfg.GitRef,
		Critical: m.Critical,
		High:     m.High,
		Medium:   m.Medium,
		Low:      m.Low,
		Findings: m.Findings,
	}); err == nil {
		productPath = p
		fmt.Printf("[java_sast] product report: %s\n", p)
	}
	common.AttachReport(cfg, &payload, productPath, cfg.ReportPath, common.PathFromCollectHint(hint))
	if err := common.PostEvidence(cfg, payload); err != nil {
		fatal(err)
	}
	if err := common.WriteOutputEnv(outputKV(cfg, status, summary)); err != nil {
		fatal(err)
	}
}

func collectSast(workspace, reportPath string) (sevMetrics, string, error) {
	path := strings.TrimSpace(reportPath)
	hint := "parsed report_path"
	if path == "" {
		ws := strings.TrimSpace(workspace)
		if ws == "" {
			ws = "/workspace"
		}
		var err error
		path, err = findSpotBugsXML(ws)
		if err != nil {
			return sevMetrics{}, "", err
		}
		hint = "auto-discovered " + path
	}
	f, err := os.Open(path)
	if err != nil {
		return sevMetrics{}, "", err
	}
	defer f.Close()
	m, err := parseSpotBugsXML(f)
	return m, hint, err
}

func outputKV(cfg common.ReportConfig, status, summary string) map[string]string {
	return map[string]string{
		"status":  status,
		"kind":    "sast",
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
