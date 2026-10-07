package deployunit

import "strings"

// K8s 工作负载命名的**唯一定义**。
//
// 为什么必须只有一处：工作负载名会被执行器写进 Pod 模板标签
// （`app.kubernetes.io/name=<name>`），而清单内 Service 的 selector 依赖该标签。
// 这个名字原先散落在 4 个包各自读取、各自兜底
// （`service_deploy/executor`、`instance_ops/k8sops`、`service_instance/k8s_sync`、
// `workload_config_render`），任何一处兜底走偏都会变成
// 「部署成功、Pod Running、但 Service 选不到 Pod」的静默故障。
//
// 约定：**读用 WorkloadName / WorkloadContainerName，写用 SetWorkloadName**，不要在别处直接读写 KindSpec 里的键。
const (
	KindSpecDeploymentName = "deployment_name"
	KindSpecContainerName  = "container_name"
)

// WorkloadName 平台认定的工作负载名（K8s Deployment / StatefulSet 名）。
// 显式声明优先，否则回落到单元名。
func WorkloadName(unit *DeployUnit) string {
	if unit == nil {
		return ""
	}
	if v := kindSpecString(unit, KindSpecDeploymentName); v != "" {
		return v
	}
	return strings.TrimSpace(unit.Name)
}

// WorkloadContainerName 平台认定的容器名；空表示由清单/模板里的第一个容器决定。
func WorkloadContainerName(unit *DeployUnit) string {
	return kindSpecString(unit, KindSpecContainerName)
}

// SetWorkloadName 写入工作负载名（清单对齐、预发克隆、组件物化等场景共用）。
func SetWorkloadName(unit *DeployUnit, name string) {
	setKindSpecString(unit, KindSpecDeploymentName, name)
}

// SetWorkloadContainerName 写入容器名。
func SetWorkloadContainerName(unit *DeployUnit, name string) {
	setKindSpecString(unit, KindSpecContainerName, name)
}

func kindSpecString(unit *DeployUnit, key string) string {
	if unit == nil || unit.WorkloadSpec.KindSpec == nil {
		return ""
	}
	v, ok := unit.WorkloadSpec.KindSpec[key].(string)
	if !ok {
		return ""
	}
	return strings.TrimSpace(v)
}

func setKindSpecString(unit *DeployUnit, key, value string) {
	if unit == nil {
		return
	}
	v := strings.TrimSpace(value)
	if v == "" {
		return
	}
	if unit.WorkloadSpec.KindSpec == nil {
		unit.WorkloadSpec.KindSpec = map[string]any{}
	}
	unit.WorkloadSpec.KindSpec[key] = v
}
