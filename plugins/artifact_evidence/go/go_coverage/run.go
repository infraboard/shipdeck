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

// collectCovMetrics：优先读 report_path，否则 go test -coverprofile 再解析。
func collectCovMetrics(workspace, reportPath, packages string) (covMetrics, string, error) {
	if reportPath != "" {
		raw, err := os.ReadFile(reportPath)
		if err != nil {
			return covMetrics{}, "", fmt.Errorf("open report_path: %w", err)
		}
		m, err := detectAndParseCoverage(raw)
		return m, reportPath, err
	}

	if packages == "" {
		packages = "./..."
	}
	profile := filepath.Join(os.TempDir(), "coverage.out")
	pkgArgs := strings.Fields(packages)
	args := append([]string{"test"}, pkgArgs...)
	args = append(args, "-coverprofile="+profile, "-covermode=set", "-count=1")

	cmd := exec.Command("go", args...)
	cmd.Dir = workspace
	var stderr bytes.Buffer
	cmd.Stdout = os.Stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		// 测试失败仍可能写出 coverprofile；有文件则继续解析
		if _, st := os.Stat(profile); st != nil {
			return covMetrics{}, profile, fmt.Errorf("go test -coverprofile failed: %w; stderr=%s", err, strings.TrimSpace(stderr.String()))
		}
		fmt.Printf("[go_coverage] go test exit=%v, continue parse coverprofile\n", err)
	}

	raw, err := os.ReadFile(profile)
	if err != nil {
		return covMetrics{}, profile, fmt.Errorf("read coverprofile: %w", err)
	}
	m, err := parseCoverProfile(bytes.NewReader(raw))
	return m, profile, err
}
