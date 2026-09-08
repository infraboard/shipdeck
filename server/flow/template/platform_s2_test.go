package template

import (
	"context"
	"testing"

	"github.com/infraboard/shipdeck/server/flow/secret"
	"github.com/infraboard/shipdeck/server/flow/task"
)

func TestApplyS2PlatformDeny_L3ClearsEligible(t *testing.T) {
	runParams := RunParamNameSet(nil)
	src := []*task.Task{sampleTask("push", "image_push", "ci")}
	ForcePlatformRunnerEnv(src[0], DefaultPlatformRunnerEnv)
	src[0].InputParamsTemplate["password"] = "${secret:registry}"
	meta := BuildForkMetaFromTasks(&Template{ID: "src"}, "u", src, runParams)
	StampPlatformEligibility(src, meta, runParams)
	if !TaskStampedPlatformEligible(src[0]) {
		t.Fatal("precondition: should be eligible before S2")
	}

	levels := map[string]secret.SECURITY_LEVEL{
		"registry": secret.SECURITY_L3,
	}
	resolve := func(_ context.Context, _, name string) (secret.SECURITY_LEVEL, error) {
		return levels[name], nil
	}
	if err := ApplyS2PlatformDeny(context.Background(), src, "shop", resolve); err != nil {
		t.Fatal(err)
	}
	if TaskStampedPlatformEligible(src[0]) {
		t.Fatal("L3 must clear platform eligible")
	}
	if !TaskPlatformS2Denied(src[0]) {
		t.Fatal("expected s2 deny stamp")
	}
	if TaskPlatformS2DenyReason(src[0]) == "" {
		t.Fatal("expected deny reason copy")
	}
}

func TestApplyS2PlatformDeny_L1KeepsEligible(t *testing.T) {
	runParams := RunParamNameSet(nil)
	src := []*task.Task{sampleTask("push", "image_push", "ci")}
	ForcePlatformRunnerEnv(src[0], DefaultPlatformRunnerEnv)
	src[0].InputParamsTemplate["password"] = "${secret:registry}"
	meta := BuildForkMetaFromTasks(&Template{ID: "src"}, "u", src, runParams)
	StampPlatformEligibility(src, meta, runParams)

	resolve := func(_ context.Context, _, name string) (secret.SECURITY_LEVEL, error) {
		return secret.SECURITY_L1, nil
	}
	if err := ApplyS2PlatformDeny(context.Background(), src, "shop", resolve); err != nil {
		t.Fatal(err)
	}
	if !TaskStampedPlatformEligible(src[0]) {
		t.Fatal("L1 must keep platform eligible")
	}
	if TaskPlatformS2Denied(src[0]) {
		t.Fatal("must not stamp s2 deny")
	}
}

func TestApplyS2PlatformDeny_MissingSecretOK(t *testing.T) {
	runParams := RunParamNameSet(nil)
	src := []*task.Task{sampleTask("push", "image_push", "ci")}
	ForcePlatformRunnerEnv(src[0], DefaultPlatformRunnerEnv)
	src[0].InputParamsTemplate["password"] = "${secret:missing}"
	meta := BuildForkMetaFromTasks(&Template{ID: "src"}, "u", src, runParams)
	StampPlatformEligibility(src, meta, runParams)

	resolve := func(_ context.Context, _, _ string) (secret.SECURITY_LEVEL, error) {
		return "", nil
	}
	if err := ApplyS2PlatformDeny(context.Background(), src, "shop", resolve); err != nil {
		t.Fatal(err)
	}
	if !TaskStampedPlatformEligible(src[0]) {
		t.Fatal("missing secret is not S2 deny")
	}
}
