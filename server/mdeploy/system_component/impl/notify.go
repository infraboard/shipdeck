package impl

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"
)

// 通知等级（与运维习惯对齐：只有需要人介入的才打扰）。
const (
	NotifyLevelWarning  = "warning"
	NotifyLevelCritical = "critical"
)

// NotifyMessage 一条对外通知。
//
// 刻意保持**扁平、稳定、自解释**：告警通道（IM / webhook / 值班系统）通常只做转发，
// 复杂的结构在接收端没人愿意解析；出问题时人要看的是"哪个组件、哪个环境、什么摘要、怎么处理"。
type NotifyMessage struct {
	Level       string `json:"level"`
	ComponentId string `json:"component_id,omitempty"`
	Namespace   string `json:"namespace,omitempty"`
	EnvID       string `json:"environment_id,omitempty"`
	InstallId   string `json:"install_id,omitempty"`
	Title       string `json:"title"`
	Message     string `json:"message"`
	// Action 建议动作（例如"重新安装以刷新"），让值班的人不必再去翻文档
	Action string `json:"action,omitempty"`
	// DedupeKey 去重键：同一条问题只应打扰一次
	DedupeKey string `json:"dedupe_key,omitempty"`
	At        string `json:"at"`
}

// notifier 通知发送器。
type notifier struct {
	webhook string
	token   string
	timeout time.Duration
	client  *http.Client

	mu       sync.Mutex
	lastSent map[string]time.Time
}

func newNotifier(webhook, token string, timeout time.Duration) *notifier {
	if timeout <= 0 {
		timeout = 8 * time.Second
	}
	return &notifier{
		webhook:  strings.TrimSpace(webhook),
		token:    strings.TrimSpace(token),
		timeout:  timeout,
		client:   &http.Client{Timeout: timeout},
		lastSent: map[string]time.Time{},
	}
}

func (n *notifier) enabled() bool {
	return n != nil && n.webhook != ""
}

// Notify 发送通知（未配置 webhook 时是安全的空操作）。
//
// 去重：同一个 DedupeKey 在 dedupeWindow 内只发一次 —— 巡检每个周期都跑，
// 不去重会把告警通道刷爆，最后所有人都把告警静音，等于没有告警。
func (n *notifier) Notify(ctx context.Context, msg NotifyMessage) error {
	if !n.enabled() {
		return nil
	}
	if msg.Level == "" {
		msg.Level = NotifyLevelWarning
	}
	if msg.At == "" {
		msg.At = time.Now().Format(time.RFC3339)
	}
	if key := strings.TrimSpace(msg.DedupeKey); key != "" {
		if !n.allow(key) {
			return nil
		}
	}

	body, err := json.Marshal(msg)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, n.webhook, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if n.token != "" {
		// 兼容常见的两种约定：Bearer 与自定义头，接收端任选其一识别
		req.Header.Set("Authorization", "Bearer "+n.token)
		req.Header.Set("X-ShipDeck-Token", n.token)
	}
	resp, err := n.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("webhook HTTP %d", resp.StatusCode)
	}
	return nil
}

const notifyDedupeWindow = 30 * time.Minute

// allow 去重判定；返回 false 表示窗口内已发过。
func (n *notifier) allow(key string) bool {
	n.mu.Lock()
	defer n.mu.Unlock()
	now := time.Now()
	// 顺手清理过期项，避免长期运行时 map 无界增长
	for k, t := range n.lastSent {
		if now.Sub(t) > notifyDedupeWindow {
			delete(n.lastSent, k)
		}
	}
	if last, ok := n.lastSent[key]; ok && now.Sub(last) < notifyDedupeWindow {
		return false
	}
	n.lastSent[key] = now
	return true
}

// notifications 进程内的通知器；由服务 Init 依据配置装配。
var notifications = newNotifier("", "", 0)

func setupNotifications(webhook, token string) {
	notifications = newNotifier(webhook, token, 0)
}

// notifyf 组装并发送通知；失败只记录，不影响主流程（告警不能反过来把业务搞挂）。
func notifyf(ctx context.Context, msg NotifyMessage) {
	if !notifications.enabled() {
		return
	}
	if err := notifications.Notify(ctx, msg); err != nil {
		portForwards.warn().Warn().Err(err).
			Str("dedupe_key", msg.DedupeKey).
			Msg("send notification failed")
	}
}
