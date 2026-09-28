package main

// sbom — 生成/解析 SBOM，上报 sbom 证据（跨语言通用）。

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
		cfg.Tool = "trivy"
	}
	if cfg.ToolVersion == "" {
		cfg.ToolVersion = toolVersion("trivy", "--version")
	}
	if err := cfg.ValidateBase(); err != nil {
		fatal(err)
	}

	targetImage := envOr("target_image", "")
	formatHint := envOr("sbom_format", "cyclonedx")
	m, local, err := collectSbom(cfg.ReportPath, targetImage, formatHint)
	status := "error"
	summary := ""
	extra := m.extra()

	if err != nil {
		summary = truncate(err.Error(), 480)
		payload := cfg.BasePayload("sbom", status, summary, extra)
		productHTML := ""
		m.TargetImage = targetImage
		rep := buildSbomProductReport(cfg.Tool, m)
		if path, werr := WriteSbomProductReport(rep); werr == nil {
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
		fmt.Printf("[sbom] local report: %s\n", local)
	}
	m.TargetImage = targetImage

	productHTML := ""
	rep := buildSbomProductReport(cfg.Tool, m)
	if path, werr := WriteSbomProductReport(rep); werr != nil {
		fmt.Printf("[sbom] write product report warn: %v\n", werr)
	} else {
		productHTML = path
		fmt.Printf("[sbom] product report: %s (components=%d)\n", path, rep.ComponentCount)
	}

	payload := cfg.BasePayload("sbom", status, summary, extra)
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
		"kind":    "sbom",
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
