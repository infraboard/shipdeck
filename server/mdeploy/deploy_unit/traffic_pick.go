package deployunit

import (
	"fmt"
	"strings"
)

// PickTrafficUnit 正式主流量里，当前真正在接流量的单元。
// 蓝绿切完后只剩一侧还有就绪副本，缩到 0 的另一侧不再代表「集群已运行」。
// 预发槽、灰度槽不参与。
func PickTrafficUnit(units []*DeployUnit) *DeployUnit {
	mains := make([]*DeployUnit, 0, len(units))
	for _, unit := range units {
		if unit == nil || IsRollbackSideUnit(unit) {
			continue
		}
		mains = append(mains, unit)
	}
	if len(mains) == 0 {
		return nil
	}
	serving := make([]*DeployUnit, 0, len(mains))
	for _, unit := range mains {
		if unit.ReadyReplicas > 0 {
			serving = append(serving, unit)
		}
	}
	pool := mains
	if len(serving) > 0 {
		pool = serving
	}
	best := pool[0]
	for _, unit := range pool[1:] {
		if trafficUnitBeats(unit, best) {
			best = unit
		}
	}
	return best
}

// ServingEntryRouteID 服务「正式入口路由 id」的**唯一解析口径** ✓（预发/灰度泳道不写白名单 ✓）。
//
// 顺序（每一档都有线上实例 ✓）：
//  1. 正式槽流量绑定里的 `gateway_ref` ✓（如 `demo-shop-web-prod` ✓）；
//  2. 正式槽所在**泳道** `lane_id` ✓（多槽/蓝绿的正式泳道，如 `demo-payment-prod-serving` ✓）；
//  3. **单槽正式（single/stable）没有泳道** ✓ ⇒ 入口路由就是**它自己的名字** ✓ ——
//     与线上既有形态一致 ✓（`demo-shop-web-prod` 的正式入口就是同名路由 ✓）。
//
// ⚠️ 第 3 档**必须先有入口**（`exposure.enabled` ✓）：没有暴露 ⇒ 平台根本造不出这条路由 ✓
// ⇒ 返回空串 ✓，由调用方报「先给正式槽配入口」（**不编造一个不存在的路由 id** ✗）。
//
// 为什么必须是**纯函数**且**唯一**：白名单（`AdmitRouteID` 的旧口径 ✓）与路由下发
// （`traffic.BuildRouteContext` ✓）必须得出**同一个** id ✓，否则插件会挂到一条空路由上、
// 名单永远停在"未生效" ✓（真实事故：灰度槽没有 gateway_ref ⇒ 选不中 ⇒ 白名单永远不生效 ✓）。
func ServingEntryRouteID(units []*DeployUnit) string {
	serving := PickServingUnit(units)
	if serving == nil {
		return ""
	}
	if ref := serving.TrafficBindingGatewayRef(); ref != "" {
		return ref
	}
	if lane := strings.TrimSpace(serving.LaneId); lane != "" {
		return lane
	}
	if !serving.Exposure.Enabled {
		return ""
	}
	return strings.TrimSpace(serving.Name)
}

// ServingEntryRouteProblem 解析不出正式入口路由时，给人话原因 ✓（不要只说"找不到路由" ✗）。
//
// 三种真实情形分开说 ✓，因为**改法完全不同** ✗：
//   - 没有正式槽 ⇒ 先建正式部署单元；
//   - 正式槽没有入口（暴露未开）⇒ 先给正式槽配入口（暴露 + 端口 + 路径）；
//   - 其它 ⇒ 补 traffic_binding.gateway_ref / lane_id。
func ServingEntryRouteProblem(units []*DeployUnit) string {
	serving := PickServingUnit(units)
	if serving == nil {
		return "这个服务在环境里还没有正式部署单元（stable / slot_a 这类接流槽），白名单没有可挂的入口路由。请先建正式部署单元"
	}
	name := strings.TrimSpace(serving.Name)
	if name == "" {
		name = serving.Id
	}
	if !serving.Exposure.Enabled {
		return fmt.Sprintf(
			"正式槽「%s」还没有网关入口（暴露未开启）⇒ 平台造不出这条入口路由，白名单无处可挂。"+
				"先给正式槽配入口（暴露 + 端口 + 路径），再配白名单", name)
	}
	return fmt.Sprintf("正式槽「%s」的流量绑定缺 gateway_ref / lane_id，解析不出入口路由", name)
}

// AdmitGatewayFacilityRef 优先正式槽钉的网关，否则同环境任意单元上的网关。
func AdmitGatewayFacilityRef(units []*DeployUnit) string {
	if serving := PickServingUnit(units); serving != nil && serving.TrafficBinding != nil {
		if ref := strings.TrimSpace(serving.TrafficBinding.GatewayFacilityRef); ref != "" {
			return ref
		}
	}
	for _, unit := range units {
		if unit == nil || unit.TrafficBinding == nil {
			continue
		}
		if ref := strings.TrimSpace(unit.TrafficBinding.GatewayFacilityRef); ref != "" {
			return ref
		}
	}
	return ""
}

// MultiSlotMainUnit 多槽泳道的**主版本槽**（灰度阶段切正式时判定的接流主槽）：
//   - 金丝雀 = stable（主版本池）；
//   - 灰度滚动 = slot_a（A/B 对等双槽的基线主槽）。
//
// 两个子形态的槽位角色语义化后（见 MultiSlotRoles），这里不再靠「slot_a 约定」猜。
func MultiSlotMainUnit(units []*DeployUnit) *DeployUnit {
	var fallback *DeployUnit
	for _, u := range units {
		if !isStandardMultiSlotUnit(u) {
			continue
		}
		if u.SlotRole == SLOT_STABLE {
			return u
		}
		if fallback == nil && u.SlotRole == SLOT_A {
			fallback = u
		}
	}
	return fallback
}

// MultiSlotPeerUnit 多槽泳道里与 main 相对的**对侧槽**（灰度滚动的新/旧交替另一槽）。
func MultiSlotPeerUnit(units []*DeployUnit, main *DeployUnit) *DeployUnit {
	if main == nil {
		return nil
	}
	for _, u := range units {
		if !isStandardMultiSlotUnit(u) || u.Id == main.Id {
			continue
		}
		if strings.TrimSpace(string(u.SlotRole)) != "" {
			return u
		}
	}
	return nil
}

func isStandardMultiSlotUnit(u *DeployUnit) bool {
	return u != nil && u.ReleaseShape == SHAPE_MULTI_SLOT && u.CapacityClass != CAPACITY_VALIDATION
}

func trafficUnitBeats(a, b *DeployUnit) bool {
	if a == nil || b == nil {
		return a != nil
	}
	if a.ReadyReplicas != b.ReadyReplicas {
		return a.ReadyReplicas > b.ReadyReplicas
	}
	aActive := a.TrafficBinding != nil && a.TrafficBinding.IsActive
	bActive := b.TrafficBinding != nil && b.TrafficBinding.IsActive
	if aActive != bActive {
		return aActive
	}
	return trafficUnitScore(a) > trafficUnitScore(b)
}

func trafficUnitScore(unit *DeployUnit) int {
	if unit == nil {
		return -1
	}
	score := 0
	if unit.CapacityClass == CAPACITY_STANDARD {
		score += 10
	}
	if unit.SlotRole == SLOT_STABLE || unit.SlotRole == "" {
		score += 5
	}
	if strings.TrimSpace(unit.LaneId) == "" {
		score += 3
	}
	if unit.Status == UNIT_STATUS_ACTIVE {
		score += 2
	}
	return score
}
