package deployunit

import (
	"context"
	"strings"

	"github.com/infraboard/shipdeck/server/cmdb/facility"
	"github.com/infraboard/shipdeck/server/pkg/clusterproxy"
)

// PickGatewayFacilityFunc 解析环境网关设施（默认查设施表 ✓）。
//
// 暴露为变量**仅为单测注入** ✓ —— 生产只有一处实现 ✓，与
// `clusterproxy.ResolveClusterIDFunc` 同一模式 ✓（不构成两个入口 ✗）。
var PickGatewayFacilityFunc = facility.PickGateway

// GatewayAddressInClusterFunc 按设施 Admin 地址形态判定网关位置
// （默认 `clusterproxy.GatewayInCluster` ✓；同样仅为单测注入 ✓）。
var GatewayAddressInClusterFunc = clusterproxy.GatewayInCluster

// GatewayPlacementInCluster 判定该环境（可优先用 preferRef 钉的设施 ✓）的网关是否在集群内。
//
// 这是"业务 Service 暴露方式该用 ClusterIP 还是 NodePort"的**唯一判定入口** ✓
// （见 slot_exposure.go / backend_ref.go / pre_release_path.go 的注释 ✓）。
//
// 判据**两条，先真相后形态** ✓：
//  1. **受管系统组件** ✓：网关设施由系统组件安装流程登记（带 `facility.LabelManagedComponent` ✓）
//     ⇒ 该网关**必然装在该环境的集群里** ✓ ⇒ 集群内 ✓。这一条与"平台用什么通道访问它"无关 ✗
//     —— 真实踩到（2026-10-08 ✓）：集群内 APISIX 用 `port_forward` 暴露（地址 `127.0.0.1:29180` ✓），
//     旧实现只看地址形态 ⇒ 把**集群内**的网关判成集群外 ✗ ⇒ 既误报 `exposure_not_reachable`
//     假缺口 ✗，又让"一键修复"把本来正确的 ClusterIP 槽改回 NodePort ⇒ NodePort 重分配后
//     `backend_ref` 端口过期 ⇒ 502 ✗。
//     ⚠️ **手工登记**的本地网关（宿主机 docker APISIX ✓）不带该标签 ⇒ 仍按集群外处理 ✓，
//     不会把"平台本机回环地址"一概当成集群内 ✗（这正是旧实现只用地址形态的原因 ✓）。
//  2. **地址形态** ✓（回落）：显式登记成集群内 DNS / ClusterIP 的网关 ✓ —— 复用
//     `clusterproxy.GatewayInCluster` ✓，不新造第二套"网关在哪"的判定 ✗。
//
// 解析失败时**保守返回 false**（按集群外处理 ⇒ 保留 NodePort 形态 ✓）：
// 暴露对齐是幂等动作，网关位置解析不到不应阻断建单元/修复 ✓；
// 但若实际网关在集群内却用了 NodePort，会出现端口漂移 ⇒ 应尽快修正设施 Admin 地址。
func GatewayPlacementInCluster(ctx context.Context, environmentID, preferRef string) bool {
	// ① 真相优先：受管网关 = 系统组件装在该环境集群里，与访问通道无关。
	if fac, err := PickGatewayFacilityFunc(ctx, environmentID, preferRef); err == nil && facility.ManagedByComponent(fac) {
		return true
	}
	// ② 回落：按 Admin 地址形态（手工登记的集群内 DNS / ClusterIP）。
	ok, err := GatewayAddressInClusterFunc(ctx, environmentID, preferRef)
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
