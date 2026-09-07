package pipeline

import (
	"context"
	"testing"

	"github.com/infraboard/shipdeck/server/flow/task"
)

func TestEffectiveWorkspaceAffinity(t *testing.T) {
	p := NewPipelineTask(NewRunPipelineRequest())
	p.WorkspaceAffinity = WORKSPACE_AFFINITY_NONE

	t.Run("default none", func(t *testing.T) {
		tk := &task.Task{TaskSpec: task.TaskSpec{}}
		got, err := EffectiveWorkspaceAffinity(p, tk)
		if err != nil || got != string(WORKSPACE_AFFINITY_NONE) {
			t.Fatalf("got=%s err=%v", got, err)
		}
	})

	t.Run("uses_workspace implies pipeline", func(t *testing.T) {
		tk := &task.Task{TaskSpec: task.TaskSpec{UsesWorkspace: true}}
		got, err := EffectiveWorkspaceAffinity(p, tk)
		if err != nil || got != string(WORKSPACE_AFFINITY_PIPELINE) {
			t.Fatalf("got=%s err=%v", got, err)
		}
	})

	t.Run("uses_workspace vs none conflict", func(t *testing.T) {
		tk := &task.Task{TaskSpec: task.TaskSpec{UsesWorkspace: true, WorkspaceAffinity: "none"}}
		if _, err := EffectiveWorkspaceAffinity(p, tk); err == nil {
			t.Fatal("expected conflict error")
		}
	})

	t.Run("inherit pipeline default", func(t *testing.T) {
		p2 := NewPipelineTask(NewRunPipelineRequest())
		p2.WorkspaceAffinity = WORKSPACE_AFFINITY_PIPELINE
		tk := &task.Task{TaskSpec: task.TaskSpec{}}
		got, err := EffectiveWorkspaceAffinity(p2, tk)
		if err != nil || got != string(WORKSPACE_AFFINITY_PIPELINE) {
			t.Fatalf("got=%s err=%v", got, err)
		}
	})

	t.Run("same_as", func(t *testing.T) {
		tk := &task.Task{TaskSpec: task.TaskSpec{WorkspaceAffinity: "same_as:build"}}
		got, err := EffectiveWorkspaceAffinity(p, tk)
		if err != nil || got != "same_as:build" {
			t.Fatalf("got=%s err=%v", got, err)
		}
	})
}

func TestOrchestratorAdvance_WorkspaceStickyChain(t *testing.T) {
	ignore := false
	p := NewPipelineTask(NewRunPipelineRequest())
	p.Tasks = []*task.Task{
		{TaskSpec: task.TaskSpec{Id: "1", Name: "clone", UsesWorkspace: true, AgentLable: map[string]string{"env_name": "dev"}, IgnoreError: &ignore}, TaskStatus: task.TaskStatus{Status: task.STATUS_PENDDING}},
		{TaskSpec: task.TaskSpec{Id: "2", Name: "build", DependsTasks: []string{"clone"}, UsesWorkspace: true, AgentLable: map[string]string{"env_name": "dev"}, IgnoreError: &ignore}, TaskStatus: task.TaskStatus{Status: task.STATUS_PENDDING}},
	}
	p.MarkedRunning()

	runner := &memRunner{after: func(tk *task.Task) {
		tk.SetScheduledAgentId("agent-A")
	}}
	store := &memStore{}
	orch := &Orchestrator{Runner: runner, Tasks: store, Pipelines: store}

	if err := orch.Advance(context.Background(), p); err != nil {
		t.Fatal(err)
	}
	if p.WorkspaceAnchorAgentId != "agent-A" {
		t.Fatalf("anchor=%q", p.WorkspaceAnchorAgentId)
	}
	clone := p.GetTaskById("1")
	clone.Success("ok")
	p.CurrentRunningTaskIds = []string{}

	if err := orch.Advance(context.Background(), p); err != nil {
		t.Fatal(err)
	}
	build := p.GetTaskById("2")
	if build.ScheduleAgent != "agent-A" {
		t.Fatalf("build schedule_agent=%q want agent-A", build.ScheduleAgent)
	}
}

func TestOrchestratorAdvance_WorkspaceParallelSingleFlight(t *testing.T) {
	ignore := false
	p := NewPipelineTask(NewRunPipelineRequest())
	p.Tasks = []*task.Task{
		{TaskSpec: task.TaskSpec{Id: "1", Name: "a", UsesWorkspace: true, AgentLable: map[string]string{"env_name": "dev"}, IgnoreError: &ignore}, TaskStatus: task.TaskStatus{Status: task.STATUS_PENDDING}},
		{TaskSpec: task.TaskSpec{Id: "2", Name: "b", UsesWorkspace: true, AgentLable: map[string]string{"env_name": "dev"}, IgnoreError: &ignore}, TaskStatus: task.TaskStatus{Status: task.STATUS_PENDDING}},
	}
	p.MarkedRunning()
	runner := &memRunner{after: func(tk *task.Task) {
		tk.SetScheduledAgentId("agent-A")
	}}
	store := &memStore{}
	orch := &Orchestrator{Runner: runner, Tasks: store, Pipelines: store}
	if err := orch.Advance(context.Background(), p); err != nil {
		t.Fatal(err)
	}
	// 首步自由选锚并写入；同轮后续 sticky 钉住同一 Agent（不必再 defer）
	if len(runner.calls) != 2 {
		t.Fatalf("want both after anchor set in-round, calls=%v", runner.calls)
	}
	if p.WorkspaceAnchorAgentId != "agent-A" {
		t.Fatalf("anchor=%q", p.WorkspaceAnchorAgentId)
	}
	if p.GetTaskById("2").ScheduleAgent != "agent-A" {
		t.Fatalf("sibling schedule_agent=%q", p.GetTaskById("2").ScheduleAgent)
	}
}

func TestOrchestratorAdvance_WorkspaceDeferWithoutAgentYet(t *testing.T) {
	ignore := false
	p := NewPipelineTask(NewRunPipelineRequest())
	p.Tasks = []*task.Task{
		{TaskSpec: task.TaskSpec{Id: "1", Name: "a", UsesWorkspace: true, AgentLable: map[string]string{"env_name": "dev"}, IgnoreError: &ignore}, TaskStatus: task.TaskStatus{Status: task.STATUS_PENDDING}},
		{TaskSpec: task.TaskSpec{Id: "2", Name: "b", UsesWorkspace: true, AgentLable: map[string]string{"env_name": "dev"}, IgnoreError: &ignore}, TaskStatus: task.TaskStatus{Status: task.STATUS_PENDDING}},
	}
	p.MarkedRunning()
	// RunTask 未带回 ScheduledAgentId，锚点写不进去 → 同轮第二步 defer
	runner := &memRunner{}
	store := &memStore{}
	orch := &Orchestrator{Runner: runner, Tasks: store, Pipelines: store}
	if err := orch.Advance(context.Background(), p); err != nil {
		t.Fatal(err)
	}
	if len(runner.calls) != 1 {
		t.Fatalf("want single-flight while anchor empty, calls=%v", runner.calls)
	}
	if p.GetTaskById("2").Status != task.STATUS_PENDDING {
		t.Fatalf("deferred sibling status=%s", p.GetTaskById("2").Status)
	}
}

func TestOrchestratorAdvance_ManualScheduleConflictsAnchor(t *testing.T) {
	ignore := false
	p := NewPipelineTask(NewRunPipelineRequest())
	p.WorkspaceAnchorAgentId = "agent-A"
	p.Tasks = []*task.Task{
		{TaskSpec: task.TaskSpec{Id: "1", Name: "build", UsesWorkspace: true, ScheduleAgent: "agent-B", AgentLable: map[string]string{"env_name": "dev"}, IgnoreError: &ignore}, TaskStatus: task.TaskStatus{Status: task.STATUS_PENDDING}},
	}
	p.MarkedRunning()
	runner := &memRunner{}
	store := &memStore{}
	orch := &Orchestrator{Runner: runner, Tasks: store, Pipelines: store}
	if err := orch.Advance(context.Background(), p); err != nil {
		t.Fatal(err)
	}
	if len(runner.calls) != 0 {
		t.Fatalf("should not schedule on conflict, calls=%v", runner.calls)
	}
	tk := p.GetTaskById("1")
	if tk.Status != task.STATUS_FAILED {
		t.Fatalf("status=%s msg=%s", tk.Status, tk.Message)
	}
}

func TestResolveWorkspaceAffinity_SoftPreferAnchor(t *testing.T) {
	ignore := false
	p := NewPipelineTask(NewRunPipelineRequest())
	p.WorkspaceBackend = WORKSPACE_BACKEND_OBJECT_STORAGE
	p.WorkspaceObjectURI = "https://blob.example/ws"
	p.WorkspaceAnchorAgentId = "agent-A"
	tk := &task.Task{
		TaskSpec:   task.TaskSpec{Id: "1", Name: "build", UsesWorkspace: true, AgentLable: map[string]string{"env_name": "dev"}, IgnoreError: &ignore},
		TaskStatus: task.TaskStatus{Status: task.STATUS_PENDDING},
	}
	d, err := ResolveWorkspaceAffinity(p, tk, false)
	if err != nil {
		t.Fatal(err)
	}
	if !d.Soft || tk.ScheduleAgent != "agent-A" {
		t.Fatalf("soft=%v agent=%s", d.Soft, tk.ScheduleAgent)
	}
}

func TestOrchestratorAdvance_SameAsNode(t *testing.T) {
	ignore := false
	agentA := "agent-A"
	p := NewPipelineTask(NewRunPipelineRequest())
	p.Tasks = []*task.Task{
		{TaskSpec: task.TaskSpec{Id: "1", Name: "clone", AgentLable: map[string]string{"env_name": "dev"}, IgnoreError: &ignore}, TaskStatus: task.TaskStatus{Status: task.STATUS_SUCCESS, ScheduledAgentId: &agentA}},
		{TaskSpec: task.TaskSpec{Id: "2", Name: "build", DependsTasks: []string{"clone"}, WorkspaceAffinity: "same_as:clone", AgentLable: map[string]string{"env_name": "dev"}, IgnoreError: &ignore}, TaskStatus: task.TaskStatus{Status: task.STATUS_PENDDING}},
	}
	p.MarkedRunning()
	runner := &memRunner{}
	store := &memStore{}
	orch := &Orchestrator{Runner: runner, Tasks: store, Pipelines: store}
	if err := orch.Advance(context.Background(), p); err != nil {
		t.Fatal(err)
	}
	build := p.GetTaskById("2")
	if build.ScheduleAgent != "agent-A" {
		t.Fatalf("schedule_agent=%q", build.ScheduleAgent)
	}
}
