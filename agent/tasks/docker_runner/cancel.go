package dockerrunner

import (
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/agent/script"
)

func ContainerName(taskID string) string {
	return script.DockerContainerName(taskID)
}

func (t *DockerRunner) Cancel(taskID, mode string, grace time.Duration) error {
	name := ContainerName(taskID)
	if strings.TrimSpace(name) == "" {
		return nil
	}
	if strings.EqualFold(strings.TrimSpace(mode), "force") {
		_ = exec.Command("docker", "kill", name).Run()
		_ = exec.Command("docker", "rm", "-f", name).Run()
		return nil
	}
	sec := int(grace / time.Second)
	if sec <= 0 {
		sec = 30
	}
	return exec.Command("docker", "stop", "-t", strconv.Itoa(sec), name).Run()
}
