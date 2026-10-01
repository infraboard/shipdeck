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
)

// SESSION_STATUS 发布会话状态
type SESSION_STATUS string

func (s SESSION_STATUS) String() string { return string(s) }

const (
	SESSION_STATUS_OPEN          SESSION_STATUS = "open"
	SESSION_STATUS_AWAITING_USER SESSION_STATUS = "awaiting_user"
	SESSION_STATUS_COMPLETED     SESSION_STATUS = "completed"
	SESSION_STATUS_FAILED        SESSION_STATUS = "failed"
	SESSION_STATUS_CANCELLED     SESSION_STATUS = "cancelled"
)

func (s SESSION_STATUS) IsActive() bool {
	switch s {
	case SESSION_STATUS_OPEN, SESSION_STATUS_AWAITING_USER:
		return true
	default:
		return false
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
	ACTION_ACK_VERIFY            SESSION_ACTION = "ack_verify"
	ACTION_COMPLETE              SESSION_ACTION = "complete"
)
