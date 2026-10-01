package main

// go_coverage — 跑 go test -coverprofile（或读报告），上报 coverage 证据。
// 设计：flow/artifact DESIGN §12.10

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
		cfg.Tool = "go_cover"
	}
	if cfg.ToolVersion == "" {
		cfg.ToolVersion = goVersion()
	}
	if err := cfg.ValidateBase(); err != nil {
		fatal(err)
	}

	packages := envOr("packages", "./...")
	m, reportLocal, err := collectCovMetrics(cfg.Workspace, cfg.ReportPath, packages)
	status := "error"
	summary := ""
	extra := m.extra()

	if err != nil {
		summary = err.Error()
		if len(summary) > 480 {
			summary = summary[:480]
		}
		payload := cfg.BasePayload("coverage", status, summary, extra)
		_ = common.PostEvidence(cfg, payload)
		_ = common.WriteOutputEnv(outputKV(cfg, status, summary))
		fatal(err)
	}

	uploads, extras := common.CoverageReportUploads(cfg.Workspace, m.Hits, m.LineRate, func(rate float64) {
		m.DiffRate = rate
	})
	extra = m.extra()
	for k, v := range extras {
		extra[k] = v
	}

	status = "succeeded"
	summary = m.summary()
	if reportLocal != "" && cfg.ReportPath == "" {
		fmt.Printf("[go_coverage] local coverprofile: %s\n", reportLocal)
	}

	payload := cfg.BasePayload("coverage", status, summary, extra)
	common.AttachReports(cfg, &payload, uploads)
	if err := common.PostEvidence(cfg, payload); err != nil {
		fatal(err)
	}
	if err := common.WriteOutputEnv(outputKV(cfg, status, summary)); err != nil {
		fatal(err)
	}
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

func goVersion() string {
	out, err := exec.Command("go", "version").Output()
	if err != nil {
		return ""
	}
	fields := strings.Fields(string(out))
	if len(fields) >= 3 {
		return strings.TrimPrefix(fields[2], "go")
	}
	return strings.TrimSpace(string(out))
}

func fatal(err error) {
	fmt.Fprintf(os.Stderr, "[error] %v\n", err)
	os.Exit(1)
}
