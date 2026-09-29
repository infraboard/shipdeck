package pipeline

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/infraboard/shipdeck/server/flow/agent"
	"github.com/infraboard/shipdeck/server/flow/task"
)

type memRunner struct {
	calls []string
	fail  map[string]error
	after func(*task.Task)
}

func (m *memRunner) RunTask(ctx context.Context, in *task.Task) (*task.Task, error) {
	m.calls = append(m.calls, in.Name)
	if err, ok := m.fail[in.Name]; ok {
		return in, err
	}
	if m.after != nil {
		m.after(in)
	}
	return in, nil
}

type memStore struct {
	pipelines int
	tasks     int
	saved     []string
	// claimRejectIDs：ClaimTaskRunning 对这些 id 返回 claimed=false（模拟并发已被领取）
	claimRejectIDs map[string]bool
}

func (m *memStore) SaveTask(ctx context.Context, t *task.Task) error {
	m.tasks++
	if t != nil {
		m.saved = append(m.saved, t.Id)
	}
	return nil
}

func (m *memStore) SavePipeline(ctx context.Context, p *PipelineTask) error {
	m.pipelines++
	return nil
}

func (m *memStore) ClaimTaskRunning(ctx context.Context, t *task.Task) (bool, error) {
	if m.claimRejectIDs[t.Id] {
		return false, nil
	}
	t.MarkedRunning()
	m.tasks++
	return true, nil
}

func TestOrchestratorAdvance_Linear(t *testing.T) {
	ignore := false
	p := NewPipelineTask(NewRunPipelineRequest())
	p.Tasks = []*task.Task{
		{TaskSpec: task.TaskSpec{Id: "1", Name: "a", AgentLable: map[string]string{"os": "linux"}, IgnoreError: &ignore}, TaskStatus: task.TaskStatus{Status: task.STATUS_PENDDING}},
		{TaskSpec: task.TaskSpec{Id: "2", Name: "b", DependsTasks: []string{"a"}, AgentLable: map[string]string{"os": "linux"}, IgnoreError: &ignore}, TaskStatus: task.TaskStatus{Status: task.STATUS_PENDDING}},
	}
	p.MarkedRunning()

	runner := &memRunner{fail: map[string]error{}}
	store := &memStore{}
	orch := &Orchestrator{Runner: runner, Tasks: store, Pipelines: store}

	if err := orch.Advance(context.Background(), p); err != nil {
		t.Fatal(err)
	}
	if len(runner.calls) != 1 || runner.calls[0] != "a" {
		t.Fatalf("calls=%v", runner.calls)
	}
	if p.Status != STATUS_RUNNING || len(p.CurrentRunningTaskIds) != 1 {
		t.Fatalf("status=%s running=%v", p.Status, p.CurrentRunningTaskIds)
	}

	// 模拟 a 成功上报
	a := p.GetTaskById("1")
	a.Success("ok")
	p.CurrentRunningTaskIds = []string{}
	if err := orch.Advance(context.Background(), p); err != nil {
		t.Fatal(err)
	}
	if len(runner.calls) != 2 || runner.calls[1] != "b" {
		t.Fatalf("calls=%v", runner.calls)
	}

	b := p.GetTaskById("2")
	b.Success("ok")
	p.CurrentRunningTaskIds = []string{}
	if err := orch.Advance(context.Background(), p); err != nil {
		t.Fatal(err)
	}
	if p.Status != STATUS_SUCCESS {
		t.Fatalf("want success, got %s", p.Status)
	}
}

func TestOrchestratorAdvance_IgnoreError(t *testing.T) {
	yes := true
	p := NewPipelineTask(NewRunPipelineRequest())
	p.Tasks = []*task.Task{
		{TaskSpec: task.TaskSpec{Id: "1", Name: "a", AgentLable: map[string]string{"os": "linux"}, IgnoreError: &yes}, TaskStatus: task.TaskStatus{Status: task.STATUS_PENDDING}},
		{TaskSpec: task.TaskSpec{Id: "2", Name: "b", DependsTasks: []string{"a"}, AgentLable: map[string]string{"os": "linux"}}, TaskStatus: task.TaskStatus{Status: task.STATUS_PENDDING}},
	}
	p.MarkedRunning()

	runner := &memRunner{fail: map[string]error{"a": fmt.Errorf("boom")}}
	store := &memStore{}
	orch := &Orchestrator{Runner: runner, Tasks: store, Pipelines: store}

	if err := orch.Advance(context.Background(), p); err != nil {
		t.Fatal(err)
	}
	// a 调度失败被 ignore → skip，同轮应继续调度 b
	if len(runner.calls) < 2 || runner.calls[1] != "b" {
		t.Fatalf("calls=%v", runner.calls)
	}
	a := p.GetTaskById("1")
	if a.Status != task.STATUS_SKIP {
		t.Fatalf("a status=%s", a.Status)
	}
}

func TestApplyReportedStatus_IgnoreError(t *testing.T) {
	yes := true
	t0 := &task.Task{
		TaskSpec:   task.TaskSpec{IgnoreError: &yes},
		TaskStatus: task.TaskStatus{Status: task.STATUS_RUNNING},
	}
	st := &task.TaskStatus{Status: task.STATUS_FAILED, Message: "x"}
	ApplyReportedStatus(t0, st)
	if t0.Status != task.STATUS_SKIP {
		t.Fatalf("got %s", t0.Status)
	}
}

func TestApplyReportedStatus_KeepsScheduleFields(t *testing.T) {
	agent := "agent-1"
	confirmed := true
	at := time.Now().Add(-time.Minute)
	start := at
	t0 := &task.Task{
		TaskStatus: task.TaskStatus{
			Status:              task.STATUS_RUNNING,
			ScheduledAgentId:    &agent,
			ScheduledConfirmed:  &confirmed,
			ScheduledAt:         &at,
			ScheduledConfirmTTL: 30,
			StartAt:             &start,
		},
	}
	st := &task.TaskStatus{Status: task.STATUS_SUCCESS, Message: "ok"}
	ApplyReportedStatus(t0, st)
	if t0.Status != task.STATUS_SUCCESS {
		t.Fatalf("status=%s", t0.Status)
	}
	if t0.ScheduledAgentId == nil || *t0.ScheduledAgentId != "agent-1" {
		t.Fatal("scheduled agent lost")
	}
	if t0.ScheduledConfirmed == nil || !*t0.ScheduledConfirmed {
		t.Fatal("confirmed lost")
	}
	if t0.ScheduledAt == nil || t0.ScheduledConfirmTTL != 30 {
		t.Fatal("schedule meta lost")
	}
	if t0.StartAt == nil {
		t.Fatal("start_at lost")
	}
}

func TestOrchestratorAdvance_ClaimRejectSkipsRun(t *testing.T) {
	ignore := false
	p := NewPipelineTask(NewRunPipelineRequest())
	p.Tasks = []*task.Task{
		{TaskSpec: task.TaskSpec{Id: "1", Name: "a", AgentLable: map[string]string{"os": "linux"}, IgnoreError: &ignore}, TaskStatus: task.TaskStatus{Status: task.STATUS_PENDDING}},
	}
	p.MarkedRunning()
	runner := &memRunner{}
	store := &memStore{claimRejectIDs: map[string]bool{"1": true}}
	orch := &Orchestrator{Runner: runner, Tasks: store, Pipelines: store}
	if err := orch.Advance(context.Background(), p); err != nil {
		t.Fatal(err)
	}
	if len(runner.calls) != 0 {
		t.Fatalf("should not run when claim rejected, calls=%v", runner.calls)
	}
	if p.Status != STATUS_RUNNING {
		t.Fatalf("claim reject should keep pipeline running, got %s", p.Status)
	}
	if p.GetTaskById("1").Status != task.STATUS_PENDDING {
		t.Fatal("local task must stay pending when claim fails")
	}
}

func TestOrchestratorAdvance_ParallelKeepsRunningSibling(t *testing.T) {
	ignore := false
	p := NewPipelineTask(NewRunPipelineRequest())
	p.Tasks = []*task.Task{
		{TaskSpec: task.TaskSpec{Id: "1", Name: "a", AgentLable: map[string]string{"os": "linux"}, IgnoreError: &ignore}, TaskStatus: task.TaskStatus{Status: task.STATUS_PENDDING}},
		{TaskSpec: task.TaskSpec{Id: "2", Name: "b", AgentLable: map[string]string{"os": "linux"}, IgnoreError: &ignore}, TaskStatus: task.TaskStatus{Status: task.STATUS_PENDDING}},
	}
	p.MarkedRunning()
	runner := &memRunner{}
	store := &memStore{}
	orch := &Orchestrator{Runner: runner, Tasks: store, Pipelines: store}
	if err := orch.Advance(context.Background(), p); err != nil {
		t.Fatal(err)
	}
	if len(runner.calls) != 2 {
		t.Fatalf("want both scheduled, calls=%v", runner.calls)
	}
	a := p.GetTaskById("1")
	a.Success("ok")
	if err := orch.Advance(context.Background(), p); err != nil {
		t.Fatal(err)
	}
	if p.Status != STATUS_RUNNING {
		t.Fatalf("sibling still running, status=%s", p.Status)
	}
	if len(p.CurrentRunningTaskIds) != 1 || p.CurrentRunningTaskIds[0] != "2" {
		t.Fatalf("running=%v", p.CurrentRunningTaskIds)
	}
	b := p.GetTaskById("2")
	b.Success("ok")
	if err := orch.Advance(context.Background(), p); err != nil {
		t.Fatal(err)
	}
	if p.Status != STATUS_SUCCESS {
		t.Fatalf("want success, got %s", p.Status)
	}
}

func TestOrchestratorAdvance_AuditDoesNotBlockSibling(t *testing.T) {
	ignore := false
	p := NewPipelineTask(NewRunPipelineRequest())
	p.Tasks = []*task.Task{
		{TaskSpec: task.TaskSpec{Id: "1", Name: "gate", AgentLable: map[string]string{"env_name": "dev"}, IgnoreError: &ignore}, TaskStatus: task.TaskStatus{Status: task.STATUS_PENDING_AUDIT}},
		{TaskSpec: task.TaskSpec{Id: "2", Name: "side", AgentLable: map[string]string{"env_name": "dev"}, IgnoreError: &ignore}, TaskStatus: task.TaskStatus{Status: task.STATUS_PENDDING}},
		{TaskSpec: task.TaskSpec{Id: "3", Name: "after", DependsTasks: []string{"gate"}, AgentLable: map[string]string{"env_name": "dev"}, IgnoreError: &ignore}, TaskStatus: task.TaskStatus{Status: task.STATUS_PENDDING}},
	}
	p.MarkedRunning()
	runner := &memRunner{}
	store := &memStore{}
	orch := &Orchestrator{Runner: runner, Tasks: store, Pipelines: store}
	if err := orch.Advance(context.Background(), p); err != nil {
		t.Fatal(err)
	}
	if p.Status != STATUS_RUNNING {
		t.Fatalf("audit must keep pipeline running, got %s", p.Status)
	}
	if len(p.CurrentAuditTaskIds) != 1 || p.CurrentAuditTaskIds[0] != "1" {
		t.Fatalf("audit ids=%v", p.CurrentAuditTaskIds)
	}
	if len(runner.calls) != 1 || runner.calls[0] != "side" {
		t.Fatalf("want only unrelated sibling, calls=%v", runner.calls)
	}
	if p.GetTaskById("3").Status != task.STATUS_PENDDING {
		t.Fatal("dependent of audit must stay pending")
	}
}

func TestOrchestratorAdvance_QueueFullFailsStepKeepsSibling(t *testing.T) {
	ignore := false
	p := NewPipelineTask(NewRunPipelineRequest())
	p.Tasks = []*task.Task{
		{TaskSpec: task.TaskSpec{Id: "1", Name: "a", AgentLable: map[string]string{"env_name": "dev"}, IgnoreError: &ignore}, TaskStatus: task.TaskStatus{Status: task.STATUS_PENDDING}},
		{TaskSpec: task.TaskSpec{Id: "2", Name: "b", AgentLable: map[string]string{"env_name": "dev"}, IgnoreError: &ignore}, TaskStatus: task.TaskStatus{Status: task.STATUS_PENDDING}},
	}
	p.MarkedRunning()
	runner := &memRunner{fail: map[string]error{
		"a": agent.NewError(agent.CodeQueueFull, "max_queued_per_env exceeded"),
	}}
	store := &memStore{}
	orch := &Orchestrator{Runner: runner, Tasks: store, Pipelines: store}
	if err := orch.Advance(context.Background(), p); err != nil {
		t.Fatal(err)
	}
	if p.Status != STATUS_RUNNING {
		t.Fatalf("QUEUE_FULL must not sink whole pipeline while sibling can run, got %s", p.Status)
	}
	a := p.GetTaskById("1")
	if a.Status != task.STATUS_FAILED || a.FailCode() != agent.CodeQueueFull {
		t.Fatalf("a status=%s code=%s", a.Status, a.FailCode())
	}
	if len(runner.calls) < 2 {
		t.Fatalf("want sibling scheduled, calls=%v", runner.calls)
	}
}

func TestOrchestratorAdvance_QueueFullRunsOnFailureBranch(t *testing.T) {
	ignore := false
	p := NewPipelineTask(NewRunPipelineRequest())
	p.Tasks = []*task.Task{
		{TaskSpec: task.TaskSpec{Id: "1", Name: "a", AgentLable: map[string]string{"env_name": "dev"}, IgnoreError: &ignore}, TaskStatus: task.TaskStatus{Status: task.STATUS_PENDDING}},
		{TaskSpec: task.TaskSpec{Id: "2", Name: "cleanup", DependsTasks: []string{"a"}, WhenCondition: "on_failure", AgentLable: map[string]string{"env_name": "dev"}, IgnoreError: &ignore}, TaskStatus: task.TaskStatus{Status: task.STATUS_PENDDING}},
	}
	p.MarkedRunning()
	runner := &memRunner{fail: map[string]error{
		"a": agent.NewError(agent.CodePresenceUnavailable, "redis down"),
	}}
	store := &memStore{}
	orch := &Orchestrator{Runner: runner, Tasks: store, Pipelines: store}
	if err := orch.Advance(context.Background(), p); err != nil {
		t.Fatal(err)
	}
	if p.GetTaskById("1").FailCode() != agent.CodePresenceUnavailable {
		t.Fatalf("code=%s", p.GetTaskById("1").FailCode())
	}
	if len(runner.calls) < 2 || runner.calls[len(runner.calls)-1] != "cleanup" {
		t.Fatalf("on_failure should run after QUEUE/Presence fail, calls=%v", runner.calls)
	}
	if p.Status != STATUS_RUNNING {
		t.Fatalf("cleanup scheduled, want running got %s", p.Status)
	}
}

func TestOrchestratorAdvance_OccupancyKeepsPipelineRunning(t *testing.T) {
	ignore := false
	p := NewPipelineTask(NewRunPipelineRequest())
	p.Tasks = []*task.Task{
		{TaskSpec: task.TaskSpec{Id: "1", Name: "a", AgentLable: map[string]string{"env_name": "dev"}, IgnoreError: &ignore}, TaskStatus: task.TaskStatus{Status: task.STATUS_PENDDING}},
		{TaskSpec: task.TaskSpec{Id: "2", Name: "b", DependsTasks: []string{"a"}, AgentLable: map[string]string{"env_name": "dev"}, IgnoreError: &ignore}, TaskStatus: task.TaskStatus{Status: task.STATUS_PENDDING}},
	}
	p.MarkedRunning()

	deadline := time.Now().Add(time.Hour)
	runner := &memRunner{
		after: func(in *task.Task) {
			in.MarkCapacityWait(task.WaitReasonOccupancy, deadline, time.Now())
			in.Message = "等待空位"
		},
	}
	store := &memStore{}
	orch := &Orchestrator{Runner: runner, Tasks: store, Pipelines: store}
	if err := orch.Advance(context.Background(), p); err != nil {
		t.Fatal(err)
	}
	if p.Status != STATUS_RUNNING {
		t.Fatalf("occupancy must not fail pipeline, got %s", p.Status)
	}
	a := p.GetTaskById("1")
	if a.Status != task.STATUS_QUEUED || a.WaitReason != task.WaitReasonOccupancy {
		t.Fatalf("a status=%s reason=%s", a.Status, a.WaitReason)
	}
	if len(p.CurrentRunningTaskIds) != 1 || p.CurrentRunningTaskIds[0] != "1" {
		t.Fatalf("running=%v", p.CurrentRunningTaskIds)
	}
}

func TestAdvanceDoesNotRewriteUnchangedSiblings(t *testing.T) {
	ignore := false
	p := NewPipelineTask(NewRunPipelineRequest())
	p.Tasks = []*task.Task{
		{TaskSpec: task.TaskSpec{Id: "push", Name: "push_0", IgnoreError: &ignore}, TaskStatus: task.TaskStatus{Status: task.STATUS_SUCCESS}},
		{TaskSpec: task.TaskSpec{Id: "reg", Name: "register_0", DependsTasks: []string{"push_0"}, WhenCondition: "never", IgnoreError: &ignore}, TaskStatus: task.TaskStatus{Status: task.STATUS_PENDDING}},
		{TaskSpec: task.TaskSpec{Id: "sibling", Name: "push_1", IgnoreError: &ignore}, TaskStatus: task.TaskStatus{Status: task.STATUS_RUNNING}},
	}
	p.MarkedRunning()

	store := &memStore{}
	orch := &Orchestrator{Runner: &memRunner{}, Tasks: store, Pipelines: store}
	if err := orch.Advance(context.Background(), p); err != nil {
		t.Fatal(err)
	}
	reg := p.GetTaskById("reg")
	if reg.Status != task.STATUS_SKIP {
		t.Fatalf("when=never should skip register, got %s", reg.Status)
	}
	for _, id := range store.saved {
		if id == "push" || id == "sibling" {
			t.Fatalf("unchanged task %s was saved: %v", id, store.saved)
		}
	}
	found := false
	for _, id := range store.saved {
		if id == "reg" {
			found = true
		}
	}
	if !found {
		t.Fatalf("skipped register was not persisted: %v", store.saved)
	}
}
