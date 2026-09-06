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

func collectSast(workspace, reportPath, packages string) (sevMetrics, string, error) {
	if reportPath != "" {
		f, err := os.Open(reportPath)
		if err != nil {
			return sevMetrics{}, "", fmt.Errorf("open report_path: %w", err)
		}
		defer f.Close()
		m, err := parseGosecJSON(f)
		return m, reportPath, err
	}

	if packages == "" {
		packages = "./..."
	}
	outPath := filepath.Join(os.TempDir(), "gosec.json")
	pkgArgs := strings.Fields(packages)
	args := append([]string{"-fmt=json", "-no-fail"}, pkgArgs...)

	cmd := exec.Command("gosec", args...)
	cmd.Dir = workspace
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	runErr := cmd.Run()
	_ = os.WriteFile(outPath, stdout.Bytes(), 0o644)

	if stdout.Len() == 0 {
		return sevMetrics{}, outPath, fmt.Errorf("gosec produced no output: %v; stderr=%s", runErr, strings.TrimSpace(stderr.String()))
	}
	m, err := parseGosecJSON(bytes.NewReader(stdout.Bytes()))
	if err != nil {
		return m, outPath, err
	}
	// -no-fail：有 findings 仍 exit 0；非 0 多半是工具/路径错误
	if runErr != nil && m.FindingsCount == 0 {
		return m, outPath, fmt.Errorf("gosec failed: %w; stderr=%s", runErr, strings.TrimSpace(stderr.String()))
	}
	return m, outPath, nil
}
