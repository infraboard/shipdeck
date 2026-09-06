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

func collectImageScan(reportPath, targetImage string) (imgMetrics, string, error) {
	if reportPath != "" {
		f, err := os.Open(reportPath)
		if err != nil {
			return imgMetrics{}, "", fmt.Errorf("open report_path: %w", err)
		}
		defer f.Close()
		m, err := parseTrivyJSON(f)
		m.TargetImage = targetImage
		return m, reportPath, err
	}

	if targetImage == "" {
		return imgMetrics{}, "", fmt.Errorf("target_image is required when report_path is empty")
	}

	outPath := filepath.Join(os.TempDir(), "trivy.json")
	args := []string{
		"image",
		"--format", "json",
		"--quiet",
		"--exit-code", "0", // 有漏洞也不因 exit 失败；门禁看度量
		targetImage,
	}
	cmd := exec.Command("trivy", args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	runErr := cmd.Run()
	_ = os.WriteFile(outPath, stdout.Bytes(), 0o644)

	if stdout.Len() == 0 {
		return imgMetrics{TargetImage: targetImage}, outPath, fmt.Errorf("trivy produced no output: %v; stderr=%s", runErr, strings.TrimSpace(stderr.String()))
	}
	m, err := parseTrivyJSON(bytes.NewReader(stdout.Bytes()))
	m.TargetImage = targetImage
	if err != nil {
		return m, outPath, err
	}
	if runErr != nil {
		return m, outPath, fmt.Errorf("trivy failed: %w; stderr=%s", runErr, strings.TrimSpace(stderr.String()))
	}
	return m, outPath, nil
}
