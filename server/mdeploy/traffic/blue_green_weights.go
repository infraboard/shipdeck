package traffic

import deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"

// BlueGreenWeightsFromReady 按两侧 Ready 副本计算 Upstream 槽位权重（合计 100）。
// opposite = 升新版本侧；primary = 开场主版本/旧侧。
func BlueGreenWeightsFromReady(readyOpposite, readyPrimary int) (wOpposite, wPrimary int) {
	if readyOpposite < 0 {
		readyOpposite = 0
	}
	if readyPrimary < 0 {
		readyPrimary = 0
	}
	sum := readyOpposite + readyPrimary
	if sum <= 0 {
		return 0, 100
	}
	// 四舍五入到百分比，避免长期偏向旧侧
	wOpposite = (readyOpposite*100 + sum/2) / sum
	if wOpposite > 100 {
		wOpposite = 100
	}
	wPrimary = 100 - wOpposite
	return wOpposite, wPrimary
}

func isBlueGreenServingRole(role deployunit.SLOT_ROLE) bool {
	switch role {
	case deployunit.SLOT_GRAY, deployunit.SLOT_PRE_RELEASE:
		return false
	default:
		return role != ""
	}
}

// PickBlueGreenSides 从泳道单元中选出主版本侧与对侧。
// primaryHint / oppositeHint 为 slot_role；空则按 is_active 推断 primary。
func PickBlueGreenSides(units []*deployunit.DeployUnit, primaryHint, oppositeHint string) (primary, opposite *deployunit.DeployUnit) {
	serving := make([]*deployunit.DeployUnit, 0, 2)
	for _, u := range units {
		if u == nil || !isBlueGreenServingRole(u.SlotRole) {
			continue
		}
		role := string(u.SlotRole)
		if primaryHint != "" && role == primaryHint {
			primary = u
			continue
		}
		if oppositeHint != "" && role == oppositeHint {
			opposite = u
			continue
		}
		serving = append(serving, u)
	}
	if primary == nil {
		for _, u := range serving {
			if u.TrafficBinding != nil && u.TrafficBinding.IsActive {
				primary = u
				break
			}
		}
	}
	if primary == nil && len(serving) > 0 {
		primary = serving[0]
	}
	if opposite == nil {
		for _, u := range serving {
			if primary != nil && u.Id == primary.Id {
				continue
			}
			opposite = u
			break
		}
	}
	return primary, opposite
}
