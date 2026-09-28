package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"
)

// ensureNpmInstall：流水线 clone 后通常没有 node_modules；有则跳过。
// 并行证据 Job 共享 workspace 时用文件锁避免 npm 并发装包冲突。
func ensureNpmInstall(workspace string) error {
	ws := filepath.Clean(workspace)
	if st, err := os.Stat(filepath.Join(ws, "node_modules")); err == nil && st.IsDir() {
		return nil
	}
	lockPath := filepath.Join(ws, ".shipdeck-npm.lock")
	lf, err := os.OpenFile(lockPath, os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return fmt.Errorf("npm lock open: %w", err)
	}
	defer lf.Close()
	deadline := time.Now().Add(10 * time.Minute)
	for {
		if err := syscall.Flock(int(lf.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err == nil {
			break
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("timeout waiting for npm lock at %s", lockPath)
		}
		// 锁期间其他 Job 可能已装好
		if st, err := os.Stat(filepath.Join(ws, "node_modules")); err == nil && st.IsDir() {
			return nil
		}
		time.Sleep(500 * time.Millisecond)
	}
	defer syscall.Flock(int(lf.Fd()), syscall.LOCK_UN)

	if st, err := os.Stat(filepath.Join(ws, "node_modules")); err == nil && st.IsDir() {
		return nil
	}
	args := []string{"install"}
	if _, err := os.Stat(filepath.Join(ws, "package-lock.json")); err == nil {
		args = []string{"ci"}
	}
	fmt.Printf("[node] npm %s (workspace=%s)\n", args[0], ws)
	cmd := exec.Command("npm", args...)
	cmd.Dir = ws
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		if args[0] == "ci" {
			fmt.Printf("[node] npm ci failed (%v); fallback npm install\n", err)
			cmd = exec.Command("npm", "install")
			cmd.Dir = ws
			cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
			return cmd.Run()
		}
		return err
	}
	return nil
}
