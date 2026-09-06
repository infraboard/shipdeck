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
	args := []string{
		"image",
		"--format", trivyFmt,
		"--quiet",
		"--exit-code", "0",
		targetImage,
	}
	cmd := exec.Command("trivy", args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	runErr := cmd.Run()
	_ = os.WriteFile(outPath, stdout.Bytes(), 0o644)

	if stdout.Len() == 0 {
		return sbomMetrics{Format: format}, outPath, fmt.Errorf("trivy produced no output: %v; stderr=%s", runErr, strings.TrimSpace(stderr.String()))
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
