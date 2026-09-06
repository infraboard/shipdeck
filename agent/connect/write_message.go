package connect

import (
	"github.com/infraboard/shipdeck/server/flow/agent/protocol"
	"time"

	"github.com/gorilla/websocket"
	"github.com/infraboard/mcube/v2/exception"
)

// 处理服务器消息
// 使用单一写锁 (mu) 保护连接状态、写入与最后活动时间：
// - 保证与重连过程互斥（重连期间写入会阻塞，符合语义）
// - 保证多个 goroutine 写入序列化，避免 WebSocket 帧交错
// - 心跳的 WriteControl 也在同一把锁下，确保所有 WebSocket 写操作串行
func (c *Client) writeMessages(msg *protocol.Message) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if !c.isConnected || c.conn == nil {
		// 连接不可用时，暂时记录错误（未来可以加入重试队列）
		return exception.NewBadRequest("连接不可用，无法发送消息")
	}

	// 编码Protocol V2消息
	data, err := msg.Encode()
	if err != nil {
		return err
	}

	// 使用二进制帧发送
	err = c.conn.WriteMessage(websocket.BinaryMessage, data)
	if err == nil {
		// 在持有写锁时直接更新最后活动时间（发送成功时）
		c.lastActivityTime = time.Now()
	}
	return err
}
