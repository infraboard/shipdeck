// 双槽（multi_slot）的正式方式必须由**档案声明透传**，不能再被前端写死。
//
// 真实缺陷（本会话修掉）：`buildDeployUnitCreatePayload` 曾经对 multi_slot 硬编码
// `intended_session_type: 'canary'`，且 `validateDeployUnitCreatePayload` 只放行 canary
// ⇒ 向导选了「灰度滚动（A/B 对等双槽）」也会被改写成 `canary`、或直接被拦下，
// 用户只能在单元上看到「金丝雀」，无法建立 `slot_a`/`slot_b` 档案。
//
// 这里把两条规则钉成纯函数用例：**保真透传** + **两种方式都放行，空值才拦**。
import { describe, expect, it } from 'vitest'
import '@/test/storageShim'
import {
  buildDeployUnitCreatePayload,
  createEmptyDeployUnitForm,
  validateDeployUnitCreatePayload,
} from './useDeployUnitFormCore'

const scope = { app_id: 'app-1', service_id: 'svc-1', environment_id: 'env-1', env_name: 'prod' }

const multiSlotForm = (intended, slotRole) =>
  createEmptyDeployUnitForm({
    name: `demo-${slotRole}`,
    release_shape: 'multi_slot',
    capacity_class: 'standard',
    lane_id: 'demo-lane',
    slot_role: slotRole,
    intended_session_type: intended,
    // 双槽必须绑网关流量入口（APISIX 泳道单元要 backend_ref），否则校验会先卡在流量绑定上。
    traffic_provider: 'apisix',
    gateway_facility_ref: 'gw-1',
    backend_ref: '10.0.0.1:8080',
    workload_spec: { replicas: 1, manifest_yaml: 'apiVersion: apps/v1\nkind: Deployment\n' },
    target: { k8s_namespace: 'default', facility_pool: 'default' },
  })

describe('buildDeployUnitCreatePayload：multi_slot 正式方式保真透传', () => {
  it('slot_rollout 原样保留，不被改写成 canary', () => {
    const payload = buildDeployUnitCreatePayload(multiSlotForm('slot_rollout', 'slot_a'), scope)
    expect(payload.intended_session_type).toBe('slot_rollout')
    expect(payload.slot_role).toBe('slot_a')
  })

  it('canary 原样保留', () => {
    const payload = buildDeployUnitCreatePayload(multiSlotForm('canary', 'stable'), scope)
    expect(payload.intended_session_type).toBe('canary')
    expect(payload.slot_role).toBe('stable')
  })

  it('非 multi_slot 不携带 intended_session_type', () => {
    const form = createEmptyDeployUnitForm({ name: 'single', release_shape: 'single' })
    const payload = buildDeployUnitCreatePayload(form, scope)
    expect(payload.intended_session_type).toBeUndefined()
  })
})

describe('validateDeployUnitCreatePayload：multi_slot 只拦「未声明」', () => {
  const k8sScope = { placementMode: 'pool', platform: 'k8s' }

  it('slot_rollout 放行（灰度滚动：slot_a/slot_b 对等槽）', () => {
    const payload = buildDeployUnitCreatePayload(multiSlotForm('slot_rollout', 'slot_b'), scope)
    expect(validateDeployUnitCreatePayload(payload, k8sScope)).toBe('')
  })

  it('canary 放行（金丝雀：stable + canary）', () => {
    const payload = buildDeployUnitCreatePayload(multiSlotForm('canary', 'canary'), scope)
    expect(validateDeployUnitCreatePayload(payload, k8sScope)).toBe('')
  })

  it('未声明正式方式时报错（提示两种方式，而不是只让选金丝雀）', () => {
    const payload = buildDeployUnitCreatePayload(multiSlotForm('', 'stable'), scope)
    const msg = validateDeployUnitCreatePayload(payload, k8sScope)
    expect(msg).toContain('金丝雀')
    expect(msg).toContain('灰度滚动')
  })
})
