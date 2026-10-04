package traffic

import (
	"strings"

	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
)

// PlanRestoreServing 决定补救如何把入口收回发版前。
// 金丝雀/多槽：默认 weight=0（100% slot_a），即使基线末次成功在 slot_b。
// preferSwitchToBaseline：灰度/蓝绿会话为 true 时，钉了基线槽则切到该槽（multi_slot 上跑灰度常见）。
// 蓝绿/灰度形态：切到采集时的槽；槽空则无法规划。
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
