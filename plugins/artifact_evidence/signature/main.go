package main

// signature — Cosign 校验（或解析报告），上报 signature 证据（跨语言通用）。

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
		cfg.Tool = "cosign"
	}
	if cfg.ToolVersion == "" {
		cfg.ToolVersion = toolVersion("cosign", "version")
	}
	if err := cfg.ValidateBase(); err != nil {
		fatal(err)
	}

	opts := sigOpts{
		ReportPath:            cfg.ReportPath,
		TargetImage:           envOr("target_image", ""),
		Scheme:                envOr("scheme", "cosign"),
		Identity:              envOr("identity", ""),
		CosignKey:             envOr("cosign_key", ""),
		CertificateIdentity:   envOr("certificate_identity", ""),
		CertificateOIDCIssuer: envOr("certificate_oidc_issuer", ""),
	}

	m, local, err := collectSignature(opts)
	status := "succeeded"
	summary := ""
	extra := m.extra()

	// cosign 校验失败：仍上报 verified=false，Job 默认不失败（门禁看 require_gate_passed）
	if err != nil && opts.ReportPath == "" {
		summary = m.summary() + "; " + truncate(err.Error(), 400)
		fmt.Printf("[signature] verify failed (will report verified=false): %v\n", err)
	} else if err != nil {
		status = "error"
		summary = truncate(err.Error(), 480)
		payload := cfg.BasePayload("signature", status, summary, extra)
		_ = common.PostEvidence(cfg, payload)
		_ = common.WriteOutputEnv(outputKV(cfg, status, summary))
		fatal(err)
	} else {
		summary = m.summary()
		if local != "" && cfg.ReportPath == "" {
			fmt.Printf("[signature] local report: %s\n", local)
		}
	}

	payload := cfg.BasePayload("signature", status, summary, extra)
	common.AttachReport(cfg, &payload, cfg.ReportPath, local)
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
		"kind":    "signature",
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
	text := string(out)
	// cosign version 会先打印 ASCII banner；优先取 GitVersion 行。
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "GitVersion:") {
			return strings.TrimSpace(strings.TrimPrefix(line, "GitVersion:"))
		}
	}
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		// 跳过 banner / 空装饰行
		if strings.ContainsAny(line, "_/\\|") && !strings.Contains(line, ".") {
			continue
		}
		if strings.HasPrefix(line, "cosign:") {
			continue
		}
		return line
	}
	return ""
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
