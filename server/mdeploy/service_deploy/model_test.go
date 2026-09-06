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
