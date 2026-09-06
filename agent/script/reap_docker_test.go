package script_test

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/infraboard/shipdeck/agent/script"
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

func dockerIDsByLabel(t *testing.T, agentID string) []string {
	t.Helper()
	out, err := exec.Command("docker", "ps", "-aq", "--filter", "label=devops.agent_id="+agentID).Output()
	if err != nil {
		t.Fatalf("docker ps: %v", err)
	}
	return strings.Fields(string(out))
}

func TestReapOnStartDeletesLedgerFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "dead.json")
	body, err := json.Marshal(map[string]any{"task_id": "dead", "pgid": 1 << 30, "started_at": time.Now()})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, body, 0644); err != nil {
		t.Fatal(err)
	}
	ex := &script.ScriptExcutor{ReapDirPrefix: dir}
	ex.ReapOnStart()
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("reap file must be removed, err=%v", err)
	}
}

func TestReapOnStartRemovesLabeledContainer(t *testing.T) {
	requireDocker(t)
	agentID := "reap-" + strings.ReplaceAll(time.Now().Format("150405.000000"), ".", "")
	name := script.DockerContainerName("label-" + agentID)
	t.Setenv("AGENT_ID", agentID)
	out, err := exec.Command("docker", "run", "-d", "--name", name, "--init",
		"--label", "devops.agent_id="+agentID,
		"alpine:3.20", "sleep", "120").CombinedOutput()
	if err != nil {
		t.Skipf("docker run: %s %v", out, err)
	}
	t.Cleanup(func() { _ = exec.Command("docker", "rm", "-f", name).Run() })
	if n := len(dockerIDsByLabel(t, agentID)); n != 1 {
		t.Fatalf("setup want 1 container, got %d", n)
	}

	ex := &script.ScriptExcutor{ReapDirPrefix: t.TempDir()}
	ex.ReapOnStart()
	if n := len(dockerIDsByLabel(t, agentID)); n != 0 {
		t.Fatalf("启动 reap 必须按 label 收尸, leftover=%d", n)
	}
}

func TestReapOnStartRemovesNamedContainerFromLedger(t *testing.T) {
	requireDocker(t)
	taskID := "ledger-" + strings.ReplaceAll(time.Now().Format("150405.000000"), ".", "")
	name := script.DockerContainerName(taskID)
	out, err := exec.Command("docker", "run", "-d", "--name", name, "--init",
		"alpine:3.20", "sleep", "120").CombinedOutput()
	if err != nil {
		t.Skipf("docker run: %s %v", out, err)
	}
	t.Cleanup(func() { _ = exec.Command("docker", "rm", "-f", name).Run() })

	dir := t.TempDir()
	body, err := json.Marshal(map[string]any{"task_id": taskID, "pgid": 1 << 30})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, taskID+".json"), body, 0644); err != nil {
		t.Fatal(err)
	}
	ex := &script.ScriptExcutor{ReapDirPrefix: dir}
	ex.ReapOnStart()
	if err := exec.Command("docker", "inspect", name).Run(); err == nil {
		t.Fatal("ledger reap 必须 docker rm -f 命名容器")
	}
}
