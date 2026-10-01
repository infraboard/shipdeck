package main

import (
	"fmt"
	"os"

	"github.com/infraboard/shipdeck/plugins/artifact_evidence/common"
)

func main() {
	cfg := common.LoadReportConfigFromEnv()
	if cfg.Tool == "" {
		cfg.Tool = "cargo_llvm_cov"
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
	uploads, extras := common.CoverageReportUploads(cfg.Workspace, m.Hits, m.LineRate, func(rate float64) {
		m.DiffRate = rate
	})
	extra = m.extra()
	for k, v := range extras {
		extra[k] = v
	}
	status, summary = "succeeded", m.summary()
	if hint != "" {
		fmt.Printf("[rust_coverage] %s\n", hint)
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
	return map[string]string{"status": status, "kind": "coverage", "tool": cfg.Tool, "digest": cfg.Digest, "dry_run": fmt.Sprintf("%v", cfg.DryRun), "summary": summary}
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
