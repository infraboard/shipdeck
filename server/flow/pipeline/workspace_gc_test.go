package pipeline

import "testing"

func TestShouldWorkspaceGC(t *testing.T) {
	p := NewPipelineTask(NewRunPipelineRequest())
	p.WorkspaceGC = WORKSPACE_GC_ON_SUCCESS
	p.MarkedSuccess()
	if !ShouldWorkspaceGC(p) {
		t.Fatal("on_success + success should gc")
	}
	p.MarkedFailed("x")
	if ShouldWorkspaceGC(p) {
		t.Fatal("on_success + failed should not gc")
	}
	p.WorkspaceGC = WORKSPACE_GC_ON_TERMINAL
	if !ShouldWorkspaceGC(p) {
		t.Fatal("on_terminal + failed should gc")
	}
	p.WorkspaceGC = WORKSPACE_GC_RETAIN
	p.MarkedSuccess()
	if ShouldWorkspaceGC(p) {
		t.Fatal("retain should not gc")
	}
}

func TestResolveWorkspaceGCAgent(t *testing.T) {
	p := NewPipelineTask(NewRunPipelineRequest())
	p.WorkspaceAnchorAgentId = "agent-A"
	if got := ResolveWorkspaceGCAgent(p); got != "agent-A" {
		t.Fatalf("got %s", got)
	}
}
