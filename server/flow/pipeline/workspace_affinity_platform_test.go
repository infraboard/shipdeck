package pipeline

import (
	"testing"

	"github.com/infraboard/shipdeck/server/flow/task"
)

func TestAffinityGroupRequiresLocalNS(t *testing.T) {
	req := &RunPipelineRequest{
		WorkspaceAffinity: WORKSPACE_AFFINITY_PIPELINE,
	}
	req.Tasks = []*task.Task{
		{TaskSpec: task.TaskSpec{
			NodeName:      "clone",
			UsesWorkspace: true,
			Extras:        map[string]string{"platform_eligible": "true"},
			AgentLable:    map[string]string{"env_name": "ci"},
		}},
		{TaskSpec: task.TaskSpec{
			NodeName:      "notify",
			UsesWorkspace: true,
			Extras:        map[string]string{},
			AgentLable:    map[string]string{"env_name": "ci"},
		}},
	}
	p := &PipelineTask{RunPipelineRequest: req}
	if !AffinityGroupRequiresLocalNS(p) {
		t.Fatal("group with local step must require local NS")
	}
	MarkAffinityLocalOnly(p)
	if p.Tasks[0].Extras["platform_affinity_local_only"] != "true" {
		t.Fatal("expected local_only stamp on sticky steps")
	}
}

func TestAffinityGroupAllFrozenOK(t *testing.T) {
	req := &RunPipelineRequest{
		WorkspaceAffinity: WORKSPACE_AFFINITY_PIPELINE,
	}
	req.Tasks = []*task.Task{
		{TaskSpec: task.TaskSpec{
			NodeName:      "a",
			UsesWorkspace: true,
			Extras:        map[string]string{"platform_eligible": "true"},
			AgentLable:    map[string]string{"env_name": "ci"},
		}},
		{TaskSpec: task.TaskSpec{
			NodeName:      "b",
			UsesWorkspace: true,
			Extras:        map[string]string{"platform_eligible": "true"},
			AgentLable:    map[string]string{"env_name": "ci"},
		}},
	}
	p := &PipelineTask{RunPipelineRequest: req}
	if AffinityGroupRequiresLocalNS(p) {
		t.Fatal("all eligible sticky must not force local")
	}
}
