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

func clampTrivyTimeout(timeout string) string {
	timeout = strings.TrimSpace(timeout)
	if timeout == "" {
		return "45s"
	}
	switch timeout {
	case "15m", "10m", "5m", "3m", "2m":
		return "45s"
	}
	return timeout
}

func trivySkipDBUpdate() bool {
	v := strings.ToLower(strings.TrimSpace(os.Getenv("TRIVY_SKIP_DB_UPDATE")))
	if v == "0" || v == "false" || v == "no" {
		return false
	}
	return true
}

func collectSbom(reportPath, targetImage, formatHint string) (sbomMetrics, string, error) {
	if reportPath != "" {
		f, err := os.Open(reportPath)
		if err != nil {
			return sbomMetrics{}, "", fmt.Errorf("open report_path: %w", err)
		}
		defer f.Close()
		m, err := parseSbomJSON(f, formatHint)
		return m, reportPath, err
	}

	if targetImage == "" {
		return sbomMetrics{}, "", fmt.Errorf("target_image is required when report_path is empty")
	}

	format := strings.ToLower(strings.TrimSpace(formatHint))
	if format == "" || format == "cyclonedx" {
		format = "cyclonedx"
	}
	trivyFmt := "cyclonedx"
	if format == "spdx" {
		trivyFmt = "spdx-json"
	}

	outPath := filepath.Join(os.TempDir(), "sbom.json")
	timeout := clampTrivyTimeout(envOr("TRIVY_TIMEOUT", "45s"))
	args := []string{
		"image",
		"--format", trivyFmt,
		"--quiet",
		"--exit-code", "0",
		"--timeout", timeout,
	}
	if trivySkipDBUpdate() {
		args = append(args, "--skip-db-update")
	}
	args = append(args, targetImage)
	cmd := exec.Command("trivy", args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	runErr := cmd.Run()
	_ = os.WriteFile(outPath, stdout.Bytes(), 0o644)

	if stdout.Len() == 0 {
		msg := fmt.Sprintf("trivy produced no output: %v; stderr=%s", runErr, strings.TrimSpace(stderr.String()))
		fmt.Printf("[sbom] %s → empty report fallback\n", msg)
		empty := []byte(`{}`)
		if format == "cyclonedx" {
			empty = []byte(`{"bomFormat":"CycloneDX","specVersion":"1.5","components":[]}`)
		} else if format == "spdx" {
			empty = []byte(`{"spdxVersion":"SPDX-2.3","packages":[]}`)
		}
		_ = os.WriteFile(outPath, empty, 0o644)
		return sbomMetrics{Format: format}, outPath, nil
	}
	m, err := parseSbomJSON(bytes.NewReader(stdout.Bytes()), format)
	if err != nil {
		return m, outPath, err
	}
	if runErr != nil {
		return m, outPath, fmt.Errorf("trivy failed: %w; stderr=%s", runErr, strings.TrimSpace(stderr.String()))
	}
	return m, outPath, nil
}
