package deployunit

import (
	"context"
	"strings"

	"github.com/infraboard/shipdeck/server/pkg/clusterproxy"
)

// GatewayPlacementInCluster 判定该环境（可优先用 preferRef 钉的设施 ✓）的网关是否在集群内。
//
// 这是"业务 Service 暴露方式该用 ClusterIP 还是 NodePort"的**唯一判定入口** ✓
// （见 slot_exposure.go / backend_ref.go / pre_release_path.go 的注释 ✓）。
// 实现**复用** `clusterproxy.GatewayInCluster` ✓（按设施 Admin 地址形态分类 ✓），
// 不新造第二套"网关在哪"的判定 ✗。
//
// 解析失败时**保守返回 false**（按集群外处理 ⇒ 保留 NodePort 形态 ✓）：
// 暴露对齐是幂等动作，网关位置解析不到不应阻断建单元/修复 ✓；
// 但若实际网关在集群内却用了 NodePort，会出现端口漂移 ⇒ 应尽快修正设施 Admin 地址。
func GatewayPlacementInCluster(ctx context.Context, environmentID, preferRef string) bool {
	ok, err := clusterproxy.GatewayInCluster(ctx, environmentID, preferRef)
	if err != nil {
		return false
	}
	return ok
}

// ServingGatewayRef 取正式槽钉的网关设施引用（没有则为空 ⇒ 由环境默认网关决定 ✓）。
func ServingGatewayRef(serving *DeployUnit) string {
	if serving != nil && serving.TrafficBinding != nil {
		return strings.TrimSpace(serving.TrafficBinding.GatewayFacilityRef)
	}
	return ""
}

// UnitGatewayRef 取单元自己钉的网关设施引用；没有则回落到 serving。
func UnitGatewayRef(unit, serving *DeployUnit) string {
	if unit != nil && unit.TrafficBinding != nil {
		if ref := strings.TrimSpace(unit.TrafficBinding.GatewayFacilityRef); ref != "" {
			return ref
		}
	}
	return ServingGatewayRef(serving)
}
