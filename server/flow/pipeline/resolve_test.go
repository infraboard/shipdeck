package pipeline

import (
	"testing"

	"github.com/infraboard/shipdeck/server/flow/task"
)

func TestResolveValue_TaskAndGlobal(t *testing.T) {
	p := NewPipelineTask(NewRunPipelineRequest())
	p.Params = PipelineRunParams{
		{Name: "env", Value: "prod"},
	}
	p.RunBy = "alice"
	upstream := &task.Task{
		TaskSpec:   task.TaskSpec{Name: "build", InputParams: map[string]string{}},
		TaskStatus: task.TaskStatus{Status: task.STATUS_SUCCESS, Output: map[string]string{"image": "app:1"}},
	}
	current := &task.Task{
		TaskSpec: task.TaskSpec{
			Name: "deploy",
			InputParams: map[string]string{
				"image": "${build.image}",
				"env":   "${env}",
				"who":   "${run_by}",
			},
		},
	}
	p.Tasks = []*task.Task{upstream, current}
	p.InjectOutputParams(current)

	if current.InputParams["image"] != "app:1" {
		t.Fatalf("image=%q", current.InputParams["image"])
	}
	if current.InputParams["env"] != "prod" {
		t.Fatalf("env=%q", current.InputParams["env"])
	}
	if current.InputParams["who"] != "alice" {
		t.Fatalf("who=%q", current.InputParams["who"])
	}
}

func TestPipelineRunParamsToAnyMap(t *testing.T) {
	p := PipelineRunParams{{Name: "k", Value: "v"}, nil, {Name: "", Value: "x"}}
	m := p.ToAnyMap()
	if m["k"] != "v" || len(m) != 1 {
		t.Fatalf("%#v", m)
	}
}

func TestInjectOutputParams_PreservesSecretRefs(t *testing.T) {
	p := NewPipelineTask(NewRunPipelineRequest())
	p.Params = PipelineRunParams{{Name: "env", Value: "prod"}}
	current := &task.Task{
		TaskSpec: task.TaskSpec{
			Name: "sync",
			InputParams: map[string]string{
				"env":        "${env}",
				"server_url": "${devops_api_token.metadata.server_url}",
				"api_token":  "${devops_api_token.value}",
			},
		},
	}
	p.Tasks = []*task.Task{current}
	p.InjectOutputParams(current)

	if current.InputParams["env"] != "prod" {
		t.Fatalf("env=%q", current.InputParams["env"])
	}
	if current.InputParams["server_url"] != "${devops_api_token.metadata.server_url}" {
		t.Fatalf("server_url=%q", current.InputParams["server_url"])
	}
	if current.InputParams["api_token"] != "${devops_api_token.value}" {
		t.Fatalf("api_token=%q", current.InputParams["api_token"])
	}
}
