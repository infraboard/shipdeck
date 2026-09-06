package job

import (
	"testing"

	"github.com/infraboard/shipdeck/server/flow/task"
)

func TestBuildTaskFromJob(t *testing.T) {
	j := NewJob(*NewCreateJobRequest().SetName("build"))
	j.RunnerType = task.RUNNER_TYPE_DOCKER_RUNNER
	j.Status = STATUS_PUBLISHED
	j.InputParams = []*RunParam{{Name: "branch", Value: "main"}}
	j.RunnerSpec = []*RunnerParam{{Name: "image", Value: "golang:1.22"}}

	got, err := BuildTaskFromJob(j, &BuildTaskOptions{
		NodeName:    "build",
		AgentLabel:  map[string]string{"env_name": "dev"},
		InputParams: map[string]string{"branch": "feat"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != string(task.RUNNER_TYPE_DOCKER_RUNNER) {
		t.Fatalf("name=%s", got.Name)
	}
	if got.NodeName != "build" || got.RefJobName != "build" {
		t.Fatalf("node/ref=%s/%s", got.NodeName, got.RefJobName)
	}
	if got.InputParams["branch"] != "feat" {
		t.Fatalf("input=%v", got.InputParams)
	}
	if _, ok := got.RunnerSpec["docker_runner_spec"]; !ok {
		t.Fatalf("runner_spec=%v", got.RunnerSpec)
	}
	if got.AgentLable["env_name"] != "dev" {
		t.Fatal("env_name")
	}
	if len(got.InputParamsTemplate) == 0 || got.InputParamsTemplate["branch"] != "feat" {
		t.Fatalf("template=%v", got.InputParamsTemplate)
	}
}

func TestBuildTaskFromJob_RequiresEnvName(t *testing.T) {
	j := NewJob(*NewCreateJobRequest().SetName("build"))
	j.RunnerType = task.RUNNER_TYPE_DOCKER_RUNNER
	j.Status = STATUS_PUBLISHED
	_, err := BuildTaskFromJob(j, &BuildTaskOptions{NodeName: "build"})
	if err == nil {
		t.Fatal("expected env_name required")
	}
}

func TestBuildTaskFromJob_RejectsDraft(t *testing.T) {
	j := NewJob(*NewCreateJobRequest().SetName("build"))
	j.RunnerType = task.RUNNER_TYPE_DOCKER_RUNNER
	j.Status = STATUS_DRAFT
	_, err := BuildTaskFromJob(j, &BuildTaskOptions{
		NodeName:   "build",
		AgentLabel: map[string]string{"env_name": "dev"},
	})
	if err == nil {
		t.Fatal("expected draft rejected")
	}
}

func TestBuildTaskFromJob_RequiresRunnerType(t *testing.T) {
	j := NewJob(*NewCreateJobRequest().SetName("build"))
	j.RunnerType = ""
	j.Status = STATUS_PUBLISHED
	_, err := BuildTaskFromJob(j, &BuildTaskOptions{
		NodeName:   "build",
		AgentLabel: map[string]string{"env_name": "dev"},
	})
	if err == nil {
		t.Fatal("expected runner_type required")
	}
}
