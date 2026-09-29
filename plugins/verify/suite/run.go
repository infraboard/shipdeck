package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func rejectCallerCommand(command string) error {
	if strings.TrimSpace(command) != "" {
		return fmt.Errorf("command must come from .shipdeck/verify.yaml")
	}
	return nil
}

// missingSecrets 契约点了名、环境里却没有的账号。不改用别的环境的值。
func missingSecrets(names []string, env map[string]string) []string {
	var missing []string
	for _, name := range names {
		if strings.TrimSpace(env[name]) == "" {
			missing = append(missing, name)
		}
	}
	return missing
}

// runCommand 只执行契约里的那一行。额外环境变量由调用方放进 cmd.Env。
func runCommand(ctx context.Context, dir, command string, env []string) (int, string, error) {
	command = strings.TrimSpace(command)
	if command == "" {
		return 0, "", fmt.Errorf("empty command")
	}
	cmd := exec.CommandContext(ctx, "sh", "-c", command)
	cmd.Dir = dir
	cmd.Env = env
	var buf bytes.Buffer
	// 命令输出同时进任务终端。套件写在文件里的请求明细由 writeSuiteTranscript 再补上。
	cmd.Stdout = io.MultiWriter(os.Stdout, &buf)
	cmd.Stderr = io.MultiWriter(os.Stderr, &buf)
	err := cmd.Run()
	out := strings.TrimSpace(buf.String())
	if err == nil {
		return 0, out, nil
	}
	if exit, ok := err.(*exec.ExitError); ok {
		return exit.ExitCode(), out, nil
	}
	return -1, out, err
}

func contractPath(root, suitePath string) string {
	dir := strings.TrimSpace(suitePath)
	if dir == "" || dir == "." {
		return filepath.Join(root, ".shipdeck", "verify.yaml")
	}
	return filepath.Join(root, filepath.FromSlash(dir), ".shipdeck", "verify.yaml")
}

func readContractFile(root, suitePath string) (map[string]TrackContract, error) {
	raw, err := os.ReadFile(contractPath(root, suitePath))
	if err != nil {
		return nil, err
	}
	return ParseContract(raw)
}
