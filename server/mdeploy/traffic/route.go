package traffic

import (
	"strings"
	"sync"

	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	"github.com/infraboard/shipdeck/server/mdeploy/traffic/dye"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/log"
)

// RouteContext 泳道流量路由上下文，供 Adapter 执行面消费。
type RouteContext struct {
	Namespace          string
	ServiceId          string
	AppId              string
	EnvironmentId      string
	LaneId             string
	Provider           deployunit.TRAFFIC_PROVIDER
	GatewayFacilityRef string
	GatewayRef         string
	WebhookURL         string
	// LegacyBackendWebhook backend_ref 仍为 http(s) URL（历史兼容），非 APISIX 节点。
	LegacyBackendWebhook bool
	Units                []*deployunit.DeployUnit
	// Dye 非空时，入口先跑准入，命中才盖 x-release-tag。
	// 空表示这次调用没有染色计划：会话单独同步仍会无条件盖标。全链路未选择策略时不会走到这里。
	Dye *dye.Policy
	// ReleaseTag 预发 Route 无条件 proxy-rewrite 盖 x-release-tag。不要走 serving 的 SyncGatewayReleaseTag。
	ReleaseTag string
}

// SlotBackend 槽位与后端池映射（Webhook 载荷）。
type SlotBackend struct {
	DeployUnitId string `json:"deploy_unit_id" description:"部署单元 Id"`
	SlotRole     string `json:"slot_role" description:"槽位角色"`
	BackendRef   string `json:"backend_ref,omitempty"`
	IsActive     bool   `json:"is_active"`
}

var legacyWebhookWarned sync.Map

func BuildRouteContext(namespace, serviceID, envID, laneID string, units []*deployunit.DeployUnit) *RouteContext {
	rc := &RouteContext{
		Namespace:     strings.TrimSpace(namespace),
		ServiceId:     strings.TrimSpace(serviceID),
		EnvironmentId: strings.TrimSpace(envID),
		LaneId:        strings.TrimSpace(laneID),
		Units:         units,
	}
	for _, u := range units {
		if u == nil {
			continue
		}
		if rc.AppId == "" {
			rc.AppId = strings.TrimSpace(u.AppId)
		}
		if u.TrafficBinding == nil {
			continue
		}
		tb := u.TrafficBinding
		if rc.Provider == "" && tb.Provider != "" {
			rc.Provider = tb.Provider
		}
		if rc.GatewayFacilityRef == "" && strings.TrimSpace(tb.GatewayFacilityRef) != "" {
			rc.GatewayFacilityRef = strings.TrimSpace(tb.GatewayFacilityRef)
		}
		if rc.GatewayRef == "" && strings.TrimSpace(tb.GatewayRef) != "" {
			rc.GatewayRef = strings.TrimSpace(tb.GatewayRef)
		}
		ref := strings.TrimSpace(tb.BackendRef)
		if ref == "" {
			continue
		}
		if isHTTPURL(ref) {
			if rc.WebhookURL == "" {
				rc.WebhookURL = ref
				rc.LegacyBackendWebhook = true
				warnLegacyBackendWebhook(rc.LaneId, ref)
			}
		}
	}
	if rc.GatewayRef == "" {
		// 记录层没写 gateway_ref（单槽正式单元的常态 ✓）时，回落到**唯一判据** ✓
		//（`ServingEntryRouteID` ✓：gateway_ref → lane_id → 单槽正式自己的名字 ✓）。
		// 必须与白名单（`gateway.ResolveAdmitTarget` ✓）同一口径 ✓，否则插件挂到的路由
		// 与下发路由不是同一条 ✓ ⇒ 名单永远停在"未生效" ✓（真实事故 ✓）。
		rc.GatewayRef = deployunit.ServingEntryRouteID(units)
	}
	if rc.Provider == "" {
		rc.Provider = deployunit.TRAFFIC_PROVIDER_APISIX
	}
	if rc.WebhookURL == "" {
		rc.WebhookURL = strings.TrimSpace(GetConfig().WebhookURL)
	}
	return rc
}

func warnLegacyBackendWebhook(laneID, ref string) {
	key := laneID + "|" + ref
	if _, loaded := legacyWebhookWarned.LoadOrStore(key, struct{}{}); loaded {
		return
	}
	log.L().Warn().
		Str("lane_id", laneID).
		Str("backend_ref", ref).
		Msg("traffic: backend_ref 仍为 http(s) URL，按 webhook 兼容；请改用 mdeploy_traffic.webhook_url，APISIX 节点填 host:port")
}

// AssertServingSwitchTarget 切流目标必须是泳道内 serving 槽（排除 gray/pre_release）。
func AssertServingSwitchTarget(units []*deployunit.DeployUnit, to deployunit.SLOT_ROLE) error {
	to = deployunit.SLOT_ROLE(strings.TrimSpace(string(to)))
	if to == "" {
		return exception.NewBadRequest("to_slot_role is required")
	}
	if to == deployunit.SLOT_GRAY || to == deployunit.SLOT_PRE_RELEASE {
		return exception.NewBadRequest("to_slot_role 不能是 gray/pre_release；灰度旁路请用 apply_whitelist")
	}
	found := false
	for _, u := range units {
		if u == nil || u.SlotRole != to {
			continue
		}
		if u.SlotRole == deployunit.SLOT_GRAY || u.SlotRole == deployunit.SLOT_PRE_RELEASE {
			continue
		}
		found = true
		break
	}
	if !found {
		return exception.NewBadRequest("to_slot_role=%s 不在泳道 serving 单元中", to)
	}
	return nil
}

// AssertLaneTrafficBindingConsistent 同泳道各槽 provider / gateway_facility_ref 必须一致。
func AssertLaneTrafficBindingConsistent(units []*deployunit.DeployUnit) error {
	var provider, gatewayRef string
	for _, u := range units {
		if u == nil || u.TrafficBinding == nil {
			continue
		}
		tb := u.TrafficBinding
		if p := string(tb.Provider); p != "" {
			if provider == "" {
				provider = p
			} else if p != provider {
				return exception.NewBadRequest("lane traffic provider mismatch: %s vs %s", provider, p)
			}
		}
		if ref := strings.TrimSpace(tb.GatewayFacilityRef); ref != "" {
			if gatewayRef == "" {
				gatewayRef = ref
			} else if ref != gatewayRef {
				return exception.NewBadRequest("lane gateway_facility_ref mismatch: %s vs %s", gatewayRef, ref)
			}
		}
	}
	return nil
}

func (r *RouteContext) SlotBackends() []SlotBackend {
	out := make([]SlotBackend, 0, len(r.Units))
	for _, u := range r.Units {
		if u == nil {
			continue
		}
		sb := SlotBackend{
			DeployUnitId: u.Id,
			SlotRole:     string(u.SlotRole),
		}
		if u.TrafficBinding != nil {
			ref := strings.TrimSpace(u.TrafficBinding.BackendRef)
			if ref != "" && !isHTTPURL(ref) {
				sb.BackendRef = ref
			}
			sb.IsActive = u.TrafficBinding.IsActive
		}
		out = append(out, sb)
	}
	return out
}

func isHTTPURL(s string) bool {
	low := strings.ToLower(strings.TrimSpace(s))
	return strings.HasPrefix(low, "http://") || strings.HasPrefix(low, "https://")
}

// BuildWeightSplit 兼容入口：不带候选槽（蓝绿/单槽等按 is_active 推断；金丝雀按语义角色）。
func BuildWeightSplit(units []*deployunit.DeployUnit, weightPercent int) map[string]int {
	return BuildWeightSplitForLane(units, weightPercent, "")
}

// BuildWeightSplitForLane 将 promote 权重映射到槽位。
//   - 金丝雀（multi_slot + stable/canary）：stable（主版本池）接 (100-w)%，canary（验证槽）接 w%；
//   - 灰度滚动（multi_slot + slot_a/slot_b 对等）：候选（新）槽接 w%，另一槽 (100-w)%。
//     候选槽由会话给出（deploy.roll 落在哪一槽）—— **不再假设 slot_b 一定是新槽**（A/B 会交替）；
//   - blue_green 等：非 is_active 槽接 weight%，is_active 槽接余量（兼容旧逻辑）。
func BuildWeightSplitForLane(units []*deployunit.DeployUnit, weightPercent int, candidateSlotRole deployunit.SLOT_ROLE) map[string]int {
	if weightPercent < 0 {
		weightPercent = 0
	}
	if weightPercent > 100 {
		weightPercent = 100
	}
	if stable, canary := findMultiSlotCanaryPair(units); stable != nil && canary != nil {
		out := map[string]int{
			string(stable.SlotRole): 100 - weightPercent,
			string(canary.SlotRole): weightPercent,
		}
		return out
	}
	if split := rolloutWeightSplit(units, weightPercent, candidateSlotRole); split != nil {
		return split
	}

	out := map[string]int{}
	var inactive, active *deployunit.DeployUnit
	for _, u := range units {
		if u == nil {
			continue
		}
		activeFlag := u.TrafficBinding != nil && u.TrafficBinding.IsActive
		if activeFlag {
			active = u
		} else if inactive == nil {
			inactive = u
		}
	}
	if inactive != nil {
		out[string(inactive.SlotRole)] = weightPercent
	}
	if active != nil {
		out[string(active.SlotRole)] = 100 - weightPercent
	}
	if len(out) == 0 {
		for _, u := range units {
			if u == nil {
				continue
			}
			out[string(u.SlotRole)] = 0
		}
		if len(units) == 1 && units[0] != nil {
			out[string(units[0].SlotRole)] = weightPercent
		}
	}
	return out
}

// FindMultiSlotCanaryPair 金丝雀泳道约定：stable=主版本池，canary=金丝雀验证槽。
func FindMultiSlotCanaryPair(units []*deployunit.DeployUnit) (stable, canary *deployunit.DeployUnit) {
	return findMultiSlotCanaryPair(units)
}

// findMultiSlotCanaryPair 金丝雀泳道约定：stable=主版本池，canary=金丝雀验证槽。
//
// 角色已语义化（见 deployunit.SLOT_CANARY），不再用「slot_a=stable / slot_b=canary」这种位置约定；
// 灰度滚动用 slot_a/slot_b 对等槽，不会命中这里（改走 rolloutWeightSplit）。
func findMultiSlotCanaryPair(units []*deployunit.DeployUnit) (stable, canary *deployunit.DeployUnit) {
	for _, u := range units {
		if u == nil {
			continue
		}
		deployunit.ApplyReleaseDefaults(&u.CreateDeployUnitSpec)
		if u.ReleaseShape != deployunit.SHAPE_MULTI_SLOT {
			continue
		}
		if u.CapacityClass == deployunit.CAPACITY_VALIDATION {
			continue
		}
		switch u.SlotRole {
		case deployunit.SLOT_STABLE:
			stable = u
		case deployunit.SLOT_CANARY:
			canary = u
		}
	}
	if stable != nil && canary != nil {
		return stable, canary
	}
	return nil, nil
}

// rolloutWeightSplit 灰度滚动（slot_a/slot_b 对等双槽）：候选（新）槽接 w%，另一槽 (100-w)%。
// 候选槽由会话指定（deploy.roll 落在哪一槽）；未指定时退化为「主槽之外的对侧槽」，避免 slot_b 硬编码。
func rolloutWeightSplit(units []*deployunit.DeployUnit, weightPercent int, candidate deployunit.SLOT_ROLE) map[string]int {
	slots := make([]*deployunit.DeployUnit, 0, len(units))
	for _, u := range units {
		if u == nil || u.ReleaseShape != deployunit.SHAPE_MULTI_SLOT || u.CapacityClass == deployunit.CAPACITY_VALIDATION {
			continue
		}
		if deployunit.IsMultiSlotRolloutRole(u.SlotRole) {
			slots = append(slots, u)
		}
	}
	if len(slots) == 0 {
		return nil
	}
	var candidateUnit, otherUnit *deployunit.DeployUnit
	for _, u := range slots {
		if candidate != "" && u.SlotRole == candidate {
			candidateUnit = u
			break
		}
	}
	if candidateUnit == nil {
		// 未指定候选：取主槽（slot_a）之外的对侧槽作为新槽。
		main := deployunit.MultiSlotMainUnit(units)
		for _, u := range slots {
			if main == nil || u.Id != main.Id {
				candidateUnit = u
				break
			}
		}
	}
	if candidateUnit == nil {
		return nil
	}
	for _, u := range slots {
		if u.Id != candidateUnit.Id {
			otherUnit = u
			break
		}
	}
	out := map[string]int{string(candidateUnit.SlotRole): weightPercent}
	if otherUnit != nil {
		out[string(otherUnit.SlotRole)] = 100 - weightPercent
	}
	return out
}
