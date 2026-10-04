package deployunit

import (
	"net"
	"strings"

	"github.com/infraboard/mcube/v2/exception"
)

func trim(s string) string { return strings.TrimSpace(s) }

func normalizeEnum(s string) string { return strings.ToLower(strings.TrimSpace(s)) }

// ValidateAPISIXBackendRef 要求非空 host:port（可逗号分隔），禁止 URL。
func ValidateAPISIXBackendRef(ref string) error {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return exception.NewBadRequest("apisix 需要 backend_ref（host:port，多个用逗号分隔）")
	}
	low := strings.ToLower(ref)
	if strings.HasPrefix(low, "http://") || strings.HasPrefix(low, "https://") {
		return exception.NewBadRequest("backend_ref 须为 host:port（可逗号分隔），不能是 URL")
	}
	parts := strings.Split(ref, ",")
	n := 0
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		host, port, err := net.SplitHostPort(p)
		if err != nil || strings.TrimSpace(host) == "" || strings.TrimSpace(port) == "" {
			return exception.NewBadRequest("invalid backend node %q, want host:port", p)
		}
		n++
	}
	if n == 0 {
		return exception.NewBadRequest("apisix 需要 backend_ref（host:port，多个用逗号分隔）")
	}
	return nil
}

// ApplyReleaseDefaults 未填发布档案时补默认值（兼容历史数据）
func ApplyReleaseDefaults(spec *CreateDeployUnitSpec) {
	if spec == nil {
		return
	}
	if spec.CapacityClass == "" {
		spec.CapacityClass = CAPACITY_STANDARD
	}
	if spec.ReleaseShape == "" {
		spec.ReleaseShape = defaultShapeForClass(spec.CapacityClass)
	}
	if spec.SlotRole == "" {
		spec.SlotRole = defaultSlotForShape(spec.ReleaseShape)
	}
	if spec.TrafficBinding == nil {
		tb := DefaultTrafficBinding(spec.CapacityClass, spec.ReleaseShape, spec.SlotRole)
		spec.TrafficBinding = &tb
	} else {
		spec.TrafficBinding.Normalize()
	}
}

func defaultShapeForClass(c CAPACITY_CLASS) RELEASE_SHAPE {
	switch c {
	case CAPACITY_VALIDATION:
		return SHAPE_PRE_RELEASE
	default:
		return SHAPE_SINGLE
	}
}

func defaultSlotForShape(shape RELEASE_SHAPE) SLOT_ROLE {
	switch shape {
	case SHAPE_BLUE_GREEN:
		return SLOT_BLUE
	case SHAPE_MULTI_SLOT:
		return SLOT_A
	case SHAPE_PRE_RELEASE:
		return SLOT_PRE_RELEASE
	case SHAPE_GRAY:
		return SLOT_GRAY
	default:
		return SLOT_STABLE
	}
}

func ValidCapacityClass(c CAPACITY_CLASS) bool {
	switch c {
	case CAPACITY_STANDARD, CAPACITY_VALIDATION:
		return true
	default:
		return false
	}
}

func ValidReleaseShapeForClass(c CAPACITY_CLASS, s RELEASE_SHAPE) bool {
	switch c {
	case CAPACITY_STANDARD:
		switch s {
		case SHAPE_SINGLE, SHAPE_BLUE_GREEN, SHAPE_MULTI_SLOT:
			return true
		}
	case CAPACITY_VALIDATION:
		switch s {
		case SHAPE_PRE_RELEASE, SHAPE_GRAY:
			return true
		}
	}
	return false
}

func ValidSlotRoleForShape(shape RELEASE_SHAPE, role SLOT_ROLE) bool {
	switch shape {
	case SHAPE_SINGLE:
		return role == SLOT_STABLE
	case SHAPE_BLUE_GREEN:
		return role == SLOT_BLUE || role == SLOT_GREEN
	case SHAPE_MULTI_SLOT:
		return isMultiSlotRole(role)
	case SHAPE_PRE_RELEASE:
		return role == SLOT_PRE_RELEASE
	case SHAPE_GRAY:
		return role == SLOT_GRAY
	default:
		return false
	}
}

// ValidateReleaseProfile 校验发布档案组合
func ValidateReleaseProfile(spec *CreateDeployUnitSpec) error {
	if spec == nil {
		return exception.NewBadRequest("release profile spec is required")
	}
	ApplyReleaseDefaults(spec)

	if !ValidCapacityClass(spec.CapacityClass) {
		return exception.NewBadRequest("invalid capacity_class")
	}
	if !ValidReleaseShapeForClass(spec.CapacityClass, spec.ReleaseShape) {
		return exception.NewBadRequest("release_shape %s not allowed for capacity_class %s", spec.ReleaseShape, spec.CapacityClass)
	}
	if !ValidSlotRoleForShape(spec.ReleaseShape, spec.SlotRole) {
		return exception.NewBadRequest("slot_role %s not allowed for release_shape %s", spec.SlotRole, spec.ReleaseShape)
	}
	if requiresLane(spec.ReleaseShape) && trim(spec.LaneId) == "" {
		return exception.NewBadRequest("lane_id is required for release_shape %s", spec.ReleaseShape)
	}
	if spec.TrafficBinding != nil {
		spec.TrafficBinding.Normalize()
		if spec.TrafficBinding.Provider == TRAFFIC_PROVIDER_APISIX {
			ref := spec.TrafficBinding.BackendRef
			// 泳道切流形态创建时就必须有节点；单槽可后补，切流 Ensure 时再校验
			if ref != "" || requiresAPISIXBackendRef(spec.ReleaseShape) {
				if err := ValidateAPISIXBackendRef(ref); err != nil {
					return err
				}
			}
		}
	}
	if spec.ReleaseShape == SHAPE_SINGLE {
		spec.LaneId = ""
		spec.IntendedSessionType = ""
	}
	if spec.ReleaseShape == SHAPE_BLUE_GREEN || spec.ReleaseShape == SHAPE_PRE_RELEASE {
		spec.IntendedSessionType = ""
	}
	if spec.ReleaseShape == SHAPE_GRAY && spec.IntendedSessionType == "" {
		spec.IntendedSessionType = "gray"
	}
	if spec.ReleaseShape == SHAPE_MULTI_SLOT {
		switch strings.ToLower(strings.TrimSpace(spec.IntendedSessionType)) {
		case "canary":
			spec.IntendedSessionType = "canary"
		case "gray":
			return exception.NewBadRequest("multi_slot 请用 intended_session_type=canary；灰度档案请用 release_shape=gray（勿把 gray 写成金丝雀）")
		default:
			return exception.NewBadRequest("intended_session_type must be canary for multi_slot")
		}
	}
	if err := ValidateExposureForShape(spec.ReleaseShape, spec.Exposure); err != nil {
		return err
	}
	return nil
}

// isMultiSlotRole slot_{label}，lane 内唯一；P0 不设硬上限。
func isMultiSlotRole(role SLOT_ROLE) bool {
	r := strings.ToLower(strings.TrimSpace(string(role)))
	if !strings.HasPrefix(r, "slot_") {
		return false
	}
	return strings.TrimSpace(strings.TrimPrefix(r, "slot_")) != ""
}

func requiresLane(shape RELEASE_SHAPE) bool {
	switch shape {
	case SHAPE_SINGLE:
		return false
	default:
		return true
	}
}

func requiresAPISIXBackendRef(shape RELEASE_SHAPE) bool {
	switch shape {
	case SHAPE_BLUE_GREEN, SHAPE_MULTI_SLOT, SHAPE_GRAY:
		return true
	default:
		return false
	}
}

// LaneSlotKey 泳道内槽位唯一键
func LaneSlotKey(laneID string, role SLOT_ROLE) string {
	return trim(laneID) + "|" + string(role)
}
