package deployunit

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
	SHAPE_GRAY        RELEASE_SHAPE = "gray"
)

// SLOT_ROLE 泳道内逻辑槽位（lane 内唯一）
type SLOT_ROLE string

func (r SLOT_ROLE) String() string { return string(r) }

const (
	SLOT_STABLE      SLOT_ROLE = "stable"
	SLOT_BLUE        SLOT_ROLE = "blue"
	SLOT_GREEN       SLOT_ROLE = "green"
	SLOT_A           SLOT_ROLE = "slot_a"
	SLOT_B           SLOT_ROLE = "slot_b"
	SLOT_C           SLOT_ROLE = "slot_c"
	SLOT_PRE_RELEASE SLOT_ROLE = "pre_release"
	SLOT_GRAY        SLOT_ROLE = "gray"
)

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
