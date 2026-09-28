package main

// go_sca — 跑 govulncheck（或读报告），上报 sca 证据。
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
		cfg.Tool = "govulncheck"
	}
	if cfg.ToolVersion == "" {
		cfg.ToolVersion = toolVersion("govulncheck", "-version")
	}
	if err := cfg.ValidateBase(); err != nil {
		fatal(err)
	}

	packages := envOr("packages", "./...")
	m, local, err := collectSCA(cfg.Workspace, cfg.ReportPath, packages)
	status := "error"
	summary := ""
	extra := m.extra()

	if err != nil {
		summary = truncate(err.Error(), 480)
		payload := cfg.BasePayload("sca", status, summary, extra)
		productHTML := ""
		rep := buildScaProductReport(cfg, m)
		if path, werr := WriteScaProductReport(rep); werr == nil {
			productHTML = path
		}
		common.AttachReport(cfg, &payload, productHTML, cfg.ReportPath, local)
		_ = common.PostEvidence(cfg, payload)
		_ = common.WriteOutputEnv(outputKV(cfg, status, summary))
		fatal(err)
	}

	status = "succeeded"
	summary = m.summary()
	if local != "" && cfg.ReportPath == "" {
		fmt.Printf("[go_sca] local report: %s\n", local)
	}

	productHTML := ""
	rep := buildScaProductReport(cfg, m)
	if path, werr := WriteScaProductReport(rep); werr != nil {
		fmt.Printf("[go_sca] write product report warn: %v\n", werr)
	} else {
		productHTML = path
		fmt.Printf("[go_sca] product report: %s (findings=%d module_fixes=%d)\n", path, len(rep.Findings), len(rep.ModuleFixes))
	}

	payload := cfg.BasePayload("sca", status, summary, extra)
	common.AttachReport(cfg, &payload, productHTML, cfg.ReportPath, local)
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
		"kind":    "sca",
		"tool":    cfg.Tool,
		"digest":  cfg.Digest,
		"dry_run": fmt.Sprintf("%v", cfg.DryRun),
		"summary": summary,
	}
}

func toolVersion(bin string, args ...string) string {
	out, err := exec.Command(bin, args...).CombinedOutput()
	if err != nil {
		return ""
	}
	line := strings.TrimSpace(string(out))
	if i := strings.IndexByte(line, '\n'); i >= 0 {
		line = line[:i]
	}
	return line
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
