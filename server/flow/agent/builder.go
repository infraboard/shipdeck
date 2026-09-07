package agent

import (
	"strings"

	"github.com/infraboard/shipdeck/agent/script"
	"github.com/infraboard/shipdeck/server/flow/agent/protocol"
	"github.com/infraboard/shipdeck/server/flow/agent_metric"
	"github.com/infraboard/shipdeck/server/flow/task"

	"github.com/google/uuid"
)

// 心跳消息
func NewHeartbeatMessage() *protocol.Message {
	return protocol.NewMessage(protocol.MSG_TYPE_HEARTBEAT)
}

// 任务运行消息
func NewTaskRunMessage(requestID uuid.UUID, ins *task.Task) (*protocol.Message, error) {
	msg := protocol.NewMessage(protocol.MSG_TYPE_TASK_RUN)
	msg.Header.SetFlag(protocol.FLAG_NEED_ACK)
	msg.Header.SetRequestID(requestID)
	if err := msg.SetJSONBody(ins); err != nil {
		return nil, err
	}
	return msg, nil
}

// 任务结果消息(成功或失败)
func NewTaskResultMessage(requestID uuid.UUID, result *script.ExecutionResult) (*protocol.Message, error) {
	msg := protocol.NewMessage(protocol.MSG_TYPE_TASK_RESULT)
	msg.Header.StatusCode = 200
	msg.Header.SetRequestID(requestID)
	if err := msg.SetJSONBody(result); err != nil {
		return nil, err
	}
	return msg, nil
}

// 任务日志消息
func NewTaskLogMessage(requestID, taskID string, logMsg any) (*protocol.Message, error) {
	msg := protocol.NewMessage(protocol.MSG_TYPE_TASK_LOG)
	msg.Header.SetFlag(protocol.FLAG_JSON_BODY)
	if err := msg.SetJSONBody(logMsg); err != nil {
		return nil, err
	}
	// 设置Headers
	headers := map[string]string{
		"request_id": requestID,
		"task_id":    taskID,
	}
	if err := msg.SetHeaders(headers); err != nil {
		return nil, err
	}
	return msg, nil
}

// TaskLogUploadDoneMessage Agent 日志流结束指令。
type TaskLogUploadDoneMessage struct {
	TaskId string `json:"task_id" description:"task Id"`
}

// NewTaskLogUploadDoneMessage 构造日志上传结束消息（须在冲刷完日志内容之后发送）。
func NewTaskLogUploadDoneMessage(requestID, taskID string) (*protocol.Message, error) {
	msg := protocol.NewMessage(protocol.MSG_TYPE_TASK_LOG_EOF)
	msg.Header.SetFlag(protocol.FLAG_JSON_BODY)
	body := &TaskLogUploadDoneMessage{TaskId: taskID}
	if err := msg.SetJSONBody(body); err != nil {
		return nil, err
	}
	headers := map[string]string{
		"request_id": requestID,
		"task_id":    taskID,
	}
	if err := msg.SetHeaders(headers); err != nil {
		return nil, err
	}
	return msg, nil
}

// 调度确认消息
type TaskConfirmMessage struct {
	TaskId  string `json:"task_id" description:"task Id"`
	AgentId string `json:"agent_id" description:"agent Id"`
}

// 任务确认消息
func NewTaskConfirmMessage(requestID string, confirm *TaskConfirmMessage) (*protocol.Message, error) {
	msg := protocol.NewMessage(protocol.MSG_TYPE_TASK_CONFIRM)
	msg.Header.SetFlag(protocol.FLAG_JSON_BODY)
	if err := msg.SetJSONBody(confirm); err != nil {
		return nil, err
	}
	// 设置Headers
	headers := map[string]string{
		"request_id": requestID,
		"task_id":    confirm.TaskId,
	}
	if err := msg.SetHeaders(headers); err != nil {
		return nil, err
	}
	return msg, nil
}

// 代理上报指标消息
func NewAgentMetricMessage(agentID string, metrics *agent_metric.Metric) (*protocol.Message, error) {
	msg := protocol.NewMessage(protocol.MSG_TYPE_AGENT_METRIC)
	msg.Header.SetFlag(protocol.FLAG_JSON_BODY)
	if err := msg.SetJSONBody(metrics); err != nil {
		return nil, err
	}
	return msg, nil
}

type TaskCancelRequestMessage struct {
	TaskId   string `json:"task_id" description:"task Id"`
	Mode     string `json:"mode,omitempty" description:"graceful|force"`
	GraceSec int    `json:"grace_sec,omitempty" description:"graceful TERM→KILL 秒数"`
}

// 任务取消消息
func NewTaskCancelMessage(requestID string, cancel *TaskCancelRequestMessage) (*protocol.Message, error) {
	msg := protocol.NewMessage(protocol.MSG_TYPE_TASK_CANCEL_REQUEST)
	msg.Header.SetFlag(protocol.FLAG_JSON_BODY)
	if err := msg.SetJSONBody(cancel); err != nil {
		return nil, err
	}
	return msg, nil
}

// DumpMessage Agent 重连后上报的执行快照。
type DumpMessage struct {
	Epoch   int64    `json:"epoch,omitempty"`
	TaskIDs []string `json:"task_ids"`
}

func NewDumpMessage(epoch int64, taskIDs []string) (*protocol.Message, error) {
	msg := protocol.NewMessage(protocol.MSG_TYPE_DUMP)
	if err := msg.SetJSONBody(&DumpMessage{Epoch: epoch, TaskIDs: taskIDs}); err != nil {
		return nil, err
	}
	return msg, nil
}

func NewEchoMessage() *protocol.Message {
	msg := protocol.NewMessage(protocol.MSG_TYPE_ECHO)
	msg.Header.SetFlag(protocol.FLAG_NEED_ACK)
	return msg
}

type DrainMessage struct {
	Mode     string `json:"mode,omitempty"`
	GraceSec int    `json:"grace_sec,omitempty"`
}

func NewDrainMessage(mode string, graceSec int) (*protocol.Message, error) {
	msg := protocol.NewMessage(protocol.MSG_TYPE_DRAIN)
	msg.Header.SetFlag(protocol.FLAG_JSON_BODY)
	if err := msg.SetJSONBody(&DrainMessage{Mode: mode, GraceSec: graceSec}); err != nil {
		return nil, err
	}
	return msg, nil
}

// WorkspaceGCMessage 删除 Agent 上 Pipeline SharedDir：shared/<pipeline_task_id>。
type WorkspaceGCMessage struct {
	PipelineTaskId string `json:"pipeline_task_id" description:"流水线运行 Id（SharedDir 子目录名）"`
}

func NewWorkspaceGCMessage(pipelineTaskID string) (*protocol.Message, error) {
	msg := protocol.NewMessage(protocol.MSG_TYPE_WORKSPACE_GC)
	msg.Header.SetFlag(protocol.FLAG_JSON_BODY)
	msg.Header.SetFlag(protocol.FLAG_NEED_ACK)
	if err := msg.SetJSONBody(&WorkspaceGCMessage{PipelineTaskId: strings.TrimSpace(pipelineTaskID)}); err != nil {
		return nil, err
	}
	return msg, nil
}

// CachePruneMessage 删除 Agent 本机构建缓存：cache/ns/<namespace>/…
type CachePruneMessage struct {
	// Namespace 业务命名空间；空= _default；"*"= 清空整个 cache/ns（慎用）
	Namespace string `json:"namespace" description:"命名空间；空=_default；*=全部 ns"`
	// Scope: all | buildkit | lang
	Scope string `json:"scope" description:"all|buildkit|lang"`
}

func NewCachePruneMessage(namespace, scope string) (*protocol.Message, error) {
	scope = strings.TrimSpace(strings.ToLower(scope))
	if scope == "" {
		scope = "all"
	}
	msg := protocol.NewMessage(protocol.MSG_TYPE_CACHE_PRUNE)
	msg.Header.SetFlag(protocol.FLAG_JSON_BODY)
	msg.Header.SetFlag(protocol.FLAG_NEED_ACK)
	if err := msg.SetJSONBody(&CachePruneMessage{
		Namespace: strings.TrimSpace(namespace),
		Scope:     scope,
	}); err != nil {
		return nil, err
	}
	return msg, nil
}

// 取消的响应
type TaskCancelResponseMessage struct {
	TaskId string `json:"task_id" description:"task Id"`
	Code   int    `json:"code"`    // 取消状态码 0
	Error  string `json:"message"` // 取消失败的原因

}

// 任务取消响应消息
func NewTaskCancelResponseMessage(requestID string, cancel *TaskCancelResponseMessage) (*protocol.Message, error) {
	msg := protocol.NewMessage(protocol.MSG_TYPE_TASK_CANCEL_RESPONSE)
	msg.Header.SetFlag(protocol.FLAG_JSON_BODY)
	if err := msg.SetJSONBody(cancel); err != nil {
		return nil, err
	}
	return msg, nil
}
