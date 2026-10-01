import { beforeEach, describe, expect, it } from 'vitest'
import {
  clearApprovalTicket,
  clearExecutionReplay,
  listExecutionReplays,
  readApprovalTicket,
  readExecutionReplay,
  readExecutionReplayById,
  replayMatchesApproval,
  stashApprovalTicket,
  stashExecutionReplay,
} from './executionApprovalReplay'

function installMemorySessionStorage() {
  const store = new Map()
  globalThis.sessionStorage = {
    getItem: (k) => (store.has(k) ? store.get(k) : null),
    setItem: (k, v) => {
      store.set(String(k), String(v))
    },
    removeItem: (k) => {
      store.delete(k)
    },
    clear: () => {
      store.clear()
    },
  }
}

describe('executionApprovalReplay', () => {
  beforeEach(() => {
    installMemorySessionStorage()
  })

  it('stashes and reads replay + ticket', () => {
    stashExecutionReplay({
      approvalId: 42,
      method: 'POST',
      url: '/api/devops-server/v1/release_session/abc/action',
      body: { action: 'promote_weight', weight_percent: 10 },
      label: '金丝雀调权到 10%',
      returnRoute: { name: 'ReleaseSessionDetail', params: { id: 'abc' } },
    })
    const replay = readExecutionReplay()
    expect(replay.approvalId).toBe('42')
    expect(replay.body.weight_percent).toBe(10)
    expect(replayMatchesApproval(replay, 42)).toBe(true)
    expect(replayMatchesApproval(replay, 99)).toBe(false)

    stashApprovalTicket(42, '42:ticket-hex')
    expect(readApprovalTicket(42)).toBe('42:ticket-hex')
    clearApprovalTicket(42)
    clearExecutionReplay()
    expect(readExecutionReplay()).toBeNull()
    expect(readApprovalTicket(42)).toBe('')
  })

  it('ignores incomplete stash', () => {
    stashExecutionReplay({ approvalId: '', url: '/x' })
    expect(readExecutionReplay()).toBeNull()
  })

  it('survives bad JSON in storage', () => {
    sessionStorage.setItem('shipdeck.executionApproval.replay', '{not-json')
    expect(readExecutionReplay()).toBeNull()
  })

  it('keeps replays by approval id', () => {
    stashExecutionReplay({
      approvalId: 1,
      method: 'POST',
      url: '/api/a',
      body: { action: 'scale', replicas: 1 },
      label: '调整副本到 1',
      actionKey: 'scale',
      scopeKey: 'deploy-unit:u1',
      createdAt: 10,
    })
    stashExecutionReplay({
      approvalId: 2,
      method: 'POST',
      url: '/api/b',
      body: { action: 'restart' },
      label: '重启部署单元',
      actionKey: 'restart',
      scopeKey: 'deploy-unit:u1',
      createdAt: 20,
    })
    expect(readExecutionReplay().approvalId).toBe('2')
    expect(readExecutionReplayById(1).label).toBe('调整副本到 1')
    expect(listExecutionReplays()).toHaveLength(2)
    clearExecutionReplay(2)
    expect(readExecutionReplayById(2)).toBeNull()
    expect(readExecutionReplay().approvalId).toBe('1')
  })
})
