package dockerrunner

import (
	"os/exec"
	"strings"
	"testing"
	"time"
)

func requireDocker(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("docker"); err != nil {
		t.Skip("docker not in PATH")
	}
	if err := exec.Command("docker", "info").Run(); err != nil {
		t.Skip("docker daemon not reachable")
	}
}

func TestCancelGracefulDockerStop(t *testing.T) {
	requireDocker(t)
	taskID := "stop-" + strings.ReplaceAll(time.Now().Format("150405.000000"), ".", "")
	name := ContainerName(taskID)
	out, err := exec.Command("docker", "run", "-d", "--name", name, "--init",
		"alpine:3.20", "sleep", "120").CombinedOutput()
	if err != nil {
		t.Skipf("docker run: %s %v", out, err)
	}
	t.Cleanup(func() { _ = exec.Command("docker", "rm", "-f", name).Run() })

	if err := (&DockerRunner{}).Cancel(taskID, "graceful", time.Second); err != nil {
		t.Fatalf("docker stop -t: %v", err)
	}
	inspect, err := exec.Command("docker", "inspect", "-f", "{{.State.Running}}", name).Output()
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(string(inspect)) != "false" {
		t.Fatalf("graceful cancel 必须 docker stop, running=%s", inspect)
	}
}

func TestCancelForceDockerKill(t *testing.T) {
	requireDocker(t)
	taskID := "kill-" + strings.ReplaceAll(time.Now().Format("150405.000000"), ".", "")
	name := ContainerName(taskID)
	out, err := exec.Command("docker", "run", "-d", "--name", name, "--init",
		"alpine:3.20", "sleep", "120").CombinedOutput()
	if err != nil {
		t.Skipf("docker run: %s %v", out, err)
	}
	t.Cleanup(func() { _ = exec.Command("docker", "rm", "-f", name).Run() })

	if err := (&DockerRunner{}).Cancel(taskID, "force", 0); err != nil {
		t.Fatal(err)
	}
	if err := exec.Command("docker", "inspect", name).Run(); err == nil {
		t.Fatal("force cancel 必须 docker rm -f")
	}
}
