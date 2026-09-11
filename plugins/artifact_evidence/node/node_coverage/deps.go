package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

// ensureNpmInstall：流水线 clone 后通常没有 node_modules；有则跳过。
func ensureNpmInstall(workspace string) error {
	ws := filepath.Clean(workspace)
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
		// ci 失败时回退 install（lock 与 package 不一致时）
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
