package pipeline

import (
	"testing"

	"github.com/infraboard/shipdeck/server/flow/task"
)

func TestResolveWorkspaceObjectURI(t *testing.T) {
	got := ResolveWorkspaceObjectURI("https://blob.example/ws/", "pid-1")
	want := "https://blob.example/ws/pid-1.tar.gz"
	if got != want {
		t.Fatalf("got %s want %s", got, want)
	}
}

func TestValidateWorkspaceObjectURI(t *testing.T) {
	if err := ValidateWorkspaceObjectURI("https://example.com/ws"); err != nil {
		t.Fatal(err)
	}
	if err := ValidateWorkspaceObjectURI("s3://bucket/ws"); err == nil {
		t.Fatal("s3 should be rejected in Phase 3")
	}
	if err := ValidateWorkspaceObjectURI(""); err == nil {
		t.Fatal("empty should fail")
	}
}

func TestSoftWorkspaceAffinity(t *testing.T) {
	p := NewPipelineTask(NewRunPipelineRequest())
	if SoftWorkspaceAffinity(p) {
		t.Fatal("local should not be soft")
	}
	p.WorkspaceBackend = WORKSPACE_BACKEND_OBJECT_STORAGE
	if !SoftWorkspaceAffinity(p) {
		t.Fatal("object_storage should be soft")
	}
}

func TestInjectWorkspaceEnv(t *testing.T) {
	p := NewPipelineTask(NewRunPipelineRequest())
	p.Id = "run-1"
	p.WorkspaceBackend = WORKSPACE_BACKEND_OBJECT_STORAGE
	p.WorkspaceObjectURI = "https://blob.example/ws"
	tk := &task.Task{}
	InjectWorkspaceEnv(p, tk)
	if tk.InputParams["WORKSPACE_BACKEND"] != "object_storage" {
		t.Fatalf("%v", tk.InputParams)
	}
	if tk.InputParams["WORKSPACE_URI"] != "https://blob.example/ws/run-1.tar.gz" {
		t.Fatalf("%v", tk.InputParams)
	}
}
