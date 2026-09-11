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
		cfg.Tool = "istanbul"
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

	diffReport := ""
	if len(m.Hits) > 0 {
		res, path := common.ApplyDiffCoverage(cfg.Workspace, m.Hits)
		if res.OK {
			m.DiffRate = res.Rate
		}
		if path != "" {
			diffReport = path
			fmt.Printf("[node_coverage] diff report: %s\n", path)
		}
		extra = m.extra()
		if res.Total > 0 || res.BaseRef != "" {
			extra["diff_instrumented"] = res.Total
			extra["diff_covered"] = res.Covered
			extra["diff_uncovered"] = res.Uncovered
			if res.BaseRef != "" {
				extra["base_ref"] = res.BaseRef
				extra["compare_ref"] = res.CompareRef
			}
		}
	}

	status, summary = "succeeded", m.summary()
	if hint != "" {
		fmt.Printf("[node_coverage] %s\n", hint)
	}
	payload := cfg.BasePayload("coverage", status, summary, extra)
	common.AttachReport(cfg, &payload, diffReport, cfg.ReportPath, common.PathFromCollectHint(hint))
	if err := common.PostEvidence(cfg, payload); err != nil {
		fatal(err)
	}
	if err := common.WriteOutputEnv(outputKV(cfg, status, summary)); err != nil {
		fatal(err)
	}
}

func collect(workspace, reportPath string) (covMetrics, string, error) {
	ws := strings.TrimSpace(workspace)
	if ws == "" {
		ws = "/workspace"
	}
	if p := strings.TrimSpace(reportPath); p != "" {
		f, err := os.Open(p)
		if err != nil {
			return covMetrics{}, "", err
		}
		defer f.Close()
		m, err := parseCoverageSummary(f)
		if err != nil {
			return m, "", err
		}
		attachIstanbulHits(&m, ws, p)
		return m, "parsed report_path", nil
	}
	if p, err := findCoverageSummary(ws); err == nil {
		f, err := os.Open(p)
		if err != nil {
			return covMetrics{}, "", err
		}
		defer f.Close()
		m, err := parseCoverageSummary(f)
		if err != nil {
			return m, "", err
		}
		attachIstanbulHits(&m, ws, p)
		return m, "auto-discovered "+p, nil
	}
	if err := ensureNpmInstall(ws); err != nil {
		return covMetrics{}, "", fmt.Errorf("npm install: %w", err)
	}
	script := envOr("coverage_script", "test")
	fmt.Printf("[node_coverage] npm run %s -- --coverage --coverageReporters=json-summary --coverageReporters=json\n", script)
	cmd := exec.Command("npm", "run", script, "--", "--coverage", "--coverageReporters=json-summary", "--coverageReporters=json")
	cmd.Dir = ws
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	_ = cmd.Run()
	p, err := findCoverageSummary(ws)
	if err != nil {
		return covMetrics{}, "", err
	}
	f, err := os.Open(p)
	if err != nil {
		return covMetrics{}, "", err
	}
	defer f.Close()
	m, err := parseCoverageSummary(f)
	if err != nil {
		return m, "", err
	}
	attachIstanbulHits(&m, ws, p)
	return m, "ran npm coverage", nil
}

func outputKV(cfg common.ReportConfig, status, summary string) map[string]string {
	return map[string]string{
		"status": status, "kind": "coverage", "tool": cfg.Tool,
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
