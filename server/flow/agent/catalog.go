package agent

import "github.com/infraboard/shipdeck/server/pkg/catalog"

type CatalogOption = catalog.Option

type AgentCatalog struct {
	Statuses    []*CatalogOption `json:"statuses" description:"派生在线状态（Presence overlay）"`
	Errors      []*CatalogOption `json:"errors" description:"运行面错误码"`
	CancelModes []*CatalogOption `json:"cancel_modes" description:"取消模式"`
}

func DefaultAgentCatalog() *AgentCatalog {
	return &AgentCatalog{
		Statuses: []*CatalogOption{
			catalog.Opt(StatusToString[STATUS_ONLINE], "在线", catalog.Desc("enabled 且存在 Presence session")),
			catalog.Opt(StatusToString[STATUS_OFFLINE], "离线", catalog.Desc("无 Presence session；未注册也是离线")),
		},
		Errors: []*CatalogOption{
			catalog.Opt(CodeInvNotFound, "档案不存在", catalog.Desc("拒绝注册")),
			catalog.Opt(CodeInvKeyMismatch, "凭证不匹配", catalog.Desc("拒绝注册")),
			catalog.Opt(CodeInvDisabled, "已停用", catalog.Desc("仍可注册以便 Dump 附着；Select 不选中")),
			catalog.Opt(CodeProtoTooOld, "协议过旧", catalog.Desc("低于 min_agent_proto，拒绝注册")),
			catalog.Opt(CodeProtoUnsupported, "协议不支持", catalog.Desc("高于 max_agent_proto，拒绝注册")),
			catalog.Opt(CodePresenceNoSession, "无会话", catalog.Desc("该 Agent 当前不在线")),
			catalog.Opt(CodePresenceUnavailable, "Presence 不可用", catalog.Desc("Redis 命令失败，不得推断离线")),
			catalog.Opt(CodeDispatchStaleNode, "epoch 落后", catalog.Desc("旧连接 fencing")),
			catalog.Opt(CodeDispatchNoSession, "投递时会话已消失", catalog.Desc("选中后 session 没了，未写出，还槽再选")),
			catalog.Opt(CodeDispatchNSMismatch, "空间不匹配", catalog.Desc("任务空间 ≠ session.namespace")),
			catalog.Opt(CodeDispatchWriteFail, "写出失败", catalog.Desc("本进程 Write 明确失败，未送达，可还槽再选")),
			catalog.Opt(CodeDispatchAckTimeout, "投递回执超时", catalog.Desc("maybe-delivered，不换人，占槽直到 Confirm/Dump")),
			catalog.Opt(CodeDispatchUnsealedForbidden, "禁止明文上 Fabric", catalog.Desc("未密封 Secret 不得跨副本")),
			catalog.Opt(CodeScheduleOccupancyFull, "槽位已满", catalog.Desc("在线 Agent 均无空槽；默认留在排队中等待 Wake")),
			catalog.Opt(CodeScheduleNoCandidate, "无候选 Agent", catalog.Desc("该环境没有启用的 Agent 档案")),
			catalog.Opt(CodeScheduleWaitTimeout, "排队等待超时", catalog.Desc("occupancy/no_agent 等到 queue_deadline；不含 env_paused")),
			catalog.Opt(CodeEnvPaused, "环境暂停调度", catalog.Desc("新任务 queued 等到 until，已占槽继续")),
			catalog.Opt(CodeQueueFull, "等待队列已满", catalog.Desc("同 ns+env 排队超过 max_queued_per_env")),
			catalog.Opt(CodeAgentOccupancyReject, "Agent 拒绝占槽", catalog.Desc("本地 executing 已达 max_running，拒绝新 TASK_RUN")),
			catalog.Opt(CodeAgentDraining, "Agent 排空中", catalog.Desc("Select 跳过 draining 会话")),
			catalog.Opt(CodeGWDraining, "Gateway 排空中", catalog.Desc("拒新注册；已有连接仍可写出")),
			catalog.Opt(CodeConfirmTimeout, "确认超时", catalog.Desc("已下发未 Confirm 且未 Dump 附着；禁止改派")),
			catalog.Opt(CodeTaskExecTimeout, "执行超时兜底回收", catalog.Desc("已确认占槽超过该任务 timeout_second 仍未回写终态；按 start_at/scheduled_at 兜底回收释放槽位")),
			catalog.Opt(CodeAgentOfflineActive, "Agent 离线回收", catalog.Desc("running 且 grace 内未重连")),
			catalog.Opt(CodeAgentExecLost, "执行已丢失", catalog.Desc("已重连但 Dump 不含该 task，立刻回收")),
			catalog.Opt(CodeAgentDeleted, "档案已删除", catalog.Desc("名下占槽立刻回收，不可再附着")),
			catalog.Opt(CodeAgentStaleResult, "迟到回执", catalog.Desc("任务已终态，忽略 Confirm/Result，并向 Agent 发 ABORT")),
			catalog.Opt(CodeCancelRequested, "取消中", catalog.Desc("已落账，L1 正在 TERM 宽限")),
			catalog.Opt(CodeCancelForce, "强制取消", catalog.Desc("立刻 SIGKILL")),
			catalog.Opt(CodeCancelGraceExpired, "取消宽限到期", catalog.Desc("再发 force；仍无 Result 则控制面收口")),
		},
		CancelModes: []*CatalogOption{
			catalog.Opt(CancelModeGraceful, "取消", catalog.Desc("先 SIGTERM，宽限后再 SIGKILL")),
			catalog.Opt(CancelModeForce, "强制取消", catalog.Desc("立刻 SIGKILL / docker kill；任务已结束时不可用")),
		},
	}
}
