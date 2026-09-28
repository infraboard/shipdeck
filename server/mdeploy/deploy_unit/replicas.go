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
