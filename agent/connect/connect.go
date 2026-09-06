package connect

import (
	"context"
	"github.com/infraboard/shipdeck/agent/script"
	"github.com/infraboard/shipdeck/server/flow/agent"
	"github.com/infraboard/shipdeck/server/flow/agent/protocol"
	"fmt"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gorilla/websocket"
	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/application"
	"github.com/infraboard/mcube/v2/ioc/config/http"
	"github.com/infraboard/mcube/v2/ioc/config/log"
	"github.com/infraboard/mcube/v2/ioc/config/validator"
	"github.com/rs/zerolog"
	"resty.dev/v3"
)

func init() {
	ioc.Config().Registry(&Client{
		ServerAddress:              "ws://127.0.0.1:8080",
		PingInterval:               60,
		HandshakeTimeoutSecond:     5,
		RetryQueueDir:              "data/retry-queue",
		RetryQueueMemorySize:       1000,
		RetryQueueDiskSize:         10000,
		RetryQueueMaxRetries:       3,
		RetryQueueDiskTTL:          "24h",
		RetryQueueWarningThreshold: 5000,
		RetryQueueLoadInterval:     "500ms",
		RetryQueueBatchLoadSize:    100,
		RetryQueueCleanupInterval:  "1h",
		logSequences:               map[string]*int64{},
		logBuffers:                 map[string]*LogBuffer{},
	})
}

// 并发模型说明：
// - mu: 统一互斥锁，保护连接状态、WebSocket 写入与最后活动时间。
//   - 重连/关闭/发送/心跳都通过该锁序列化，避免在连接切换期间写入；
//   - 所有 WebSocket 写操作必须在 mu 写锁下执行；
//   - 最后活动时间的读取用 RLock，更新在持有写锁时直接写入。
//
// - 其他细粒度锁（logSequenceMu/logBuffersMu）分别用于独立的任务日志序列与缓冲管理，避免跨职责的大锁竞争。
type Client struct {
	ioc.ObjectImpl
	log    *zerolog.Logger
	client *resty.Client

	// ServerAddress 服务器地址
	ServerAddress string `json:"server_address" yaml:"server_address" toml:"server_address" env:"SERVER_ADDRESS" validate:"required,url"`
	// AgentId Agent唯一标识
	AgentId string `json:"agent_id" yaml:"agent_id" toml:"agent_id" env:"AGENT_ID" validate:"required"`
	// AgentKey Agent密钥
	AgentKey string `json:"agent_key" yaml:"agent_key" toml:"agent_key" env:"AGENT_KEY" validate:"required"`
	// EncPrivateKeyFile 应用层加密私钥 PEM（与控制台 API Key MLE 配对）；空则不解密密封入参
	EncPrivateKeyFile string `json:"enc_private_key_file" yaml:"enc_private_key_file" toml:"enc_private_key_file" env:"ENC_PRIVATE_KEY_FILE"`
	// EncKid 可选：期望的 kid，不匹配则拒绝任务
	EncKid string `json:"enc_kid" yaml:"enc_kid" toml:"enc_kid" env:"ENC_KID"`
	// PingInterval 心跳间隔时间, 默认60秒
	PingInterval int `json:"ping_interval" yaml:"ping_interval" toml:"ping_interval" env:"PING_INTERVAL" validate:"required"`
	// 握手超时时间, 默认5秒
	HandshakeTimeoutSecond int `json:"handshake_timeout_second" yaml:"handshake_timeout_second" toml:"handshake_timeout_second" env:"HANDSHAKE_TIMEOUT_SECOND" validate:"required"`

	// 消息重试队列配置
	// 重试队列存储目录，默认 data/retry-queue
	RetryQueueDir string `json:"retry_queue_dir" yaml:"retry_queue_dir" toml:"retry_queue_dir" env:"RETRY_QUEUE_DIR"`
	// 内存队列最大容量，默认1000
	RetryQueueMemorySize int `json:"retry_queue_memory_size" yaml:"retry_queue_memory_size" toml:"retry_queue_memory_size" env:"RETRY_QUEUE_MEMORY_SIZE"`
	// 磁盘队列最大文件数，默认10000
	RetryQueueDiskSize int `json:"retry_queue_disk_size" yaml:"retry_queue_disk_size" toml:"retry_queue_disk_size" env:"RETRY_QUEUE_DISK_SIZE"`
	// 单条消息最大重试次数，默认3
	RetryQueueMaxRetries int `json:"retry_queue_max_retries" yaml:"retry_queue_max_retries" toml:"retry_queue_max_retries" env:"RETRY_QUEUE_MAX_RETRIES"`
	// 磁盘文件保留时间，默认24小时
	RetryQueueDiskTTL string `json:"retry_queue_disk_ttl" yaml:"retry_queue_disk_ttl" toml:"retry_queue_disk_ttl" env:"RETRY_QUEUE_DISK_TTL"`
	// 磁盘队列告警阈值，默认5000
	RetryQueueWarningThreshold int `json:"retry_queue_warning_threshold" yaml:"retry_queue_warning_threshold" toml:"retry_queue_warning_threshold" env:"RETRY_QUEUE_WARNING_THRESHOLD"`
	// 后台加载间隔，默认500ms
	RetryQueueLoadInterval string `json:"retry_queue_load_interval" yaml:"retry_queue_load_interval" toml:"retry_queue_load_interval" env:"RETRY_QUEUE_LOAD_INTERVAL"`
	// 单次加载最大消息数，默认100
	RetryQueueBatchLoadSize int `json:"retry_queue_batch_load_size" yaml:"retry_queue_batch_load_size" toml:"retry_queue_batch_load_size" env:"RETRY_QUEUE_BATCH_LOAD_SIZE"`
	// 过期文件清理间隔，默认1小时
	RetryQueueCleanupInterval string `json:"retry_queue_cleanup_interval" yaml:"retry_queue_cleanup_interval" toml:"retry_queue_cleanup_interval" env:"RETRY_QUEUE_CLEANUP_INTERVAL"`
	// DrainTimeoutSec SIGTERM / drain 帧冲刷在途任务的秒数，默认 60
	DrainTimeoutSec int `json:"drain_timeout_sec" yaml:"drain_timeout_sec" toml:"drain_timeout_sec" env:"AGENT_DRAIN_TIMEOUT_SEC"`
	// 解析后的时间配置（内部使用）
	retryQueueDiskTTLParsed         time.Duration
	retryQueueLoadIntervalParsed    time.Duration
	retryQueueCleanupIntervalParsed time.Duration

	// 重连相关字段
	mu            sync.RWMutex
	conn          *websocket.Conn
	isConnected   bool
	reconnectChan chan struct{}
	stopChan      chan struct{}
	wg            sync.WaitGroup

	// 最后活动时间（用于智能心跳）
	// 由 mu 统一保护：读取用 RLock，写入在持有写锁期间直接更新
	lastActivityTime time.Time

	// 日志序列号计数器（每个任务的日志序列号）
	logSequenceMu sync.Mutex
	logSequences  map[string]*int64 // taskId -> sequence

	// 日志缓冲器（每个任务的日志缓冲）
	// 仅管理缓冲的创建/关闭/刷新，避免与连接状态锁耦合
	logBuffersMu sync.Mutex
	logBuffers   map[string]*LogBuffer // taskId -> log buffer

	// 消息重试队列（连接失败时自动重发）
	retryQueue *RetryQueue
	executing  sync.Map // task_id -> runner name
	draining   atomic.Bool
	closeOnce  sync.Once
}

func (c *Client) Name() string {
	return APP_NAME
}

// 关闭客户端
func (c *Client) Close(ctx context.Context) {
	c.log.Info().Msg("关闭Agent客户端")
	c.drainInflight(ctx)

	c.closeOnce.Do(func() {
		close(c.stopChan)
	})

	// 清理连接
	c.cleanupConnection()

	// 使用带超时的 Wait
	done := make(chan struct{})
	go func() {
		c.wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		c.log.Info().Msg("Agent客户端已关闭")
		return
	case <-ctx.Done():
		c.log.Warn().Msg("Agent客户端关闭超时，强制退出")
		return
	case <-time.After(30 * time.Second): // 设置最大等待时间
		c.log.Warn().Msg("Agent客户端关闭超时")
		return
	}
}

func (c *Client) Init() error {
	c.log = log.Sub(c.Name())

	if err := validator.Validate(c); err != nil {
		return exception.NewBadRequest("agent client 配置验证失败: %s", err)
	}

	// 解析时间配置参数
	if err := c.parseTimeDurations(); err != nil {
		return err
	}

	// 初始化消息重试队列
	var retryQueueDir string
	if c.RetryQueueDir != "" {
		retryQueueDir = c.RetryQueueDir
	} else {
		retryQueueDir = "data/retry-queue"
	}

	// 创建目录如果不存在
	if err := os.MkdirAll(retryQueueDir, 0755); err != nil {
		c.log.Warn().Err(err).Str("dir", retryQueueDir).Msg("创建重试队列目录失败")
	}

	retryQueue, err := NewRetryQueue(c, retryQueueDir)
	if err != nil {
		c.log.Warn().Err(err).Msg("初始化重试队列失败，消息重发功能将不可用")
	} else {
		c.retryQueue = retryQueue
		c.log.Info().Str("dir", retryQueueDir).Msg("消息重试队列已初始化")
	}

	// 验证必要配置
	c.log.Info().Msg("初始化Agent客户端配置, Address: " + c.ServerAddress + ", AgentId: " + c.AgentId)

	c.client = resty.New().
		SetDebug(application.Get().Debug).
		SetBaseURL(c.ServerAddress).AddRequestMiddleware(func(client *resty.Client, r *resty.Request) error {
		return nil
	}).AddResponseMiddleware(func(c *resty.Client, r *resty.Response) error {
		if r.StatusCode()/100 != 2 {
			return exception.NewApiExceptionFromString(r.String())
		}
		return nil
	})

	// 初始化重连相关通道
	c.reconnectChan = make(chan struct{}, 1)
	c.stopChan = make(chan struct{})

	c.log.Info().Msg("启动前收尸残留进程/容器")
	script.ReapOnStart()

	return c.Connect()
}

// Agent注册
// /ws/devops-server/v1/agents
func (c *Client) Connect() error {
	c.log.Info().Msg("启动Agent注册和连接管理")

	// 启动连接管理器
	c.wg.Add(1)
	go c.connectionManager()

	// 触发首次连接
	c.triggerReconnect()
	return nil
}

// 连接管理器，负责重连逻辑
func (c *Client) connectionManager() {
	defer c.wg.Done()

	reconnectDelay := time.Second
	var reconnectTimer *time.Timer

	for {
		select {
		case <-c.stopChan:
			c.log.Info().Msg("连接管理器停止")
			if reconnectTimer != nil {
				reconnectTimer.Stop()
			}
			return
		case <-c.reconnectChan:
			// 如果有定时器，先停止
			if reconnectTimer != nil {
				reconnectTimer.Stop()
			}

			// 使用定时器实现延迟重连
			reconnectTimer = time.NewTimer(reconnectDelay)

			select {
			case <-c.stopChan:
				if reconnectTimer != nil {
					reconnectTimer.Stop()
				}
				return
			case <-reconnectTimer.C:
				// 继续执行连接逻辑
			}

			c.log.Info().Msgf("尝试建立WebSocket连接, 延迟: %v", reconnectDelay)

			if err := c.connect(); err != nil {
				c.log.Error().Msgf("WebSocket连接失败: %s", err)

				// 连接失败，增加重连延迟（指数退避，最大1分钟）
				reconnectDelay = c.nextReconnectDelay(reconnectDelay)
				c.log.Info().Msgf("下次重连延迟: %v", reconnectDelay)

				// 触发重连
				c.triggerReconnect()
				continue
			}

			// 连接成功，重置重连延迟
			reconnectDelay = time.Second
			c.log.Info().Msg("WebSocket连接建立成功")

			// 启动消息处理
			ctx, cancel := context.WithCancel(context.Background())

			// 启动心跳和消息处理
			c.wg.Add(3)
			go c.ping(ctx)
			go c.handleMessages(ctx)
			go c.metricReporter(ctx) // 启动指标上报

			// 等待连接断开
			c.waitForDisconnection()
			cancel()

			// 清理连接
			c.cleanupConnection()

			c.log.Info().Msg("连接断开，准备重连")
			c.triggerReconnect()
		}
	}
}

// 建立WebSocket连接
func (c *Client) connect() error {
	// 构建WebSocket URL（需与 server app.name 一致：devops-server）
	// 服务端注册路径见 server/flow/agent/api/registry_api.go
	wsURL := fmt.Sprintf("%s/ws/devops-server/v1/agents", c.ServerAddress)
	c.log.Info().Msgf("开始建立WebSocket连接,URL: %s", wsURL)

	// 构建请求头
	header, err := c.buildAgentRegistryRequest()
	if err != nil {
		return err
	}

	dialer := &websocket.Dialer{
		HandshakeTimeout:  time.Duration(c.HandshakeTimeoutSecond) * time.Second,
		ReadBufferSize:    65536, // 64KB
		WriteBufferSize:   65536, // 64KB
		EnableCompression: true,  // 启用压缩
	}

	// 建立WebSocket连接
	conn, resp, err := dialer.Dial(wsURL, header)
	if err != nil {
		if resp != nil {
			return fmt.Errorf("WebSocket连接失败: %s, 响应: %s, Headers: %v", err.Error(), resp.Status, resp.Header)
		}
		return fmt.Errorf("WebSocket连接失败: %w", err)
	}

	c.mu.Lock()
	c.conn = conn
	c.isConnected = true
	c.mu.Unlock()

	c.log.Info().Msg("✅ WebSocket 连接已建立")

	c.afterConnected()

	conn.SetCloseHandler(func(code int, text string) error {
		c.log.Info().Msgf("连接关闭: %d - %s", code, text)
		c.mu.Lock()
		c.isConnected = false
		c.mu.Unlock()
		return nil
	})

	// 设置Pong处理器
	conn.SetPongHandler(func(data string) error {
		c.log.Debug().Msgf("收到Pong: %s", data)
		return nil
	})

	return nil
}

// 触发重连
func (c *Client) triggerReconnect() {
	select {
	case c.reconnectChan <- struct{}{}:
		// 成功触发重连
	default:
		// 已经有待处理的重连请求
	}
}

// 计算下一次重连延迟（指数退避，最大1分钟）
func (c *Client) nextReconnectDelay(currentDelay time.Duration) time.Duration {
	maxDelay := time.Minute
	newDelay := currentDelay * 2
	if newDelay > maxDelay {
		return maxDelay
	}
	return newDelay
}

// 等待连接断开
func (c *Client) waitForDisconnection() {
	// 创建一个定时器检查连接状态
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			c.mu.RLock()
			connected := c.isConnected
			c.mu.RUnlock()

			if !connected {
				return
			}
		case <-c.stopChan:
			return
		}
	}
}

// 构建 WebSocket 连接请求头
func (c *Client) buildAgentRegistryRequest() (map[string][]string, error) {
	hostname, _ := os.Hostname()
	header := make(map[string][]string)

	// 基本信息
	header[agent.HEADER_AGENT_ID] = []string{c.AgentId}
	header[agent.HEADER_AGENT_HOSTNAME] = []string{hostname}
	header[agent.HEADER_AGENT_ADDRESS] = []string{http.Get().Addr()}

	// Agent 版本信息
	header[agent.HEADER_AGENT_GIT_TAG] = []string{application.GIT_TAG}
	header[agent.HEADER_AGENT_GIT_BRANCH] = []string{application.GIT_BRANCH}
	header[agent.HEADER_AGENT_GIT_COMMIT] = []string{application.GIT_COMMIT}
	header[agent.HEADER_AGENT_BUILD_TIME] = []string{application.BUILD_TIME}

	// 认证信息（解密密钥）
	if c.AgentKey == "" {
		return nil, fmt.Errorf("AgentKey 为空，请检查配置")
	}

	key, err := agent.DecryptAgentKey(c.AgentKey)
	if err != nil {
		return nil, fmt.Errorf("解密 AgentKey 失败: %w, AgentKey长度: %d", err, len(c.AgentKey))
	}

	if key == "" {
		return nil, fmt.Errorf("解密后的密钥为空")
	}

	header[agent.HEADER_AGENT_KEY] = []string{key}

	header[agent.HEADER_AGENT_PROTO_VER] = []string{fmt.Sprintf("%d", protocol.ProtocolVersion)}

	// 应用层加密能力：有私钥文件即上报 ready；enc_kid 可选
	if strings.TrimSpace(c.EncPrivateKeyFile) != "" {
		header[agent.HEADER_AGENT_ENC_READY] = []string{"true"}
		if kid := strings.TrimSpace(c.EncKid); kid != "" {
			header[agent.HEADER_AGENT_ENC_KID] = []string{kid}
		}
	} else {
		header[agent.HEADER_AGENT_ENC_READY] = []string{"false"}
	}

	return header, nil
}

// 清理连接
func (c *Client) cleanupConnection() {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.conn != nil {
		c.conn.Close()
		c.conn = nil
	}
	c.isConnected = false
}

// 检查连接状态
func (c *Client) IsConnected() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.isConnected
}

// GetOrCreateLogBuffer 获取或创建日志缓冲器
func (c *Client) GetOrCreateLogBuffer(requestId, taskId string) *LogBuffer {
	c.logBuffersMu.Lock()
	defer c.logBuffersMu.Unlock()

	buffer, exists := c.logBuffers[taskId]
	if !exists {
		buffer = NewLogBuffer(c, requestId, taskId)
		c.logBuffers[taskId] = buffer
		c.log.Debug().Str("task_id", taskId).Msg("创建日志缓冲器")
	}

	return buffer
}

// CloseLogBuffer 关闭并清理日志缓冲器
func (c *Client) CloseLogBuffer(taskId string) error {
	c.logBuffersMu.Lock()
	buffer, exists := c.logBuffers[taskId]
	if exists {
		delete(c.logBuffers, taskId)
	}
	c.logBuffersMu.Unlock()

	if buffer != nil {
		c.log.Debug().Str("task_id", taskId).Msg("关闭日志缓冲器")
		return buffer.Close()
	}

	return nil
}

// parseTimeDurations 解析所有 string 类型的时间配置为 time.Duration
func (c *Client) parseTimeDurations() error {
	var err error

	// 解析 RetryQueueDiskTTL
	if c.retryQueueDiskTTLParsed, err = time.ParseDuration(c.RetryQueueDiskTTL); err != nil {
		return fmt.Errorf("解析 RetryQueueDiskTTL 失败 (%s): %w", c.RetryQueueDiskTTL, err)
	}

	// 解析 RetryQueueLoadInterval
	if c.retryQueueLoadIntervalParsed, err = time.ParseDuration(c.RetryQueueLoadInterval); err != nil {
		return fmt.Errorf("解析 RetryQueueLoadInterval 失败 (%s): %w", c.RetryQueueLoadInterval, err)
	}

	// 解析 RetryQueueCleanupInterval
	if c.retryQueueCleanupIntervalParsed, err = time.ParseDuration(c.RetryQueueCleanupInterval); err != nil {
		return fmt.Errorf("解析 RetryQueueCleanupInterval 失败 (%s): %w", c.RetryQueueCleanupInterval, err)
	}

	c.log.Debug().
		Str("disk_ttl", c.RetryQueueDiskTTL).
		Str("load_interval", c.RetryQueueLoadInterval).
		Str("cleanup_interval", c.RetryQueueCleanupInterval).
		Msg("时间配置已解析")

	return nil
}

// GetRetryQueueDiskTTL 获取磁盘队列 TTL
func (c *Client) GetRetryQueueDiskTTL() time.Duration {
	return c.retryQueueDiskTTLParsed
}

// GetRetryQueueLoadInterval 获取后台加载间隔
func (c *Client) GetRetryQueueLoadInterval() time.Duration {
	return c.retryQueueLoadIntervalParsed
}

// GetRetryQueueCleanupInterval 获取清理间隔
func (c *Client) GetRetryQueueCleanupInterval() time.Duration {
	return c.retryQueueCleanupIntervalParsed
}

// GetRetryQueue 获取重试队列
func (c *Client) GetRetryQueue() *RetryQueue {
	return c.retryQueue
}

func (c *Client) dumpTaskIDs() []string {
	seen := map[string]struct{}{}
	var ids []string
	add := func(id string) {
		id = strings.TrimSpace(id)
		if id == "" {
			return
		}
		if _, ok := seen[id]; ok {
			return
		}
		seen[id] = struct{}{}
		ids = append(ids, id)
	}
	for _, id := range script.DumpRunningTaskIDs() {
		add(id)
	}
	c.executing.Range(func(key, _ any) bool {
		if s, ok := key.(string); ok {
			add(s)
		}
		return true
	})
	return ids
}

func (c *Client) sendDump() error {
	ids := c.dumpTaskIDs()
	msg, err := agent.NewDumpMessage(0, ids)
	if err != nil {
		return err
	}
	c.log.Info().Int("dump_tasks", len(ids)).Msg("发送重连 Dump")
	return c.writeMessages(msg)
}

func (c *Client) afterConnected() {
	if c.retryQueue != nil {
		c.log.Info().Msg("冲刷上行重试队列")
		c.retryQueue.ProcessRetries()
	}
	if err := c.sendDump(); err != nil {
		c.log.Warn().Err(err).Msg("发送 Dump 失败")
	}
}
