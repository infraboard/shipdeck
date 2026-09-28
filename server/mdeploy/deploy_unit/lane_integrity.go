package deployunit

import (
	"strings"

	"github.com/infraboard/mcube/v2/exception"
)

// AssertLaneConsistentWithExisting 新单元与同泳道已有单元的发布档案字段一致。
func AssertLaneConsistentWithExisting(spec *CreateDeployUnitSpec, existing []*DeployUnit) error {
	if spec == nil || strings.TrimSpace(spec.LaneId) == "" || len(existing) == 0 {
		return nil
	}
	ApplyReleaseDefaults(spec)
	ref := existing[0]
	ApplyReleaseDefaults(&ref.CreateDeployUnitSpec)

	if spec.CapacityClass != ref.CapacityClass {
		return exception.NewBadRequest("lane %s capacity_class mismatch: new=%s existing=%s",
			spec.LaneId, spec.CapacityClass, ref.CapacityClass)
	}
	if spec.ReleaseShape != ref.ReleaseShape {
		return exception.NewBadRequest("lane %s release_shape mismatch: new=%s existing=%s",
			spec.LaneId, spec.ReleaseShape, ref.ReleaseShape)
	}
	if spec.Platform != ref.Platform {
		return exception.NewBadRequest("lane %s platform mismatch: new=%s existing=%s",
			spec.LaneId, spec.Platform, ref.Platform)
	}
	if strings.TrimSpace(spec.IntendedSessionType) != strings.TrimSpace(ref.IntendedSessionType) {
		return exception.NewBadRequest("lane %s intended_session_type mismatch: new=%s existing=%s",
			spec.LaneId, spec.IntendedSessionType, ref.IntendedSessionType)
	}
	if err := assertLaneTrafficBindingMatch(spec.TrafficBinding, ref.TrafficBinding, spec.LaneId); err != nil {
		return err
	}
	return nil
}

func assertLaneTrafficBindingMatch(newTB, refTB *TrafficBinding, laneID string) error {
	if newTB == nil || refTB == nil {
		return nil
	}
	newP := string(newTB.Provider)
	refP := string(refTB.Provider)
	if newP != "" && refP != "" && newP != refP {
		return exception.NewBadRequest("lane %s traffic provider mismatch: new=%s existing=%s",
			laneID, newP, refP)
	}
	newGW := strings.TrimSpace(newTB.GatewayFacilityRef)
	refGW := strings.TrimSpace(refTB.GatewayFacilityRef)
	if newGW != "" && refGW != "" && newGW != refGW {
		return exception.NewBadRequest("lane %s gateway_facility_ref mismatch: new=%s existing=%s",
			laneID, newGW, refGW)
	}
	return nil
}

// AssessLaneIntegrity 评估泳道完整性（不抛错，供 Describe / UI 提示）。
func AssessLaneIntegrity(shape RELEASE_SHAPE, units []*DeployUnit) *LaneIntegrityView {
	view := &LaneIntegrityView{
		Complete:  true,
		Shape:     string(shape),
		UnitCount: countNonNilUnits(units),
	}
	switch shape {
	case SHAPE_BLUE_GREEN:
		hasBlue, hasGreen := false, false
		for _, u := range units {
			if u == nil {
				continue
			}
			switch u.SlotRole {
			case SLOT_BLUE:
				hasBlue = true
			case SLOT_GREEN:
				hasGreen = true
			}
		}
		if !hasBlue {
			view.Missing = append(view.Missing, string(SLOT_BLUE))
		}
		if !hasGreen {
			view.Missing = append(view.Missing, string(SLOT_GREEN))
		}
		view.Complete = hasBlue && hasGreen
		if !view.Complete {
			view.Message = "蓝绿泳道需成对 blue + green 槽位；创建发布会话前请补齐对端单元"
		}
	case SHAPE_MULTI_SLOT:
		if view.UnitCount < 2 {
			view.Complete = false
			view.Missing = []string{"additional_slot"}
			view.Message = "多槽泳道至少需要 2 个部署单元（如 slot_a + slot_b）"
		}
	default:
		// single / gray / pre_release：不要求多槽成对
	}
	return view
}

func countNonNilUnits(units []*DeployUnit) int {
	n := 0
	for _, u := range units {
		if u != nil {
			n++
		}
	}
	return n
}

func LaneSiblingsFromUnits(units []*DeployUnit) []*LaneSiblingView {
	out := make([]*LaneSiblingView, 0, len(units))
	for _, u := range units {
		if u == nil || strings.TrimSpace(u.Id) == "" {
			continue
		}
		active := u.TrafficBinding != nil && u.TrafficBinding.IsActive
		out = append(out, &LaneSiblingView{
			Id:       u.Id,
			Name:     u.Name,
			SlotRole: u.SlotRole,
			IsActive: active,
		})
	}
	return out
}

// ValidateLaneIntegrity 校验泳道槽位完整性（DESIGN §3.5）。
func ValidateLaneIntegrity(shape RELEASE_SHAPE, units []*DeployUnit) error {
	view := AssessLaneIntegrity(shape, units)
	if view == nil || view.Complete {
		return nil
	}
	switch shape {
	case SHAPE_BLUE_GREEN:
		return exception.NewBadRequest("blue_green lane requires exactly blue and green slots (have %d units)", len(units))
	case SHAPE_MULTI_SLOT:
		return exception.NewBadRequest("multi_slot lane requires at least 2 deploy units")
	default:
		return exception.NewBadRequest("%s", view.Message)
	}
}

// ValidateLaneUnitsShape 泳道内单元 release_shape 一致且匹配期望形态。
func ValidateLaneUnitsShape(units []*DeployUnit, want RELEASE_SHAPE) error {
	if want == "" {
		return nil
	}
	for _, u := range units {
		if u == nil {
			continue
		}
		ApplyReleaseDefaults(&u.CreateDeployUnitSpec)
		if u.ReleaseShape != want {
			return exception.NewBadRequest("lane unit %s has release_shape %s, want %s", u.Name, u.ReleaseShape, want)
		}
	}
	return ValidateLaneIntegrity(want, units)
}
