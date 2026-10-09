import { describe, expect, it } from 'vitest'
import {
  ENTRY_TEST_GRAY,
  ENTRY_TEST_PRE,
  ENTRY_TEST_SERVING,
  entryTestKindFromUnit,
  entryTestLabel,
  servingTestLabel,
} from './entryTest'

describe('entryTestKindFromUnit', () => {
  it('maps slot to named test', () => {
    expect(entryTestKindFromUnit({ slot_role: 'pre_release' })).toBe(ENTRY_TEST_PRE)
    expect(entryTestKindFromUnit({ release_shape: 'gray' })).toBe(ENTRY_TEST_GRAY)
    expect(entryTestKindFromUnit({ slot_role: 'stable' })).toBe(ENTRY_TEST_SERVING)
    expect(entryTestLabel(ENTRY_TEST_PRE)).toBe('预发测试')
    expect(entryTestLabel(ENTRY_TEST_GRAY)).toBe('灰度白名单测试')
  })

  it('names serving test by environment type', () => {
    expect(servingTestLabel('prod')).toBe('生产测试')
    expect(servingTestLabel('dev')).toBe('开发测试')
    expect(servingTestLabel('test')).toBe('测试入口')
    expect(servingTestLabel('staging')).toBe('集成测试')
    expect(servingTestLabel('dr')).toBe('灾备测试')
    expect(servingTestLabel('')).toBe('正式测试')
    expect(entryTestLabel(ENTRY_TEST_SERVING, 'dev')).toBe('开发测试')
    expect(entryTestLabel(ENTRY_TEST_SERVING, 'prod')).toBe('生产测试')
  })
})
