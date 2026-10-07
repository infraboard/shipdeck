package clusterproxy

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/flow/task"
)

// WaitTaskResult 同步等待任务到达**终态**并返回它（会话 6 缺失的"同步原语" ✓，见 §9.2-3 ✓）。
//
// 为什么需要它 ✓：现有 `dispatch.Dispatch` 只等**写 ack** ✓，执行结果走
// `MSG_TYPE_TASK_RESULT` **异步落库** ✗；而"从集群内视角判定可达性"必须**同步**拿到结论 ✓。
//
// 实现选择：**先短轮询** `task.DescribeTask` ✓（简单、复用现有基建、不新建订阅 ✗）。
// 若日后压测显示轮询开销大，再评估换结果总线订阅 ✓。
//
// 错误语义（**关键** ✓）：超时 / ctx 取消 / 查询失败 ⇒ `ErrUnverifiable` ✓（**不是**不可达 ✗）。
// ⇒ 上层据此**保持现状** ✓（不切流、也不撤路由 ✓），这正是本轮 502 的教训 ✓。
func WaitTaskResult(ctx context.Context, taskID string, timeout time.Duration) (*task.Task, error) {
	return waitTaskResult(ctx, taskID, timeout, probePollInterval, describeTaskViaService)
}

// describeTaskViaService 生产用的查询实现（唯一 ✓）。
func describeTaskViaService(ctx context.Context, taskID string) (*task.Task, error) {
	return task.GetService().DescribeTask(ctx, task.NewDescribeTaskRequest(taskID))
}

// waitTaskResult 轮询本体（**纯逻辑 + 注入 describe ✓**）⇒ 无需 ioc/DB 即可单测 ✓。
func waitTaskResult(
	ctx context.Context,
	taskID string,
	timeout time.Duration,
	interval time.Duration,
	describe func(context.Context, string) (*task.Task, error),
) (*task.Task, error) {
	taskID = strings.TrimSpace(taskID)
	if taskID == "" {
		return nil, fmt.Errorf("%w: 任务 Id 为空", ErrUnverifiable)
	}
	if timeout <= 0 {
		timeout = probeWaitTimeout
	}
	if interval <= 0 {
		interval = probePollInterval
	}
	deadline := time.Now().Add(timeout)

	var last *task.Task
	for {
		ins, err := describe(ctx, taskID)
		if err != nil {
			return nil, fmt.Errorf("%w: 查询任务 %s 失败: %v", ErrUnverifiable, taskID, err)
		}
		if ins != nil {
			last = ins
			if ins.Status.IsComplete() {
				return ins, nil
			}
		}
		if !time.Now().Before(deadline) {
			return nil, fmt.Errorf("%w: 等待任务 %s 结果超时（%s，末态=%s）",
				ErrUnverifiable, taskID, timeout, lastStatus(last))
		}
		select {
		case <-ctx.Done():
			return nil, fmt.Errorf("%w: 等待任务 %s 被取消: %v", ErrUnverifiable, taskID, ctx.Err())
		case <-time.After(interval):
		}
	}
}

func lastStatus(t *task.Task) string {
	if t == nil {
		return "未知"
	}
	return string(t.Status)
}
