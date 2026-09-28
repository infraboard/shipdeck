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
		cfg.Tool = "cargo_test"
	}
	if cfg.ToolVersion == "" {
		cfg.ToolVersion = rustcVersion()
	}
	if err := cfg.ValidateBase(); err != nil {
		fatal(err)
	}
	m, hint, err := collect(cfg.Workspace, cfg.ReportPath)
	status, summary, extra := "error", "", m.extra()
	if err != nil {
		summary = truncate(err.Error(), 480)
		_ = common.PostEvidence(cfg, cfg.BasePayload("unit_test", status, summary, extra))
		_ = common.WriteOutputEnv(outputKV(cfg, status, summary))
		fatal(err)
	}
	status, summary = m.status(), m.summary()
	if hint != "" {
		fmt.Printf("[rust_unit_test] %s\n", hint)
	}
	payload := cfg.BasePayload("unit_test", status, summary, extra)
	productPath := ""
	if p, err := common.WriteUnitProductReport(common.UnitProductReport{
		Tool: cfg.Tool, RepoURL: cfg.RepoURL, GitSHA: cfg.GitSHA, GitRef: cfg.GitRef,
		Total: m.Total, Passed: m.Passed, Failed: m.Failed, Skipped: m.Skipped,
		PassRate: m.PassRate, DurationMs: m.DurationMs,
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
	if status == "failed" {
		os.Exit(1)
	}
}

func collect(workspace, reportPath string) (unitMetrics, string, error) {
	if p := strings.TrimSpace(reportPath); p != "" {
		f, err := os.Open(p)
		if err != nil {
			return unitMetrics{}, "", err
		}
		defer f.Close()
		m, err := parseCargoTestLog(f)
		return m, "parsed report_path", err
	}
	ws := strings.TrimSpace(workspace)
	if ws == "" {
		ws = "/workspace"
	}
	if err := requireCargoProject(ws); err != nil {
		return unitMetrics{}, "", err
	}
	fmt.Printf("[rust_unit_test] cargo test\n")
	cmd := exec.Command("cargo", "test", "--quiet")
	cmd.Dir = ws
	out, runErr := cmd.CombinedOutput()
	m, parseErr := parseCargoTestLog(strings.NewReader(string(out)))
	if parseErr != nil && runErr != nil {
		return unitMetrics{}, "", fmt.Errorf("cargo test: %w\n%s", runErr, truncate(string(out), 400))
	}
	if parseErr != nil {
		return unitMetrics{}, "", parseErr
	}
	if runErr != nil && m.Failed == 0 {
		return m, "ran cargo test", fmt.Errorf("cargo test: %w", runErr)
	}
	return m, "ran cargo test", nil
}

func outputKV(cfg common.ReportConfig, status, summary string) map[string]string {
	return map[string]string{"status": status, "kind": "unit_test", "tool": cfg.Tool, "digest": cfg.Digest, "dry_run": fmt.Sprintf("%v", cfg.DryRun), "summary": summary}
}

func rustcVersion() string {
	out, err := exec.Command("rustc", "--version").Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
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
