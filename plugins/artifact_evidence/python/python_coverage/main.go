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

	diffReport := ""
	if len(m.Hits) > 0 {
		res, path := common.ApplyDiffCoverage(cfg.Workspace, m.Hits)
		if res.OK {
			m.DiffRate = res.Rate
		}
		if path != "" {
			diffReport = path
			fmt.Printf("[python_coverage] diff report: %s\n", path)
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
		fmt.Printf("[python_coverage] %s\n", hint)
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
		// 无测试 / 未采集到数据时 coverage xml 非 0；按 0 覆盖率成功上报，避免流水线误报 error。
		fmt.Printf("[python_coverage] coverage xml failed (%v); treat as line_rate=0\n", err)
		return covMetrics{}, "ran coverage.py (no data)", nil
	}
	p, err := findCoverageXML(ws)
	if err != nil {
		fmt.Printf("[python_coverage] %v; treat as line_rate=0\n", err)
		return covMetrics{}, "ran coverage.py (no xml)", nil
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
	if len(s) <= n {
		return s
	}
	return s[:n]
}
func fatal(err error) { fmt.Fprintf(os.Stderr, "[error] %v\n", err); os.Exit(1) }
