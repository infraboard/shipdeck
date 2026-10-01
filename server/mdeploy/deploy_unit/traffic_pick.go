package deployunit

import "strings"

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
