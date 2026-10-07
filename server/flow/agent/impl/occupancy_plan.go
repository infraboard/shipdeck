package impl

import "strings"

// occupancyRepairPlan 计算「需要校正占槽的 agent → 目标占槽数」✓（纯函数 ✓，可单测 ✓）。
//
// 两个来源**必须都取**（缺一不可 ✓），target 只认账本（`mdeploy`/`devops_tasks` 里真正的占槽态 ✓）：
//  1. 账本占槽（`OccupyingCounts` ✓）：含**已离线但仍占槽**的 agent ✓（结果回写丢失时靠它复位 ✓）；
//  2. 在线 session（`ListSessions` ✓）：含**未入索引**的 agent ✓。
//
// 为什么不能只用索引集合（旧实现用 `LiveIDs`＝扫 `agent:idx:*` ✗，真实故障 ✓，2026-10-07）：
// `presence.luaPut` 只对 `enabled == '1' AND ns <> '' AND env <> ''` 才 `SADD agent:idx:<ns>:<env>` ✗
// ⇒ **`env` 为空的 agent 永远不进任何 idx 集合** ✗ —— 集群 agent 正是这种（它服务**一整个集群** ✓，
// 没有唯一环境归属 ✓，见 `OPEN_ITEMS.md` **A28** ✓）。后果：它**不在** `LiveIDs` 里 ✓、
// 而"账本占槽=0"时也**不在** `counts` 里 ✓ ⇒ 两个来源都没覆盖它 ⇒ **占槽漂移无法自愈** ✗
// （实测 ✓：`agent:running:`=2 而账本占槽=0，持续 >10 分钟 ✗，其间 watchdog `@every 1m` 一直在跑 ✓，
// 只有手工 `POST /agent/{id}/repair_occupancy` 才归零 ✓）。停用（未索引）的 agent 同理 ✓。
//
// ⚠️ 旧实现里的 `LiveIDs` 是 `ListSessions` 的**子集** ✓（两者都要求 session 仍存在 ✓）
// ⇒ 换成 session 扫描**不会**少覆盖任何 agent ✓，只会多覆盖"未入索引"的 ✓。
func occupancyRepairPlan(counts map[string]int, sessionIDs []string) map[string]int {
	out := make(map[string]int, len(counts)+len(sessionIDs))
	for id, n := range counts {
		id = strings.TrimSpace(id)
		if id == "" {
			continue
		}
		if n < 0 {
			n = 0
		}
		out[id] = n
	}
	for _, id := range sessionIDs {
		id = strings.TrimSpace(id)
		if id == "" {
			continue
		}
		if _, ok := out[id]; ok {
			continue
		}
		out[id] = 0
	}
	return out
}
