package servicedeploy_test

import (
	"testing"

	servicedeploy "github.com/infraboard/shipdeck/server/mdeploy/service_deploy"
)

func TestIsConfigOnlyDeploy(t *testing.T) {
	releaseNo := uint64(3)
	spec := servicedeploy.NewCreateServiceDeploySpec()
	spec.DeployUnitId = "unit-1"
	spec.ConfigReleaseNo = &releaseNo

	if !spec.IsConfigOnlyDeploy() {
		t.Fatal("expected config-only when only config_release_no set")
	}

	spec.ArtifactTag = "v1.0.0"
	if spec.IsConfigOnlyDeploy() {
		t.Fatal("artifact_tag present should not be config-only")
	}
}

func TestValidateRequiresArtifactOrConfigOnly(t *testing.T) {
	spec := servicedeploy.NewCreateServiceDeploySpec()
	spec.DeployUnitId = "unit-1"
	if err := spec.Validate(); err == nil {
		t.Fatal("expected artifact required")
	}
}

func TestLatestImageArtifactIDSkipsScaleOnly(t *testing.T) {
	scale := &servicedeploy.ServiceDeploy{}
	scale.SpecSnapshot = map[string]any{servicedeploy.SpecKeyScaleOnly: true}
	scale.ArtifactId = "should-ignore"
	roll := &servicedeploy.ServiceDeploy{}
	roll.ArtifactId = "baf4bf8d"
	got := servicedeploy.LatestImageArtifactID([]*servicedeploy.ServiceDeploy{scale, nil, roll})
	if got != "baf4bf8d" {
		t.Fatalf("got %q", got)
	}
}

func TestValidateScaleOnlySkipsArtifact(t *testing.T) {
	spec := servicedeploy.NewCreateServiceDeploySpec()
	// 空间由 API 从 Token 注入 ✓（`validate:"required"` ✓）：单测要补齐这个前置，
	// 否则校验先卡在 namespace 上 ✗，测不到"仅扩缩容不要求制品"这条规则 ✓。
	spec.Namespace = "system"
	spec.DeployUnitId = "unit-1"
	spec.Strategy = servicedeploy.STRATEGY_ROLLING
	spec.ScaleOnly = true
	if err := spec.Validate(); err != nil {
		t.Fatalf("scale_only should not require artifact: %v", err)
	}
	if !spec.IsScaleOnly() {
		t.Fatal("expected IsScaleOnly")
	}
}
