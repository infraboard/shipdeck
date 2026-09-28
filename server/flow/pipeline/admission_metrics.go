package pipeline

import (
	"sync"
	"sync/atomic"
	"time"
)

// AdmissionRejectReason 拒绝/淘汰原因（指标标签，控制 cardinality）。
const (
	AdmissionRejectBusy      = "busy"
	AdmissionRejectQueueFull = "queue_full"
	AdmissionRejectTimeout   = "timeout"
	AdmissionRejectCoalesced = "coalesced"
	AdmissionRejectReplaced  = "replaced" // 被 replace 的持锁方（观测侧）
)

type admissionMetrics struct {
	rejectBusy      atomic.Int64
	rejectQueueFull atomic.Int64
	rejectTimeout   atomic.Int64
	rejectCoalesced atomic.Int64
	rejectReplaced  atomic.Int64
	enqueueTotal    atomic.Int64
	acquireTotal    atomic.Int64
	acquireWaitMs   atomic.Int64 // 累计等待毫秒（入队→获锁）
	acquireSamples  atomic.Int64

	mu          sync.Mutex
	lastDepthNS map[string]int64
	lastDepthAt time.Time
}

var globalAdmissionMetrics = &admissionMetrics{
	lastDepthNS: map[string]int64{},
}

// ObserveAdmissionReject 记录准入拒绝/淘汰。
func ObserveAdmissionReject(reason string) {
	switch reason {
	case AdmissionRejectBusy:
		globalAdmissionMetrics.rejectBusy.Add(1)
	case AdmissionRejectQueueFull:
		globalAdmissionMetrics.rejectQueueFull.Add(1)
	case AdmissionRejectTimeout:
		globalAdmissionMetrics.rejectTimeout.Add(1)
	case AdmissionRejectCoalesced:
		globalAdmissionMetrics.rejectCoalesced.Add(1)
	case AdmissionRejectReplaced:
		globalAdmissionMetrics.rejectReplaced.Add(1)
	}
}

// ObserveAdmissionEnqueue 进入 waiting。
func ObserveAdmissionEnqueue() {
	globalAdmissionMetrics.enqueueTotal.Add(1)
}

// ObserveAdmissionAcquire 从 waiting 获锁；waited 为入队至今时长。
func ObserveAdmissionAcquire(waited time.Duration) {
	globalAdmissionMetrics.acquireTotal.Add(1)
	if waited > 0 {
		globalAdmissionMetrics.acquireWaitMs.Add(waited.Milliseconds())
		globalAdmissionMetrics.acquireSamples.Add(1)
	}
}

// NoteAdmissionWaitingDepth 看门狗/查询刷新的按空间 waiting 深度快照。
func NoteAdmissionWaitingDepth(namespace string, depth int64) {
	ns := namespace
	if ns == "" {
		ns = "_"
	}
	m := globalAdmissionMetrics
	m.mu.Lock()
	m.lastDepthNS[ns] = depth
	m.lastDepthAt = time.Now()
	m.mu.Unlock()
}

// AdmissionMetricsSnapshot 进程内准入计数（非 Prometheus；供 API / 排障）。
type AdmissionMetricsSnapshot struct {
	RejectBusy          int64            `json:"reject_busy"`
	RejectQueueFull     int64            `json:"reject_queue_full"`
	RejectTimeout       int64            `json:"reject_timeout"`
	RejectCoalesced     int64            `json:"reject_coalesced"`
	RejectReplaced      int64            `json:"reject_replaced"`
	EnqueueTotal        int64            `json:"enqueue_total"`
	AcquireTotal        int64            `json:"acquire_total"`
	AcquireWaitAvgMs    int64            `json:"acquire_wait_avg_ms"`
	WaitingDepthByNS    map[string]int64 `json:"waiting_depth_by_ns,omitempty"`
	WaitingDepthNotedAt *time.Time       `json:"waiting_depth_noted_at,omitempty"`
}

// SnapshotAdmissionMetrics 返回当前进程计数快照。
func SnapshotAdmissionMetrics() AdmissionMetricsSnapshot {
	m := globalAdmissionMetrics
	out := AdmissionMetricsSnapshot{
		RejectBusy:      m.rejectBusy.Load(),
		RejectQueueFull: m.rejectQueueFull.Load(),
		RejectTimeout:   m.rejectTimeout.Load(),
		RejectCoalesced: m.rejectCoalesced.Load(),
		RejectReplaced:  m.rejectReplaced.Load(),
		EnqueueTotal:    m.enqueueTotal.Load(),
		AcquireTotal:    m.acquireTotal.Load(),
	}
	if n := m.acquireSamples.Load(); n > 0 {
		out.AcquireWaitAvgMs = m.acquireWaitMs.Load() / n
	}
	m.mu.Lock()
	if len(m.lastDepthNS) > 0 {
		out.WaitingDepthByNS = make(map[string]int64, len(m.lastDepthNS))
		for k, v := range m.lastDepthNS {
			out.WaitingDepthByNS[k] = v
		}
	}
	if !m.lastDepthAt.IsZero() {
		t := m.lastDepthAt
		out.WaitingDepthNotedAt = &t
	}
	m.mu.Unlock()
	return out
}

// AdmissionStats 空间级准入观测（DB 真相 + 进程计数）。
type AdmissionStats struct {
	Namespace              string                   `json:"namespace"`
	WaitingDepth           int64                    `json:"waiting_depth" description:"当前准入等待条数"`
	HoldingCount           int64                    `json:"holding_count" description:"当前持锁运行数"`
	WaitingNearCap         bool                     `json:"waiting_near_cap" description:"waiting 是否超过空间 cap 的 80%"`
	MaxWaitingPerNamespace int                      `json:"max_waiting_per_namespace"`
	Process                AdmissionMetricsSnapshot `json:"process" description:"本进程累计计数"`
}
