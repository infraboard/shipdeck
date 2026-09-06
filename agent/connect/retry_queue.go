package connect

import (
	"github.com/infraboard/shipdeck/server/flow/agent/protocol"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// RetryMessage 待重发的消息
type RetryMessage struct {
	Message   *protocol.Message `json:"message"`
	RetryAt   time.Time         `json:"retry_at"`   // 下次重试时间
	Attempt   int               `json:"attempt"`    // 已重试次数
	CreatedAt time.Time         `json:"created_at"` // 创建时间
	ID        string            `json:"id"`         // 消息唯一ID
	Status    string            `json:"status"`     // 消息状态: pending, processing, completed
}

// RetryQueue 消息重发队列（混合存储：内存+磁盘）
type RetryQueue struct {
	mu sync.Mutex

	// 内存队列（快速访问）
	memoryQueue []*RetryMessage

	// 磁盘队列目录（溢出存储）
	diskDir string

	// 正在处理标志（防止并发处理）
	processing bool

	// 磁盘加载 ticker（后台持续从磁盘加载消息）
	diskLoadTicker *time.Ticker
	diskLoadDone   chan struct{}

	// 统计信息
	stats struct {
		TotalEnqueued int64 // 总入队数
		TotalDequeued int64 // 总出队数
		TotalDropped  int64 // 总丢弃数（超过重试次数）
		TotalSpilled  int64 // 总溢出到磁盘数
		TotalRejected int64 // 总拒绝数（磁盘队列满）
		CurrentMemory int   // 当前内存队列大小
		CurrentDisk   int   // 当前磁盘队列大小
	}

	client *Client
}

// NewRetryQueue 创建重试队列
func NewRetryQueue(client *Client, diskDir string) (*RetryQueue, error) {
	// 创建磁盘队列目录
	if err := os.MkdirAll(diskDir, 0755); err != nil {
		return nil, fmt.Errorf("创建磁盘队列目录失败: %w", err)
	}

	rq := &RetryQueue{
		memoryQueue: make([]*RetryMessage, 0, client.RetryQueueMemorySize),
		diskDir:     diskDir,
		client:      client,
	}

	// 启动时加载磁盘中未完成的消息
	if err := rq.loadFromDisk(); err != nil {
		client.log.Warn().Err(err).Msg("加载磁盘队列失败")
	}

	// 启动后台 goroutine 持续加载磁盘消息
	rq.diskLoadTicker = time.NewTicker(client.GetRetryQueueLoadInterval())
	rq.diskLoadDone = make(chan struct{})
	go rq.backgroundDiskLoader()

	// 清理过期的磁盘文件
	go rq.cleanupExpiredDiskFiles()

	return rq, nil
}

// Enqueue 将消息加入重试队列
func (rq *RetryQueue) Enqueue(msg *protocol.Message) error {
	rq.mu.Lock()
	defer rq.mu.Unlock()

	// 从消息头提取 request_id 用于标识
	msgID := msg.Header.GetMessageID()

	retryMsg := &RetryMessage{
		Message:   msg,
		RetryAt:   time.Now().Add(5 * time.Second), // 5秒后首次重试
		Attempt:   0,
		CreatedAt: time.Now(),
		ID:        fmt.Sprintf("%d-%s", time.Now().UnixNano(), msgID),
		Status:    "pending",
	}

	// 检查内存队列是否已满
	if len(rq.memoryQueue) >= rq.client.RetryQueueMemorySize {
		// 检查磁盘队列是否已满
		if rq.stats.CurrentDisk >= rq.client.RetryQueueDiskSize {
			rq.client.log.Error().
				Int("memory_size", len(rq.memoryQueue)).
				Int("disk_size", rq.stats.CurrentDisk).
				Int("max_disk_size", rq.client.RetryQueueDiskSize).
				Msg("重试队列已满（内存+磁盘），消息被拒绝")
			rq.stats.TotalRejected++
			return fmt.Errorf("重试队列已满，无法加入新消息")
		}

		// 溢出到磁盘
		if err := rq.spillToDisk(retryMsg); err != nil {
			rq.client.log.Error().Err(err).Msg("消息溢出到磁盘失败")
			return err
		}
		rq.stats.TotalSpilled++
		rq.stats.CurrentDisk++
	} else {
		// 加入内存队列
		rq.memoryQueue = append(rq.memoryQueue, retryMsg)
		rq.stats.CurrentMemory = len(rq.memoryQueue)
	}

	rq.stats.TotalEnqueued++
	rq.client.log.Debug().
		Str("msg_id", retryMsg.ID).
		Int("memory_size", rq.stats.CurrentMemory).
		Int("disk_size", rq.stats.CurrentDisk).
		Msg("消息已加入重试队列")

	return nil
}

// ProcessRetries 处理重试（连接恢复后调用）
func (rq *RetryQueue) ProcessRetries() {
	rq.mu.Lock()
	// 防止并发处理
	if rq.processing {
		rq.mu.Unlock()
		rq.client.log.Debug().Msg("重试队列正在处理中，跳过本次调用")
		return
	}
	rq.processing = true
	defer func() {
		rq.mu.Lock()
		rq.processing = false
		rq.mu.Unlock()
	}()
	rq.mu.Unlock()

	rq.mu.Lock()
	defer rq.mu.Unlock()

	now := time.Now()
	processed := 0
	dropped := 0

	// 处理内存队列
	remaining := make([]*RetryMessage, 0, len(rq.memoryQueue))
	for _, retryMsg := range rq.memoryQueue {
		// 检查是否到达重试时间
		if retryMsg.RetryAt.After(now) {
			remaining = append(remaining, retryMsg)
			continue
		}

		// 检查是否超过最大重试次数
		if retryMsg.Attempt >= rq.client.RetryQueueMaxRetries {
			rq.client.log.Warn().
				Str("msg_id", retryMsg.ID).
				Int("attempts", retryMsg.Attempt).
				Msg("消息超过最大重试次数，已丢弃")
			dropped++
			rq.stats.TotalDropped++
			// 删除对应的磁盘文件（如果存在）
			rq.cleanupDiskFile(retryMsg.ID)
			continue
		}

		// 标记为处理中并更新磁盘文件（如果在磁盘上）
		retryMsg.Status = "processing"
		rq.updateDiskFile(retryMsg)

		// 尝试重发（不持有锁，避免阻塞）
		rq.mu.Unlock()
		err := rq.retrySend(retryMsg)
		rq.mu.Lock()

		if err != nil {
			// 重发失败，增加重试次数并延迟
			retryMsg.Attempt++
			retryMsg.RetryAt = now.Add(time.Duration(retryMsg.Attempt*retryMsg.Attempt) * 10 * time.Second) // 指数退避
			retryMsg.Status = "pending"
			remaining = append(remaining, retryMsg)
			rq.updateDiskFile(retryMsg) // 更新状态到磁盘
			rq.client.log.Warn().
				Str("msg_id", retryMsg.ID).
				Int("attempt", retryMsg.Attempt).
				Err(err).
				Msg("消息重发失败，稍后重试")
		} else {
			// 重发成功，标记为完成并删除磁盘文件
			retryMsg.Status = "completed"
			rq.cleanupDiskFile(retryMsg.ID)
			processed++
			rq.stats.TotalDequeued++
			rq.client.log.Info().
				Str("msg_id", retryMsg.ID).
				Int("attempt", retryMsg.Attempt).
				Msg("消息重发成功")
		}
	}

	rq.memoryQueue = remaining
	rq.stats.CurrentMemory = len(rq.memoryQueue)

	// 从磁盘加载消息到内存（如果内存有空间）
	if len(rq.memoryQueue) < rq.client.RetryQueueMemorySize {
		loaded := rq.loadBatchFromDisk(rq.client.RetryQueueMemorySize - len(rq.memoryQueue))
		if loaded > 0 {
			rq.client.log.Info().Int("loaded", loaded).Msg("从磁盘加载消息到内存队列")
		}
	}

	if processed > 0 || dropped > 0 {
		rq.client.log.Info().
			Int("processed", processed).
			Int("dropped", dropped).
			Int("remaining_memory", len(rq.memoryQueue)).
			Int("remaining_disk", rq.stats.CurrentDisk).
			Msg("重试队列处理完成")
	}
}

// retrySend 实际执行重发（内部方法，不加锁）
func (rq *RetryQueue) retrySend(retryMsg *RetryMessage) error {
	// 使用 writeMessages 发送（会处理连接检查和编码）
	return rq.client.writeMessages(retryMsg.Message)
}

// spillToDisk 将消息溢出到磁盘
func (rq *RetryQueue) spillToDisk(retryMsg *RetryMessage) error {
	filename := filepath.Join(rq.diskDir, fmt.Sprintf("%s.json", retryMsg.ID))

	data, err := json.Marshal(retryMsg)
	if err != nil {
		return fmt.Errorf("序列化消息失败: %w", err)
	}

	if err := os.WriteFile(filename, data, 0644); err != nil {
		return fmt.Errorf("写入磁盘文件失败: %w", err)
	}

	return nil
}

// loadFromDisk 从磁盘加载所有消息（启动时）
func (rq *RetryQueue) loadFromDisk() error {
	files, err := os.ReadDir(rq.diskDir)
	if err != nil {
		return err
	}

	loaded := 0
	for _, file := range files {
		if file.IsDir() || filepath.Ext(file.Name()) != ".json" {
			continue
		}

		filename := filepath.Join(rq.diskDir, file.Name())
		data, err := os.ReadFile(filename)
		if err != nil {
			rq.client.log.Warn().Err(err).Str("file", filename).Msg("读取磁盘队列文件失败")
			continue
		}

		var retryMsg RetryMessage
		if err := json.Unmarshal(data, &retryMsg); err != nil {
			rq.client.log.Warn().Err(err).Str("file", filename).Msg("解析磁盘队列文件失败")
			continue
		}

		// 检查是否过期
		if time.Since(retryMsg.CreatedAt) > rq.client.GetRetryQueueDiskTTL() {
			os.Remove(filename)
			continue
		}

		// 跳过已完成或正在处理的消息
		if retryMsg.Status == "completed" || retryMsg.Status == "processing" {
			continue
		}

		// 加入内存队列（如果有空间），但保留磁盘文件直到处理完成
		if len(rq.memoryQueue) < rq.client.RetryQueueMemorySize {
			retryMsg.Status = "processing"
			rq.memoryQueue = append(rq.memoryQueue, &retryMsg)
			// 更新磁盘文件状态，而不是删除
			rq.updateDiskFileSync(&retryMsg, filename)
			loaded++
		}
	}

	if loaded > 0 {
		rq.client.log.Info().Int("count", loaded).Msg("从磁盘恢复消息到内存队列")
	}

	rq.stats.CurrentMemory = len(rq.memoryQueue)
	rq.updateDiskCount()

	return nil
}

// loadBatchFromDisk 从磁盘批量加载消息到内存
func (rq *RetryQueue) loadBatchFromDisk(maxCount int) int {
	files, err := os.ReadDir(rq.diskDir)
	if err != nil {
		return 0
	}

	loaded := 0
	for _, file := range files {
		if loaded >= maxCount {
			break
		}

		if file.IsDir() || filepath.Ext(file.Name()) != ".json" {
			continue
		}

		filename := filepath.Join(rq.diskDir, file.Name())
		data, err := os.ReadFile(filename)
		if err != nil {
			continue
		}

		var retryMsg RetryMessage
		if err := json.Unmarshal(data, &retryMsg); err != nil {
			continue
		}

		// 检查是否过期
		if time.Since(retryMsg.CreatedAt) > rq.client.GetRetryQueueDiskTTL() {
			os.Remove(filename)
			continue
		}

		// 跳过已完成或正在处理的消息
		if retryMsg.Status == "completed" || retryMsg.Status == "processing" {
			continue
		}

		// 标记为处理中并更新磁盘文件
		retryMsg.Status = "processing"
		rq.memoryQueue = append(rq.memoryQueue, &retryMsg)
		if len(rq.memoryQueue) < rq.client.RetryQueueMemorySize {
			rq.updateDiskFileSync(&retryMsg, filename)
			loaded++
		}
	}

	rq.updateDiskCount()
	return loaded
}

// cleanupExpiredDiskFiles 定期清理过期的磁盘文件
func (rq *RetryQueue) cleanupExpiredDiskFiles() {
	ticker := time.NewTicker(rq.client.GetRetryQueueCleanupInterval())
	defer ticker.Stop()

	for range ticker.C {
		files, err := os.ReadDir(rq.diskDir)
		if err != nil {
			continue
		}

		cleaned := 0
		for _, file := range files {
			if file.IsDir() || filepath.Ext(file.Name()) != ".json" {
				continue
			}

			info, err := file.Info()
			if err != nil {
				continue
			}

			if time.Since(info.ModTime()) > rq.client.GetRetryQueueDiskTTL() {
				filename := filepath.Join(rq.diskDir, file.Name())
				if err := os.Remove(filename); err == nil {
					cleaned++
				}
			}
		}

		if cleaned > 0 {
			rq.client.log.Info().Int("count", cleaned).Msg("清理过期的磁盘队列文件")
			rq.mu.Lock()
			rq.updateDiskCount()
			rq.mu.Unlock()
		}
	}
}

// updateDiskCount 更新磁盘队列计数
func (rq *RetryQueue) updateDiskCount() {
	files, err := os.ReadDir(rq.diskDir)
	if err != nil {
		return
	}

	count := 0
	for _, file := range files {
		if !file.IsDir() && filepath.Ext(file.Name()) == ".json" {
			count++
		}
	}
	rq.stats.CurrentDisk = count
}

// cleanupDiskFile 删除磁盘文件（消息完成或丢弃后）
func (rq *RetryQueue) cleanupDiskFile(msgID string) {
	filename := filepath.Join(rq.diskDir, fmt.Sprintf("%s.json", msgID))
	if err := os.Remove(filename); err != nil && !os.IsNotExist(err) {
		rq.client.log.Warn().Err(err).Str("msg_id", msgID).Msg("删除磁盘文件失败")
	}
}

// updateDiskFile 更新磁盘文件状态（如果文件存在）
func (rq *RetryQueue) updateDiskFile(retryMsg *RetryMessage) {
	filename := filepath.Join(rq.diskDir, fmt.Sprintf("%s.json", retryMsg.ID))
	// 检查文件是否存在
	if _, err := os.Stat(filename); os.IsNotExist(err) {
		return
	}
	rq.updateDiskFileSync(retryMsg, filename)
}

// updateDiskFileSync 同步更新磁盘文件
func (rq *RetryQueue) updateDiskFileSync(retryMsg *RetryMessage, filename string) {
	data, err := json.Marshal(retryMsg)
	if err != nil {
		return
	}
	if err := os.WriteFile(filename, data, 0644); err != nil {
		rq.client.log.Warn().Err(err).Str("file", filename).Msg("更新磁盘文件失败")
	}
}

// backgroundDiskLoader 后台持续加载磁盘消息到内存（避免磁盘队列积压）
func (rq *RetryQueue) backgroundDiskLoader() {
	rq.diskLoadTicker = time.NewTicker(rq.client.GetRetryQueueLoadInterval())
	defer rq.diskLoadTicker.Stop()

	for {
		select {
		case <-rq.diskLoadDone:
			return
		case <-rq.diskLoadTicker.C:
			rq.mu.Lock()
			currentMemorySize := len(rq.memoryQueue)
			rq.mu.Unlock()

			// 只有内存队列有空间才加载
			if currentMemorySize >= rq.client.RetryQueueMemorySize {
				continue
			}

			// 计算本次可以加载的消息数
			canLoadCount := rq.client.RetryQueueMemorySize - currentMemorySize
			if canLoadCount > rq.client.RetryQueueBatchLoadSize {
				canLoadCount = rq.client.RetryQueueBatchLoadSize
			}

			loaded := rq.loadBatchFromDisk(canLoadCount)

			// 如果磁盘队列很大且持续在加载，说明有积压，需要告警
			rq.mu.Lock()
			updatedDiskSize := rq.stats.CurrentDisk
			if updatedDiskSize > rq.client.RetryQueueWarningThreshold {
				rq.client.log.Warn().
					Int("disk_queue_size", updatedDiskSize).
					Int("memory_queue_size", len(rq.memoryQueue)).
					Int("loaded_batch", loaded).
					Msg("磁盘队列积压过多，请检查连接或发送性能")
			}
			rq.mu.Unlock()
		}
	}
}

// Close 关闭重试队列（停止后台 goroutine）
func (rq *RetryQueue) Close() error {
	if rq.diskLoadTicker != nil {
		close(rq.diskLoadDone)
	}
	return nil
}

// GetStats 获取统计信息
func (rq *RetryQueue) GetStats() map[string]any {
	rq.mu.Lock()
	defer rq.mu.Unlock()

	return map[string]any{
		"total_enqueued":   rq.stats.TotalEnqueued,
		"total_dequeued":   rq.stats.TotalDequeued,
		"total_dropped":    rq.stats.TotalDropped,
		"total_spilled":    rq.stats.TotalSpilled,
		"total_rejected":   rq.stats.TotalRejected,
		"current_memory":   rq.stats.CurrentMemory,
		"current_disk":     rq.stats.CurrentDisk,
		"memory_capacity":  rq.client.RetryQueueMemorySize,
		"disk_capacity":    rq.client.RetryQueueDiskSize,
		"disk_usage_ratio": float64(rq.stats.CurrentDisk) / float64(rq.client.RetryQueueDiskSize),
	}
}
