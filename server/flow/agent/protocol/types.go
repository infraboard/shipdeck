package protocol

import "context"

type MessageType uint8

const (
	// 心跳消息
	MSG_TYPE_HEARTBEAT MessageType = 0x00
	// 认证消息
	MSG_TYPE_AUTH MessageType = 0x01
	// 握手消息
	MSG_TYPE_HANDSHAKE MessageType = 0x02
	// 任务运行消息
	MSG_TYPE_TASK_RUN MessageType = 0x10
	// 任务确认消息
	MSG_TYPE_TASK_CONFIRM MessageType = 0x11
	// 任务结果消息
	MSG_TYPE_TASK_RESULT MessageType = 0x12
	// 任务取消消息
	MSG_TYPE_TASK_CANCEL_REQUEST MessageType = 0x13
	// 任务取消响应消息
	MSG_TYPE_TASK_CANCEL_RESPONSE MessageType = 0x14

	// 任务状态消息
	MSG_TYPE_TASK_STATUS MessageType = 0x14
	// 任务日志消息
	MSG_TYPE_TASK_LOG MessageType = 0x30
	// 代理指标消息
	MSG_TYPE_AGENT_METRIC MessageType = 0x31
	// 任务日志上传结束（Agent 冲刷完日志后发送，Server 写入 log_upload_done_at）
	MSG_TYPE_TASK_LOG_EOF MessageType = 0x32
	// 重连 Dump：当前进程仍在执行的 task_id
	MSG_TYPE_DUMP MessageType = 0x33
	// 运维 Echo：写出成功即 Dispatch ACK
	MSG_TYPE_ECHO MessageType = 0x34
	// Agent Drain：拒新 TASK_RUN，TERM 在途后断开
	MSG_TYPE_DRAIN MessageType = 0x35
	// Pipeline SharedDir GC：删除 shared/<pipeline_task_id>
	MSG_TYPE_WORKSPACE_GC MessageType = 0x36
	// Agent Build Cache prune：删除 cache/ns/<namespace>/…
	MSG_TYPE_CACHE_PRUNE MessageType = 0x37

	// 配置更新消息
	MSG_TYPE_CONFIG_UPDATE MessageType = 0x60
	// 代理信息消息
	MSG_TYPE_AGENT_INFO MessageType = 0x61
)

func (t MessageType) String() string {
	switch t {
	case MSG_TYPE_HEARTBEAT:
		return "heartbeat"
	case MSG_TYPE_AUTH:
		return "auth"
	case MSG_TYPE_HANDSHAKE:
		return "handshake"
	case MSG_TYPE_TASK_RUN:
		return "task_run"
	case MSG_TYPE_TASK_CONFIRM:
		return "task_confirm"
	case MSG_TYPE_TASK_RESULT:
		return "task_result"
	case MSG_TYPE_TASK_CANCEL_REQUEST:
		return "task_cancel"
	case MSG_TYPE_TASK_STATUS:
		return "task_status"
	case MSG_TYPE_TASK_LOG:
		return "task_log"
	case MSG_TYPE_AGENT_METRIC:
		return "agent_metric"
	case MSG_TYPE_TASK_LOG_EOF:
		return "task_log_eof"
	case MSG_TYPE_DUMP:
		return "dump"
	case MSG_TYPE_ECHO:
		return "echo"
	case MSG_TYPE_DRAIN:
		return "drain"
	case MSG_TYPE_WORKSPACE_GC:
		return "workspace_gc"
	case MSG_TYPE_CACHE_PRUNE:
		return "cache_prune"
	case MSG_TYPE_CONFIG_UPDATE:
		return "config_update"
	case MSG_TYPE_AGENT_INFO:
		return "agent_info"
	default:
		return "unknown"
	}
}

// 消息处理器
type MessageHandler interface {
	HandleMessage(ctx context.Context, msg *Message) error
}

func IsValidMessageType(t MessageType) bool {
	switch t {
	case MSG_TYPE_HEARTBEAT, MSG_TYPE_AUTH, MSG_TYPE_HANDSHAKE,
		MSG_TYPE_TASK_RUN, MSG_TYPE_TASK_RESULT, MSG_TYPE_TASK_CONFIRM,
		MSG_TYPE_TASK_CANCEL_REQUEST, MSG_TYPE_TASK_STATUS,
		MSG_TYPE_TASK_LOG, MSG_TYPE_AGENT_METRIC, MSG_TYPE_TASK_LOG_EOF, MSG_TYPE_DUMP,
		MSG_TYPE_ECHO, MSG_TYPE_DRAIN, MSG_TYPE_WORKSPACE_GC, MSG_TYPE_CACHE_PRUNE,
		MSG_TYPE_CONFIG_UPDATE, MSG_TYPE_AGENT_INFO:
		return true
	default:
		return false
	}
}

type Flag uint16

const (
	FLAG_COMPRESSED  Flag = 0x0001
	FLAG_NEED_ACK    Flag = 0x0002
	FLAG_IS_ACK      Flag = 0x0004
	FLAG_CHUNKED     Flag = 0x0008
	FLAG_LAST_CHUNK  Flag = 0x0010
	FLAG_ERROR       Flag = 0x0020
	FLAG_JSON_BODY   Flag = 0x0040
	FLAG_BINARY_BODY Flag = 0x0080
)
