package script_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/infraboard/shipdeck/agent/script"
	"github.com/infraboard/shipdeck/agent/test"
)

func TestDockerContainerName(t *testing.T) {
	name := script.DockerContainerName("a1b2c3d4-e5f6-7890-abcd-ef1234567890")
	if name != "devops-a1b2c3d4e5f67890abcdef1234567890" {
		t.Fatalf("name=%s", name)
	}
}

func TestCancelGracefulTERMThenExit(t *testing.T) {
	test.Setup()
	wd := "cancel-grace-" + time.Now().Format("150405.000")
	req := script.NewExecuteScriptRequest("sleep_n.sh", []string{"20"})
	req.SetWorkDir(wd)
	req.SetTimeout(30 * time.Second)
	req.SetTerminationGrace(1 * time.Second)
	req.SetLogFile("stdout.txt")
	req.SetTags(map[string]string{"task_id": wd})

	done := make(chan *script.ExecutionResult, 1)
	go func() {
		resp, _ := script.ExecuteScript(t.Context(), req)
		done <- resp
	}()

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if script.CancelScriptByTaskID(wd, "graceful", time.Second) {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}

	select {
	case resp := <-done:
		if resp == nil {
			t.Fatal("nil result")
		}
		if !resp.Canceled {
			t.Fatalf("expected canceled, got %+v", resp)
		}
	case <-time.After(8 * time.Second):
		t.Fatal("cancel did not finish within grace")
	}
}

func TestCancelGracefulTERMThenSIGKILL(t *testing.T) {
	test.Setup()
	wd := "cancel-kill-" + time.Now().Format("150405.000")
	req := script.NewExecuteScriptRequest("trap_term.sh", []string{"20"})
	req.SetWorkDir(wd)
	req.SetTimeout(30 * time.Second)
	req.SetTerminationGrace(1 * time.Second)
	req.SetLogFile("stdout.txt")
	req.SetTags(map[string]string{"task_id": wd})

	done := make(chan *script.ExecutionResult, 1)
	go func() {
		resp, _ := script.ExecuteScript(t.Context(), req)
		done <- resp
	}()

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if script.CancelScriptByTaskID(wd, "graceful", time.Second) {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}

	select {
	case resp := <-done:
		if resp == nil {
			t.Fatal("nil result")
		}
		if !resp.Canceled {
			t.Fatalf("expected canceled, got %+v", resp)
		}
		if resp.ExitCode != 137 && resp.ExitCode != -1 {
			t.Fatalf("ignore TERM 后应变 SIGKILL (137), exit=%d", resp.ExitCode)
		}
	case <-time.After(8 * time.Second):
		t.Fatal("SIGKILL path did not finish")
	}
}

func TestReapFileRoundtrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "t.json")
	if err := os.WriteFile(path, []byte(`{"task_id":"x","pgid":1}`), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatal(err)
	}
}
