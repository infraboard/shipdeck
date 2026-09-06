package watch

import (
	"sync"

	tasklog "github.com/infraboard/shipdeck/server/flow/task_log"
)

// Event 任务日志流事件（Agent 上报 / 上传结束）。
type Event struct {
	TaskID string           `json:"task_id" description:"task Id"`
	Log    *tasklog.TaskLog `json:"log,omitempty"`
	Done   bool             `json:"done,omitempty"`
}

type Hub struct {
	mu   sync.Mutex
	subs map[string]map[chan Event]struct{}
}

var defaultHub = &Hub{subs: map[string]map[chan Event]struct{}{}}

func GetHub() *Hub {
	return defaultHub
}

func (h *Hub) Subscribe(taskID string) chan Event {
	ch := make(chan Event, 8)
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.subs[taskID] == nil {
		h.subs[taskID] = map[chan Event]struct{}{}
	}
	h.subs[taskID][ch] = struct{}{}
	return ch
}

func (h *Hub) Unsubscribe(taskID string, ch chan Event) {
	if ch == nil {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if m := h.subs[taskID]; m != nil {
		delete(m, ch)
		if len(m) == 0 {
			delete(h.subs, taskID)
		}
	}
}

func (h *Hub) Publish(ev Event) {
	taskID := ev.TaskID
	if taskID == "" {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	for ch := range h.subs[taskID] {
		select {
		case ch <- ev:
		default:
		}
	}
}
