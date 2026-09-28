package deployunit

import (
	"strings"
	"testing"
)

func TestPatchYAMLReplicas(t *testing.T) {
	in := `apiVersion: apps/v1
kind: Deployment
spec:
  replicas: 2
  template:
    spec:
      containers: []
`
	out := patchYAMLReplicas(in, 4)
	if out == in {
		t.Fatal("expected replicas line patched")
	}
	if !strings.Contains(out, "replicas: 4\n") {
		t.Fatalf("got:\n%s", out)
	}
}

func TestApplyDesiredReplicasToSpec(t *testing.T) {
	unit := NewDeployUnit(*NewCreateDeployUnitSpec())
	unit.WorkloadSpec.KindSpec = map[string]any{
		"manifests": map[string]any{
			"deployment": "spec:\n  replicas: 1\n",
		},
		"manifest_yaml": "spec:\n  replicas: 1\n",
	}
	ApplyDesiredReplicasToSpec(unit, 3)
	if unit.DesiredReplicas != 3 {
		t.Fatalf("desired=%d", unit.DesiredReplicas)
	}
	if unit.WorkloadSpec.Replicas == nil || *unit.WorkloadSpec.Replicas != 3 {
		t.Fatal("workload spec replicas")
	}
	m := unit.WorkloadSpec.KindSpec["manifests"].(map[string]any)
	if yaml := m["deployment"].(string); yaml != "spec:\n  replicas: 3\n" {
		t.Fatalf("manifest=%q", yaml)
	}
}
