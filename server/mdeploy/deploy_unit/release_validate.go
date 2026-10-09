package deployunit

import (
	"net"
	"strings"

	"github.com/infraboard/mcube/v2/exception"
)

func trim(s string) string { return strings.TrimSpace(s) }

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
		// 语义化：金丝雀用 stable/canary；灰度滚动用 slot_a/slot_b 这类对等槽。
		return isMultiSlotRole(role) || role == SLOT_STABLE || role == SLOT_CANARY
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
		if err := normalizeMultiSlotIntent(spec); err != nil {
			return err
		}
	}
	if err := ValidateExposureForShape(spec.ReleaseShape, spec.Exposure); err != nil {
		return err
	}
	return nil
}

// normalizeMultiSlotIntent 归一 multi_slot 的正式方式，并校验槽位角色与之匹配（语义化、无歧义）。
//
// 规则：
//   - 已声明 canary（金丝雀）/ slot_rollout（灰度滚动）：原样保留；
//   - 空：按槽位角色反推（stable/canary ⇒ 金丝雀；否则默认灰度滚动）；
//   - gray：明确拒绝 —— 这是**阶段**「灰度白名单验证」，不是正式方式，须用 release_shape=gray；
//   - 其它：报错。
func normalizeMultiSlotIntent(spec *CreateDeployUnitSpec) error {
	switch normalizeEnum(spec.IntendedSessionType) {
	case "canary", "slot_rollout":
		spec.IntendedSessionType = normalizeEnum(spec.IntendedSessionType)
	case "":
		if IsMultiSlotCanaryRoles(spec.SlotRole) {
			spec.IntendedSessionType = "canary"
		} else {
			spec.IntendedSessionType = "slot_rollout"
		}
	case "gray":
		return exception.NewBadRequest(
			"intended_session_type=gray 是发布**阶段**的「灰度白名单验证」，不是正式方式。" +
				"multi_slot 的正式方式请选 slot_rollout（灰度滚动，A/B 对等双槽）或 canary（金丝雀，主版本池 + 验证槽）；" +
				"阶段灰度白名单验证请用 release_shape=gray")
	default:
		return exception.NewBadRequest("multi_slot 的 intended_session_type 只支持 slot_rollout（灰度滚动）或 canary（金丝雀）")
	}

	switch spec.IntendedSessionType {
	case "canary":
		if !IsMultiSlotCanaryRoles(spec.SlotRole) {
			return exception.NewBadRequest(
				"金丝雀 multi_slot 的槽位角色须为 stable（主版本池）或 canary（金丝雀验证槽），当前 slot_role=%s", spec.SlotRole)
		}
	default: // slot_rollout
		if !isMultiSlotRole(spec.SlotRole) {
			return exception.NewBadRequest(
				"灰度滚动 multi_slot 的槽位角色须为 slot_a/slot_b 这类对等槽，当前 slot_role=%s", spec.SlotRole)
		}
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
