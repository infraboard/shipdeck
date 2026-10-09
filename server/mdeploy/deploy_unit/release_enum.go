package deployunit

import "strings"

// ============================================================================
// 三条正交轴（命名必须互不混淆）
//
// 1) 发布**阶段** release_phase：pre（预发）→ gray → formal（正式）。
//    阶段里的部署都是**验证性**的 —— 预发槽 / 灰度白名单验证槽，临时、可回收、不接主流量。
//
// 2) 发布**形态** release_shape：泳道内槽位的**结构**。
//    standard：single（单槽）/ blue_green（蓝绿双集群）/ multi_slot（多槽 A/B…）；
//    validation：pre_release（预发槽）/ gray（**灰度白名单验证槽**）。
//
// 3) 发布**方式（正式方式）** session_type：正式阶段用什么方法发，**也是部署最终状态**。
//    direct / sequential / blue_green / canary / slot_rollout。
//
// ★ 最容易混的两个「灰度」：★
//   - 阶段 / 形态的 `gray` = **灰度白名单验证**（临时验证槽，可能回收，不接主流量）。
//   - 正式方式的 `slot_rollout` = **灰度滚动**（A/B 对等双槽交替放量，正式、最终状态）。
//   二者不是一回事，命名里必须带「白名单验证」或「滚动」加以区分，禁止只写「灰度」。
//
// multi_slot 的两个子形态（用 intended_session_type 区分，且槽位角色**语义化**，杜绝推断歧义）：
//   - 金丝雀 canary：两槽**不对等** —— `stable`（主版本池）+ `canary`（金丝雀验证槽）。
//   - 灰度滚动 slot_rollout：两槽**对等、可交替** —— `slot_a` + `slot_b`。
// ============================================================================

// CAPACITY_CLASS 容量大类：标准集群 vs 验证集群
type CAPACITY_CLASS string

func (c CAPACITY_CLASS) String() string { return string(c) }

const (
	CAPACITY_STANDARD   CAPACITY_CLASS = "standard"
	CAPACITY_VALIDATION CAPACITY_CLASS = "validation"
)

// RELEASE_SHAPE 发布形态（随 capacity_class 解释）
type RELEASE_SHAPE string

func (s RELEASE_SHAPE) String() string { return string(s) }

const (
	// standard 下
	SHAPE_SINGLE     RELEASE_SHAPE = "single"
	SHAPE_BLUE_GREEN RELEASE_SHAPE = "blue_green"
	SHAPE_MULTI_SLOT RELEASE_SHAPE = "multi_slot"
	// validation 下
	SHAPE_PRE_RELEASE RELEASE_SHAPE = "pre_release"
	// SHAPE_GRAY 灰度白名单验证槽（阶段验证载体，非正式方式）。
	//
	// 值固定为 "gray"（历史库/接口兼容）；语义是「**阶段**灰度白名单验证」，
	// 与正式方式 SESSION_SLOT_ROLLOUT（灰度滚动）完全不同，勿混。
	SHAPE_GRAY RELEASE_SHAPE = "gray"
)

// SLOT_ROLE 泳道内逻辑槽位（lane 内唯一）
type SLOT_ROLE string

func (r SLOT_ROLE) String() string { return string(r) }

const (
	// SLOT_STABLE 稳定主槽：single 直发单槽；或金丝雀泳道的**主版本池**。
	SLOT_STABLE SLOT_ROLE = "stable"
	// SLOT_BLUE / SLOT_GREEN 蓝绿双集群。
	SLOT_BLUE  SLOT_ROLE = "blue"
	SLOT_GREEN SLOT_ROLE = "green"
	// SLOT_A / SLOT_B / SLOT_C 灰度滚动（slot_rollout）的**对等**槽位，可交替承载新/旧版本。
	SLOT_A SLOT_ROLE = "slot_a"
	SLOT_B SLOT_ROLE = "slot_b"
	SLOT_C SLOT_ROLE = "slot_c"
	// SLOT_CANARY 金丝雀泳道的**金丝雀验证槽**（承接小流量抽检，非主版本池）。
	SLOT_CANARY SLOT_ROLE = "canary"
	// SLOT_PRE_RELEASE 预发验证槽（阶段验证载体）。
	SLOT_PRE_RELEASE SLOT_ROLE = "pre_release"
	// SLOT_GRAY 灰度白名单验证槽（阶段验证载体，可临时/回收）。
	SLOT_GRAY SLOT_ROLE = "gray"
)

// MultiSlotRoles 依 intended_session_type 规定 multi_slot 的槽位角色（语义化，无歧义）：
//   - 金丝雀 canary：stable（主版本池）+ canary（金丝雀验证槽）；
//   - 灰度滚动 slot_rollout（默认）：slot_a + slot_b（对等、可交替）。
func MultiSlotRoles(intended string) []SLOT_ROLE {
	if normalizeEnum(intended) == "canary" {
		return []SLOT_ROLE{SLOT_STABLE, SLOT_CANARY}
	}
	return []SLOT_ROLE{SLOT_A, SLOT_B}
}

// IsMultiSlotCanaryRoles 该角色是否属于金丝雀双槽（主版本池 / 金丝雀验证槽）。
func IsMultiSlotCanaryRoles(role SLOT_ROLE) bool {
	return role == SLOT_STABLE || role == SLOT_CANARY
}

// IsMultiSlotRolloutRole 该角色是否属于灰度滚动的对等槽（slot_a/slot_b/slot_c…）。
func IsMultiSlotRolloutRole(role SLOT_ROLE) bool {
	return isMultiSlotRole(role)
}

func normalizeEnum(s string) string { return strings.ToLower(strings.TrimSpace(s)) }

// TRAFFIC_PROVIDER 流量对接提供方（流量轴后置，先记账）
type TRAFFIC_PROVIDER string

func (p TRAFFIC_PROVIDER) String() string { return string(p) }

const (
	TRAFFIC_PROVIDER_APISIX  TRAFFIC_PROVIDER = "apisix"
	TRAFFIC_PROVIDER_LB      TRAFFIC_PROVIDER = "lb"
	TRAFFIC_PROVIDER_INGRESS TRAFFIC_PROVIDER = "ingress"
	TRAFFIC_PROVIDER_MESH    TRAFFIC_PROVIDER = "mesh"
	TRAFFIC_PROVIDER_MANUAL  TRAFFIC_PROVIDER = "manual"
)

// BLUE_GREEN_PHASE 蓝绿发布会话阶段（ServiceDeploy 编排用，catalog 下发）
type BLUE_GREEN_PHASE string

func (p BLUE_GREEN_PHASE) String() string { return string(p) }

// IsRollbackSideUnit 预发槽和灰度临时槽不承接「回上一版」。
func IsRollbackSideUnit(unit *DeployUnit) bool {
	if unit == nil {
		return false
	}
	switch unit.ReleaseShape {
	case SHAPE_PRE_RELEASE, SHAPE_GRAY:
		return true
	}
	switch unit.SlotRole {
	case SLOT_PRE_RELEASE, SLOT_GRAY:
		return true
	}
	return false
}

const (
	BG_PHASE_EXPAND_TARGET  BLUE_GREEN_PHASE = "expand_target"
	BG_PHASE_VERIFY_TARGET  BLUE_GREEN_PHASE = "verify_target"
	BG_PHASE_SWITCH_TRAFFIC BLUE_GREEN_PHASE = "switch_traffic"
	BG_PHASE_RETIRE_SOURCE  BLUE_GREEN_PHASE = "retire_source"
)
