package systemcomponent

import "github.com/infraboard/shipdeck/server/pkg/kube"

// WorkloadNames 从步骤清单里取出工作负载的 metadata.name 与第一个容器名。
//
// 实现委托给 kube.WorkloadName：取名的规则与「平台会改写 Pod 标签」这件事强相关，
// 属于清单语义而不是组件语义，放在 kube 里才会被所有下发路径共用（避免各写一份走偏）。
//
// 为什么必须由清单反推：执行器给 Deployment 打补丁时会把 Pod 模板标签改写为
// `app.kubernetes.io/name=<部署名>`，而清单里 Service selector 用的正是这个标签。
// 两处名字不一致就会出现「部署成功但访问不通」，且没有任何报错。
func WorkloadNames(docs []kube.WorkloadManifestDoc) (deploymentName, containerName string, err error) {
	return kube.WorkloadName(docs)
}
