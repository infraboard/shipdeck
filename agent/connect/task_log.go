package connect

import (
	"github.com/infraboard/shipdeck/server/flow/agent"
	tasklog "github.com/infraboard/shipdeck/server/flow/task_log"
	"time"
)

// SendTaskLog 发送任务日志 (使用Protocol V2)
func (c *Client) SendTaskLog(requestId, taskId, content string) error {
	c.log.Debug().Str("task_id", taskId).Str("request_id", requestId).Int("content_length", len(content)).Msg("准备发送任务日志")

	// 获取并递增序列号
	c.logSequenceMu.Lock()
	if c.logSequences[taskId] == nil {
		var seq int64 = 0
		c.logSequences[taskId] = &seq
	}
	*c.logSequences[taskId]++
	seq := *c.logSequences[taskId]
	c.logSequenceMu.Unlock()

	logMsg := &tasklog.TaskLog{
		TaskId:   taskId,
		Content:  content,
		Time:     time.Now(),
		Sequence: seq,
	}

	// 使用Protocol V2构造消息
	msg, err := agent.NewTaskLogMessage(requestId, taskId, logMsg)
	if err != nil {
		c.log.Error().Str("task_id", taskId).Err(err).Msg("构造任务日志消息失败")
		return err
	}

	err = c.writeMessages(msg)
	if err != nil {
		c.log.Error().Str("task_id", taskId).Err(err).Msg("发送任务日志消息失败")
		return err
	}

	c.log.Debug().Str("task_id", taskId).Msg("任务日志已成功发送")
	return nil
}

// SendTaskLogBuffered 通过缓冲器发送任务日志（推荐使用）
func (c *Client) SendTaskLogBuffered(requestId, taskId, content string) error {
	buffer := c.GetOrCreateLogBuffer(requestId, taskId)
	return buffer.Write(content)
}

// FinishTaskLogUpload 冲刷缓冲日志并发送日志上传结束指令（task_log_eof）。
// 须在 TASK_RESULT 之前调用，便于 Server 先落齐日志再标记完成。
func (c *Client) FinishTaskLogUpload(requestId, taskId string) error {
	if err := c.CloseLogBuffer(taskId); err != nil {
		c.log.Warn().Str("task_id", taskId).Err(err).Msg("关闭日志缓冲失败，继续发送结束指令")
	}
	msg, err := agent.NewTaskLogUploadDoneMessage(requestId, taskId)
	if err != nil {
		c.log.Error().Str("task_id", taskId).Err(err).Msg("构造日志上传结束消息失败")
		return err
	}
	if err := c.writeMessages(msg); err != nil {
		c.log.Error().Str("task_id", taskId).Err(err).Msg("发送日志上传结束消息失败")
		return err
	}
	c.log.Info().Str("task_id", taskId).Msg("任务日志上传结束指令已发送")
	return nil
}
