package connect

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/agent/script"
	"github.com/infraboard/shipdeck/agent/tasks"
	"github.com/infraboard/shipdeck/server/flow/agent"
	"github.com/infraboard/shipdeck/server/flow/agent/protocol"
	"github.com/infraboard/shipdeck/server/flow/task"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

// 处理服务器消息
func (c *Client) handleMessages(ctx context.Context) {
	defer c.wg.Done()

	for {
		select {
		case <-ctx.Done():
			return
		case <-c.stopChan:
			return
		default:
			c.mu.RLock()
			conn := c.conn
			connected := c.isConnected
			c.mu.RUnlock()

			if !connected || conn == nil {
				return
			}

			// 使用Protocol V2读取二进制消息
			messageType, rawData, err := conn.ReadMessage()
			if err != nil {
				// 错误处理逻辑保持不变
				if websocket.IsCloseError(err, websocket.CloseNormalClosure, websocket.CloseGoingAway) {
					c.log.Info().Msgf("连接正常关闭: %s", err)
				} else {
					c.log.Error().Msgf("读取消息失败: %s", err)
				}
				c.mu.Lock()
				c.isConnected = false
				c.mu.Unlock()
				return
			}

			// 只处理二进制消息
			if messageType != websocket.BinaryMessage {
				c.log.Warn().Int("message_type", messageType).Msg("收到非二进制消息，忽略")
				continue
			}

			// 在处理消息时添加安全保护
			c.handleMessageSafe(rawData)
		}
	}
}

// 安全处理消息
func (c *Client) handleMessageSafe(rawData []byte) {
	defer func() {
		if r := recover(); r != nil {
			c.log.Error().Stack().Msgf("处理消息时发生 panic: %v, %s", r, debug.Stack())
		}
	}()

	// 解码Protocol V2消息
	msg, err := protocol.DecodeMessage(rawData)
	if err != nil {
		c.log.Error().Err(err).Msg("解码Protocol V2消息失败")
		return
	}

	// 验证消息头
	if err := msg.Header.Validate(); err != nil {
		c.log.Error().Err(err).Msg("消息头验证失败")
		return
	}

	// 根据消息类型处理
	switch protocol.MessageType(msg.Header.MessageType) {
	// 任务确认消息
	case protocol.MSG_TYPE_TASK_CONFIRM:
		c.log.Debug().Msg("忽略下行 TASK_CONFIRM")
	case protocol.MSG_TYPE_TASK_RUN:
		req := &task.Task{}
		if err := msg.GetJSONBody(req); err != nil {
			c.log.Error().Err(err).Msg("解码JSON body失败")
			return
		}
		t := *req
		requestID := msg.GetRequestID()
		if err := c.claimExecuting(t.Id, t.Name); err != nil {
			c.log.Info().Str("task_id", t.Id).Str("agent_id", c.AgentId).Msg("忽略重复 TASK_RUN")
			return
		}
		if err := c.handleTaskConfirmMessage(requestID, &agent.TaskConfirmMessage{
			TaskId:  t.Id,
			AgentId: c.AgentId,
		}); err != nil {
			c.log.Warn().Str("task_id", t.Id).Err(err).Msg("发送调度确认失败，仍继续执行")
		}
		go c.completeTaskRun(requestID, &t)
	case protocol.MSG_TYPE_TASK_CANCEL_REQUEST:
		// 任务取消消息
		req := &agent.TaskCancelRequestMessage{}
		if err := msg.GetJSONBody(req); err != nil {
			c.log.Error().Err(err).Msg("解码JSON body失败")
			return
		}
		response, err := c.handleTaskCancelMessage(msg.GetRequestID(), req)
		if err != nil {
			c.log.Error().Err(err).Msg("处理任务取消消息失败")
			errMsg, err := agent.NewTaskCancelResponseMessage(msg.GetRequestID(), &agent.TaskCancelResponseMessage{
				TaskId: req.TaskId,
				Code:   1,
				Error:  err.Error(),
			})
			if err != nil {
				c.log.Error().Err(err).Msg("创建任务取消消息失败")
				return
			}
			c.writeMessages(errMsg)
			return
		}
		msg, err := agent.NewTaskCancelResponseMessage(msg.GetRequestID(), response)
		if err != nil {
			c.log.Error().Err(err).Msg("创建任务取消响应消息失败")
			errMsg, err := agent.NewTaskCancelResponseMessage(msg.GetRequestID(), &agent.TaskCancelResponseMessage{
				TaskId: req.TaskId,
				Code:   1,
				Error:  err.Error(),
			})
			if err != nil {
				c.log.Error().Err(err).Msg("创建任务取消消息失败")
				return
			}
			c.writeMessages(errMsg)
			return
		}
		c.writeMessages(msg)
		c.log.Info().Str("task_id", req.TaskId).Str("request_id", msg.GetRequestID()).Str("agent_id", c.AgentId).Msg("任务取消消息已处理")
	case protocol.MSG_TYPE_ECHO:
		c.log.Debug().Msg("收到 Echo")
	case protocol.MSG_TYPE_DRAIN:
		var req agent.DrainMessage
		if err := msg.GetJSONBody(&req); err != nil {
			c.log.Warn().Err(err).Msg("解析 Drain 帧失败，按开启排空处理")
			c.applyDrain(true)
			return
		}
		mode := strings.TrimSpace(strings.ToLower(req.Mode))
		c.applyDrain(mode != "off")
	case protocol.MSG_TYPE_WORKSPACE_GC:
		var req agent.WorkspaceGCMessage
		if err := msg.GetJSONBody(&req); err != nil {
			c.log.Warn().Err(err).Msg("解析 WorkspaceGC 帧失败")
			return
		}
		c.handleWorkspaceGC(req.PipelineTaskId)
	case protocol.MSG_TYPE_CACHE_PRUNE:
		var req agent.CachePruneMessage
		if err := msg.GetJSONBody(&req); err != nil {
			c.log.Warn().Err(err).Msg("解析 CachePrune 帧失败")
			return
		}
		c.handleCachePrune(req.Namespace, req.Scope)
	default:
		c.log.Warn().Str("msg_type", msg.Header.GetMessageType().String()).Msg("未知的消息类型")
	}
}

func (c *Client) completeTaskRun(requestID string, req *task.Task) {
	defer func() {
		if r := recover(); r != nil {
			c.log.Error().Stack().Msgf("异步执行任务时发生 panic: %v, %s", r, debug.Stack())
		}
	}()
	defer c.releaseExecuting(req.Id)
	result, err := c.handleTaskRunMessage(requestID, req)
	if finErr := c.FinishTaskLogUpload(requestID, req.Id); finErr != nil {
		c.log.Warn().Str("task_id", req.Id).Err(finErr).Msg("发送日志上传结束指令失败")
	}
	if result == nil && err != nil {
		c.log.Error().Err(err).Msg("处理任务运行消息失败")
		result = &script.ExecutionResult{
			ExitCode: 1,
			Error:    err.Error(),
			Success:  false,
			Metadata: &script.CommandMetadata{
				RefTask: req.Id,
				Tags:    map[string]string{"task_id": req.Id},
			},
		}
	} else if result != nil && err != nil {
		if !result.Deferred && !result.ManualGate && !result.Skipped {
			c.log.Error().Err(err).Msg("任务执行返回错误，仍上报完整执行结果")
			result.Success = false
			if strings.TrimSpace(result.Error) == "" {
				result.Error = err.Error()
			}
		} else {
			c.log.Info().
				Err(err).
				Bool("deferred", result.Deferred).
				Bool("manual_gate", result.ManualGate).
				Bool("skipped", result.Skipped).
				Int("exit_code", result.ExitCode).
				Msg("非 0 退出但属平台保留语义，按 result 标志上报")
		}
		if result.Metadata == nil {
			result.Metadata = &script.CommandMetadata{}
		}
		if result.Metadata.Tags == nil {
			result.Metadata.Tags = map[string]string{}
		}
		if result.Metadata.GetTagValue("task_id") == "" {
			result.Metadata.Tags["task_id"] = req.Id
		}
		if strings.TrimSpace(result.Metadata.RefTask) == "" {
			result.Metadata.RefTask = req.Id
		}
	}

	out, sendErr := agent.NewTaskResultMessage(uuid.New(), result)
	if sendErr != nil {
		c.log.Error().Err(sendErr).Msg("创建任务结果消息失败")
		return
	}
	if err := c.writeMessages(out); err != nil {
		c.log.Error().Str("task_id", req.Id).Err(err).Msg("发送任务结果失败")
		return
	}
	c.log.Info().Str("task_id", req.Id).Str("request_id", out.GetRequestID()).Str("agent_id", c.AgentId).Msg("任务运行消息已处理")
}

// 处理任务运行消息
// 当收到服务器发送的任务运行消息时调用，标记任务已开始运行
// task -> task 模块运行
// 返回的结果 -> 写回server端
// 运行过程中的日志 -> 写回server端
func (c *Client) handleTaskRunMessage(requestId string, t *task.Task) (*script.ExecutionResult, error) {
	c.log.Info().Str("task_id", t.Id).Str("request_id", requestId).Str("agent_id", c.AgentId).Msg("准备发送任务运行消息")

	if err := rejectNewTaskRun(c.draining.Load(), c.executingCount(), effectiveMaxRunning(t.MaxRunningHint)); err != nil {
		c.log.Warn().Str("task_id", t.Id).Str("code", agent.CodeOf(err)).Msg("拒绝 TASK_RUN")
		return nil, err
	}

	if err := c.unsealTaskInputParams(t); err != nil {
		c.log.Error().Str("task_id", t.Id).Err(err).Msg("解密密封入参失败")
		return nil, err
	}

	runner := tasks.GetTaskRunner(t.Name)
	if runner == nil {
		return nil, fmt.Errorf("task runner not found: %s", t.Name)
	}

	req := tasks.NewRunTaskRequest(t.Id, t.Description)

	req.RunnerSpec = t.RunnerSpec
	req.InputParams = t.InputParams
	req.EnvFileDenyKeys = secretEnvDenyKeysFromTask(t)
	req.WorkDir = t.Id
	req.TimeoutSecond = t.TimeoutSecond
	req.Namespace = strings.TrimSpace(t.Namespace)
	// Pipeline：shared/<pipelineTaskId>；独立 Job：shared/job/<taskId>（避免撞全局 shared 根）
	if pid := strings.TrimSpace(t.PipelineTaskId); pid != "" {
		req.SharedDir = pid
	} else {
		req.SharedDir = "job/" + t.Id
	}
	req.SetTag("task_id", t.Id)
	if req.Namespace != "" {
		req.SetTag("namespace", req.Namespace)
	}

	req.TaskLogCallBack = func(log string) {
		c.SendTaskLog(requestId, t.Id, log)
	}
	return runner.Run(context.Background(), req)
}

func (c *Client) handleTaskConfirmMessage(requestId string, req *agent.TaskConfirmMessage) error {
	c.log.Info().Str("task_id", req.TaskId).Str("agent_id", c.AgentId).Msg("准备发送任务调度确认")

	msg, err := agent.NewTaskConfirmMessage(requestId, req)
	if err != nil {
		c.log.Error().Str("task_id", req.TaskId).Err(err).Msg("构造任务调度确认消息失败")
		return err
	}

	if err := c.writeMessages(msg); err != nil {
		c.log.Error().Str("task_id", req.TaskId).Err(err).Msg("发送任务调度确认消息失败")
		return err
	}

	c.log.Info().Str("task_id", req.TaskId).Str("agent_id", c.AgentId).Msg("任务调度确认已发送")
	return nil
}

func (c *Client) handleTaskCancelMessage(requestId string, req *agent.TaskCancelRequestMessage) (*agent.TaskCancelResponseMessage, error) {
	c.log.Info().Str("task_id", req.TaskId).Str("request_id", requestId).Str("mode", req.Mode).Int("grace_sec", req.GraceSec).Str("agent_id", c.AgentId).Msg("收到任务取消请求")
	response := &agent.TaskCancelResponseMessage{
		TaskId: req.TaskId,
		Code:   0,
		Error:  "",
	}
	mode := strings.TrimSpace(req.Mode)
	if mode == "" {
		mode = "graceful"
	}
	grace := time.Duration(req.GraceSec) * time.Second
	if grace <= 0 {
		grace = 30 * time.Second
	}
	started := script.CancelScriptByTaskID(req.TaskId, mode, grace)
	if name, ok := c.executing.Load(req.TaskId); ok {
		if runner := tasks.GetTaskRunner(fmt.Sprint(name)); runner != nil {
			if canceler, ok := runner.(tasks.Canceler); ok {
				if err := canceler.Cancel(req.TaskId, mode, grace); err != nil {
					c.log.Warn().Str("task_id", req.TaskId).Err(err).Msg("插件 Cancel 失败")
				} else {
					started = true
				}
			}
		}
	} else if canceler, ok := tasks.GetTaskRunner("docker_runner").(tasks.Canceler); ok && mode != "" {
		if err := canceler.Cancel(req.TaskId, mode, grace); err == nil {
			started = true
		}
	}
	if !started {
		response.Code = 1
		response.Error = "task not running on this agent"
	}
	return response, nil
}

// handleWorkspaceGC 删除 Pipeline SharedDir：shared/<pipeline_task_id>。
func (c *Client) handleWorkspaceGC(pipelineTaskID string) {
	pipelineTaskID = strings.TrimSpace(pipelineTaskID)
	if pipelineTaskID == "" || pipelineTaskID == "." || pipelineTaskID == ".." ||
		strings.ContainsAny(pipelineTaskID, `/\:`) {
		c.log.Warn().Str("pipeline_task_id", pipelineTaskID).Msg("WorkspaceGC 拒绝非法 pipeline_task_id")
		return
	}
	abs, err := script.GetSharedDirAbsPath(pipelineTaskID)
	if err != nil {
		c.log.Warn().Str("pipeline_task_id", pipelineTaskID).Err(err).Msg("WorkspaceGC 解析路径失败")
		return
	}
	// 二次校验：必须落在 shared 前缀下
	root, err := script.GetSharedDirAbsPath("")
	if err != nil {
		c.log.Warn().Err(err).Msg("WorkspaceGC 解析 shared 根失败")
		return
	}
	rel, err := filepath.Rel(root, abs)
	if err != nil || strings.HasPrefix(rel, "..") {
		c.log.Warn().Str("path", abs).Msg("WorkspaceGC 路径越界，拒绝删除")
		return
	}
	if err := os.RemoveAll(abs); err != nil {
		c.log.Warn().Str("path", abs).Err(err).Msg("WorkspaceGC 删除失败")
		return
	}
	c.log.Info().Str("pipeline_task_id", pipelineTaskID).Str("path", abs).Msg("WorkspaceGC 已删除 SharedDir")
}

// handleCachePrune 删除 Agent 构建缓存：cache/ns/<namespace>/…（不碰 SharedDir）。
func (c *Client) handleCachePrune(namespace, scope string) {
	scope = strings.TrimSpace(strings.ToLower(scope))
	if scope == "" {
		scope = "all"
	}
	switch scope {
	case "all", "buildkit", "lang":
	default:
		c.log.Warn().Str("scope", scope).Msg("CachePrune 拒绝非法 scope")
		return
	}

	namespace = strings.TrimSpace(namespace)
	root, err := script.GetCacheDirAbsPath("")
	if err != nil {
		c.log.Warn().Err(err).Msg("CachePrune 解析 cache 根失败")
		return
	}

	var targets []string
	if namespace == "*" {
		nsRoot := filepath.Join(root, "ns")
		targets = append(targets, nsRoot)
		// 兼容 P0 扁平目录
		if scope == "all" || scope == "buildkit" {
			targets = append(targets, filepath.Join(root, "buildkit"))
		}
		if scope == "all" || scope == "lang" {
			targets = append(targets, filepath.Join(root, "lang"))
		}
	} else {
		sub := ""
		switch scope {
		case "buildkit":
			sub = "buildkit"
		case "lang":
			sub = "lang"
		}
		abs, err := script.ResolveCacheScopeAbs(namespace, sub)
		if err != nil {
			c.log.Warn().Str("namespace", namespace).Err(err).Msg("CachePrune 解析路径失败")
			return
		}
		targets = append(targets, abs)
	}

	for _, abs := range targets {
		rel, err := filepath.Rel(root, abs)
		if err != nil || strings.HasPrefix(rel, "..") {
			c.log.Warn().Str("path", abs).Msg("CachePrune 路径越界，拒绝删除")
			continue
		}
		if err := os.RemoveAll(abs); err != nil {
			c.log.Warn().Str("path", abs).Err(err).Msg("CachePrune 删除失败")
			continue
		}
		c.log.Info().
			Str("namespace", namespace).
			Str("scope", scope).
			Str("path", abs).
			Msg("CachePrune 已删除构建缓存")
	}
}
