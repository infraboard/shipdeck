package traffic

import (
	"strings"

	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
)

// PlanRestoreServing 决定补救如何把入口收回发版前。
//   - 金丝雀（multi_slot + stable/canary）：默认 weight=0（100% 主版本池 stable），即使基线末次成功在 canary。
//   - 灰度滚动（multi_slot + slot_a/slot_b 对等）：钉了基线槽则切到基线槽，否则把权重收回主槽（0%）。
//   - preferSwitchToBaseline：灰度/蓝绿会话为 true 时，钉了基线槽则切到该槽。
//   - 蓝绿/灰度形态：切到采集时的槽；槽空则无法规划。
func PlanRestoreServing(units []*deployunit.DeployUnit, baselineSlot deployunit.SLOT_ROLE, preferSwitchToBaseline bool) RestoreServingPlan {
	if stable, canary := findMultiSlotCanaryPair(units); stable != nil && canary != nil {
		lane := strings.TrimSpace(stable.LaneId)
		if lane == "" {
			lane = strings.TrimSpace(canary.LaneId)
		}
		if lane == "" {
			return RestoreServingPlan{}
		}
		to := deployunit.SLOT_ROLE(strings.TrimSpace(string(baselineSlot)))
		if preferSwitchToBaseline && to != "" {
			return RestoreServingPlan{Kind: RestoreSwitchSlot, LaneId: lane, ToSlotRole: to}
		}
		return RestoreServingPlan{Kind: RestorePromoteZero, LaneId: lane}
	}

	// 灰度滚动（A/B 对等双槽）：同样要把入口收回基线槽 / 主槽，禁止停在中间态。
	if lane := multiSlotLaneID(units); lane != "" {
		if to := deployunit.SLOT_ROLE(strings.TrimSpace(string(baselineSlot))); preferSwitchToBaseline && to != "" {
			return RestoreServingPlan{Kind: RestoreSwitchSlot, LaneId: lane, ToSlotRole: to}
		}
		return RestoreServingPlan{Kind: RestorePromoteZero, LaneId: lane}
	}

	var lane string
	needSwitch := false
	for _, u := range units {
		if u == nil {
			continue
		}
		deployunit.ApplyReleaseDefaults(&u.CreateDeployUnitSpec)
		if lane == "" {
			lane = strings.TrimSpace(u.LaneId)
		}
		switch u.ReleaseShape {
		case deployunit.SHAPE_BLUE_GREEN, deployunit.SHAPE_GRAY:
			needSwitch = true
		}
	}
	if !needSwitch || lane == "" {
		return RestoreServingPlan{}
	}
	to := baselineSlot
	if strings.TrimSpace(string(to)) == "" {
		return RestoreServingPlan{}
	}
	return RestoreServingPlan{Kind: RestoreSwitchSlot, LaneId: lane, ToSlotRole: to}
}

// multiSlotLaneID 灰度滚动泳道（slot_a/slot_b 这类对等槽）的 lane_id；非灰度滚动返回空。
func multiSlotLaneID(units []*deployunit.DeployUnit) string {
	for _, u := range units {
		if u == nil || u.ReleaseShape != deployunit.SHAPE_MULTI_SLOT || u.CapacityClass == deployunit.CAPACITY_VALIDATION {
			continue
		}
		if !deployunit.IsMultiSlotRolloutRole(u.SlotRole) {
			continue
		}
		if lane := strings.TrimSpace(u.LaneId); lane != "" {
			return lane
		}
	}
	return ""
}
