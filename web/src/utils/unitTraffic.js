/**
 * 「主流量承接」的唯一口径（纯函数，**不 import API** ⇒ 可直接跑单测）。
 *
 * 为什么必须收口：`traffic_binding.is_active` 的语义是「**该槽是活跃槽**」——
 * 预发槽为 true 只表示它自己的 Route 存在（见后端 `deploy_unit/release_model.go`），
 * **不是**「正在接主流量」。把它当接流会产生自相矛盾的读数（实测：
 * 「0/0 已停止」的正式槽被报成「接流 100%」，且页头「线上版本」被读成预发/灰度槽的版本）。
 */

/**
 * 是不是「承接主流量」的正式槽。预发 / 灰度 / 临时灰度槽**一律不是**。
 * @param {Record<string, any>|null|undefined} unit
 * @returns {boolean}
 */
export function isServingShapeUnit(unit) {
  if (!unit || unit._snapshotOnly) return false
  if (unit._ephemeral) return false
  const shape = String(unit.release_shape || '').trim()
  const slot = String(unit.slot_role || '').trim()
  if (shape === 'pre_release' || slot === 'pre_release') return false
  if (shape === 'gray' || slot === 'gray') return false
  return true
}

/**
 * 账本里的「活跃正式槽」。`is_active` 单独出现**不构成**接流证据 ⇒ 非正式槽一律不算。
 * @param {Record<string, any>|null|undefined} unit
 * @param {string} [activeSlotRole] 会话账本的 active_slot_role（蓝绿翻转时以它为准）
 * @returns {boolean}
 */
export function isActiveSlotUnit(unit, activeSlotRole = '') {
  if (!isServingShapeUnit(unit)) return false
  if (unit?.traffic_binding?.is_active) return true
  const role = String(activeSlotRole || '').trim()
  if (!role) return false
  return String(unit?.slot_role || '').trim() === role
}

/**
 * 该槽此刻是否真的在服务：已停止 / 期望 0 副本 ⇒ 没在服务（严格侧，宁可报「读不到」）。
 * @param {Record<string, any>|null|undefined} unit
 * @returns {boolean}
 */
export function unitServingNow(unit) {
  if (!unit) return false
  if (
    String(unit.phase || '')
      .trim()
      .toLowerCase() === 'stopped'
  )
    return false
  const desired = Number(unit.desired_replicas)
  if (Number.isFinite(desired) && desired <= 0) return false
  return true
}

/**
 * 「主流量占比」的唯一口径。
 *
 * - 非正式槽（预发 / 灰度）⇒ `0`（永不接主流量）
 * - 观测到网关权重 ⇒ 按观测
 * - 账本说不是活跃槽 ⇒ `0`（未接流）
 * - 账本标了活跃槽但权重读不到（数据面漂移 / 网关未接入）⇒ 只有该槽**确实在跑**
 *   才按 `100`，否则 `null` = **读不到**。
 *
 * `null` 是刻意的：它让「已停止 / 0 副本」的槽不再被报成「接流 100%」，
 * 也避免页头据此把「线上版本」读成错的槽（调用方按 null 走「无法确认」分支）。
 *
 * @param {Record<string, any>|null|undefined} unit
 * @param {number|string|null|undefined} observedWeight 网关观测到的权重（拿不到传 null）
 * @param {string} [activeSlotRole] 会话账本的 active_slot_role
 * @returns {number|null}
 */
export function resolveUnitTrafficPercent(unit, observedWeight, activeSlotRole = '') {
  if (!isServingShapeUnit(unit)) return 0
  const observed = Number(observedWeight)
  if (observedWeight != null && observedWeight !== '' && Number.isFinite(observed)) {
    return Math.min(100, Math.max(0, Math.round(observed)))
  }
  if (!isActiveSlotUnit(unit, activeSlotRole)) return 0
  return unitServingNow(unit) ? 100 : null
}
