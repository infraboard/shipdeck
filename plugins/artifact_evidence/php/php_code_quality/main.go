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
		cfg.Tool = "php_lint"
	}
	if err := cfg.ValidateBase(); err != nil {
		fatal(err)
	}
	m, hint, err := collect(cfg.Workspace, cfg.ReportPath)
	status, summary, extra := "error", "", m.extra()
	if err != nil {
		summary = truncate(err.Error(), 480)
		_ = common.PostEvidence(cfg, cfg.BasePayload("code_quality", status, summary, extra))
		_ = common.WriteOutputEnv(outputKV(cfg, status, summary))
		fatal(err)
	}
	status, summary = "succeeded", m.summary()
	if hint != "" {
		fmt.Printf("[php_code_quality] %s\n", hint)
	}
	payload := cfg.BasePayload("code_quality", status, summary, extra)
	productPath := ""
	if p, err := common.WriteCodeQualityProductReport(common.CQProductReport{
		Tool: cfg.Tool, RepoURL: cfg.RepoURL, GitSHA: cfg.GitSHA, GitRef: cfg.GitRef,
		Score: m.Score, Rating: m.Rating, GateStatus: m.GateStatus, SmellCount: m.SmellCountInt,
		Issues: m.Issues,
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

func collect(workspace, reportPath string) (cqMetrics, string, error) {
	ws := strings.TrimSpace(workspace)
	if ws == "" {
		ws = "/workspace"
	}
	if err := requirePhpTree(ws); err != nil {
		return cqMetrics{}, "", err
	}
	m, err := runPhpLint(ws)
	return m, "ran php -l", err
}

func outputKV(cfg common.ReportConfig, status, summary string) map[string]string {
	return map[string]string{"status": status, "kind": "code_quality", "tool": cfg.Tool, "digest": cfg.Digest, "dry_run": fmt.Sprintf("%v", cfg.DryRun), "summary": summary}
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
