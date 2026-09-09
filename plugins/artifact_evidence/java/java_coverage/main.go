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
		cfg.Tool = "jacoco"
	}
	if err := cfg.ValidateBase(); err != nil {
		fatal(err)
	}

	m, hint, err := collectCov(cfg.Workspace, cfg.ReportPath)
	status := "error"
	summary := ""
	extra := m.extra()
	if err != nil {
		summary = truncate(err.Error(), 480)
		payload := cfg.BasePayload("coverage", status, summary, extra)
		_ = common.PostEvidence(cfg, payload)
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
			fmt.Printf("[java_coverage] diff report: %s\n", path)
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
	status = "succeeded"
	summary = m.summary()
	if hint != "" {
		fmt.Printf("[java_coverage] %s\n", hint)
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

func collectCov(workspace, reportPath string) (covMetrics, string, error) {
	reportPath = strings.TrimSpace(reportPath)
	if reportPath != "" {
		f, err := os.Open(reportPath)
		if err != nil {
			return covMetrics{}, "", err
		}
		defer f.Close()
		m, err := parseJacocoXML(f)
		return m, "parsed report_path", err
	}
	ws := strings.TrimSpace(workspace)
	if ws == "" {
		ws = "/workspace"
	}
	goals := envOr("maven_goals", "test jacoco:report")
	fmt.Printf("[java_coverage] mvn -B %s (workspace=%s)\n", goals, ws)
	cmd := exec.Command("mvn", append([]string{"-B", "-q"}, strings.Fields(goals)...)...)
	cmd.Dir = ws
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	_ = cmd.Run()

	path, err := findJacocoXML(ws)
	if err != nil {
		return covMetrics{}, "", err
	}
	f, err := os.Open(path)
	if err != nil {
		return covMetrics{}, "", err
	}
	defer f.Close()
	m, err := parseJacocoXML(f)
	return m, "ran mvn then parsed "+path, err
}

func outputKV(cfg common.ReportConfig, status, summary string) map[string]string {
	return map[string]string{
		"status":  status,
		"kind":    "coverage",
		"tool":    cfg.Tool,
		"digest":  cfg.Digest,
		"dry_run": fmt.Sprintf("%v", cfg.DryRun),
		"summary": summary,
	}
}

func envOr(k, def string) string {
	v := strings.TrimSpace(os.Getenv(k))
	if v == "" {
		return def
	}
	return v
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
