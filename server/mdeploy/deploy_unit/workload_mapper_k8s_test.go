package deployunit

import (
	"testing"

	"github.com/infraboard/shipdeck/server/pkg/kube"
)

func TestMapK8sDeploymentObservation_UnifiedSummary(t *testing.T) {
	unit := &DeployUnit{
		Id: "u1",
		CreateDeployUnitSpec: CreateDeployUnitSpec{
			Name:     "demo",
			Platform: PLATFORM_K8S,
			Kind:     KIND_DEPLOYMENT,
			Target:   DeployTarget{K8sNamespace: "default"},
		},
		Phase: PHASE_DEPLOYING,
	}
	obs := &kube.DeploymentObservation{
		Found:           true,
		Namespace:       "default",
		Name:            "demo",
		DesiredReplicas: 2,
		ReadyReplicas:   1,
		UpdatedReplicas: 2,
		Strategy:        "RollingUpdate",
		Image:           "demo:latest",
		RolloutComplete: false,
		Summary:         "rolling 1/2 ready, 2 updated",
	}
	out := MapK8sDeploymentObservation(unit, obs)
	if out.Runtime.RuntimeRef != "default/demo" {
		t.Fatalf("runtime_ref=%q", out.Runtime.RuntimeRef)
	}
	if out.Runtime.PackageRef != "demo:latest" {
		t.Fatalf("package_ref=%q", out.Runtime.PackageRef)
	}
	if out.PlatformPayload == nil || out.PlatformPayload.K8s == nil {
		t.Fatal("expected k8s raw payload preserved")
	}
	if out.Basic.RuntimeScope != "default" {
		t.Fatalf("runtime_scope=%q", out.Basic.RuntimeScope)
	}
}
