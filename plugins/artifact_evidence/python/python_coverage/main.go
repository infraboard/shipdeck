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
		cfg.Tool = "coverage_py"
	}
	if err := cfg.ValidateBase(); err != nil {
		fatal(err)
	}
	m, hint, err := collect(cfg.Workspace, cfg.ReportPath)
	status, summary, extra := "error", "", m.extra()
	if err != nil {
		summary = truncate(err.Error(), 480)
		_ = common.PostEvidence(cfg, cfg.BasePayload("coverage", status, summary, extra))
		_ = common.WriteOutputEnv(outputKV(cfg, status, summary))
		fatal(err)
	}
	status, summary = "succeeded", m.summary()
	if hint != "" {
		fmt.Printf("[python_coverage] %s\n", hint)
	}
	payload := cfg.BasePayload("coverage", status, summary, extra)
	common.AttachReport(cfg, &payload, cfg.ReportPath, common.PathFromCollectHint(hint))
	if err := common.PostEvidence(cfg, payload); err != nil {
		fatal(err)
	}
	if err := common.WriteOutputEnv(outputKV(cfg, status, summary)); err != nil {
		fatal(err)
	}
}

func collect(workspace, reportPath string) (covMetrics, string, error) {
	if p := strings.TrimSpace(reportPath); p != "" {
		f, err := os.Open(p)
		if err != nil {
			return covMetrics{}, "", err
		}
		defer f.Close()
		m, err := parseCoverageXML(f)
		return m, "parsed report_path", err
	}
	ws := strings.TrimSpace(workspace)
	if ws == "" {
		ws = "/workspace"
	}
	if p, err := findCoverageXML(ws); err == nil {
		f, err := os.Open(p)
		if err != nil {
			return covMetrics{}, "", err
		}
		defer f.Close()
		m, err := parseCoverageXML(f)
		return m, "auto-discovered "+p, err
	}
	fmt.Printf("[python_coverage] coverage run -m pytest && coverage xml\n")
	run := exec.Command("coverage", "run", "-m", "pytest", "-q")
	run.Dir = ws
	run.Stdout, run.Stderr = os.Stdout, os.Stderr
	_ = run.Run()
	xmlCmd := exec.Command("coverage", "xml", "-o", "coverage.xml")
	xmlCmd.Dir = ws
	xmlCmd.Stdout, xmlCmd.Stderr = os.Stdout, os.Stderr
	if err := xmlCmd.Run(); err != nil {
		return covMetrics{}, "", fmt.Errorf("coverage xml: %w", err)
	}
	p, err := findCoverageXML(ws)
	if err != nil {
		return covMetrics{}, "", err
	}
	f, err := os.Open(p)
	if err != nil {
		return covMetrics{}, "", err
	}
	defer f.Close()
	m, err := parseCoverageXML(f)
	return m, "ran coverage.py", err
}

func outputKV(cfg common.ReportConfig, status, summary string) map[string]string {
	return map[string]string{"status": status, "kind": "coverage", "tool": cfg.Tool, "digest": cfg.Digest, "dry_run": fmt.Sprintf("%v", cfg.DryRun), "summary": summary}
}
func truncate(s string, n int) string {
	if len(s) <= n { return s }
	return s[:n]
}
func fatal(err error) { fmt.Fprintf(os.Stderr, "[error] %v\n", err); os.Exit(1) }
