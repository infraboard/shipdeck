package connect

import (
	"context"
	"fmt"
	"time"

	"github.com/gorilla/websocket"
)

// 心跳处理 - 绝对心跳版本（推荐）
// 特点：
//   - 固定间隔发送心跳，逻辑简单可靠
//   - 不检查活动时间，行为可预测
//   - 便于服务端实现超时检测和负载均衡
func (c *Client) ping(ctx context.Context) {
	defer c.wg.Done()

	ticker := time.NewTicker(time.Duration(c.PingInterval) * time.Second)
	defer ticker.Stop()

	c.log.Info().Int("interval", c.PingInterval).Msg("心跳任务已启动")

	for {
		select {
		case <-ctx.Done():
			c.log.Info().Msg("心跳任务已停止（context 取消）")
			return
		case <-c.stopChan:
			c.log.Info().Msg("心跳任务已停止")
			return
		case <-ticker.C:
			if err := c.sendPing(); err != nil {
				c.log.Error().Err(err).Msg("发送心跳失败，退出心跳任务")
				return
			}
			c.log.Debug().Msg("心跳发送成功")
		}
	}
}

// 发送心跳包
func (c *Client) sendPing() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	// 检查连接状态
	if !c.isConnected || c.conn == nil {
		return fmt.Errorf("连接不可用")
	}

	// 发送 Ping 控制帧
	deadline := time.Now().Add(10 * time.Second)
	err := c.conn.WriteControl(websocket.PingMessage, []byte("ping"), deadline)
	if err != nil {
		// 发送失败时标记连接不可用
		c.isConnected = false
		return fmt.Errorf("发送 Ping 失败: %w", err)
	}

	return nil
}
