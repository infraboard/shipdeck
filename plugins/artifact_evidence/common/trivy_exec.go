package common

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"time"
)

// RunTrivy runs trivy, streams its stderr to the task log, and prints a heartbeat
// while it is still working. hardLimit kills the process group so a stuck scan
// cannot stay silent until the job timeout.
func RunTrivy(label string, args []string, hardLimit time.Duration) ([]byte, error) {
	if hardLimit <= 0 {
		hardLimit = 20 * time.Minute
	}
	fmt.Fprintf(os.Stderr, "[%s] 开始执行 trivy，硬超时 %s。扫描结束前每 15 秒报一次进度。\n", label, hardLimit)
	fmt.Fprintf(os.Stderr, "[%s] trivy %s\n", label, strings.Join(args, " "))

	cmd := exec.Command("trivy", args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = io.MultiWriter(os.Stderr, &stderr)
	if err := cmd.Start(); err != nil {
		return nil, err
	}

	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()

	tick := time.NewTicker(15 * time.Second)
	defer tick.Stop()
	deadline := time.NewTimer(hardLimit)
	defer deadline.Stop()
	start := time.Now()

	for {
		select {
		case runErr := <-done:
			fmt.Fprintf(os.Stderr, "[%s] trivy 结束，用时 %s，标准输出 %d 字节", label, time.Since(start).Round(time.Second), stdout.Len())
			if runErr != nil {
				fmt.Fprintf(os.Stderr, "，退出 %v", runErr)
			}
			fmt.Fprintln(os.Stderr)
			return stdout.Bytes(), withStderr(runErr, stderr.Bytes())
		case <-tick.C:
			fmt.Fprintf(os.Stderr, "[%s] 仍在运行，已等待 %s。常见是在下载漏洞库，或从本机 Docker 导出镜像层，这期间还没有扫描结果。\n", label, time.Since(start).Round(time.Second))
		case <-deadline.C:
			fmt.Fprintf(os.Stderr, "[%s] 已超过 %s 仍未结束，强制停止 trivy。\n", label, hardLimit)
			_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
			runErr := <-done
			if runErr == nil {
				runErr = fmt.Errorf("killed after %s", hardLimit)
			} else {
				runErr = fmt.Errorf("killed after %s: %w", hardLimit, runErr)
			}
			return stdout.Bytes(), withStderr(runErr, stderr.Bytes())
		}
	}
}

func withStderr(err error, stderr []byte) error {
	if err == nil {
		return nil
	}
	msg := strings.TrimSpace(string(stderr))
	if msg == "" {
		return err
	}
	if len(msg) > 400 {
		msg = msg[len(msg)-400:]
	}
	return fmt.Errorf("%w; stderr=%s", err, msg)
}
