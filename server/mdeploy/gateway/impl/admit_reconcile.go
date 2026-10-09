package impl

import (
	"context"
	"sort"
	"sync"
	"time"
)

// graySlotReconcileInterval 是同一个网关两次「确认后同步灰槽」之间的最小间隔。
//
// 为什么需要它（真实代价 ✓）：
// 入口插件是**按 route × worker × 网关实例**各起一个 5s 定时器的，会各自 pull 快照再 ack ✓；
// 实测这台机器上 `GET /gateway/{id}/admit/snapshot` 稳定 **6.6 req/s** ✓，
// 也就是说 ack 也 ~6.6 次/秒 ✓。而 ack 的同步路径里挂着 `applyConfirmedGraySlots` →
// `SyncGraySlotFromAdmit` → `ensureGraySlotReady`（逐会话查单元/环境/设施/密钥 ✗）⇒
// 退化成**每秒数千条单行查询 + 行锁** ✗（实测 Innodb_row_lock_current_waits=15、
// 两个只读接口被拖到 3s+ ✓）。
//
// 收敛口径 ✓：ack 只登记「待收敛」✓，重活按网关合并 ✓，一个窗口内最多跑一次 ✓。
// 自愈时延仍是秒级（≤ interval）✓，成本降一到两个数量级 ✓ ——
// 这就是 PHASE_REVIEW 阶段 19 的计划 A（「ack 只做 O(1)，重活交后台幂等收敛」✓）。
const graySlotReconcileInterval = 5 * time.Second

// graySlotReconcileTimeout 是单次后台收敛的上限，避免慢查询把收敛循环堵死。
const graySlotReconcileTimeout = 30 * time.Second

// graySlotReconcileRun 是重活本身：确保 ready 的会话灰槽可用、撤掉 cleared 的会话灰槽。
// 必须是**幂等**的（同一批 id 重复跑结果一致 ✓）。
type graySlotReconcileRun func(ctx context.Context, namespace string, ready, cleared []string)

type graySlotEntry struct {
	namespace string
	ready     map[string]struct{}
	cleared   map[string]struct{}
	// dirty 表示自上次收敛以来又收到了新的确认。
	dirty bool
	// working 表示该 key 已有一个收敛协程在跑（同一 key 不并发跑 ✓）。
	working bool
}

// graySlotReconciler 把插件 ack 触发的灰槽同步按网关合并。
//
// 语义 ✓：
//   - 同一 key 的多次 schedule 只登记集合，不叠加执行 ✓；
//   - 每次收敛取走并清空登记的集合（并集 ✓），所以**不会漏事件** ✓；
//   - 一轮收敛结束后至少等 interval 才跑下一轮（合并窗口 ✓）。
type graySlotReconciler struct {
	mu       sync.Mutex
	interval time.Duration
	timeout  time.Duration
	run      graySlotReconcileRun
	entries  map[string]*graySlotEntry
}

func newGraySlotReconciler(interval, timeout time.Duration, run graySlotReconcileRun) *graySlotReconciler {
	if interval < 0 {
		interval = 0
	}
	return &graySlotReconciler{
		interval: interval,
		timeout:  timeout,
		run:      run,
		entries:  map[string]*graySlotEntry{},
	}
}

// schedule 登记一次「待收敛」。key 用网关 Id：同一个网关下所有实例的 ack 合成一轮。
func (r *graySlotReconciler) schedule(namespace, key string, ready, cleared []string) {
	if r == nil || r.run == nil || key == "" {
		return
	}
	ready = nonEmptyIDs(ready)
	cleared = nonEmptyIDs(cleared)
	if len(ready) == 0 && len(cleared) == 0 {
		// 纯心跳 ack（没有可收敛的会话 ✓）不该产生任何重活 ✓。
		return
	}

	r.mu.Lock()
	e := r.entries[key]
	if e == nil {
		e = &graySlotEntry{ready: map[string]struct{}{}, cleared: map[string]struct{}{}}
		r.entries[key] = e
	}
	if e.namespace == "" {
		e.namespace = namespace
	}
	for _, id := range ready {
		e.ready[id] = struct{}{}
	}
	for _, id := range cleared {
		e.cleared[id] = struct{}{}
	}
	e.dirty = true
	already := e.working
	if !already {
		e.working = true
	}
	r.mu.Unlock()

	if !already {
		go r.loop(key)
	}
}

func nonEmptyIDs(ids []string) []string {
	var out []string
	for _, id := range ids {
		if id != "" {
			out = append(out, id)
		}
	}
	return out
}

// loop 是每个 key 的收敛协程：登记即跑，跑完按 interval 节流。
func (r *graySlotReconciler) loop(key string) {
	for {
		r.mu.Lock()
		e := r.entries[key]
		if e == nil || !e.dirty {
			if e != nil {
				e.working = false
				if len(e.ready) == 0 && len(e.cleared) == 0 {
					delete(r.entries, key)
				}
			}
			r.mu.Unlock()
			return
		}
		namespace := e.namespace
		ready := sortedKeys(e.ready)
		cleared := sortedKeys(e.cleared)
		e.ready = map[string]struct{}{}
		e.cleared = map[string]struct{}{}
		e.dirty = false
		r.mu.Unlock()

		r.invoke(namespace, ready, cleared)

		if r.interval > 0 {
			time.Sleep(r.interval)
		}
	}
}

// invoke 用**脱离请求**的 ctx 跑重活：ack 的请求 ctx 在响应返回后就取消了 ✗，
// 直接拿它跑后台重活会被中途掐断（真实踩过：挂插件挂一半 ✓）。
func (r *graySlotReconciler) invoke(namespace string, ready, cleared []string) {
	ctx := context.Background()
	if r.timeout <= 0 {
		r.run(ctx, namespace, ready, cleared)
		return
	}
	c, cancel := context.WithTimeout(ctx, r.timeout)
	defer cancel()
	r.run(c, namespace, ready, cleared)
}

func sortedKeys(set map[string]struct{}) []string {
	if len(set) == 0 {
		return nil
	}
	out := make([]string, 0, len(set))
	for k := range set {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
