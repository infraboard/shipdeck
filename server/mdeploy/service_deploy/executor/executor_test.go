package executor

import (
	"testing"

	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	servicedeploy "github.com/infraboard/shipdeck/server/mdeploy/service_deploy"
)

func TestResolveExecutionPath_K8sPrefersNative(t *testing.T) {
	unit := &deployunit.DeployUnit{
		CreateDeployUnitSpec: deployunit.CreateDeployUnitSpec{
			Platform: deployunit.PLATFORM_K8S,
			Kind:     deployunit.KIND_DEPLOYMENT,
		},
	}
	path, tpl := ResolveExecutionPath(unit, servicedeploy.STRATEGY_ROLLING, "", "tpl-registered")
	if path != PathNative {
		t.Fatalf("expected native, got %s tpl=%s", path, tpl)
	}
}

func TestResolveExecutionPath_ExplicitPipeline(t *testing.T) {
	unit := &deployunit.DeployUnit{
		CreateDeployUnitSpec: deployunit.CreateDeployUnitSpec{
			Platform: deployunit.PLATFORM_K8S,
			Kind:     deployunit.KIND_DEPLOYMENT,
		},
	}
	path, tpl := ResolveExecutionPath(unit, servicedeploy.STRATEGY_ROLLING, "tpl-explicit", "")
	if path != PathPipeline || tpl != "tpl-explicit" {
		t.Fatalf("expected pipeline/tpl-explicit, got %s/%s", path, tpl)
	}
}

func TestResolveExecutionPath_UnitAnnotationPipeline(t *testing.T) {
	unit := &deployunit.DeployUnit{
		CreateDeployUnitSpec: deployunit.CreateDeployUnitSpec{
			Platform: deployunit.PLATFORM_K8S,
			Kind:     deployunit.KIND_DEPLOYMENT,
			UpdateDeployUnitSpec: deployunit.UpdateDeployUnitSpec{
				Annotations: map[string]string{
					servicedeploy.AnnotationPipelineTemplate: "tpl-anno",
				},
			},
		},
	}
	path, tpl := ResolveExecutionPath(unit, servicedeploy.STRATEGY_ROLLING, "", "")
	if path != PathPipeline || tpl != "tpl-anno" {
		t.Fatalf("expected pipeline/tpl-anno, got %s/%s", path, tpl)
	}
}

func TestBuildImage(t *testing.T) {
	if got := buildImage("registry/app", "v1"); got != "registry/app:v1" {
		t.Fatalf("unexpected image: %s", got)
	}
	if got := buildImage("", "registry/app:v2"); got != "registry/app:v2" {
		t.Fatalf("unexpected image: %s", got)
	}
}

func TestPinnedImagePrefersDigest(t *testing.T) {
	got := PinnedImage("registry/app", "v1", "sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa")
	want := "registry/app@sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	if got != want {
		t.Fatalf("got %s want %s", got, want)
	}
	if got := PinnedImage("registry/app", "v1", ""); got != "registry/app:v1" {
		t.Fatalf("empty digest should keep tag, got %s", got)
	}
}
