package main

// image_scan — 跑 trivy image（或读报告），上报 image_scan 证据（跨语言通用）。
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
		cfg.Tool = "trivy"
	}
	if cfg.ToolVersion == "" {
		cfg.ToolVersion = toolVersion("trivy", "--version")
	}
	if err := cfg.ValidateBase(); err != nil {
		fatal(err)
	}

	targetImage := envOr("target_image", "")
	m, local, err := collectImageScan(cfg.ReportPath, targetImage)
	status := "error"
	summary := ""
	extra := m.extra()

	if err != nil {
		summary = truncate(err.Error(), 480)
		payload := cfg.BasePayload("image_scan", status, summary, extra)
		productHTML := ""
		rep := buildProductReport(m, m.Findings)
		rep.Hint = summary
		if path, werr := WriteImageScanProductReport(rep); werr != nil {
			fmt.Printf("[image_scan] write product report warn: %v\n", werr)
		} else {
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
		fmt.Printf("[image_scan] local report: %s\n", local)
	}

	productHTML := ""
	rep := buildProductReport(m, m.Findings)
	if path, werr := WriteImageScanProductReport(rep); werr != nil {
		fmt.Printf("[image_scan] write product report warn: %v\n", werr)
	} else {
		productHTML = path
		fmt.Printf("[image_scan] product report: %s (findings=%d package_fixes=%d)\n", path, len(rep.Findings), len(rep.PackageFixes))
	}

	payload := cfg.BasePayload("image_scan", status, summary, extra)
	// 优先上传产品 HTML（含修复建议）；否则回落原始 trivy.json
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
		"kind":    "image_scan",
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
