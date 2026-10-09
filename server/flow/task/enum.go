package task

type STATUS string

func (s STATUS) IsComplete() bool {
	for _, c := range CompleteStatuses() {
		if s == c {
			return true
		}
	}
	return false
}

// CompleteStatuses 终态集合（结果已落地）。
// 状态机单调：任何非终态写入都不得覆盖这些状态（见 task/impl.persistTaskUpdateMergingExtras）。
func CompleteStatuses() []STATUS {
	return []STATUS{STATUS_SUCCESS, STATUS_FAILED, STATUS_SKIP, STATUS_CANCELED}
}

// IsParked 步骤已释放 Agent，等待平台再调度或人工（非终态，也不占并发）。
func (s STATUS) IsParked() bool {
	return s == STATUS_WAITING || s == STATUS_PENDING_AUDIT
}

// IsActive 步骤已进入编排/调度/执行链路，尚未终态。
func (s STATUS) IsActive() bool {
	return s == STATUS_QUEUED || s == STATUS_SCHEDULING || s == STATUS_DISPATCHED || s == STATUS_RUNNING
}

// ActiveStatuses 占用 Agent 并发或需看门狗巡检的活跃态（不含等待依赖的 pending）。
func ActiveStatuses() []STATUS {
	return []STATUS{STATUS_QUEUED, STATUS_SCHEDULING, STATUS_DISPATCHED, STATUS_RUNNING}
}

func (s STATUS) OccupiesSlot() bool {
	return s == STATUS_SCHEDULING || s == STATUS_DISPATCHED || s == STATUS_RUNNING
}

func (s STATUS) String() string {
	return string(s)
}

const (
	// 等待依赖满足或编排器尚未领取
	STATUS_PENDDING STATUS = "等待处理"
	// 编排器已领取，等待 RunTask
	STATUS_QUEUED STATUS = "排队中"
	// 正在选择 Agent / 下发前
	STATUS_SCHEDULING STATUS = "调度中"
	// 已下发 Agent，等待确认或脚本启动
	STATUS_DISPATCHED STATUS = "已下发"
	// Agent 已确认，脚本执行中
	STATUS_RUNNING STATUS = "运行中"
	// 有状态步骤：本段结束，等待平台按 wake_at 再调度（exit 42）
	STATUS_WAITING STATUS = "等待中"
	// 失败暂停或主动门禁，等待人工审核（exit 1+pause / exit 44）
	STATUS_PENDING_AUDIT STATUS = "待审核"
	// 忽略执行, 等同为成功
	STATUS_SKIP     STATUS = "忽略执行"
	STATUS_SUCCESS  STATUS = "成功"
	STATUS_CANCELED STATUS = "取消"
	STATUS_FAILED   STATUS = "失败"
)

type RUNNER_TYPE string

func (t RUNNER_TYPE) String() string {
	return string(t)
}

const (
	// 用户自定义任务类型, 由用户指定镜像进行允许
	RUNNER_TYPE_DOCKER_RUNNER RUNNER_TYPE = "docker_runner"
	// 用户自定义任务类型, 由用户指定镜像进行允许
	RUNNER_TYPE_K8S_RUNNER RUNNER_TYPE = "k8s_runner"
)

const (
	CONDITION_OPERATOR_IN CONDITION_OPERATOR = "in"
)

type CONDITION_OPERATOR string
