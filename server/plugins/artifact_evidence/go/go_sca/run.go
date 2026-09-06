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

func collectSCA(workspace, reportPath, packages string) (scaMetrics, string, error) {
	if reportPath != "" {
		f, err := os.Open(reportPath)
		if err != nil {
			return scaMetrics{}, "", fmt.Errorf("open report_path: %w", err)
		}
		defer f.Close()
		m, err := parseGovulncheckJSON(f)
		return m, reportPath, err
	}

	if packages == "" {
		packages = "./..."
	}
	outPath := filepath.Join(os.TempDir(), "govulncheck.json")
	pkgArgs := strings.Fields(packages)
	args := append([]string{"-json"}, pkgArgs...)

	cmd := exec.Command("govulncheck", args...)
	cmd.Dir = workspace
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	runErr := cmd.Run()
	_ = os.WriteFile(outPath, stdout.Bytes(), 0o644)

	if stdout.Len() == 0 {
		return scaMetrics{}, outPath, fmt.Errorf("govulncheck produced no output: %v; stderr=%s", runErr, strings.TrimSpace(stderr.String()))
	}
	m, err := parseGovulncheckJSON(bytes.NewReader(stdout.Bytes()))
	if err != nil {
		return m, outPath, err
	}
	// 有漏洞时 govulncheck 常 exit 3；仍视为扫描成功
	if runErr != nil && stdout.Len() == 0 {
		return m, outPath, fmt.Errorf("govulncheck failed: %w; stderr=%s", runErr, strings.TrimSpace(stderr.String()))
	}
	return m, outPath, nil
}
