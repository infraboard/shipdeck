package main

// go_code_quality — 跑 golangci-lint（或读报告），上报 code_quality 证据。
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
		cfg.Tool = "golangci_lint"
	}
	if cfg.ToolVersion == "" {
		cfg.ToolVersion = toolVersion("golangci-lint", "version")
	}
	if err := cfg.ValidateBase(); err != nil {
		fatal(err)
	}

	packages := envOr("packages", "./...")
	m, local, err := collectCQ(cfg.Workspace, cfg.ReportPath, packages)
	status := "error"
	summary := ""
	extra := m.extra()

	if err != nil {
		summary = truncate(err.Error(), 480)
		payload := cfg.BasePayload("code_quality", status, summary, extra)
		_ = common.PostEvidence(cfg, payload)
		_ = common.WriteOutputEnv(outputKV(cfg, status, summary))
		fatal(err)
	}

	status = "succeeded"
	summary = m.summary()
	if local != "" && cfg.ReportPath == "" {
		fmt.Printf("[go_code_quality] local report: %s\n", local)
	}

	productHTML := ""
	rep := buildCQProductReport(cfg, m)
	if path, werr := WriteCQProductReport(rep); werr != nil {
		fmt.Printf("[go_code_quality] write product report warn: %v\n", werr)
	} else {
		productHTML = path
		fmt.Printf("[go_code_quality] product report: %s (smells=%d)\n", path, rep.SmellCount)
	}

	payload := cfg.BasePayload("code_quality", status, summary, extra)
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
		"kind":    "code_quality",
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
	// "golangci-lint has version 1.64.8 built with ..." → "1.64.8"（DB tool_version varchar(64)）
	if i := strings.Index(line, "version "); i >= 0 {
		rest := strings.TrimSpace(line[i+len("version "):])
		if j := strings.IndexByte(rest, ' '); j >= 0 {
			rest = rest[:j]
		}
		if rest != "" {
			return rest
		}
	}
	return truncate(line, 64)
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
