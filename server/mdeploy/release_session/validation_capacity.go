package releasesession

import deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"

// ValidationSlotTargetReplicas 决定一次「试运行」（deploy.roll）是否要顺带改**校验槽**的期望副本。
//
// 为什么需要（真实事故 ✓）：校验槽（`capacity_class=validation`：pre / gray，含临时槽）会被
// **闲置回收缩到 0**（真实约束：单节点内存 requests 长期 9x%）。而会话期间 `instance_ops` 的
// 「调整副本」被**显式禁用**（`scaleBlockedByActiveSession`：「有进行中发布会话，请在会话里放量」）
// —— 可灰度会话的 `deploy.roll` 之前**不透传** `target_replicas`（只有蓝绿支持）✗
// ⇒ 缩 0 的灰度槽**没有任何平台入口**能拉起来 ✗ ⇒ 白名单命中后临时槽没有实例，
// 网关测试必然 502、`ack_verify` 一直被拦 ⇒ 整个会话**卡在灰度阶段** ✗（用户真实反馈 ✓）。
//
// 判据（**只对校验槽** ✓）：
//   - 显式 `target_replicas`：按值设（含 0，允许显式缩回）；
//   - 未给：缩到 0 的槽拉回 1（"试运行"= 真的要跑起来 ✓）；已在跑则**不动**（幂等 ✓，
//     否则每次 roll 都改副本，会把运维的手工调整抹掉 ✗）。
//
// 标准槽**不在此列** ✗：它的副本属于正式容量，仍由各自的发布方式决定（蓝绿 `target_replicas` ✓、
// 金丝雀 `promote_weight` ✓、滚动升级策略 ✓）。返回 `ok=false` 表示这次不动副本。
func ValidationSlotTargetReplicas(unit *deployunit.DeployUnit, requested *int) (int, bool) {
	if unit == nil || unit.CapacityClass != deployunit.CAPACITY_VALIDATION {
		return 0, false
	}
	if requested != nil {
		return *requested, true
	}
	if unit.DesiredReplicas < 1 {
		return 1, true
	}
	return 0, false
}
