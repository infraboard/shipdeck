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

// DEPLOY_INTENT 本条记录在干什么：升级族 vs 回滚族
type DEPLOY_INTENT string

func (s DEPLOY_INTENT) String() string { return string(s) }

const (
	DEPLOY_INTENT_FORWARD  DEPLOY_INTENT = "forward"
	DEPLOY_INTENT_ROLLBACK DEPLOY_INTENT = "rollback"
)

func (s DEPLOY_INTENT) Normalize() DEPLOY_INTENT {
	if s == DEPLOY_INTENT_ROLLBACK {
		return DEPLOY_INTENT_ROLLBACK
	}
	return DEPLOY_INTENT_FORWARD
}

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
	// DEPLOY_STATUS_ROLLED_BACK 已废弃：从未作为「回滚单」写入；禁止新写。
	DEPLOY_STATUS_ROLLED_BACK DEPLOY_STATUS = "rolled_back"

	DEPLOY_STATUS_ROLLBACK_PENDING   DEPLOY_STATUS = "rollback_pending"
	DEPLOY_STATUS_ROLLING_BACK       DEPLOY_STATUS = "rolling_back"
	DEPLOY_STATUS_ROLLBACK_PAUSED    DEPLOY_STATUS = "rollback_paused"
	DEPLOY_STATUS_ROLLBACK_SUCCESS   DEPLOY_STATUS = "rollback_success"
	DEPLOY_STATUS_ROLLBACK_FAILED    DEPLOY_STATUS = "rollback_failed"
	DEPLOY_STATUS_ROLLBACK_CANCELLED DEPLOY_STATUS = "rollback_cancelled"
)

// CanonicalStatus 把两族状态映回执行器使用的升级族值。
func CanonicalStatus(s DEPLOY_STATUS) DEPLOY_STATUS {
	switch s {
	case DEPLOY_STATUS_ROLLBACK_PENDING:
		return DEPLOY_STATUS_PENDING
	case DEPLOY_STATUS_ROLLING_BACK:
		return DEPLOY_STATUS_RUNNING
	case DEPLOY_STATUS_ROLLBACK_PAUSED:
		return DEPLOY_STATUS_PAUSED
	case DEPLOY_STATUS_ROLLBACK_SUCCESS, DEPLOY_STATUS_ROLLED_BACK:
		return DEPLOY_STATUS_SUCCESS
	case DEPLOY_STATUS_ROLLBACK_FAILED:
		return DEPLOY_STATUS_FAILED
	case DEPLOY_STATUS_ROLLBACK_CANCELLED:
		return DEPLOY_STATUS_CANCELLED
	default:
		return s
	}
}

// StatusForIntent 按意图写入对应族，禁止回滚单写成 success/running。
func StatusForIntent(intent DEPLOY_INTENT, status DEPLOY_STATUS) DEPLOY_STATUS {
	can := CanonicalStatus(status)
	if intent.Normalize() != DEPLOY_INTENT_ROLLBACK {
		if can == DEPLOY_STATUS_ROLLED_BACK {
			return DEPLOY_STATUS_SUCCESS
		}
		return can
	}
	switch can {
	case DEPLOY_STATUS_PENDING:
		return DEPLOY_STATUS_ROLLBACK_PENDING
	case DEPLOY_STATUS_RUNNING:
		return DEPLOY_STATUS_ROLLING_BACK
	case DEPLOY_STATUS_PAUSED:
		return DEPLOY_STATUS_ROLLBACK_PAUSED
	case DEPLOY_STATUS_SUCCESS:
		return DEPLOY_STATUS_ROLLBACK_SUCCESS
	case DEPLOY_STATUS_FAILED:
		return DEPLOY_STATUS_ROLLBACK_FAILED
	case DEPLOY_STATUS_CANCELLED:
		return DEPLOY_STATUS_ROLLBACK_CANCELLED
	default:
		return DEPLOY_STATUS_ROLLING_BACK
	}
}

func (s DEPLOY_STATUS) IsInFlight() bool {
	switch CanonicalStatus(s) {
	case DEPLOY_STATUS_PENDING, DEPLOY_STATUS_RUNNING, DEPLOY_STATUS_PAUSED:
		return true
	default:
		return false
	}
}

func (s DEPLOY_STATUS) IsTerminal() bool {
	switch CanonicalStatus(s) {
	case DEPLOY_STATUS_SUCCESS, DEPLOY_STATUS_FAILED, DEPLOY_STATUS_CANCELLED:
		return true
	default:
		return false
	}
}

func (s DEPLOY_STATUS) IsSelectableTarget() bool {
	switch s {
	case DEPLOY_STATUS_SUCCESS, DEPLOY_STATUS_ROLLBACK_SUCCESS:
		return true
	default:
		return false
	}
}

func InFlightStatuses() []string {
	return []string{
		string(DEPLOY_STATUS_PENDING),
		string(DEPLOY_STATUS_RUNNING),
		string(DEPLOY_STATUS_PAUSED),
		string(DEPLOY_STATUS_ROLLBACK_PENDING),
		string(DEPLOY_STATUS_ROLLING_BACK),
		string(DEPLOY_STATUS_ROLLBACK_PAUSED),
	}
}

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
