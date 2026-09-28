package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/infraboard/shipdeck/plugins/artifact_evidence/common"
)

func main() {
	cfg := common.LoadReportConfigFromEnv()
	if cfg.Tool == "" {
		cfg.Tool = "jest"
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
		fmt.Printf("[node_unit_test] %s\n", hint)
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
		m, err := parseUnitReport(f)
		return m, "parsed report_path", err
	}
	ws := strings.TrimSpace(workspace)
	if ws == "" {
		ws = "/workspace"
	}
	if p, err := findJestReport(ws); err == nil {
		f, err := os.Open(p)
		if err != nil {
			return unitMetrics{}, "", err
		}
		defer f.Close()
		m, err := parseUnitReport(f)
		return m, "auto-discovered "+p, err
	}
	if err := ensureNpmInstall(ws); err != nil {
		return unitMetrics{}, "", fmt.Errorf("npm install: %w", err)
	}
	out := filepath.Join(os.TempDir(), "node_jest.json")
	script := envOr("test_script", "test")
	fmt.Printf("[node_unit_test] npm run %s -- --json --outputFile=%s\n", script, out)
	cmd := exec.Command("npm", "run", script, "--", "--json", "--outputFile="+out)
	cmd.Dir = ws
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	_ = cmd.Run()
	f, err := os.Open(out)
	if err != nil {
		return unitMetrics{}, "", fmt.Errorf("after npm test: %w (set report_path or ensure jest --json)", err)
	}
	defer f.Close()
	m, err := parseUnitReport(f)
	return m, "ran npm test", err
}

func outputKV(cfg common.ReportConfig, status, summary string) map[string]string {
	return map[string]string{
		"status": status, "kind": "unit_test", "tool": cfg.Tool,
		"digest": cfg.Digest, "dry_run": fmt.Sprintf("%v", cfg.DryRun), "summary": summary,
	}
}
func envOr(k, def string) string {
	if v := strings.TrimSpace(os.Getenv(k)); v != "" {
		return v
	}
	return def
}
func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}
func fatal(err error) { fmt.Fprintf(os.Stderr, "[error] %v\n", err); os.Exit(1) }
