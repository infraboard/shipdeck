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

const (
	defaultQueueWaitSec         = 3600
	defaultMaxQueuedPerEnv      = 100
	defaultMaxQueuedPerPipeline = 20
	defaultWakeInflightMax      = 8
	queuedOrphanTimeout         = 60 * time.Second
)

func capacityWaitReason(err error) (string, bool) {
	switch agent.CodeOf(err) {
	case agent.CodeScheduleOccupancyFull:
		return task.WaitReasonOccupancy, true
	case agent.CodePresenceNoSession:
		return task.WaitReasonNoAgent, true
	case agent.CodeEnvPaused:
		return task.WaitReasonEnvPaused, true
	default:
		return "", false
	}
}

func (i *TaskServiceImpl) queueWaitSec() int {
	if i.QueueWaitSec > 0 {
		return i.QueueWaitSec
	}
	return defaultQueueWaitSec
}

func (i *TaskServiceImpl) maxQueuedPerEnv() int {
	if i.MaxQueuedPerEnv > 0 {
		return i.MaxQueuedPerEnv
	}
	return defaultMaxQueuedPerEnv
}

func (i *TaskServiceImpl) maxQueuedPerPipeline() int {
	if i.MaxQueuedPerPipeline > 0 {
		return i.MaxQueuedPerPipeline
	}
	return defaultMaxQueuedPerPipeline
}

func (i *TaskServiceImpl) wakeInflightMax() int {
	if i.WakeInflightMax > 0 {
		return i.WakeInflightMax
	}
	return defaultWakeInflightMax
}

func (i *TaskServiceImpl) wakeSlots() chan struct{} {
	i.wakeOnce.Do(func() {
		i.wakeSem = make(chan struct{}, i.wakeInflightMax())
	})
	return i.wakeSem
}

func (i *TaskServiceImpl) tryAcquireWake() bool {
	select {
	case i.wakeSlots() <- struct{}{}:
		return true
	default:
		return false
	}
}

func (i *TaskServiceImpl) releaseWake() {
	select {
	case <-i.wakeSlots():
	default:
	}
}

func (i *TaskServiceImpl) parkCapacityWait(ctx context.Context, in *task.Task, reason string) error {
	if in == nil {
		return nil
	}
	ns := strings.TrimSpace(in.Namespace)
	env := in.EnvName()
	now := time.Now()

	deadline := now.Add(time.Duration(i.queueWaitSec()) * time.Second)
	if reason == task.WaitReasonEnvPaused {
		until, err := presence.GetService().EnvPausedUntil(ctx, ns, env)
		if err != nil {
			return err
		}
		if until == nil {
			return agent.NewError(agent.CodeEnvPaused, "env pause until missing")
		}
		deadline = *until
	} else if in.WaitReason == reason && in.QueueDeadline != nil && in.QueueDeadline.After(now) {
		deadline = *in.QueueDeadline
	}

	queuedAt := now
	if in.WaitQueuedAt != nil && !in.WaitQueuedAt.IsZero() {
		queuedAt = *in.WaitQueuedAt
	}

	if err := i.ensureQueueCapacity(ctx, in, ns, env); err != nil {
		return err
	}

	in.MarkCapacityWait(reason, deadline, queuedAt)
	in.SetScheduledAgentId("")
	in.AppendDispatchHop(task.DispatchHop{
		Hop:  agent.HopWait,
		Code: reason,
		Env:  env,
	})
	switch reason {
	case task.WaitReasonOccupancy:
		in.LogInfo("在线 Agent 槽位已满，进入排队等待空位")
	case task.WaitReasonNoAgent:
		in.LogInfo("该环境暂无在线 Agent，进入排队等待上线")
	case task.WaitReasonEnvPaused:
		in.LogInfo("环境暂停调度，进入排队直到 " + deadline.Format(time.RFC3339))
	}

	updates := map[string]any{
		"status":          task.STATUS_QUEUED,
		"wait_reason":     reason,
		"queue_deadline":  deadline,
		"wait_queued_at":  queuedAt,
		"update_at":       now,
		"scheduled_agent": "",
	}
	if err := datasource.DBFromCtx(ctx).Model(&task.Task{}).
		Where("id = ?", in.Id).
		Updates(updates).Error; err != nil {
		return err
	}
	if err := persistStatusExtras(ctx, in.Id, in.StatusExtras); err != nil {
		i.log.Warn().Str("task_id", in.Id).Err(err).Msg("排队足迹落库失败")
	}
	return presence.GetService().WaitPush(ctx, ns, env, in.Id, queuedAt)
}

func (i *TaskServiceImpl) ensureQueueCapacity(ctx context.Context, in *task.Task, ns, env string) error {
	if in.HasCapacityWait() {
		return nil
	}
	n, err := presence.GetService().WaitLen(ctx, ns, env)
	if err != nil {
		return err
	}
	if n >= int64(i.maxQueuedPerEnv()) {
		return agent.NewError(agent.CodeQueueFull, "max_queued_per_env exceeded")
	}
	pid := strings.TrimSpace(in.PipelineTaskId)
	if pid == "" {
		return nil
	}
	var count int64
	err = datasource.DBFromCtx(ctx).Model(&task.Task{}).
		Where("pipeline_task_id = ? AND status = ? AND wait_reason <> '' AND wait_reason IS NOT NULL", pid, task.STATUS_QUEUED).
		Count(&count).Error
	if err != nil {
		return err
	}
	if int(count) >= i.maxQueuedPerPipeline() {
		return agent.NewError(agent.CodeQueueFull, "max_queued_per_pipeline exceeded")
	}
	return nil
}

func (i *TaskServiceImpl) dropWaitIndex(ctx context.Context, in *task.Task) {
	if in == nil {
		return
	}
	_ = presence.GetService().WaitRemove(ctx, strings.TrimSpace(in.Namespace), in.EnvName(), in.Id)
}

func (i *TaskServiceImpl) clearCapacityWaitRow(ctx context.Context, in *task.Task) {
	if in == nil {
		return
	}
	in.ClearCapacityWait()
	i.dropWaitIndex(ctx, in)
}

// KickWakeQueued 异步唤队。**env 允许为空** ✓（集群 agent 无环境归属 ✓，见 WakeQueued）。
func (i *TaskServiceImpl) KickWakeQueued(ns, env string, n int) {
	ns = strings.TrimSpace(ns)
	env = strings.TrimSpace(env)
	if ns == "" {
		return
	}
	if n <= 0 {
		n = 1
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
		defer cancel()
		if _, err := i.WakeQueued(ctx, ns, env, n); err != nil && i.log != nil {
			i.log.Warn().Str("namespace", ns).Str("env", env).Err(err).Msg("WakeQueued 失败")
		}
	}()
}

// WakeQueued 有界 Pop 等待队，每条自己 RunTask/TryIncr。满槽则回队头。
//
// **env 允许为空** ✓（旧实现 `env == ""` 直接返回 0 ✗ ⇒ 静默丢弃）：集群 agent 服务一整个集群、
// 没有唯一环境归属 ✓（A28 ✓），其排队键就是 `agent:wait:<ns>:`；正因这个静默丢弃 ✗，
// 该队列**永远不会被唤醒** ✗ ⇒ 任务排到天荒地老，同时 `QUEUE_FULL` 一直占着（真实事故 A37 ✓）。
// 队列维度按 (ns, env) 记账 ✓：env 为空即"该命名空间下无环境归属"的队列 ✓，语义唯一 ✓。
func (i *TaskServiceImpl) WakeQueued(ctx context.Context, namespace, env string, limit int) (int, error) {
	namespace = strings.TrimSpace(namespace)
	env = strings.TrimSpace(env)
	if namespace == "" {
		return 0, nil
	}
	until, err := presence.GetService().EnvPausedUntil(ctx, namespace, env)
	if err != nil {
		return 0, err
	}
	if until != nil {
		return 0, nil
	}
	if limit <= 0 {
		limit = 1
	}
	n := 0
	for k := 0; k < limit; k++ {
		if !i.tryAcquireWake() {
			break
		}
		ids, err := presence.GetService().WaitPop(ctx, namespace, env, 1)
		if err != nil {
			i.releaseWake()
			return n, err
		}
		if len(ids) == 0 {
			i.releaseWake()
			break
		}
		err = i.wakeOne(ctx, ids[0])
		i.releaseWake()
		if err != nil && i.log != nil {
			i.log.Warn().Str("task_id", ids[0]).Err(err).Msg("Wake 单条失败")
		}
		n++
	}
	return n, nil
}

// wakeOne 唤醒单条：行已不是排队中（终态/被取消/已被别人唤醒）⇒ 直接丢弃该索引条目 ✓。
// 这就是**等待队孤儿条目的自然清扫点** ✓（Pop 即出队 ✓）：行不存在时 `DescribeTask` 报错 ✗、
// 行已终态时状态不匹配 ✓ —— 两种情况都不会把它放回队里 ✓，所以无需额外的"索引清扫器" ✓。
func (i *TaskServiceImpl) wakeOne(ctx context.Context, taskID string) error {
	fresh, err := i.DescribeTask(ctx, task.NewDescribeTaskRequest(taskID))
	if err != nil {
		return err
	}
	if fresh.Status != task.STATUS_QUEUED {
		return nil
	}
	keepAt := fresh.WaitQueuedAt
	keepDeadline := fresh.QueueDeadline
	keepReason := fresh.WaitReason
	// occupancy 落库前会把 InputParams 还原为模板（含 ${image} 等）；唤醒时须重新注入，
	// 与 ResumeWaitingTaskID / ReRunTask 一致，否则 Agent 收到未展开字面量。
	if fresh.PipelineTaskId != "" {
		if injErr := i.injectPipelineOutputParams(ctx, fresh); injErr != nil && i.log != nil {
			i.log.Warn().Str("task_id", fresh.Id).Err(injErr).Msg("WakeQueued inject pipeline output failed")
		}
	}
	_, err = i.RunTask(ctx, fresh)
	if err == nil {
		return nil
	}
	if reason, ok := capacityWaitReason(err); ok {
		if keepAt != nil {
			fresh.WaitQueuedAt = keepAt
		}
		if keepDeadline != nil && keepReason == reason {
			fresh.QueueDeadline = keepDeadline
			fresh.WaitReason = keepReason
		}
		return i.parkCapacityWait(ctx, fresh, reason)
	}
	return err
}

// DrainWaitQueues 逐队列唤醒一轮（看门狗每 tick 的"该醒的都醒一次"✓）。
//
// 为什么必须有这一步 ✓（A37 的另一半成因 ✓）：槽位被**兜底回收**（Dump/Kick/看门狗 ✓）后
// 若没人唤队 ✗，等待中的任务只能等 `queue_deadline`（1h ✗）或下一次"还槽"（可能永远没有 ✗）。
// 单条唤醒上限用 `wake_inflight_max` ✓（与唤醒并发闸门同一把尺 ✓，不新造魔数 ✗）。
func (i *TaskServiceImpl) DrainWaitQueues(ctx context.Context, maxQueues int) (int, error) {
	if maxQueues <= 0 {
		maxQueues = 20
	}
	queues, err := presence.GetService().ListWaitQueues(ctx)
	if err != nil {
		return 0, err
	}
	woken := 0
	for idx, q := range queues {
		if idx >= maxQueues {
			break
		}
		k, werr := i.WakeQueued(ctx, q.Namespace, q.Env, i.wakeInflightMax())
		if werr != nil {
			if i.log != nil {
				i.log.Warn().Str("namespace", q.Namespace).Str("env", q.Env).Err(werr).Msg("DrainWaitQueues 唤醒失败")
			}
			continue
		}
		woken += k
	}
	return woken, nil
}

// ReindexStrandedQueuedTasks 对账"**行在排队、队里却没有**"的走失任务并补回队 ✓。
//
// 场景（真实可能 ✓）：`parkCapacityWait` 先落库 `status=排队中` 再 `WaitPush` ✓；
// 若 ZAdd 失败（Redis 抖动 ✓）而调用方只记了日志 ✗ ⇒ 该任务既等不到唤醒、也不会有人还槽 ✓，
// 只能等 1h 的 `queue_deadline` 才失败 ✗。补索引是幂等的 ✓（ZAdd ✓，score 取原 `wait_queued_at` ✓
// ⇒ 不插队 ✓），所以直接重放即可 ✓。
// 只处理**仍等得起**的任务（`queue_deadline > now` ✓）：已过期的交给 FailQueueTimeouts ✓（职责不重叠 ✓）。
func (i *TaskServiceImpl) ReindexStrandedQueuedTasks(ctx context.Context, batch int) (int, error) {
	if batch <= 0 {
		batch = 50
	}
	now := time.Now()
	var tasks []*task.Task
	err := datasource.DBFromCtx(ctx).Model(&task.Task{}).
		Where("status = ?", task.STATUS_QUEUED).
		Where("wait_reason IN ?", []string{task.WaitReasonOccupancy, task.WaitReasonNoAgent}).
		Where("queue_deadline IS NOT NULL AND queue_deadline > ?", now).
		Where("update_at IS NOT NULL AND update_at <= ?", now.Add(-queuedOrphanTimeout)).
		Order("wait_queued_at ASC").
		Limit(batch).
		Find(&tasks).Error
	if err != nil {
		return 0, err
	}
	pres := presence.GetService()
	reindexed := 0
	for _, t := range tasks {
		if t == nil {
			continue
		}
		ns := strings.TrimSpace(t.Namespace)
		env := t.EnvName()
		if ns == "" {
			continue
		}
		ok, rerr := pres.WaitRank(ctx, ns, env, t.Id)
		if rerr != nil {
			return reindexed, rerr
		}
		if ok {
			continue
		}
		queuedAt := now
		if t.WaitQueuedAt != nil && !t.WaitQueuedAt.IsZero() {
			queuedAt = *t.WaitQueuedAt
		}
		if err := pres.WaitPush(ctx, ns, env, t.Id, queuedAt); err != nil {
			return reindexed, err
		}
		reindexed++
		if i.log != nil {
			i.log.Warn().Str("task_id", t.Id).Str("namespace", ns).Str("env", env).
				Msg("排队任务在等待队中缺失，已按原排队时刻补回")
		}
	}
	return reindexed, nil
}

func (i *TaskServiceImpl) FailQueueTimeouts(ctx context.Context, batch int) (int, error) {
	if batch <= 0 {
		batch = 50
	}
	now := time.Now()
	var tasks []*task.Task
	err := datasource.DBFromCtx(ctx).Model(&task.Task{}).
		Where("status = ?", task.STATUS_QUEUED).
		Where("wait_reason IN ?", []string{task.WaitReasonOccupancy, task.WaitReasonNoAgent}).
		Where("queue_deadline IS NOT NULL AND queue_deadline <= ?", now).
		Order("queue_deadline ASC").
		Limit(batch).
		Find(&tasks).Error
	if err != nil {
		return 0, err
	}
	n := 0
	for _, t := range tasks {
		if t == nil {
			continue
		}
		t.FailedCode(agent.CodeScheduleWaitTimeout, "排队等待超时")
		if err := i.UpdateTaskStatus(ctx, &task.UpdateTaskStatusRequest{
			DescribeTaskRequest: task.DescribeTaskRequest{TaskId: t.Id},
			TaskStatus:          t.TaskStatus,
		}); err != nil {
			i.log.Warn().Str("task_id", t.Id).Err(err).Msg("排队超时失败落库失败")
			continue
		}
		i.dropWaitIndex(ctx, t)
		n++
	}

	orphanBefore := now.Add(-queuedOrphanTimeout)
	var orphans []*task.Task
	err = datasource.DBFromCtx(ctx).Model(&task.Task{}).
		Where("status = ?", task.STATUS_QUEUED).
		Where("(wait_reason = '' OR wait_reason IS NULL)").
		Where("update_at IS NOT NULL AND update_at <= ?", orphanBefore).
		Limit(batch).
		Find(&orphans).Error
	if err != nil {
		return n, err
	}
	for _, t := range orphans {
		if t == nil {
			continue
		}
		t.Failedf("领取后未开始容量等待，判定编排中断")
		if err := i.UpdateTaskStatus(ctx, &task.UpdateTaskStatusRequest{
			DescribeTaskRequest: task.DescribeTaskRequest{TaskId: t.Id},
			TaskStatus:          t.TaskStatus,
		}); err != nil {
			continue
		}
		n++
	}
	return n, nil
}

func (i *TaskServiceImpl) ResumeExpiredEnvPauses(ctx context.Context, batch int) (int, error) {
	if batch <= 0 {
		batch = 50
	}
	now := time.Now()
	var tasks []*task.Task
	err := datasource.DBFromCtx(ctx).Model(&task.Task{}).
		Where("status = ? AND wait_reason = ?", task.STATUS_QUEUED, task.WaitReasonEnvPaused).
		Where("queue_deadline IS NOT NULL AND queue_deadline <= ?", now).
		Order("wait_queued_at ASC").
		Limit(batch).
		Find(&tasks).Error
	if err != nil {
		return 0, err
	}
	seen := map[string]struct{}{}
	woken := 0
	for _, t := range tasks {
		if t == nil {
			continue
		}
		ns := strings.TrimSpace(t.Namespace)
		env := t.EnvName()
		key := ns + "\x00" + env
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		_ = presence.GetService().ResumeEnv(ctx, ns, env)
		k, err := i.WakeQueued(ctx, ns, env, 1)
		if err != nil {
			i.log.Warn().Str("namespace", ns).Str("env", env).Err(err).Msg("env_paused 到期 Wake 失败")
			continue
		}
		woken += k
	}
	return woken, nil
}
