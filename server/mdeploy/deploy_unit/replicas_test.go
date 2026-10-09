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

// 缩到 0 必须写成「已停止」✓：否则「停止」动作执行后单元永远停在 deploying ✗，
// 与 `DerivePhaseFromReplicas(0, 0, true) == stopped` 的既有约定自相矛盾 ✗。
// 真实代价 ✓：dev 单元 stop 后被「同步运行态」按旧期望拉回（见 instance_ops stop 修复 ✓）。
func TestScaleNextPhase(t *testing.T) {
	cases := []struct {
		name     string
		prev     UNIT_PHASE
		ready    int
		replicas int
		want     UNIT_PHASE
	}{
		{"缩到 0 就是已停止", PHASE_RUNNING, 2, 0, PHASE_STOPPED},
		{"从没起来也能停止", PHASE_FAILED, 0, 0, PHASE_STOPPED},
		{"扩到 2 且未就绪是发布中", PHASE_STOPPED, 0, 2, PHASE_DEPLOYING},
		{"稳态扩缩不切相位", PHASE_RUNNING, 2, 2, PHASE_RUNNING},
		{"从停止回到运行", PHASE_STOPPED, 1, 1, PHASE_RUNNING},
		{"降副本未就绪是发布中", PHASE_RUNNING, 3, 2, PHASE_DEPLOYING},
	}
	for _, c := range cases {
		if got := ScaleNextPhase(c.prev, c.ready, c.replicas); got != c.want {
			t.Fatalf("%s: ScaleNextPhase(%s,%d,%d)=%s want %s", c.name, c.prev, c.ready, c.replicas, got, c.want)
		}
	}
}
