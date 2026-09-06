package watch

import (
	"context"
	"strings"
	"sync"
)

// Hub 流水线运行详情 SSE 订阅中心（进程内；多实例部署可后续接 Redis Pub/Sub）。
type Hub struct {
	mu   sync.Mutex
	subs map[string]map[chan struct{}]struct{}
}

var defaultHub = &Hub{subs: map[string]map[chan struct{}]struct{}{}}

func GetHub() *Hub {
	return defaultHub
}

func (h *Hub) Subscribe(pipelineTaskID string) chan struct{} {
	ch := make(chan struct{}, 1)
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.subs[pipelineTaskID] == nil {
		h.subs[pipelineTaskID] = map[chan struct{}]struct{}{}
	}
	h.subs[pipelineTaskID][ch] = struct{}{}
	return ch
}

func (h *Hub) Unsubscribe(pipelineTaskID string, ch chan struct{}) {
	if ch == nil {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if m := h.subs[pipelineTaskID]; m != nil {
		delete(m, ch)
		if len(m) == 0 {
			delete(h.subs, pipelineTaskID)
		}
	}
}

// Notify 通知订阅方拉取最新快照（非阻塞，合并突发更新）。
func (h *Hub) Notify(pipelineTaskID string) {
	if pipelineTaskID == "" {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	for ch := range h.subs[pipelineTaskID] {
		select {
		case ch <- struct{}{}:
		default:
		}
	}
}

// SubscribeMany 合并订阅多条流水线；cancel 后释放全部订阅。
func (h *Hub) SubscribeMany(ids []string) (<-chan string, context.CancelFunc) {
	out := make(chan string, 16)
	ctx, cancel := context.WithCancel(context.Background())
	var wg sync.WaitGroup

	seen := map[string]struct{}{}
	for _, raw := range ids {
		id := strings.TrimSpace(raw)
		if id == "" {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		sub := h.Subscribe(id)
		wg.Add(1)
		go func(pipelineID string, ch chan struct{}) {
			defer wg.Done()
			for {
				select {
				case <-ctx.Done():
					h.Unsubscribe(pipelineID, ch)
					return
				case _, ok := <-ch:
					if !ok {
						return
					}
					select {
					case out <- pipelineID:
					case <-ctx.Done():
						h.Unsubscribe(pipelineID, ch)
						return
					default:
					}
				}
			}
		}(id, sub)
	}

	go func() {
		wg.Wait()
		close(out)
	}()

	wrapCancel := func() {
		cancel()
	}
	return out, wrapCancel
}
