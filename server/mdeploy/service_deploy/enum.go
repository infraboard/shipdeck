package servicedeploy

// DEPLOY_STRATEGY 部署策略
type DEPLOY_STRATEGY string

func (s DEPLOY_STRATEGY) String() string { return string(s) }

const (
	STRATEGY_ROLLING    DEPLOY_STRATEGY = "rolling"
	STRATEGY_SEQUENTIAL DEPLOY_STRATEGY = "sequential"
	STRATEGY_BLUE_GREEN DEPLOY_STRATEGY = "blue_green"
	STRATEGY_CANARY     DEPLOY_STRATEGY = "canary"
	STRATEGY_RECREATE   DEPLOY_STRATEGY = "recreate"
	STRATEGY_CUSTOM     DEPLOY_STRATEGY = "custom"
)

// DEPLOY_STATUS 部署记录状态
type DEPLOY_STATUS string

func (s DEPLOY_STATUS) String() string { return string(s) }

const (
	DEPLOY_STATUS_PENDING     DEPLOY_STATUS = "pending"
	DEPLOY_STATUS_RUNNING     DEPLOY_STATUS = "running"
	DEPLOY_STATUS_PAUSED      DEPLOY_STATUS = "paused"
	DEPLOY_STATUS_SUCCESS     DEPLOY_STATUS = "success"
	DEPLOY_STATUS_FAILED      DEPLOY_STATUS = "failed"
	DEPLOY_STATUS_CANCELLED   DEPLOY_STATUS = "cancelled"
	DEPLOY_STATUS_ROLLED_BACK DEPLOY_STATUS = "rolled_back"
)

// DEPLOY_COLOR 蓝绿颜色
type DEPLOY_COLOR string

func (c DEPLOY_COLOR) String() string { return string(c) }

const (
	COLOR_BLUE  DEPLOY_COLOR = "blue"
	COLOR_GREEN DEPLOY_COLOR = "green"
)

// SEQUENTIAL_ON_FAILURE 逐台失败策略
type SEQUENTIAL_ON_FAILURE string

func (s SEQUENTIAL_ON_FAILURE) String() string { return string(s) }

const (
	SEQUENTIAL_ON_FAILURE_STOP              SEQUENTIAL_ON_FAILURE = "stop"
	SEQUENTIAL_ON_FAILURE_CONTINUE          SEQUENTIAL_ON_FAILURE = "continue"
	SEQUENTIAL_ON_FAILURE_PAUSE_FOR_APPROVE SEQUENTIAL_ON_FAILURE = "pause_for_approve"
)

// ADVANCE_ACTION 推进动作（蓝绿切流 / 下一批等）
type ADVANCE_ACTION string

func (a ADVANCE_ACTION) String() string { return string(a) }

const (
	ADVANCE_CONTINUE_BATCH ADVANCE_ACTION = "continue_batch"
	ADVANCE_SWITCH_TRAFFIC ADVANCE_ACTION = "switch_traffic"
	ADVANCE_PROMOTE_CANARY ADVANCE_ACTION = "promote_canary"
	ADVANCE_RESUME         ADVANCE_ACTION = "resume"
)
