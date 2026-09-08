package template

import (
	"testing"

	"github.com/infraboard/shipdeck/server/flow/job"
	"github.com/infraboard/shipdeck/server/flow/task"
)

func sampleTask(node, jobName, env string) *task.Task {
	return &task.Task{
		TaskSpec: task.TaskSpec{
			NodeName:   node,
			Name:       "docker_runner",
			RefJobName: jobName,
			AgentLable: map[string]string{"env_name": env},
			InputParams: map[string]string{
				"git_url":  "${params.git_url}",
				"registry": "${secret:registry}",
			},
			InputParamsTemplate: map[string]string{
				"git_url":  "${params.git_url}",
				"registry": "${secret:registry}",
			},
			RunnerSpec: map[string]string{"image": "ci:1"},
		},
	}
}

func TestComputeStepFingerprint_StableCanonical(t *testing.T) {
	runParams := RunParamNameSet([]*job.RunParam{{Name: "git_url"}})
	a := sampleTask("clone", "git_clone", "ci")
	b := sampleTask("clone", "git_clone", "ci")
	// map 插入顺序不同不应影响
	b.AgentLable = map[string]string{"env_name": "ci"}
	b.RunnerSpec = map[string]string{"image": "ci:1"}
	fa := ComputeStepFingerprint(a, runParams)
	fb := ComputeStepFingerprint(b, runParams)
	if fa == "" || fa != fb {
		t.Fatalf("fingerprint mismatch: %q vs %q", fa, fb)
	}
}

func TestComputeStepFingerprint_EnvChange(t *testing.T) {
	runParams := RunParamNameSet([]*job.RunParam{{Name: "git_url"}})
	a := sampleTask("clone", "git_clone", "ci")
	b := sampleTask("clone", "git_clone", "prod")
	if ComputeStepFingerprint(a, runParams) == ComputeStepFingerprint(b, runParams) {
		t.Fatal("env change must alter fingerprint")
	}
}

func TestComputeStepFingerprint_RunParamExcluded(t *testing.T) {
	runParams := RunParamNameSet([]*job.RunParam{{Name: "git_url"}})
	a := sampleTask("clone", "git_clone", "ci")
	b := sampleTask("clone", "git_clone", "ci")
	b.InputParams["git_url"] = "https://other.example/repo.git"
	b.InputParamsTemplate["git_url"] = "https://other.example/repo.git"
	if ComputeStepFingerprint(a, runParams) != ComputeStepFingerprint(b, runParams) {
		t.Fatal("run_param value change must not alter fingerprint")
	}
}

func TestValidateFrozenStepsUnchanged_DeleteOK(t *testing.T) {
	runParams := RunParamNameSet(nil)
	src := []*task.Task{sampleTask("a", "j1", "ci"), sampleTask("b", "j2", "ci")}
	ForcePlatformRunnerEnv(src[0], DefaultPlatformRunnerEnv)
	ForcePlatformRunnerEnv(src[1], DefaultPlatformRunnerEnv)
	meta := BuildForkMetaFromTasks(&Template{ID: "src"}, "u1", src, runParams)
	// 仅保留 a
	left := []*task.Task{src[0]}
	if err := ValidateFrozenStepsUnchanged(meta, left, runParams); err != nil {
		t.Fatal(err)
	}
}

func TestValidateFrozenStepsUnchanged_BodyReject(t *testing.T) {
	runParams := RunParamNameSet(nil)
	src := []*task.Task{sampleTask("a", "j1", "ci")}
	ForcePlatformRunnerEnv(src[0], DefaultPlatformRunnerEnv)
	meta := BuildForkMetaFromTasks(&Template{ID: "src"}, "u1", src, runParams)
	cur := sampleTask("a", "j1", "ci")
	ForcePlatformRunnerEnv(cur, DefaultPlatformRunnerEnv)
	cur.InputParams["extra"] = "hack"
	cur.InputParamsTemplate["extra"] = "hack"
	if err := ValidateFrozenStepsUnchanged(meta, []*task.Task{cur}, runParams); err == nil {
		t.Fatal("expected fingerprint mismatch error")
	}
}

func TestCloneTasksForFork_PinsEnv(t *testing.T) {
	src := []*task.Task{sampleTask("a", "j1", "dev")}
	src[0].ScheduleAgent = "agent-x"
	out, err := CloneTasksForFork(src, "ns-shop", DefaultPlatformRunnerEnv)
	if err != nil {
		t.Fatal(err)
	}
	if out[0].AgentLable["env_name"] != "ci" {
		t.Fatalf("env=%q", out[0].AgentLable["env_name"])
	}
	if out[0].ScheduleAgent != "" {
		t.Fatal("schedule_agent should be cleared")
	}
	if out[0].Namespace != "ns-shop" {
		t.Fatalf("ns=%q", out[0].Namespace)
	}
	if out[0].Id == src[0].Id {
		t.Fatal("task id should be regenerated")
	}
}
