package reconcile

import (
	"context"

	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	"github.com/infraboard/shipdeck/server/mdeploy/instance_ops/k8sops"
	"github.com/infraboard/shipdeck/server/pkg/kube"
)

// SlotServiceShape 槽在**集群里**的 Service 实际形态（**从现实读** ✓，不是从记录推 ✗）。
type SlotServiceShape struct {
	// Type 集群里 Service 的 `spec.type`（ClusterIP / NodePort / LoadBalancer ✓）。
	Type string
	// Absent 集群里没有这个 Service（该槽从未真正部署 ✓）。
	Absent bool
}

// SlotServiceShapeFunc 读集群里该槽 Service 的真实形态。
//
// 暴露为变量**仅为单测注入** ✓ —— 生产只有一处实现 ✓，与 `deployunit.PickGatewayFacilityFunc`
// / `deployunit.GatewayAddressInClusterFunc` 同一模式 ✓（不构成两个入口 ✗）。
//
// 为什么必须从现实读（真实踩到 2026-10-08 ✓）：`Converge` 只改**记录**，而 Service 的
// `spec.type` 是**渲染清单时**才生效的 ⇒ 只有部署路径会重建它 ✗。只读记录会让
// "记录已是 ClusterIP、集群还是 NodePort" 被报成**对账一致** ✗ ——
// 正是 A40「把账本收敛当成数据面收敛」的同一个坑 ✓。
//
// 解析路径复用**既有唯一入口** ✓：`k8sops.ResolveClient`（按单元的设施凭证解析集群 ✓）
// + `kube.DescribeServiceEndpoint`（读 Service 入口信息 ✓，NodePort 这类"分配出来的值"
// 本来就必须从集群读 ✓）。**不要**在这里另建一套 k8s 客户端 ✗。
var SlotServiceShapeFunc = func(ctx context.Context, u *deployunit.DeployUnit) (SlotServiceShape, error) {
	cli, err := k8sops.ResolveClient(ctx, u)
	if err != nil {
		return SlotServiceShape{}, err
	}
	defer cli.Close()

	// Service 名字/命名空间与渲染清单**同源** ✓（`WorkloadName` + `K8sNamespaceForUnit` ✓）：
	// 自己再拼一份名字就会在"改了命名规则之后"读错对象 ✗。
	ep, err := cli.DescribeServiceEndpoint(ctx, deployunit.K8sNamespaceForUnit(u), deployunit.WorkloadName(u))
	if err != nil {
		if kube.IsNotFound(err) {
			return SlotServiceShape{Absent: true}, nil
		}
		return SlotServiceShape{}, err
	}
	return SlotServiceShape{Type: string(ep.Type)}, nil
}
