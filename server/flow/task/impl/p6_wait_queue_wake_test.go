package impl

import (
	"context"
	"testing"
	"time"

	"github.com/infraboard/shipdeck/server/flow/agent/presence"
	"github.com/infraboard/shipdeck/server/flow/task"

	"github.com/infraboard/mcube/v2/ioc/config/datasource"
)

// p6TerminalLeakedInQueue 造一个"已经终态、却还留在等待队里"的孤儿条目 ✓
// —— 线上 A37 里 `agent:wait:system:` 攒了 101 条的正是这个形状 ✓。
func p6TerminalLeakedInQueue(t *testing.T, ctx context.Context, ns string, env string) *task.Task {
	t.Helper()
	tk := p1WaitTask(t, ctx, task.WaitReasonOccupancy, "")
	tk.Namespace = ns
	tk.AgentLable = map[string]string{}
	if env != "" {
		tk.AgentLable["env_name"] = env
	}
	tk.Success("already done")
	if err := datasource.DBFromCtx(ctx).Save(tk).Error; err != nil {
		t.Fatal(err)
	}
	if err := presence.GetService().WaitPush(ctx, ns, env, tk.Id, time.Now().Add(-time.Minute)); err != nil {
		t.Fatal(err)
	}
	return tk
}

// TestWakeQueuedWakesEnvlessQueue 钉死 F2 ✓：**env 为空**的等待队（集群 agent ✓）必须能被唤醒 ✓。
//
// 旧实现 `if env == "" { return 0, nil }` 是**静默丢弃** ✗ ⇒ 该队列永远排不出去，
// 同时 `QUEUE_FULL` 一直占着 ⇒ 整条集群内网关 Admin 通道整段打不开（真实事故 A37 ✓）。
func TestWakeQueuedWakesEnvlessQueue(t *testing.T) {
	ctx, svc := p0Ctx(t)
	tk := p6TerminalLeakedInQueue(t, ctx, "system", "")

	n, err := svc.WakeQueued(ctx, "system", "", 1)
	if err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("env 为空的等待队必须被唤醒（旧实现静默返回 0 ✗），n=%d", n)
	}
	left, err := presence.GetService().WaitLen(ctx, "system", "")
	if err != nil || left != 0 {
		t.Fatalf("已终态条目必须随 Pop 清除（F3 自然清扫 ✓），left=%d err=%v", left, err)
	}
	if got := p0Load(t, ctx, tk.Id); got.Status != task.STATUS_SUCCESS {
		t.Fatalf("孤儿条目不得反改任务状态，got %s", got.Status)
	}
}

// TestDrainWaitQueuesCoversEnvlessQueue 钉死看门狗链路 ✓：`ListWaitQueues` 必须**看得见**
// env 为空的队列（旧 `parseWaitKey` 把它判为非法键 ✗）且 `DrainWaitQueues` 能唤醒它 ✓。
func TestDrainWaitQueuesCoversEnvlessQueue(t *testing.T) {
	ctx, svc := p0Ctx(t)
	p6TerminalLeakedInQueue(t, ctx, "system", "")
	p6TerminalLeakedInQueue(t, ctx, "ns", "dev")

	queues, err := presence.GetService().ListWaitQueues(ctx)
	if err != nil {
		t.Fatal(err)
	}
	sawEnvless := false
	for _, q := range queues {
		if q.Namespace == "system" && q.Env == "" {
			sawEnvless = true
		}
	}
	if !sawEnvless {
		t.Fatalf("ListWaitQueues 必须列出 env 为空的队列，got %+v", queues)
	}

	n, err := svc.DrainWaitQueues(ctx, 20)
	if err != nil || n != 2 {
		t.Fatalf("两条队列都要被唤醒，n=%d err=%v", n, err)
	}
	for _, key := range [][2]string{{"system", ""}, {"ns", "dev"}} {
		if left, err := presence.GetService().WaitLen(ctx, key[0], key[1]); err != nil || left != 0 {
			t.Fatalf("queue %v 应清空，left=%d err=%v", key, left, err)
		}
	}
}

// TestReindexStrandedQueuedTasksRepushes 钉死 F3 的另一半 ✓：落库成功但 ZAdd 失败（Redis 抖动 ✓）
// 的任务不能白等 1 小时 ✓ —— 对账时按**原排队时刻**补回索引（幂等 ✓、不插队 ✓）。
func TestReindexStrandedQueuedTasksRepushes(t *testing.T) {
	ctx, svc := p0Ctx(t)
	tk := p1WaitTask(t, ctx, task.WaitReasonOccupancy, "")
	past := time.Now().Add(-5 * time.Minute)
	deadline := time.Now().Add(time.Hour)
	tk.WaitQueuedAt = &past
	tk.QueueDeadline = &deadline
	tk.UpdateAt = &past
	if err := datasource.DBFromCtx(ctx).Save(tk).Error; err != nil {
		t.Fatal(err)
	}

	n, err := svc.ReindexStrandedQueuedTasks(ctx, 50)
	if err != nil || n != 1 {
		t.Fatalf("n=%d err=%v", n, err)
	}
	ok, err := presence.GetService().WaitRank(ctx, "ns", "dev", tk.Id)
	if err != nil || !ok {
		t.Fatalf("走失任务必须补回队列，ok=%v err=%v", ok, err)
	}

	again, err := svc.ReindexStrandedQueuedTasks(ctx, 50)
	if err != nil || again != 0 {
		t.Fatalf("补索引必须幂等，again=%d err=%v", again, err)
	}
}

// TestReindexSkipsFreshQueuedTask 刚排进去的任务不得被当成走失 ✗（避免和正在进行的 WaitPush 抢时序 ✓）。
func TestReindexSkipsFreshQueuedTask(t *testing.T) {
	ctx, svc := p0Ctx(t)
	tk := p1WaitTask(t, ctx, task.WaitReasonOccupancy, "")
	deadline := time.Now().Add(time.Hour)
	tk.QueueDeadline = &deadline
	if err := datasource.DBFromCtx(ctx).Save(tk).Error; err != nil {
		t.Fatal(err)
	}

	n, err := svc.ReindexStrandedQueuedTasks(ctx, 50)
	if err != nil || n != 0 {
		t.Fatalf("新鲜任务不该被补索引，n=%d err=%v", n, err)
	}
	if ok, _ := presence.GetService().WaitRank(ctx, "ns", "dev", tk.Id); ok {
		t.Fatal("不该凭空补索引")
	}
}
