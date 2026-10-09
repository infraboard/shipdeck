package releasesession

import (
	"strings"

	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"

	"github.com/infraboard/mcube/v2/exception"
)

// ValidateSessionLane 按会话类型校验泳道完整性（创建发布会话前调用）。
func ValidateSessionLane(sessionType SESSION_TYPE, units []*deployunit.DeployUnit) error {
	switch sessionType {
	case SESSION_BLUE_GREEN:
		if err := deployunit.ValidateLaneUnitsShape(units, deployunit.SHAPE_BLUE_GREEN); err != nil {
			return err
		}
		return nil
	case SESSION_CANARY:
		// 金丝雀：两槽**不对等** —— stable（主版本池）+ canary（金丝雀验证槽）。
		return validateMultiSlotLane(units, sessionType,
			[]deployunit.SLOT_ROLE{deployunit.SLOT_STABLE, deployunit.SLOT_CANARY})
	case SESSION_SLOT_ROLLOUT:
		// 灰度滚动：两槽**对等、可交替** —— slot_a + slot_b。
		return validateMultiSlotLane(units, sessionType,
			[]deployunit.SLOT_ROLE{deployunit.SLOT_A, deployunit.SLOT_B})
	case SESSION_GRAY:
		if deployunit.PickServingUnit(PersistentStandardLaneUnits(units)) == nil && deployunit.PickServingUnit(units) == nil {
			return exception.NewBadRequest("灰度白名单验证阶段需要已有正式槽。请先初始化发布槽")
		}
		return nil
	case SESSION_SEQUENTIAL, SESSION_DIRECT:
		return nil
	default:
		return nil
	}
}

// validateMultiSlotLane 校验 multi_slot 泳道含全部要求的语义化槽位角色，且形状一致。
//
// 金丝雀要求 stable + canary；灰度滚动要求 slot_a + slot_b。
// 角色语义化后，会话类型与槽位一一对应，不再靠「slot_a=stable」这种约定推断。
func validateMultiSlotLane(units []*deployunit.DeployUnit, sessionType SESSION_TYPE, required []deployunit.SLOT_ROLE) error {
	if err := deployunit.ValidateLaneUnitsShape(units, deployunit.SHAPE_MULTI_SLOT); err != nil {
		return err
	}
	present := map[deployunit.SLOT_ROLE]bool{}
	for _, u := range units {
		if u == nil {
			continue
		}
		deployunit.ApplyReleaseDefaults(&u.CreateDeployUnitSpec)
		if u.CapacityClass == deployunit.CAPACITY_VALIDATION {
			continue
		}
		present[u.SlotRole] = true
	}
	var missing []string
	for _, role := range required {
		if !present[role] {
			missing = append(missing, string(role))
		}
	}
	if len(missing) > 0 {
		want := make([]string, 0, len(required))
		for _, role := range required {
			want = append(want, string(role))
		}
		return exception.NewBadRequest("%s 泳道需要 %s 槽位部署单元（缺 %s）",
			sessionType, strings.Join(want, " + "), strings.Join(missing, "、"))
	}
	return nil
}

// PersistentStandardLaneUnits 排除 validation/gray 等临时或验证槽，只保留对外服务标准单元。
func PersistentStandardLaneUnits(units []*deployunit.DeployUnit) []*deployunit.DeployUnit {
	out := make([]*deployunit.DeployUnit, 0, len(units))
	for _, u := range units {
		if u == nil {
			continue
		}
		deployunit.ApplyReleaseDefaults(&u.CreateDeployUnitSpec)
		if u.CapacityClass == deployunit.CAPACITY_VALIDATION {
			continue
		}
		if u.ReleaseShape == deployunit.SHAPE_GRAY || u.ReleaseShape == deployunit.SHAPE_PRE_RELEASE {
			continue
		}
		out = append(out, u)
	}
	return out
}

// SessionServingLane 会话执行按泳道的流量动作时用的正式接流泳道。
//
// 会话可以是**预发阶段**建单的（direct：钉部署单元、不带泳道），推进到灰度/正式后才按泳道执行；
// 老会话的 lane_id 因此可能为空 ⇒ 这里统一解析一次（正式槽所在泳道），
// 供 promote_weight / switch_traffic / 蓝绿同步 / 回滚共用，避免各自拼字符串或直接失败。
// 已有泳道的会话原样返回；直发/逐台不需要泳道，返回空。
func SessionServingLane(sessionType SESSION_TYPE, laneID string, units []*deployunit.DeployUnit) string {
	if lane := strings.TrimSpace(laneID); lane != "" {
		return lane
	}
	if !RequiresSessionLane(sessionType) {
		return ""
	}
	return deployunit.ServingLaneID(units)
}
