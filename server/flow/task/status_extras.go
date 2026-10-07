package task

import (
	"strings"
	"time"
)

// durableStatusExtraKeys Agent 回写时必须保留的平台配置/观测键（Job 物化 + 跨轮次）。
var durableStatusExtraKeys = []string{
	StatusExtraRetryCount,
	StatusExtraMaxRetry,
	StatusExtraAttempt,
	StatusExtraWakeAfterSec,
	StatusExtraAuditTimeout,
	StatusExtraMaxWaitSec,
	StatusExtraCallbackToken,
	StatusExtraOnWaitTimeout,
	StatusExtraLogMode,
	StatusExtraStateArtifact,
	StatusExtraFirstWaitingAt,
	StatusExtraEscalationAt,
	StatusExtraEscalationKind,
	StatusExtraEscalationMsg,
	StatusExtraPhase,
	StatusExtraProgress,
	StatusExtraDispatchTrace,
}

func isDurableStatusExtra(key string) bool {
	for _, k := range durableStatusExtraKeys {
		if k == key {
			return true
		}
	}
	return false
}

func cloneStringMap(in map[string]string) map[string]string {
	if len(in) == 0 {
		return nil
	}
	out := make(map[string]string, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

// MergeDurableStatusExtras 将 prev 中的 durable 键并入当前 StatusExtras；
// reported 非空值覆盖同名键（允许本轮显式更新）。
func (t *Task) MergeDurableStatusExtras(prev map[string]string) {
	if t == nil {
		return
	}
	t.InitEmbeddedFields()
	merged := make(map[string]string)
	for k, v := range prev {
		if isDurableStatusExtra(k) && strings.TrimSpace(v) != "" {
			merged[k] = v
		}
	}
	for k, v := range t.StatusExtras {
		if strings.TrimSpace(v) == "" {
			continue
		}
		if k == StatusExtraDispatchTrace {
			merged[k] = MergeDispatchTraceJSON(merged[k], v)
			continue
		}
		merged[k] = v
	}
	t.StatusExtras = merged
}

// ApplyReportedTaskStatus 应用 Agent/系统上报的 TaskStatus，保留 durable extras / task_state / callback_token。
func (t *Task) ApplyReportedTaskStatus(reported TaskStatus) {
	if t == nil {
		return
	}
	prevExtras := cloneStringMap(t.StatusExtras)
	prevState := t.TaskState
	prevToken := strings.TrimSpace(t.CallbackToken)
	prevSched := t.schedulingFacts()
	t.TaskStatus = reported
	t.restoreSchedulingFacts(reported, prevSched)
	t.InitEmbeddedFields()
	t.MergeDurableStatusExtras(prevExtras)
	if len(prevState) > 0 && len(t.TaskState) == 0 {
		t.TaskState = prevState
	} else if len(prevState) > 0 {
		// reported 可能带空 map；合并：先 prev 再本轮 output（MarkWaiting 会再 Merge）
		base := cloneStringMap(prevState)
		for k, v := range t.TaskState {
			base[k] = v
		}
		t.TaskState = base
	}
	if prevToken != "" && strings.TrimSpace(t.CallbackToken) == "" {
		t.CallbackToken = prevToken
	}
	if tok := strings.TrimSpace(t.StatusExtras[StatusExtraCallbackToken]); tok != "" && t.CallbackToken == "" {
		t.CallbackToken = tok
	}
	if t.CallbackToken != "" {
		t.StatusExtras[StatusExtraCallbackToken] = t.CallbackToken
	}
}

// schedulingFacts 平台持有的**调度事实**（上报方**不知道**、也不该知道 agent 是谁 ✗）。
type schedulingFacts struct {
	at         *time.Time
	agentID    *string
	confirmTTL int64
	confirmed  *bool
}

func (t *Task) schedulingFacts() schedulingFacts {
	return schedulingFacts{
		at:         t.ScheduledAt,
		agentID:    t.ScheduledAgentId,
		confirmTTL: t.ScheduledConfirmTTL,
		confirmed:  t.ScheduledConfirmed,
	}
}

// restoreSchedulingFacts 保住调度事实 ✓ —— **必须**在上报状态整体覆盖后回填 ✓。
//
// 为什么（真实故障 ✓，2026-10-07）：`ApplyReportedTaskStatus` 是 `t.TaskStatus = reported` 的
// **整体覆盖** ✓，而 Agent 上报的 `TaskStatus` 里**没有** `scheduled_agent`（它不该也不需要填 ✗）
// ⇒ 覆盖后 `task.ScheduledAgentId` 变空 ✗ ⇒ 同一请求里稍后执行的
// `releaseOccupancy(ctx, ins, prevStatus, in.Status)` 取 `ins.GetScheduledAgentId()` 得到空串
// ⇒ **直接 return（不 DECR）** ✗ ⇒ Redis `agent:running:` **只增不减** ✗
// ⇒ 该 agent 第 N 次调度起恒被 `SCHEDULE_OCCUPANCY_FULL` 拒 ✗（实测 ✓）。
//
// 为什么以前没暴露 ✗：普通 Agent 都在 `agent:idx:<ns>:<env>` 里 ✓ ⇒ watchdog 的
// `RepairOccupancyAll`（`@every 1m`）会把漂移抹平 ✓；而**集群 agent 的 `env` 为空** ✓
// ⇒ 永不入索引 ✓ ⇒ 无人校正 ⇒ 泄漏变成永久 ✗（见 `OPEN_ITEMS.md` A28 与
// `agent/impl/occupancy_plan.go` ✓）。修在这里而不是只修 `releaseOccupancy` ✓：
// "平台事实不被上报值覆盖" 是**这一处**的职责 ✓（收口 ✓，避免每个调用方各自记着 ✗）。
//
// 判定：上报值**自带**调度信息时才尊重它（兼容 Agent 侧回显 ✓）；否则保留平台值 ✓。
func (t *Task) restoreSchedulingFacts(reported TaskStatus, prev schedulingFacts) {
	if t == nil {
		return
	}
	reportedAgent := ""
	if reported.ScheduledAgentId != nil {
		reportedAgent = strings.TrimSpace(*reported.ScheduledAgentId)
	}
	if reportedAgent != "" || reported.ScheduledAt != nil {
		return
	}
	if prev.agentID != nil {
		t.ScheduledAgentId = prev.agentID
	}
	if prev.at != nil {
		t.ScheduledAt = prev.at
	}
	if prev.confirmTTL > 0 {
		t.ScheduledConfirmTTL = prev.confirmTTL
	}
	if prev.confirmed != nil {
		t.ScheduledConfirmed = prev.confirmed
	}
}
