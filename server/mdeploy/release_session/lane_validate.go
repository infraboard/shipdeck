package releasesession

import (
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
		if err := deployunit.ValidateLaneUnitsShape(units, deployunit.SHAPE_MULTI_SLOT); err != nil {
			return err
		}
		hasA, hasB := false, false
		for _, u := range units {
			if u == nil {
				continue
			}
			deployunit.ApplyReleaseDefaults(&u.CreateDeployUnitSpec)
			if u.CapacityClass == deployunit.CAPACITY_VALIDATION {
				continue
			}
			switch u.SlotRole {
			case deployunit.SLOT_A:
				hasA = true
			case deployunit.SLOT_B:
				hasB = true
			}
		}
		if !hasA || !hasB {
			return exception.NewBadRequest("canary session lane requires slot_a (stable) and slot_b (canary) deploy units")
		}
		return nil
	case SESSION_GRAY:
		persistent := PersistentStandardLaneUnits(units)
		if err := deployunit.ValidateLaneUnitsShape(persistent, deployunit.SHAPE_MULTI_SLOT); err != nil {
			return err
		}
		hasA, hasB := false, false
		for _, u := range persistent {
			if u == nil {
				continue
			}
			switch u.SlotRole {
			case deployunit.SLOT_A:
				hasA = true
			case deployunit.SLOT_B:
				hasB = true
			}
		}
		if !hasA || !hasB {
			return exception.NewBadRequest("gray session lane requires standard slot_a and slot_b deploy units (A/B serving pair)")
		}
		return nil
	case SESSION_SEQUENTIAL, SESSION_DIRECT:
		return nil
	default:
		return nil
	}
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
