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

// collectUnitMetrics：优先读 report_path，否则在 workspace 跑 go test -json。
func collectUnitMetrics(workspace, reportPath, packages string) (unitMetrics, string, error) {
	if reportPath != "" {
		f, err := os.Open(reportPath)
		if err != nil {
			return unitMetrics{}, "", fmt.Errorf("open report_path: %w", err)
		}
		defer f.Close()
		m, err := parseGoTestJSON(f)
		if err == nil {
			attachTestLocations(&m, workspace)
		}
		return m, reportPath, err
	}

	if packages == "" {
		packages = "./..."
	}
	outPath := filepath.Join(os.TempDir(), "go_test.json")
	pkgArgs := strings.Fields(packages)
	args := append([]string{"test"}, pkgArgs...)
	args = append(args, "-json", "-count=1")

	cmd := exec.Command("go", args...)
	cmd.Dir = workspace
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	runErr := cmd.Run()
	_ = os.WriteFile(outPath, stdout.Bytes(), 0o644)

	m, parseErr := parseGoTestJSON(bytes.NewReader(stdout.Bytes()))
	if parseErr != nil {
		return m, outPath, parseErr
	}
	attachTestLocations(&m, workspace)
	if runErr != nil && m.Failed == 0 && m.Total == 0 {
		// 编译失败等：无测试事件
		return m, outPath, fmt.Errorf("go test failed: %w; stderr=%s", runErr, strings.TrimSpace(stderr.String()))
	}
	// 有失败用例时 go test 非 0，仍上报 failed 证据，不把 Job 打成 error
	return m, outPath, nil
}
