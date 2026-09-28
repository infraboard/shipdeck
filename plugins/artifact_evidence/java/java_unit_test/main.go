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
		cfg.Tool = "surefire"
	}
	if err := cfg.ValidateBase(); err != nil {
		fatal(err)
	}

	m, hint, err := collectUnitMetrics(cfg.Workspace, cfg.ReportPath)
	status := "error"
	summary := ""
	extra := m.extra()
	if err != nil {
		summary = truncate(err.Error(), 480)
		payload := cfg.BasePayload("unit_test", status, summary, extra)
		_ = common.PostEvidence(cfg, payload)
		_ = common.WriteOutputEnv(outputKV(cfg, status, summary))
		fatal(err)
	}
	status = m.status()
	summary = m.summary()
	if hint != "" {
		fmt.Printf("[java_unit_test] %s\n", hint)
	}
	payload := cfg.BasePayload("unit_test", status, summary, extra)
	productPath := ""
	if p, err := common.WriteUnitProductReport(common.UnitProductReport{
		Tool:       cfg.Tool,
		RepoURL:    cfg.RepoURL,
		GitSHA:     cfg.GitSHA,
		GitRef:     cfg.GitRef,
		Total:      m.Total,
		Passed:     m.Passed,
		Failed:     m.Failed,
		Skipped:    m.Skipped,
		PassRate:   m.PassRate,
		DurationMs: m.DurationMs,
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

func collectUnitMetrics(workspace, reportPath string) (unitMetrics, string, error) {
	reportPath = strings.TrimSpace(reportPath)
	if reportPath != "" {
		st, err := os.Stat(reportPath)
		if err != nil {
			return unitMetrics{}, "", err
		}
		if st.IsDir() {
			m, err := parseSurefireDir(reportPath)
			return m, "parsed surefire dir", err
		}
		f, err := os.Open(reportPath)
		if err != nil {
			return unitMetrics{}, "", err
		}
		defer f.Close()
		m, err := parseSurefireXML(f)
		return m, "parsed surefire file", err
	}

	ws := strings.TrimSpace(workspace)
	if ws == "" {
		ws = "/workspace"
	}
	goals := envOr("maven_goals", "test")
	fmt.Printf("[java_unit_test] mvn -B %s (workspace=%s)\n", goals, ws)
	cmd := exec.Command("mvn", append([]string{"-B", "-q"}, strings.Fields(goals)...)...)
	cmd.Dir = ws
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	_ = cmd.Run() // Surefire 失败时仍解析报告

	dir := filepath.Join(ws, "target", "surefire-reports")
	m, err := parseSurefireDir(dir)
	return m, "ran mvn then parsed "+dir, err
}

func outputKV(cfg common.ReportConfig, status, summary string) map[string]string {
	return map[string]string{
		"status":  status,
		"kind":    "unit_test",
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
