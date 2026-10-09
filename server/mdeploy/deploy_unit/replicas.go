package deployunit

import (
	"fmt"
	"regexp"
	"strconv"
)

var replicasLine = regexp.MustCompile(`(?m)^(\s*replicas:\s*)\d+`)

// ApplyDesiredReplicasToSpec 写回期望副本到 WorkloadSpec，并尽量改部署清单里的 replicas 行。
func ApplyDesiredReplicasToSpec(unit *DeployUnit, replicas int) {
	if unit == nil {
		return
	}
	n := replicas
	unit.DesiredReplicas = n
	unit.WorkloadSpec.Replicas = &n
	patchKindSpecManifestReplicas(&unit.WorkloadSpec, n)
}

func patchKindSpecManifestReplicas(spec *WorkloadSpec, replicas int) {
	if spec == nil || spec.KindSpec == nil {
		return
	}
	raw, ok := spec.KindSpec["manifests"]
	if !ok || raw == nil {
		return
	}
	patched := false
	switch manifests := raw.(type) {
	case map[string]string:
		if yaml, ok := manifests["deployment"]; ok {
			manifests["deployment"] = patchYAMLReplicas(yaml, replicas)
			patched = true
		}
		if yaml, ok := manifests["statefulset"]; ok {
			manifests["statefulset"] = patchYAMLReplicas(yaml, replicas)
			patched = true
		}
		spec.KindSpec["manifests"] = manifests
	case map[string]any:
		if yaml, ok := manifests["deployment"].(string); ok {
			manifests["deployment"] = patchYAMLReplicas(yaml, replicas)
			patched = true
		}
		if yaml, ok := manifests["statefulset"].(string); ok {
			manifests["statefulset"] = patchYAMLReplicas(yaml, replicas)
			patched = true
		}
		spec.KindSpec["manifests"] = manifests
	}
	if patched {
		if wl, ok := spec.KindSpec["manifest_yaml"].(string); ok && wl != "" {
			spec.KindSpec["manifest_yaml"] = patchYAMLReplicas(wl, replicas)
		}
	}
}

func patchYAMLReplicas(yaml string, replicas int) string {
	if yaml == "" || !replicasLine.MatchString(yaml) {
		return yaml
	}
	return replicasLine.ReplaceAllString(yaml, "${1}"+strconv.Itoa(replicas))
}

func ScalePhaseMessage(replicas int) string {
	return fmt.Sprintf("正在调整副本至 %d", replicas)
}

// ScaleNextPhase 调整期望副本后应写的运行态（纯函数 ✓，用例守门 ✓）。
//
// 为什么单独抽出来 ✓：**缩到 0 就是「已停止」** ✓（`phase.go` 的定义：期望/实际副本为 0，
// 但目标侧工作负载对象仍在 ✓）。此前统一写成「发布中」✗ ⇒ 停止后的单元永远停在 deploying ✗，
// 与 `DerivePhaseFromReplicas(0, 0, true) == stopped` 的既有约定自相矛盾 ✗。
//
// 其它情况保持既有相位不变 ✓（发布中/运行中由发布流程与观测决定 ✓，这里不越权 ✗）。
func ScaleNextPhase(prev UNIT_PHASE, ready, replicas int) UNIT_PHASE {
	if replicas <= 0 {
		return PHASE_STOPPED
	}
	if ready != replicas {
		return PHASE_DEPLOYING
	}
	if prev == PHASE_STOPPED {
		return PHASE_RUNNING
	}
	return prev
}
