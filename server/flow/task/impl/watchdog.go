package impl

import (
	"context"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/flow/agent"
	"github.com/infraboard/shipdeck/server/flow/agent/presence"
	"github.com/infraboard/shipdeck/server/flow/task"

	"github.com/infraboard/mcube/v2/ioc/config/datasource"
)

// CheckExecutionTimeout 占槽且**已确认**的任务超过时限仍未出终态 ⇒ 兜底回收（释放 Agent 并发槽位）。
//
// **为什么不能只看 `start_at`**（真实事故 A37 ✓）：Agent 已执行完、Result 帧在平台侧**写库失败**
// （MySQL 连接瞬时断开）时，任务永远停在"运行中"✓，且 `start_at` **恰为 NULL** ✓ —— 因为
// `ConfirmSchedule` 只写 `scheduled_confirmed=true` + 状态，**不写 start_at** ✓；`start_at` 只在
// 结果回写时由 `ApplyReportedTaskStatus` 写入 ✓。于是旧实现（要求 `start_at IS NOT NULL`）
// **只能看见"结果已回来"的任务** ⇒ 对本故障结构性失明 ✗，而 `CheckScheduleTimeout` 又要求
// `scheduled_confirmed = false` ✗ ⇒ 两条看门狗中间留了一个**永久占槽**的洞 ✗。
// 更糟：`RepairOccupancy` 用 `COUNT(占槽态 Task)` 校正 Redis ⇒ 会把坏值"正确地"写回 ✗（自愈失效）。
//
// 故触发条件改为「占槽 + 已确认」，时限基准取**真正的交接时刻**：`scheduled_at`（下发/确认那一刻 ✓）
// 与 `start_at` 两者中**较晚**的一个 ✓，都没有才退化到 `update_at` 并叠加确认窗口宽限 ✓。
//
// ⚠️ 为什么**不能**直接用 `start_at`（本轮真实调试发现 ✓）：`MarkCapacityWait`（排队 ✓）会给
// `start_at` 打上**入队时刻** ✓ ⇒ 排了 1 分钟才被唤醒的任务，`start_at` 比实际开始早 1 分钟 ✗
// ⇒ 用它 + `timeout_second` 会把**刚下发还在正常执行**的任务误杀 ✗（假阳性 ✗）。
// 取"较晚者"即可两边都正确 ✓：入队戳 ≤ 下发戳 ⇒ 取下发戳 ✓；结果帧带回的真实开始时刻更晚 ⇒ 取它 ✓。
func (i *TaskServiceImpl) CheckExecutionTimeout(ctx context.Context) (int, error) {
	var tasks []*task.Task
	err := datasource.DBFromCtx(ctx).Model(&task.Task{}).
		Where("status IN ?", occupyingStatuses).
		Where("scheduled_confirmed = ?", true).
		Where("timeout_second > 0").
		Find(&tasks).Error
	if err != nil {
		return 0, err
	}
	n := 0
	now := time.Now()
	for _, t := range tasks {
		deadline, ok := occupancyDeadline(t)
		if !ok || now.Before(deadline) {
			continue
		}
		if t.IsCancelRequested() {
			continue
		}
		if err := i.reclaimOccupying(ctx, t, agent.CodeTaskExecTimeout); err != nil {
			i.log.Error().Str("task_id", t.Id).Err(err).Msg("execution timeout reclaim failed")
			continue
		}
		_, baseName, _ := occupancyDeadlineBase(t)
		i.log.Warn().
			Str("task_id", t.Id).
			Str("agent_id", t.GetScheduledAgentId()).
			Str("base", baseName).
			Int64("timeout_second", t.TimeoutSecond).
			Msg("任务超时未回写终态，占槽兜底回收")
		n++
	}
	return n, nil
}

// occupancyDeadline 占槽任务的最迟存活时刻（纯函数 ✓，可单测 ✓）。
//
// 基准 = **`scheduled_at` 与 `start_at` 中较晚者** ✓（都是"交到 Agent 手里"的证据 ✓；见
// `CheckExecutionTimeout` 注释：`MarkCapacityWait` 会让 `start_at` 变成**入队戳** ✗，不能单独用 ✓）；
// 两者皆无才退化到 `update_at` ✓ 并叠加确认窗口宽限 ✓（下发→确认本就是平台已容忍的时延 ✓）；
// 三者皆无 ⇒ 无法判定 ✗（交给 Confirm 超时 / 离线回收 ✓）。
func occupancyDeadline(t *task.Task) (time.Time, bool) {
	base, name, ok := occupancyDeadlineBase(t)
	if !ok {
		return time.Time{}, false
	}
	grace := int64(0)
	if name == baseNameUpdateAt {
		grace = confirmWindowSeconds(t)
	}
	return base.Add(time.Duration(t.TimeoutSecond+grace) * time.Second), true
}

const (
	baseNameScheduledAt = "scheduled_at"
	baseNameStartAt     = "start_at"
	baseNameUpdateAt    = "update_at"
)

// occupancyDeadlineBase 基准时刻 + 字段名（纯函数 ✓，可单测 ✓）。
func occupancyDeadlineBase(t *task.Task) (time.Time, string, bool) {
	switch {
	case t == nil || t.TimeoutSecond <= 0:
		return time.Time{}, "", false
	case t.StartAt != nil && t.ScheduledAt != nil:
		if t.ScheduledAt.After(*t.StartAt) {
			return *t.ScheduledAt, baseNameScheduledAt, true
		}
		return *t.StartAt, baseNameStartAt, true
	case t.ScheduledAt != nil:
		return *t.ScheduledAt, baseNameScheduledAt, true
	case t.StartAt != nil:
		return *t.StartAt, baseNameStartAt, true
	case t.UpdateAt != nil:
		return *t.UpdateAt, baseNameUpdateAt, true
	default:
		return time.Time{}, "", false
	}
}

// confirmWindowSeconds 任务确认窗口（`scheduled_confirm_ttl` ✓，默认取 task 包唯一来源 ✓）。
func confirmWindowSeconds(t *task.Task) int64 {
	if t == nil || t.ScheduledConfirmTTL <= 0 {
		return task.DefaultScheduledConfirmTTL
	}
	return t.ScheduledConfirmTTL
}

// ReconcileOfflineAgentTasks 无 session 且超过 grace 的占槽任务 → AGENT_OFFLINE_ACTIVE。
// Presence 不可用时冻结，不得屠宰。已重连走 Dump，不在这里 EXEC_LOST。
func (i *TaskServiceImpl) ReconcileOfflineAgentTasks(ctx context.Context, graceSeconds int) (int, error) {
	if graceSeconds <= 0 {
		graceSeconds = 120
	}
	pres := presence.GetService()
	if err := pres.Healthy(ctx); err != nil {
		i.log.Warn().Err(err).Msg("Presence 不可用，冻结离线回收")
		return 0, nil
	}
	var tasks []*task.Task
	err := datasource.DBFromCtx(ctx).Model(&task.Task{}).
		Where("status IN ?", occupyingStatuses).
		Where("scheduled_agent IS NOT NULL AND scheduled_agent <> ''").
		Find(&tasks).Error
	if err != nil {
		return 0, err
	}
	n := 0
	now := time.Now()
	grace := time.Duration(graceSeconds) * time.Second
	seen := map[string]*time.Time{}
	for _, t := range tasks {
		if t == nil {
			continue
		}
		agentID := strings.TrimSpace(t.GetScheduledAgentId())
		if agentID == "" {
			continue
		}
		since, ok := seen[agentID]
		if !ok {
			st, err := pres.AbsentSince(ctx, agentID)
			if err != nil {
				if agent.CodeOf(err) == agent.CodePresenceUnavailable {
					i.log.Warn().Err(err).Str("agent_id", agentID).Msg("Presence 不可用，跳过该 Agent 离线回收")
					seen[agentID] = nil
					continue
				}
				i.log.Warn().Err(err).Str("agent_id", agentID).Msg("查询离线时钟失败")
				continue
			}
			since = st
			seen[agentID] = st
		}
		if since == nil {
			continue
		}
		if now.Sub(*since) < grace {
			continue
		}
		if t.IsCancelRequested() {
			continue
		}
		if err := i.reclaimOccupying(ctx, t, agent.CodeAgentOfflineActive); err != nil {
			continue
		}
		n++
	}
	return n, nil
}
