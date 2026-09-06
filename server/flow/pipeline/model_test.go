package pipeline

import (
	"testing"

	"github.com/infraboard/shipdeck/server/flow/pipeline/dag"
	"github.com/infraboard/shipdeck/server/flow/task"
)

func TestGenTaskID_ForceNamespaceAndNodeName(t *testing.T) {
	req := NewRunPipelineRequest()
	req.Namespace = "ns-a"
	p := NewPipelineTask(req)
	p.RunBy = "alice"
	p.Tasks = []*task.Task{
		{TaskSpec: task.TaskSpec{Name: "build", Namespace: "wrong"}},
	}
	p.GenTaskID()
	tk := p.Tasks[0]
	if tk.Namespace != "ns-a" {
		t.Fatalf("namespace=%s", tk.Namespace)
	}
	if tk.PipelineTaskId != p.Id {
		t.Fatalf("pipeline_task_id=%s", tk.PipelineTaskId)
	}
	if tk.NodeName != "build" {
		t.Fatalf("node_name=%s", tk.NodeName)
	}
	if tk.RunBy != "alice" {
		t.Fatalf("run_by=%s", tk.RunBy)
	}
}

func TestBackfillTriggerRefId_FromLabels(t *testing.T) {
	req := NewRunPipelineRequest()
	req.TriggerSource = TRIGGER_SOURCE_CRON
	req.Labels = map[string]string{"cron_schedule_id": "sched-1"}
	p := NewPipelineTask(req)
	p.InitEmbeddedFields()
	if p.TriggerRefId != "sched-1" {
		t.Fatalf("trigger_ref_id=%q", p.TriggerRefId)
	}
}

func TestBuiltinParamTaskID(t *testing.T) {
	p := NewPipelineTask(NewRunPipelineRequest())
	self := &task.Task{TaskSpec: task.TaskSpec{Id: "task-abc", NodeName: "release"}}
	got := p.resolveVariableValueForTask("${task_id}", self)
	if got != "task-abc" {
		t.Fatalf("task_id=%q", got)
	}
}

func TestInjectOutputParams_UsesTemplateOnRerun(t *testing.T) {
	p := NewPipelineTask(NewRunPipelineRequest())
	p.Params = PipelineRunParams{{Name: "env", Value: "prod"}}
	up := &task.Task{
		TaskSpec: task.TaskSpec{Name: "build", NodeName: "build"},
		TaskStatus: task.TaskStatus{
			Status: task.STATUS_SUCCESS,
			Output: map[string]string{"image": "app:1"},
		},
	}
	cur := &task.Task{
		TaskSpec: task.TaskSpec{
			Name:     "deploy",
			NodeName: "deploy",
			InputParams: map[string]string{
				"image": "resolved-old",
				"env":   "dev",
			},
			InputParamsTemplate: map[string]string{
				"image": "${build.image}",
				"env":   "${env}",
			},
		},
	}
	p.Tasks = []*task.Task{up, cur}
	p.InjectOutputParams(cur)
	if cur.InputParams["image"] != "app:1" {
		t.Fatalf("image=%q", cur.InputParams["image"])
	}
	if cur.InputParams["env"] != "prod" {
		t.Fatalf("env=%q", cur.InputParams["env"])
	}
}

func TestGetTaskByName_UsesNodeName(t *testing.T) {
	p := NewPipelineTask(NewRunPipelineRequest())
	p.Tasks = []*task.Task{
		{TaskSpec: task.TaskSpec{Name: "docker_runner", NodeName: "build"}},
	}
	if p.getTaskByName("build") == nil {
		t.Fatal("should find by node_name")
	}
	if p.getTaskByName("docker_runner") != nil {
		t.Fatal("should not match runner name when node_name set")
	}
}

func TestMapDAGStatus(t *testing.T) {
	if MapDAGStatus(dag.DAGStatusSuccess) != STATUS_SUCCESS {
		t.Fatal("success")
	}
	if MapDAGStatus(dag.DAGStatusRunning) != STATUS_RUNNING {
		t.Fatal("running")
	}
	if MapDAGStatus(dag.DAGStatusFailed) != STATUS_FAILED {
		t.Fatal("failed")
	}
}
