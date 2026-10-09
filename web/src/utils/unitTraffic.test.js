import { describe, expect, it } from 'vitest'
import {
  isActiveSlotUnit,
  isServingShapeUnit,
  resolveUnitTrafficPercent,
  unitServingNow,
} from './unitTraffic'

/**
 * 「主流量承接」口径的守门用例。
 *
 * 背景（真实读数矛盾 ✓）：`traffic_binding.is_active` 的语义是「该槽是活跃槽」——
 * 预发槽为 true 只表示它自己的 Route 存在 —— **不是**「正在接主流量」。
 * 把它当接流会让「0/0 已停止」的正式槽被报成「接流 100%」，并让页头「线上版本」
 * 读成预发/灰度槽的版本。这里把判据钉死。
 */
const serving = (over = {}) => ({
  id: 'u-serving',
  slot_role: 'stable',
  release_shape: 'single',
  phase: 'running',
  desired_replicas: 2,
  traffic_binding: { is_active: true },
  ...over,
})

describe('isServingShapeUnit', () => {
  it('正式槽算承接主流量', () => {
    expect(isServingShapeUnit(serving())).toBe(true)
    expect(isServingShapeUnit({ slot_role: 'slot_b', release_shape: 'multi_slot' })).toBe(true)
    expect(isServingShapeUnit({ slot_role: 'blue', release_shape: 'blue_green' })).toBe(true)
  })

  it('预发 / 灰度 / 临时灰度槽一律不算', () => {
    expect(isServingShapeUnit({ slot_role: 'pre_release', release_shape: 'pre_release' })).toBe(
      false,
    )
    expect(isServingShapeUnit({ slot_role: 'gray', release_shape: 'gray' })).toBe(false)
    expect(isServingShapeUnit({ slot_role: 'stable', _ephemeral: true })).toBe(false)
    expect(isServingShapeUnit({ slot_role: 'stable', _snapshotOnly: true })).toBe(false)
  })
})

describe('isActiveSlotUnit', () => {
  it('is_active 只对正式槽构成「活跃槽」', () => {
    expect(isActiveSlotUnit(serving())).toBe(true)
    // 预发槽也常带 is_active=true（只表示它自己的 Route 存在）⇒ 不算活跃正式槽
    expect(
      isActiveSlotUnit({
        slot_role: 'pre_release',
        release_shape: 'pre_release',
        traffic_binding: { is_active: true },
      }),
    ).toBe(false)
  })

  it('账本 active_slot_role 可判活跃槽（蓝绿翻转）', () => {
    const slotB = { slot_role: 'slot_b', release_shape: 'multi_slot', traffic_binding: {} }
    expect(isActiveSlotUnit(slotB, 'slot_b')).toBe(true)
    expect(isActiveSlotUnit(slotB, 'slot_a')).toBe(false)
  })
})

describe('unitServingNow', () => {
  it('已停止 / 期望 0 副本 ⇒ 没在服务', () => {
    expect(unitServingNow(serving({ phase: 'stopped' }))).toBe(false)
    expect(unitServingNow(serving({ desired_replicas: 0 }))).toBe(false)
    expect(unitServingNow(serving())).toBe(true)
  })
})

describe('resolveUnitTrafficPercent', () => {
  it('观测到权重就按观测（不看账本）', () => {
    expect(resolveUnitTrafficPercent(serving({ desired_replicas: 0, phase: 'stopped' }), 30)).toBe(
      30,
    )
    expect(resolveUnitTrafficPercent(serving(), 0)).toBe(0)
  })

  it('预发 / 灰度槽永不接主流量', () => {
    expect(
      resolveUnitTrafficPercent(
        {
          slot_role: 'gray',
          release_shape: 'gray',
          phase: 'running',
          desired_replicas: 1,
          traffic_binding: { is_active: true },
        },
        null,
      ),
    ).toBe(0)
  })

  it('账本说不是活跃槽 ⇒ 0（未接流）', () => {
    expect(resolveUnitTrafficPercent(serving({ traffic_binding: {} }), null)).toBe(0)
  })

  it('活跃槽且权重读不到：确实在跑 ⇒ 100', () => {
    expect(resolveUnitTrafficPercent(serving(), null)).toBe(100)
  })

  it('活跃槽但已停止 / 0 副本：报「读不到」而不是 100（真实缺陷）', () => {
    // 实测：demo-worker-prod 稳定槽 0/0 已停止，旧口径硬报「接流 100%」
    expect(
      resolveUnitTrafficPercent(serving({ phase: 'stopped', desired_replicas: 0 }), null),
    ).toBeNull()
    expect(resolveUnitTrafficPercent(serving({ desired_replicas: 0 }), null)).toBeNull()
  })
})
