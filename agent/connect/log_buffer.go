package connect

import (
	"strings"
	"sync"
	"time"
)

const (
	// 默认缓冲区大小（字节）
	DefaultBufferSize = 4096 // 4KB
	// 默认刷新间隔
	DefaultFlushInterval = 1 * time.Second
)

// LogBuffer 日志缓冲器，用于批量发送日志
type LogBuffer struct {
	requestId string
	taskId    string
	client    *Client

	mu            sync.Mutex
	buffer        strings.Builder
	lastFlushAt   time.Time
	flushTimer    *time.Timer
	bufferSize    int
	flushInterval time.Duration

	closed bool
}

// NewLogBuffer 创建日志缓冲器
func NewLogBuffer(client *Client, requestId, taskId string) *LogBuffer {
	lb := &LogBuffer{
		requestId:     requestId,
		taskId:        taskId,
		client:        client,
		lastFlushAt:   time.Now(),
		bufferSize:    DefaultBufferSize,
		flushInterval: DefaultFlushInterval,
	}

	// 启动定时刷新
	lb.flushTimer = time.AfterFunc(lb.flushInterval, lb.autoFlush)

	return lb
}

// Write 写入日志内容
func (lb *LogBuffer) Write(content string) error {
	if content == "" {
		return nil
	}

	lb.mu.Lock()
	defer lb.mu.Unlock()

	if lb.closed {
		return nil
	}

	// 写入缓冲区
	lb.buffer.WriteString(content)

	// 记录缓冲区当前大小，便于定位日志未刷新的问题
	lb.client.log.Debug().
		Str("task_id", lb.taskId).
		Str("request_id", lb.requestId).
		Int("buffer_len", lb.buffer.Len()).
		Int("content_len", len(content)).
		Msg("日志写入缓冲区")

	// 检查是否需要立即刷新
	if lb.buffer.Len() >= lb.bufferSize {
		return lb.flushLocked()
	}

	return nil
}

// autoFlush 自动刷新（由定时器调用）
func (lb *LogBuffer) autoFlush() {
	lb.mu.Lock()
	defer lb.mu.Unlock()

	if lb.closed {
		return
	}

	// 如果有内容，则刷新
	if lb.buffer.Len() > 0 {
		_ = lb.flushLocked()
	}

	// 重置定时器
	if lb.flushTimer != nil {
		lb.flushTimer.Reset(lb.flushInterval)
	}
}

// Flush 手动刷新缓冲区
func (lb *LogBuffer) Flush() error {
	lb.mu.Lock()
	defer lb.mu.Unlock()
	return lb.flushLocked()
}

// flushLocked 刷新缓冲区（需要持有锁）
func (lb *LogBuffer) flushLocked() error {
	if lb.buffer.Len() == 0 {
		return nil
	}

	content := lb.buffer.String()
	lb.buffer.Reset()
	lb.lastFlushAt = time.Now()

	// 释放锁后再发送，避免阻塞写入
	lb.mu.Unlock()
	err := lb.client.SendTaskLog(lb.requestId, lb.taskId, content)
	lb.mu.Lock()

	if err != nil {
		lb.client.log.Error().
			Str("task_id", lb.taskId).
			Str("request_id", lb.requestId).
			Err(err).
			Msg("刷新日志缓冲区失败")
		return err
	}

	lb.client.log.Debug().
		Str("task_id", lb.taskId).
		Str("request_id", lb.requestId).
		Int("content_length", len(content)).
		Msg("成功刷新日志缓冲区")

	return nil
}

// Close 关闭缓冲器，刷新剩余内容
func (lb *LogBuffer) Close() error {
	lb.mu.Lock()
	defer lb.mu.Unlock()

	if lb.closed {
		return nil
	}

	lb.closed = true

	// 停止定时器
	if lb.flushTimer != nil {
		lb.flushTimer.Stop()
	}

	// 刷新剩余内容
	return lb.flushLocked()
}
