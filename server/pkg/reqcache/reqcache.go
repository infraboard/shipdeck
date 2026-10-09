// Package reqcache 提供「一次读请求」范围内的只读结果缓存。
//
// 为什么需要（真实代价 ✓）：发版单详情（DescribeApplicationRelease）会把**同一个事实**
// 反复查一遍 ✗ —— 实测一次读请求 1745 条 SQL，其中：
//
//	cmdb_environments WHERE id = ?                        157 次，去重后只有 3 个环境 ✗
//	cmdb_facilities   WHERE id = ?                        132 次，去重后只有 3 个设施 ✗
//	SELECT health_check FROM mflow_services WHERE id = ?  103 次，去重后只有 7 个服务 ✗
//	重复的 deploy_units / release_sessions / service_deploys 列表同理 ✗
//
// 根因：读路径里每个「按 id / 按过滤条件」的 Describe/Query 都各自查一次库（N+1），
// 而它们在一次请求内输入完全相同 ⇒ 输出必然相同 ✓。
//
// 做法（一职责一入口 ✓）：**只在读请求入口打开**（`Open`），由各服务在自己的
// Describe/Query 里用 `Memo` 收敛 ✓。写路径（部署 / 回滚 / 校验）不会打开缓存 ⇒
// 语义完全不变 ✓。
//
// 边界（刻意不动）：
//   - 只缓存**读**结果；任何写路径都不打开缓存；
//   - 缓存键由调用方拼装，**必须覆盖请求的全部过滤字段**（见各调用点的 Key 函数）；
//   - 缓存失败结果也视为「查过了」，避免同一个坏 id 在同一请求里反复重试 ✓。
package reqcache

import (
	"context"
	"sync"
)

type ctxKey struct{}

// Cache 是一次读请求内的结果缓存（值都是调用方自己的类型）。
type Cache struct {
	mu sync.Mutex
	m  map[string]any
}

// Open 为当前请求打开读缓存（幂等：嵌套调用不会重开）。
func Open(ctx context.Context) context.Context {
	if ctx == nil {
		return ctx
	}
	if From(ctx) != nil {
		return ctx
	}
	return context.WithValue(ctx, ctxKey{}, &Cache{m: map[string]any{}})
}

// From 取出当前请求的读缓存；不在读请求里时返回 nil。
func From(ctx context.Context) *Cache {
	if ctx == nil {
		return nil
	}
	c, _ := ctx.Value(ctxKey{}).(*Cache)
	return c
}

// Get 读取缓存值；第二个返回值表示是否命中。
func (c *Cache) Get(key string) (any, bool) {
	if c == nil {
		return nil, false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	v, ok := c.m[key]
	return v, ok
}

// Put 写入缓存值（nil 也写入，表示「查过了、结果是空」）。
func (c *Cache) Put(key string, v any) {
	if c == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.m[key] = v
}

type entry[T any] struct {
	val T
	err error
}

// Memo 让同一 key 在一次请求内只执行一次 fn；不在读请求里时直接执行 fn（行为完全不变）✓。
//
// key 必须唯一标识「输入完全相同」的查询（含 namespace / 全部过滤字段 / 分页）✓。
func Memo[T any](ctx context.Context, key string, fn func() (T, error)) (T, error) {
	c := From(ctx)
	if c == nil {
		return fn()
	}
	if v, ok := c.Get(key); ok {
		if e, ok := v.(entry[T]); ok {
			return e.val, e.err
		}
	}
	val, err := fn()
	// 失败也写缓存：同一请求内同一个坏 id 不必反复重试 ✓（读请求短命，不会长期掩盖故障）。
	c.Put(key, entry[T]{val: val, err: err})
	return val, err
}

// Join 用分隔符拼装缓存键（分隔符不会出现在 id / 名称里，避免键碰撞）✓。
func Join(parts ...string) string {
	out := ""
	for i, p := range parts {
		if i > 0 {
			out += "\x1f"
		}
		out += p
	}
	return out
}
