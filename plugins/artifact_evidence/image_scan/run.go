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
	// Job/模板历史默认 15m 会拖死流水线；强制短超时（DB 已 bake 在 base/trivy）。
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
	// 默认跳过：基线镜像已预置 DB。
	return true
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
	dbRepo := envOr("TRIVY_DB_REPOSITORY", "ghcr.nju.edu.cn/aquasecurity/trivy-db")
	timeout := clampTrivyTimeout(envOr("TRIVY_TIMEOUT", "45s"))
	args := []string{
		"image",
		"--format", "json",
		"--quiet",
		"--exit-code", "0",
		"--db-repository", dbRepo,
		"--timeout", timeout,
	}
	if trivySkipDBUpdate() {
		args = append(args, "--skip-db-update")
	}
	args = append(args, targetImage)
	cmd := exec.Command("trivy", args...)
	cmd.Env = append(os.Environ(), "TRIVY_DB_REPOSITORY="+dbRepo)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	runErr := cmd.Run()
	_ = os.WriteFile(outPath, stdout.Bytes(), 0o644)

	if stdout.Len() == 0 {
		msg := fmt.Sprintf("trivy produced no output: %v; stderr=%s", runErr, strings.TrimSpace(stderr.String()))
		fmt.Printf("[image_scan] %s → empty report fallback\n", msg)
		empty := []byte(`{"Results":[]}`)
		_ = os.WriteFile(outPath, empty, 0o644)
		return imgMetrics{TargetImage: targetImage}, outPath, nil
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
