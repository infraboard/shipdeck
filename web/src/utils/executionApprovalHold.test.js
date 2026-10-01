import { describe, expect, it } from 'vitest'
import { executionApprovalOriginPath, holdCopy } from './executionApprovalHold'

describe('executionApprovalHold', () => {
  it('explains pending and approved without asking the user to copy a header', () => {
    const pending = holdCopy('pending', '调整副本到 1')
    expect(pending.title).toContain('等待审批')
    expect(pending.block).toContain('调整副本到 1')
    expect(pending.message).toContain('不会替你执行')

    const approved = holdCopy('approved', '调整副本到 1')
    expect(approved.title).toContain('执行或放弃')
    expect(approved.message).toContain('放弃')
    expect(approved.block).toContain('执行')
  })

  it('links an approval back to the deploy unit page', () => {
    expect(
      executionApprovalOriginPath({
        origin_path: '/ops/deploy-units/93b58c34-8a5a-464f-8db2-a039f06d0ab0?tab=instances',
      }),
    ).toBe('/ops/deploy-units/93b58c34-8a5a-464f-8db2-a039f06d0ab0?tab=instances')
    expect(executionApprovalOriginPath({ origin_path: 'https://evil.example/ops' })).toBe('')
    expect(executionApprovalOriginPath({ origin_path: '//evil.example' })).toBe('')
  })
})