// 见 src/test/storageShim.ts：必须先于其它 import 求值（模块顶层用到 localStorage）。
import '@/test/storageShim'
import { describe, expect, it } from 'vitest'
import { admitRuleSyncState } from './gateway'

describe('admitRuleSyncState', () => {
  it('surfaces callback failure instead of waiting', () => {
    const state = admitRuleSyncState({
      status: 'pending',
      syncing: true,
      lastError: '已发起同步，但还没有配置数据面回调地址，插件无法拉取快照。状态会停在未生效',
    })
    expect(state.kind).toBe('failed')
    expect(state.title).toBe('名单没有下发到网关')
    expect(state.detail).toContain('连不上平台')
    expect(state.next).toContain('不用一直等')
  })

  it('keeps waiting only when there is no last error', () => {
    const state = admitRuleSyncState({ status: 'pending', syncing: true, lastError: '' })
    expect(state.kind).toBe('syncing')
  })
})
