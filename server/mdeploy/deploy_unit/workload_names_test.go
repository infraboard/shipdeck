package deployunit

import "testing"

// 保存清单时要顺带对齐部署名：否则「平台认定的部署名」与「清单里的部署名」不一致，
// 执行器改写 Pod 标签后，清单内 Service 的 selector 就选不到 Pod。
func TestSyncWorkloadNamesFromManifestsAlignsDeploymentName(t *testing.T) {
	unit := k8sUnit()
	unit.Name = "unit-name" // 与清单里的部署名故意不同
	unit.WorkloadSpec.KindSpec = map[string]any{"deployment_name": "unit-name"}

	syncWorkloadNamesFromManifests(unit, map[string]string{
		"configmap":  declaredConfigMapYAML,
		"deployment": declaredDeploymentYAML,
	})

	if got := unit.WorkloadSpec.KindSpec["deployment_name"]; got != "declared" {
		t.Fatalf("deployment_name 应对齐到清单里的名字，got %v", got)
	}
	if got := unit.WorkloadSpec.KindSpec["container_name"]; got != "app" {
		t.Fatalf("container_name 应对齐到清单里的容器名，got %v", got)
	}
}

// 清单里没有工作负载（例如只有 ConfigMap）时保持原值，不能把已有名字清空。
func TestSyncWorkloadNamesKeepsExistingWhenNoWorkload(t *testing.T) {
	unit := k8sUnit()
	unit.WorkloadSpec.KindSpec = map[string]any{"deployment_name": "keep-me"}

	syncWorkloadNamesFromManifests(unit, map[string]string{"configmap": declaredConfigMapYAML})

	if got := unit.WorkloadSpec.KindSpec["deployment_name"]; got != "keep-me" {
		t.Fatalf("无可解析工作负载时不应改动，got %v", got)
	}
}

func TestSyncWorkloadNamesHandlesNilSafely(t *testing.T) {
	syncWorkloadNamesFromManifests(nil, map[string]string{"deployment": declaredDeploymentYAML})
	unit := k8sUnit()
	syncWorkloadNamesFromManifests(unit, nil)
}
