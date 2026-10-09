package releasesession

// SESSION_TYPE 发布会话类型
type SESSION_TYPE string

func (t SESSION_TYPE) String() string { return string(t) }

const (
	SESSION_DIRECT     SESSION_TYPE = "direct"
	SESSION_BLUE_GREEN SESSION_TYPE = "blue_green"
	SESSION_CANARY     SESSION_TYPE = "canary"
	SESSION_GRAY       SESSION_TYPE = "gray"
	SESSION_SEQUENTIAL SESSION_TYPE = "sequential"
	// SESSION_SLOT_ROLLOUT A/B 双槽交替发布（界面标签「灰度」）。
	//
	// 与 SESSION_GRAY（发布**阶段**、白名单打在临时验证槽）不是一回事 ✗：
	// slot_rollout 是**正式方式**——一个槽跑老版本、另一个槽上完整新版本，
	// 权重从 0 放量到 100% 后收掉旧槽。multi_slot 档案没声明 IntendedSessionType
	// 时的默认方式（比金丝雀稳：新槽先整体就绪再放量）。
	SESSION_SLOT_ROLLOUT SESSION_TYPE = "slot_rollout"
)

// SESSION_STATUS 发布会话状态
type SESSION_STATUS string

func (s SESSION_STATUS) String() string { return string(s) }

const (
	SESSION_STATUS_OPEN            SESSION_STATUS = "open"
	SESSION_STATUS_AWAITING_USER   SESSION_STATUS = "awaiting_user"
	SESSION_STATUS_COMPLETED       SESSION_STATUS = "completed"
	SESSION_STATUS_ROLLING_BACK    SESSION_STATUS = "rolling_back"
	SESSION_STATUS_ROLLED_BACK     SESSION_STATUS = "rolled_back"
	SESSION_STATUS_ROLLBACK_FAILED SESSION_STATUS = "rollback_failed"
	SESSION_STATUS_FAILED          SESSION_STATUS = "failed"
	SESSION_STATUS_CANCELLED       SESSION_STATUS = "cancelled"
)

func (s SESSION_STATUS) IsActive() bool {
	switch s {
	case SESSION_STATUS_OPEN, SESSION_STATUS_AWAITING_USER, SESSION_STATUS_ROLLING_BACK:
		return true
	default:
		return false
	}
}

// ActiveStatusStrings 并发锁查询用的活跃状态列表。
func ActiveStatusStrings() []string {
	return []string{
		string(SESSION_STATUS_OPEN),
		string(SESSION_STATUS_AWAITING_USER),
		string(SESSION_STATUS_ROLLING_BACK),
	}
}

// CanPostCompleteRollback 办结后是否允许 POST /rollback（不含覆盖判定）。
func (s SESSION_STATUS) CanPostCompleteRollback() bool {
	return s == SESSION_STATUS_COMPLETED || s == SESSION_STATUS_ROLLBACK_FAILED
}

// RollbackStatusBlockReason 仅按 status 给出不可回滚原因；可回滚状态返回空串。
func (s SESSION_STATUS) RollbackStatusBlockReason() string {
	if s.CanPostCompleteRollback() {
		return ""
	}
	switch s {
	case SESSION_STATUS_ROLLING_BACK:
		return "回滚进行中"
	case SESSION_STATUS_ROLLED_BACK:
		return "本场已回滚"
	case SESSION_STATUS_CANCELLED, SESSION_STATUS_FAILED:
		return "中途结束的会话请用发版单回上一版或单元页"
	case SESSION_STATUS_OPEN, SESSION_STATUS_AWAITING_USER:
		return "会话尚未办结，请用取消收口或继续正向发布"
	default:
		return "当前状态不可回滚"
	}
}

// SESSION_ACTION 发布会话动作（人工触发）
type SESSION_ACTION string

func (a SESSION_ACTION) String() string { return string(a) }

const (
	ACTION_DEPLOY_ROLL           SESSION_ACTION = "deploy.roll"
	ACTION_DEPLOY_SCALE          SESSION_ACTION = "deploy.scale"
	ACTION_DEPLOY_CONTINUE_BATCH SESSION_ACTION = "deploy.continue_batch"
	ACTION_DEPLOY_CONFIG_ONLY    SESSION_ACTION = "deploy.config_only"
	ACTION_SWITCH_TRAFFIC        SESSION_ACTION = "switch_traffic"
	ACTION_PROMOTE_WEIGHT        SESSION_ACTION = "promote_weight"
	ACTION_APPLY_WHITELIST       SESSION_ACTION = "apply_whitelist"
	ACTION_SYNC_GATEWAY_TAG      SESSION_ACTION = "sync_gateway_tag"
	ACTION_SYNC_CAPACITY_WEIGHTS SESSION_ACTION = "sync_capacity_weights"
	ACTION_SYNC_UNIT_RUNTIME     SESSION_ACTION = "sync_unit_runtime"
	// ACTION_SYNC_LIVE 会话页自动刷新用的统一同步：子部署 Sync + 单元运行态（蓝绿含权重）。
	ACTION_SYNC_LIVE  SESSION_ACTION = "sync_live"
	ACTION_ACK_VERIFY SESSION_ACTION = "ack_verify"
	ACTION_COMPLETE   SESSION_ACTION = "complete"
)
