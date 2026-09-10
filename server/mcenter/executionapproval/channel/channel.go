// Package channel 执行审批通知通道（可插拔）。
// 核心状态机仍在 executionapproval；通道只负责建通知 / 深链，不决定批准。
package channel

import (
	"context"
	"sync"

	"github.com/infraboard/shipdeck/server/mcenter/executionapproval"
)

const (
	KindWeb    = "web"
	KindFeishu = "feishu"
)

// NotifyRequest 通道建通知入参（不含业务决策）。
type NotifyRequest struct {
	Pending *executionapproval.PendingExecution
	// WebPath 前端相对路径（不含 origin），如 /projects/{nsId}/execution-approvals?status=pending
	WebPath string
}

// Link 某一通道给出的深链 / 外部单号。
type Link struct {
	Channel string `json:"channel"`
	URL     string `json:"url,omitempty"`
	// ExternalID 外部审批实例 ID（飞书等）；Web 可为空。
	ExternalID string `json:"external_id,omitempty"`
	// Enabled 通道是否实际可用（飞书未配置时 false，仍可列占位）。
	Enabled bool   `json:"enabled"`
	Message string `json:"message,omitempty"`
}

// Adapter 审批通道适配器。
type Adapter interface {
	Kind() string
	// Notify 在 pending 创建后调用；失败不应阻断 pending 落库（由调用方吞错或记日志）。
	Notify(ctx context.Context, req *NotifyRequest) (*Link, error)
}

var (
	mu       sync.RWMutex
	adapters = map[string]Adapter{}
)

func Register(a Adapter) {
	if a == nil {
		return
	}
	mu.Lock()
	defer mu.Unlock()
	adapters[a.Kind()] = a
}

func Get(kind string) Adapter {
	mu.RLock()
	defer mu.RUnlock()
	return adapters[kind]
}

// All 返回已注册通道（顺序：web 优先，其余按 kind 字母序）。
func All() []Adapter {
	mu.RLock()
	defer mu.RUnlock()
	out := make([]Adapter, 0, len(adapters))
	if w, ok := adapters[KindWeb]; ok {
		out = append(out, w)
	}
	for k, a := range adapters {
		if k == KindWeb {
			continue
		}
		out = append(out, a)
	}
	return out
}

// NotifyAll 对已注册通道逐个 Notify，返回 deep_links（跳过 nil）。
func NotifyAll(ctx context.Context, req *NotifyRequest) []*Link {
	var links []*Link
	for _, a := range All() {
		link, err := a.Notify(ctx, req)
		if err != nil || link == nil {
			continue
		}
		links = append(links, link)
	}
	return links
}
