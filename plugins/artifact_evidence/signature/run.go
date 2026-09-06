package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func envOr(k, def string) string {
	v := strings.TrimSpace(os.Getenv(k))
	if v == "" {
		return def
	}
	return v
}

type sigOpts struct {
	ReportPath           string
	TargetImage          string
	Scheme               string
	Identity             string
	CosignKey            string
	CertificateIdentity  string
	CertificateOIDCIssuer string
}

func collectSignature(o sigOpts) (sigMetrics, string, error) {
	if o.ReportPath != "" {
		f, err := os.Open(o.ReportPath)
		if err != nil {
			return sigMetrics{}, "", fmt.Errorf("open report_path: %w", err)
		}
		defer f.Close()
		m, err := parseSignatureJSON(f)
		if m.Scheme == "" {
			m.Scheme = o.Scheme
		}
		if m.Identity == "" {
			m.Identity = o.Identity
		}
		return m, o.ReportPath, err
	}

	if o.TargetImage == "" {
		return sigMetrics{}, "", fmt.Errorf("target_image is required when report_path is empty")
	}

	scheme := o.Scheme
	if scheme == "" {
		scheme = "cosign"
	}

	args := []string{"verify"}
	if o.CosignKey != "" {
		args = append(args, "--key", o.CosignKey)
	}
	if o.CertificateIdentity != "" {
		args = append(args, "--certificate-identity-regexp", o.CertificateIdentity)
	}
	if o.CertificateOIDCIssuer != "" {
		args = append(args, "--certificate-oidc-issuer", o.CertificateOIDCIssuer)
	}
	args = append(args, o.TargetImage)

	cmd := exec.Command("cosign", args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	runErr := cmd.Run()

	outPath := filepath.Join(os.TempDir(), "cosign-verify.txt")
	_ = os.WriteFile(outPath, append(stdout.Bytes(), stderr.Bytes()...), 0o644)

	m := sigMetrics{
		Scheme:   scheme,
		Identity: o.Identity,
		Verified: runErr == nil,
	}
	if runErr != nil {
		// 校验失败仍可上报 verified=false（status=succeeded）；调用方决定是否 fatal
		return m, outPath, fmt.Errorf("cosign verify failed: %w; stderr=%s", runErr, strings.TrimSpace(stderr.String()))
	}
	return m, outPath, nil
}
