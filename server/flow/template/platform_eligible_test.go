package template

import (
	"testing"

	"github.com/infraboard/shipdeck/server/flow/job"
	"github.com/infraboard/shipdeck/server/flow/task"
)

func TestPlatformEligible_ForkHappyPath(t *testing.T) {
	runParams := RunParamNameSet([]*job.RunParam{{Name: "git_url"}})
	src := []*task.Task{sampleTask("clone", "git_clone", "ci")}
	ForcePlatformRunnerEnv(src[0], DefaultPlatformRunnerEnv)
	meta := BuildForkMetaFromTasks(&Template{ID: "src"}, "u", src, runParams)
	if !PlatformEligible(src[0], meta, runParams) {
		t.Fatal("expected eligible")
	}
}

func TestPlatformEligible_RejectEnvMismatch(t *testing.T) {
	runParams := RunParamNameSet(nil)
	src := []*task.Task{sampleTask("clone", "git_clone", "ci")}
	ForcePlatformRunnerEnv(src[0], DefaultPlatformRunnerEnv)
	meta := BuildForkMetaFromTasks(&Template{ID: "src"}, "u", src, runParams)
	src[0].AgentLable["env_name"] = "prod"
	if PlatformEligible(src[0], meta, runParams) {
		t.Fatal("env mismatch must reject")
	}
}

func TestPlatformEligible_RejectFingerprintDrift(t *testing.T) {
	runParams := RunParamNameSet(nil)
	src := []*task.Task{sampleTask("clone", "git_clone", "ci")}
	ForcePlatformRunnerEnv(src[0], DefaultPlatformRunnerEnv)
	meta := BuildForkMetaFromTasks(&Template{ID: "src"}, "u", src, runParams)
	src[0].InputParams["hack"] = "1"
	src[0].InputParamsTemplate["hack"] = "1"
	if PlatformEligible(src[0], meta, runParams) {
		t.Fatal("fingerprint drift must reject")
	}
}

func TestPlatformEligible_NilMeta(t *testing.T) {
	t0 := sampleTask("a", "j", "ci")
	if PlatformEligible(t0, nil, nil) {
		t.Fatal("nil meta")
	}
}

func TestStampPlatformEligibility(t *testing.T) {
	runParams := RunParamNameSet(nil)
	src := []*task.Task{sampleTask("clone", "git_clone", "ci"), sampleTask("notify", "local_notify", "ci")}
	ForcePlatformRunnerEnv(src[0], DefaultPlatformRunnerEnv)
	ForcePlatformRunnerEnv(src[1], DefaultPlatformRunnerEnv)
	meta := BuildForkMetaFromTasks(&Template{ID: "src"}, "u", []*task.Task{src[0]}, runParams)
	// notify 不在冻结集
	StampPlatformEligibility(src, meta, runParams)
	if !TaskStampedPlatformEligible(src[0]) {
		t.Fatal("clone should be stamped")
	}
	if TaskStampedPlatformEligible(src[1]) {
		t.Fatal("notify must not be stamped")
	}
}
