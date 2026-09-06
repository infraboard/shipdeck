package template

import (
	"testing"

	"github.com/infraboard/shipdeck/server/flow/job"
	"github.com/infraboard/shipdeck/server/flow/task"
)

func TestTemplateSpecValidate_RequiresRefJobAndEnv(t *testing.T) {
	spec := &TemplateSpec{
		Namespace: "default",
		Name:      "demo",
		Tasks: []*task.Task{
			{TaskSpec: task.TaskSpec{Name: "build", NodeName: "build"}},
		},
	}
	if err := spec.Validate(); err == nil {
		t.Fatal("expected ref_job_name error")
	}
	spec.Tasks[0].RefJobName = "build-job"
	if err := spec.Validate(); err == nil {
		t.Fatal("expected env_name error")
	}
	spec.Tasks[0].AgentLable = map[string]string{"env_name": "dev"}
	if err := spec.Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestTemplateSpecValidate_DuplicateNode(t *testing.T) {
	spec := &TemplateSpec{
		Namespace: "default",
		Tasks: []*task.Task{
			{TaskSpec: task.TaskSpec{Name: "a", NodeName: "build", RefJobName: "j1", AgentLable: map[string]string{"env_name": "dev"}}},
			{TaskSpec: task.TaskSpec{Name: "b", NodeName: "build", RefJobName: "j2", AgentLable: map[string]string{"env_name": "dev"}}},
		},
	}
	if err := spec.Validate(); err == nil {
		t.Fatal("expected duplicate node")
	}
}

func TestValidateResolvedPipelineRunParams_Required(t *testing.T) {
	decls := []*job.RunParam{{Name: "env", Required: true}}
	if err := ValidateResolvedPipelineRunParams(decls, map[string]any{}); err == nil {
		t.Fatal("required missing")
	}
	if err := ValidateResolvedPipelineRunParams(decls, map[string]any{"env": "prod"}); err != nil {
		t.Fatal(err)
	}
}
