package main

// go_unit_test — 跑 go test -json（或读报告），上报 unit_test 证据。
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
		cfg.Tool = "go_test"
	}
	if cfg.ToolVersion == "" {
		cfg.ToolVersion = goVersion()
	}
	if err := cfg.ValidateBase(); err != nil {
		fatal(err)
	}

	packages := envOr("packages", "./...")
	m, reportLocal, err := collectUnitMetrics(cfg.Workspace, cfg.ReportPath, packages)
	status := "error"
	summary := ""
	extra := m.extra()

	if err != nil {
		summary = err.Error()
		if len(summary) > 480 {
			summary = summary[:480]
		}
		payload := cfg.BasePayload("unit_test", status, summary, extra)
		_ = common.PostEvidence(cfg, payload)
		_ = common.WriteOutputEnv(outputKV(cfg, status, summary))
		fatal(err)
	}

	status = m.status()
	summary = m.summary()
	if reportLocal != "" && cfg.ReportPath == "" {
		fmt.Printf("[go_unit_test] local report: %s\n", reportLocal)
	}

	productHTML := ""
	rep := buildUnitProductReport(cfg, m)
	if path, werr := common.WriteUnitProductReport(rep); werr != nil {
		fmt.Printf("[go_unit_test] write product report warn: %v\n", werr)
	} else {
		productHTML = path
		fmt.Printf("[go_unit_test] product report: %s (cases=%d failures=%d)\n", path, len(rep.Cases), len(rep.Failures))
	}

	payload := cfg.BasePayload("unit_test", status, summary, extra)
	common.AttachReport(cfg, &payload, productHTML, cfg.ReportPath, reportLocal)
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

func goVersion() string {
	out, err := exec.Command("go", "version").Output()
	if err != nil {
		return ""
	}
	// go version go1.25.0 linux/amd64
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
