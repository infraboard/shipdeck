package agent

import (
	"context"
	"github.com/infraboard/shipdeck/server/flow/agent/protocol"
	"github.com/infraboard/shipdeck/server/flow/task"
	"runtime/debug"
	"sync"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
	"github.com/infraboard/mcube/v2/ioc/config/log"
	"github.com/rs/zerolog"
)

func NewConnection(ws *websocket.Conn, agent *Agent) *Connection {
	return &Connection{
		ws:        ws,
		Agent:     agent,
		writeMu:   sync.Mutex{},
		errorChan: make(chan error, 1),
		log:       log.Sub("agent.connection"),
	}
}

type Connection struct {
	ws        *websocket.Conn
	Agent     *Agent
	Epoch     int64
	Dump      []string
	dumpMu    sync.Mutex
	dumpDone  bool
	OnDump    func(taskIDs []string)
	writeMu   sync.Mutex
	errorChan chan error
	log       *zerolog.Logger
}

func (c *Connection) SetDump(taskIDs []string) {
	c.dumpMu.Lock()
	defer c.dumpMu.Unlock()
	c.Dump = append([]string(nil), taskIDs...)
}

func (c *Connection) GetDump() []string {
	c.dumpMu.Lock()
	defer c.dumpMu.Unlock()
	return append([]string(nil), c.Dump...)
}

// SettleDump 标记 Dump 已到达或超时视为空。返回 true 表示本次首次结算。
func (c *Connection) SettleDump() bool {
	c.dumpMu.Lock()
	defer c.dumpMu.Unlock()
	if c.dumpDone {
		return false
	}
	c.dumpDone = true
	return true
}

// 通过Agent连接 通知Agent执行任务
func (c *Connection) RunTask(requestID uuid.UUID, ins *task.Task) error {
	// 使用 Protocol 编码任务请求
	msg, err := NewTaskRunMessage(requestID, ins)
	if err != nil {
		return err
	}

	// WriteMessage 内部已加 writeMu，此处不可重复加锁（sync.Mutex 不可重入）
	return c.WriteMessage(msg)
}

// StartMessageLoop 启动消息循环，处理来自 Agent 的响应
// 返回error channel用于通知连接错误
func (c *Connection) StartMessageLoop(ctx context.Context) {
	go func() {
		defer func() {
			if r := recover(); r != nil {
				c.log.Error().Str("agent_id", c.Agent.Id).Interface("panic", r).Str("stack", string(debug.Stack())).Msg("消息循环发生panic")
			}
		}()

		for {
			select {
			case <-ctx.Done():
				c.log.Info().Str("agent_id", c.Agent.Id).Msg("消息循环上下文取消，退出")
				_ = c.Close()
				return
			default:
			}

			msgType, data, err := c.ws.ReadMessage()
			if err != nil {
				if websocket.IsCloseError(err, websocket.CloseNormalClosure, websocket.CloseGoingAway) {
					c.log.Info().Str("agent_id", c.Agent.Id).Msg("Agent 正常关闭连接")
				} else {
					c.log.Error().Str("agent_id", c.Agent.Id).Err(err).Msg("读取 Agent 消息失败")
				}
				select {
				case c.errorChan <- err:
				default:
				}
				return
			}

			switch msgType {
			case websocket.TextMessage:
				c.log.Warn().Str("agent_id", c.Agent.Id).Int("msg_type", msgType).Msg("收到文本消息，忽略")
			case websocket.BinaryMessage:
				msg, err := protocol.DecodeMessage(data)
				if err != nil {
					c.log.Error().Str("agent_id", c.Agent.Id).Err(err).Msg("解码消息失败")
					continue
				}
				go c.handleMessage(ctx, msg)
			case websocket.CloseMessage:
				c.Close()
			default:
				c.log.Error().Str("agent_id", c.Agent.Id).Int("msg_type", msgType).Msg("收到未知消息类型")
			}
		}
	}()
}

// handleMessage 处理单条消息（在独立goroutine中执行）
// 注意：业务处理错误不会影响WebSocket连接，只有真正的连接错误才会断开
func (c *Connection) handleMessage(ctx context.Context, msg *protocol.Message) {
	if msg.GetMessageType() == protocol.MSG_TYPE_DUMP {
		var dump DumpMessage
		if err := msg.GetJSONBody(&dump); err != nil {
			c.log.Error().Str("agent_id", c.Agent.Id).Err(err).Msg("解码 Dump 失败")
			return
		}
		c.SetDump(dump.TaskIDs)
		c.log.Info().Str("agent_id", c.Agent.Id).Int("dump_tasks", len(dump.TaskIDs)).Int64("epoch", c.Epoch).Msg("收到重连 Dump")
		if c.SettleDump() && c.OnDump != nil {
			ids := c.GetDump()
			go c.OnDump(ids)
		}
		return
	}

	handler := protocol.GetMessageHandler(msg.GetMessageType())
	if handler == nil {
		if c.log != nil {
			c.log.Warn().Str("agent_id", c.Agent.Id).Str("request_id", msg.GetMessageID()).Msg("未找到消息处理器")
		}
		return
	}
	c.log.Debug().Str("agent_id", c.Agent.Id).Str("request_id", msg.GetMessageID()).Str("msg_type", msg.GetMessageType().String()).Msg("收到消息")

	err := handler.HandleMessage(ctx, msg)
	if err != nil {
		c.log.Error().Str("agent_id", c.Agent.Id).Str("request_id", msg.GetMessageID()).Err(err).Msg("业务逻辑处理失败（不影响连接）")
		return
	}

	c.log.Debug().Str("agent_id", c.Agent.Id).Str("request_id", msg.GetMessageID()).Str("msg_type", msg.GetMessageType().String()).Msg("消息处理成功")
}

// GetErrorChan 获取错误通知channel
func (c *Connection) GetErrorChan() <-chan error {
	return c.errorChan
}

func (c *Connection) Close() error {
	if c == nil || c.ws == nil {
		return nil
	}
	return c.ws.Close()
}

func (c *Connection) WriteMessage(msg *protocol.Message) error {
	c.writeMu.Lock()
	defer c.writeMu.Unlock()

	c.log.Debug().Str("agent_id", c.Agent.Id).Str("request_id", msg.GetMessageID()).Str("msg_type", msg.GetMessageType().String()).Msg("发送消息")
	data, err := msg.Encode()
	if err != nil {
		return err
	}
	return c.ws.WriteMessage(websocket.BinaryMessage, data)
}

// CancelTask 向 Agent 发送任务取消指令。
func (c *Connection) CancelTask(requestID uuid.UUID, taskID, mode string, graceSec int) error {
	msg, err := NewTaskCancelMessage(requestID.String(), &TaskCancelRequestMessage{
		TaskId:   taskID,
		Mode:     mode,
		GraceSec: graceSec,
	})
	if err != nil {
		return err
	}
	return c.WriteMessage(msg)
}
