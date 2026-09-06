package task

import "github.com/infraboard/shipdeck/server/pkg/catalog"

// TaskCatalog 任务状态字典（前端筛选项唯一数据源）。
type TaskCatalog struct {
	Statuses    []*catalog.Option `json:"statuses" description:"状态枚举"`
	WaitReasons []*catalog.Option `json:"wait_reasons" description:"容量排队原因"`
	CancelModes []*catalog.Option `json:"cancel_modes" description:"取消模式"`
	Hops        []*catalog.Option `json:"hops" description:"调度足迹 hop"`
}

func DefaultTaskCatalog() *TaskCatalog {
	return &TaskCatalog{
		Statuses: []*catalog.Option{
			catalog.Opt(string(STATUS_PENDDING), "等待处理", catalog.Hint("等待依赖或编排领取")),
			catalog.Opt(string(STATUS_QUEUED), "排队中", catalog.Hint("编排器已领取；无 wait_reason 即将调度，有 wait_reason 则等空位/上线/环境打开")),
			catalog.Opt(string(STATUS_SCHEDULING), "调度中", catalog.Hint("选择 Agent 并下发")),
			catalog.Opt(string(STATUS_DISPATCHED), "已下发", catalog.Hint("已送达 Agent，等待确认")),
			catalog.Opt(string(STATUS_RUNNING), "运行中", catalog.Hint("脚本执行中")),
			catalog.Opt(string(STATUS_WAITING), "等待中", catalog.Hint("有状态步骤临时退出；可轮询唤醒或 callback token 唤醒")),
			catalog.Opt(string(STATUS_PENDING_AUDIT), "待审核", catalog.Hint("失败待审或人工门禁（exit 44），等待放行/重试/终止")),
			catalog.Opt(string(STATUS_SUCCESS), "成功"),
			catalog.Opt(string(STATUS_FAILED), "失败"),
			catalog.Opt(string(STATUS_CANCELED), "取消"),
			catalog.Opt(string(STATUS_SKIP), "忽略执行"),
		},
		WaitReasons: []*catalog.Option{
			catalog.Opt(WaitReasonOccupancy, "等待空位", catalog.Hint("在线 Agent 槽满")),
			catalog.Opt(WaitReasonNoAgent, "等待 Agent 上线", catalog.Hint("该环境暂无在线会话")),
			catalog.Opt(WaitReasonEnvPaused, "环境暂停", catalog.Hint("等到 PauseEnv until 自动唤醒，不按等待超时失败")),
		},
		CancelModes: []*catalog.Option{
			catalog.Opt(CancelModeGraceful, "取消", catalog.Hint("先 SIGTERM，宽限后再 SIGKILL；占槽态显示取消中")),
			catalog.Opt(CancelModeForce, "强制取消", catalog.Hint("立刻 SIGKILL；任务已结束时不可用")),
		},
		Hops: []*catalog.Option{
			catalog.Opt("schedule", "调度", catalog.Hint("选人与占槽")),
			catalog.Opt("dispatch", "下发", catalog.Hint("定点投递 ACK")),
			catalog.Opt("confirm", "确认", catalog.Hint("Agent 已接收并开始执行")),
			catalog.Opt("reattach", "重连附着", catalog.Hint("Dump 命中，任务仍在该 Agent 上")),
			catalog.Opt("reclaim", "回收", catalog.Hint("Dump 不含或离线超时，占槽回收")),
			catalog.Opt("wait", "排队", catalog.Hint("容量等待 / 环境暂停")),
			catalog.Opt("cancel", "取消", catalog.Hint("取消意图已落账")),
		},
	}
}
