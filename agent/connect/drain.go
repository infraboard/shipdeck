package connect

import (
	"context"
	"fmt"
	"time"

	"github.com/infraboard/shipdeck/agent/script"
	"github.com/infraboard/shipdeck/agent/tasks"
	"github.com/infraboard/shipdeck/server/flow/agent"
	"github.com/infraboard/shipdeck/server/flow/task"
)

func (c *Client) drainTimeout() time.Duration {
	sec := c.DrainTimeoutSec
	if sec <= 0 {
		sec = agent.AgentDrainTimeoutSec
	}
	return time.Duration(sec) * time.Second
}

func (c *Client) drainInflight(ctx context.Context) {
	if !c.draining.CompareAndSwap(false, true) {
		c.waitExecuting(ctx)
		return
	}
	c.log.Info().Msg("Agent Drain：拒绝新 TASK_RUN，TERM 在途任务")
	grace := time.Duration(task.DefaultTerminationGraceSec) * time.Second
	c.executing.Range(func(k, v any) bool {
		taskID, _ := k.(string)
		if taskID == "" {
			return true
		}
		name := fmt.Sprint(v)
		script.CancelScriptByTaskID(taskID, task.CancelModeGraceful, grace)
		if runner := tasks.GetTaskRunner(name); runner != nil {
			if canceler, ok := runner.(tasks.Canceler); ok {
				if err := canceler.Cancel(taskID, task.CancelModeGraceful, grace); err != nil {
					c.log.Warn().Str("task_id", taskID).Err(err).Msg("Drain 插件 Cancel 失败")
				}
			}
		} else if canceler, ok := tasks.GetTaskRunner("docker_runner").(tasks.Canceler); ok {
			_ = canceler.Cancel(taskID, task.CancelModeGraceful, grace)
		}
		return true
	})
	c.waitExecuting(ctx)
}

func (c *Client) waitExecuting(ctx context.Context) {
	deadline := time.Now().Add(c.drainTimeout())
	ticker := time.NewTicker(200 * time.Millisecond)
	defer ticker.Stop()
	var done <-chan struct{}
	if ctx != nil {
		done = ctx.Done()
	}
	for c.executingCount() > 0 {
		if time.Now().After(deadline) {
			c.log.Warn().Int("left", c.executingCount()).Msg("Drain 超时，仍有在途任务")
			return
		}
		select {
		case <-done:
			return
		case <-ticker.C:
		}
	}
}

func (c *Client) applyDrain(on bool) {
	if !on {
		c.draining.Store(false)
		c.log.Info().Msg("Agent Drain 已关闭，恢复接单")
		return
	}
	c.log.Info().Msg("收到 Drain 帧，开始排空")
	c.beginDrain()
}

func (c *Client) beginDrain() {
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), c.drainTimeout()+5*time.Second)
		defer cancel()
		c.drainInflight(ctx)
		// 保持进程与 WS：Drain off 才能恢复接单。不得 Close() 停掉重连循环。
	}()
}
