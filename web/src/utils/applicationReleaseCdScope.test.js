// 见 src/test/storageShim.ts：必须先于其它 import 求值（模块顶层用到 localStorage）。
import '@/test/storageShim'
import { describe, expect, it } from 'vitest'
import { applicationReleaseCdScope } from './applicationRelease'

// 就绪按需范围：只算本单「成员服务 × 阶段环境」，且不重不漏。
describe('applicationReleaseCdScope', () => {
  it('collects members and stage environments', () => {
    const scope = applicationReleaseCdScope({
      members: [{ service_id: 'svc-a' }, { service_id: 'svc-b' }],
      stages: [{ environment_id: 'env-dev' }, { environment_id: 'env-prod' }],
    })
    expect(scope.service_ids.split(',').sort()).toEqual(['svc-a', 'svc-b'])
    expect(scope.environment_ids.split(',').sort()).toEqual(['env-dev', 'env-prod'])
  })

  it('merges stage bindings and phase members, deduped and trimmed', () => {
    const scope = applicationReleaseCdScope({
      members: [{ service_id: ' svc-a ' }, { service_id: 'svc-a' }],
      stages: [
        {
          environment_id: 'env-dev',
          bindings: [{ service_id: 'svc-b' }, { service_id: '' }],
          phases: [{ members: [{ service_id: 'svc-c' }, { service_id: 'svc-a' }] }],
        },
        { environment_id: 'env-dev', bindings: [{ service_id: 'svc-b' }] },
      ],
    })
    expect(scope.service_ids.split(',').sort()).toEqual(['svc-a', 'svc-b', 'svc-c'])
    expect(scope.environment_ids).toBe('env-dev')
  })

  it('falls back to empty scope so backend keeps full-scan semantics', () => {
    expect(applicationReleaseCdScope(null)).toEqual({ service_ids: '', environment_ids: '' })
    expect(applicationReleaseCdScope({})).toEqual({ service_ids: '', environment_ids: '' })
  })
})
