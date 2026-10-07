package reconcile

import (
	"sort"
	"sync"
	"time"
)

// Store 保存**最近一次**对账结果，供接口/界面查询。
//
// 为什么需要它：对账跑在后台周期里，而人要能**随时看到结论** ✓ ——
// 本会话的痛点正是"平台知道原因，但只在后端日志里" ✗
// （用户为此连问三次："是不是没重启 / 你自己验证下 / 其他服务会不会也这样"）。
type Store struct {
	mu      sync.RWMutex
	results map[string]Result
	// LastRunAt 最近一次完成时间（零值=还没跑过）
	LastRunAt time.Time
	// selfCheck 最近一次启动自检结果（注册 + 冒烟）
	//
	// 为什么存在 Store 里而不是在请求路径现算 ✗→✓：冒烟自检要发 HTTP 请求 ✓，
	// **在接口处理器里对自己发请求**是坏味道 ✗（可能相互阻塞/放大流量 ✓）。
	// 由周期任务算一次、接口只读快照 ✓ —— 与对账结果同一模式 ✓。
	selfCheck SelfCheckSnapshot
}

// SelfCheckSnapshot 启动自检快照。
type SelfCheckSnapshot struct {
	At          time.Time `json:"at,omitempty"`
	MissingAPIs []string  `json:"missing_apis,omitempty"`
	SmokeFailed []string  `json:"smoke_failed,omitempty"`
}

// SaveSelfCheck 写入自检快照 ✓。
func (s *Store) SaveSelfCheck(missing, smokeFailed []string) {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.selfCheck = SelfCheckSnapshot{At: time.Now(), MissingAPIs: missing, SmokeFailed: smokeFailed}
}

// SelfCheck 读自检快照 ✓（含"是否跑过"——At 为零值表示没跑过 ✓）。
func (s *Store) SelfCheck() SelfCheckSnapshot {
	if s == nil {
		return SelfCheckSnapshot{}
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.selfCheck
}

var defaultStore = &Store{results: map[string]Result{}}

// DefaultStore 全局存储（驱动写入、接口读取）。
func DefaultStore() *Store { return defaultStore }

// Save 写入某个对账器的最新结果。
func (s *Store) Save(res Result) {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.results[res.Kind] = res
	s.LastRunAt = time.Now()
}

// Snapshot 取快照（按 Kind 稳定排序，便于界面/脚本复现）。
func (s *Store) Snapshot() []Result {
	if s == nil {
		return nil
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	kinds := make([]string, 0, len(s.results))
	for k := range s.results {
		kinds = append(kinds, k)
	}
	sort.Strings(kinds)
	out := make([]Result, 0, len(kinds))
	for _, k := range kinds {
		out = append(out, s.results[k])
	}
	return out
}

// Reset 清空（测试用）。
func (s *Store) Reset() {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.results = map[string]Result{}
	s.LastRunAt = time.Time{}
}
