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

func collectCQ(workspace, reportPath, packages string) (cqMetrics, string, error) {
	if reportPath != "" {
		f, err := os.Open(reportPath)
		if err != nil {
			return cqMetrics{}, "", fmt.Errorf("open report_path: %w", err)
		}
		defer f.Close()
		m, err := parseGolangCIJSON(f)
		return m, reportPath, err
	}

	if packages == "" {
		packages = "./..."
	}
	outPath := filepath.Join(os.TempDir(), "golangci-lint.json")
	pkgArgs := strings.Fields(packages)
	args := append([]string{"run", "--out-format=json"}, pkgArgs...)

	cmd := exec.Command("golangci-lint", args...)
	cmd.Dir = workspace
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	runErr := cmd.Run()
	_ = os.WriteFile(outPath, stdout.Bytes(), 0o644)

	if stdout.Len() == 0 {
		// 无 issue 时部分版本仍输出 {"Issues":null}；空则可能真失败
		if runErr != nil {
			return cqMetrics{}, outPath, fmt.Errorf("golangci-lint failed: %w; stderr=%s", runErr, strings.TrimSpace(stderr.String()))
		}
		return cqMetrics{Score: 100, Rating: "A", GateStatus: "passed", Dimensions: map[string]any{}}, outPath, nil
	}
	m, err := parseGolangCIJSON(bytes.NewReader(stdout.Bytes()))
	if err != nil {
		return m, outPath, err
	}
	return m, outPath, nil
}
