import { describe, expect, it } from 'vitest'

// releaseSession → api → token 在 import 时读 localStorage
if (typeof globalThis.localStorage === 'undefined') {
  const store = new Map()
  globalThis.localStorage = {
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

const { resolveReleaseSessionNextStep } = await import('./releaseSessionNextStep')

const baseSession = {
  status: 'awaiting_user',
  deploy_unit_id: 'unit-1',
  artifact_id: 'art-target',
  progress: { verified: false },
}

describe('resolveReleaseSessionNextStep', () => {
  it('优先引导部署，而不是未发版就确认验证', () => {
    const guide = resolveReleaseSessionNextStep({
      session: baseSession,
      deployRows: [],
      operationalActions: ['deploy.roll', 'ack_verify', 'complete'],
      extras: { artifactOnLive: false, unitId: 'unit-1' },
    })
    expect(guide?.title).toContain('第 1 步')
    expect(guide?.primaryAction).toBe('redeploy_unit')
    expect(guide?.primaryLabel).toBe('快速部署')
  })

  it('线上已是本场制品时可直接确认验证', () => {
    const guide = resolveReleaseSessionNextStep({
      session: baseSession,
      deployRows: [],
      operationalActions: ['deploy.roll', 'ack_verify'],
      extras: { artifactOnLive: true, unitId: 'unit-1' },
    })
    expect(guide?.primaryAction).toBe('ack_verify')
    expect(guide?.title).toContain('线上已是')
  })

  it('预发部署完成后主按钮是预发测试，确认验证放次按钮', () => {
    const guide = resolveReleaseSessionNextStep({
      session: {
        ...baseSession,
        release_phase: 'pre',
        progress: { verified: false, required_phases: ['pre', 'gray', 'formal'] },
      },
      deployRows: [{ id: 'd1', status: 'success', deploy_unit_id: 'unit-1' }],
      operationalActions: ['deploy.roll', 'ack_verify', 'complete'],
      extras: { artifactOnLive: true, unitId: 'unit-1' },
    })
    expect(guide?.primaryLabel).toBe('预发测试')
    expect(guide?.primaryAction).toBe('tab_units')
    expect(guide?.secondaryLabel).toBe('确认验证')
    expect(guide?.secondaryAction).toBe('ack_verify')
    expect(guide?.steps).toEqual(['部署预发槽', '预发测试', '确认验证', '完成预发'])
  })

  it('本场已有成功部署后才提示确认验证', () => {
    const guide = resolveReleaseSessionNextStep({
      session: baseSession,
      deployRows: [{ id: 'd1', status: 'success', deploy_unit_id: 'unit-1' }],
      operationalActions: ['deploy.roll', 'ack_verify'],
      extras: { artifactOnLive: true },
    })
    expect(guide?.primaryAction).toBe('ack_verify')
    expect(guide?.title).toContain('验证')
  })

  it('验证通过且线上已是目标版时引导发布成功，而不是下一批', () => {
    const guide = resolveReleaseSessionNextStep({
      session: {
        ...baseSession,
        progress: { verified: true },
        application_release_id: 'rel-1',
        session_type: 'direct',
      },
      deployRows: [{ id: 'd1', status: 'success', deploy_unit_id: 'unit-1' }],
      operationalActions: ['deploy.continue_batch', 'deploy.roll', 'complete'],
      extras: { artifactOnLive: true, unitId: 'unit-1' },
    })
    expect(guide?.primaryAction).toBe('complete_session')
    expect(guide?.primaryLabel).toBe('发布成功')
    expect(guide?.title).toMatch(/发布成功|验证通过/)
  })

  it('没有暂停中的部署时，不因 catalog 里有 continue_batch 就推下一批', () => {
    const guide = resolveReleaseSessionNextStep({
      session: {
        ...baseSession,
        progress: { verified: false },
      },
      deployRows: [{ id: 'd1', status: 'success', deploy_unit_id: 'unit-1' }],
      operationalActions: ['deploy.continue_batch', 'ack_verify'],
      extras: { artifactOnLive: true },
    })
    expect(guide?.primaryAction).toBe('ack_verify')
    expect(guide?.primaryAction).not.toBe('deploy.continue_batch')
  })

  it('金丝雀：未对齐时引导部署金丝雀槽，而不是泛化「尚未部署」', () => {
    const guide = resolveReleaseSessionNextStep({
      session: {
        ...baseSession,
        session_type: 'canary',
        progress: { verified: false, canary_weight: 0 },
      },
      deployRows: [],
      operationalActions: ['deploy.roll', 'promote_weight', 'ack_verify', 'complete'],
      extras: {
        artifactOnLive: false,
        laneUnits: [
          {
            id: 'u-b',
            name: 'demo-slot-b',
            slot_role: 'slot_b',
            phase: 'running',
            artifactOnLive: false,
            artifactBehind: true,
            ready_replicas: 2,
          },
          {
            id: 'u-a',
            name: 'demo-slot-a',
            slot_role: 'slot_a',
            phase: 'stopped',
            artifactOnLive: false,
            artifactBehind: true,
            ready_replicas: 0,
          },
        ],
      },
    })
    expect(guide?.primaryAction).toBe('redeploy_unit')
    expect(guide?.unitId).toBe('u-b')
    expect(guide?.primaryLabel).toContain('金丝雀')
    expect(guide?.title).toContain('第 1 步')
    expect(guide?.steps?.length).toBeGreaterThan(0)
  })

  it('金丝雀：金丝雀槽已对齐且权重为 0 时引导小流量抽检', () => {
    const guide = resolveReleaseSessionNextStep({
      session: {
        ...baseSession,
        session_type: 'canary',
        progress: { verified: false, canary_weight: 0 },
      },
      deployRows: [{ id: 'd1', status: 'success', deploy_unit_id: 'u-b' }],
      operationalActions: ['deploy.roll', 'promote_weight', 'ack_verify', 'complete'],
      extras: {
        laneUnits: [
          {
            id: 'u-b',
            name: 'demo-slot-b',
            slot_role: 'slot_b',
            phase: 'running',
            artifactOnLive: true,
            ready_replicas: 2,
          },
          {
            id: 'u-a',
            name: 'demo-slot-a',
            slot_role: 'slot_a',
            phase: 'running',
            artifactOnLive: false,
            ready_replicas: 2,
          },
        ],
      },
    })
    expect(guide?.primaryAction).toBe('promote_weight')
    expect(guide?.title).toContain('抽检')
    expect(guide?.currentStep).toBe(1)
  })

  it('金丝雀：已有小流量后引导升级主版本槽，而不是冲到 100%', () => {
    const guide = resolveReleaseSessionNextStep({
      session: {
        ...baseSession,
        session_type: 'canary',
        progress: { verified: false, canary_weight: 10 },
      },
      deployRows: [{ id: 'd1', status: 'success', deploy_unit_id: 'u-b' }],
      operationalActions: ['deploy.roll', 'promote_weight', 'ack_verify', 'complete'],
      extras: {
        laneUnits: [
          {
            id: 'u-b',
            slot_role: 'slot_b',
            phase: 'running',
            artifactOnLive: true,
          },
          {
            id: 'u-a',
            slot_role: 'slot_a',
            phase: 'running',
            artifactOnLive: false,
          },
        ],
      },
    })
    expect(guide?.primaryAction).toBe('redeploy_unit')
    expect(guide?.unitId).toBe('u-a')
    expect(guide?.title).toContain('主版本')
  })

  it('金丝雀：主槽已升版后引导把权重收回 0%', () => {
    const guide = resolveReleaseSessionNextStep({
      session: {
        ...baseSession,
        session_type: 'canary',
        progress: { verified: false, canary_weight: 20 },
      },
      deployRows: [
        { id: 'd1', status: 'success', deploy_unit_id: 'u-b' },
        { id: 'd2', status: 'success', deploy_unit_id: 'u-a' },
      ],
      operationalActions: ['deploy.roll', 'promote_weight', 'ack_verify', 'complete'],
      extras: {
        laneUnits: [
          { id: 'u-b', slot_role: 'slot_b', phase: 'running', artifactOnLive: true },
          { id: 'u-a', slot_role: 'slot_a', phase: 'running', artifactOnLive: true },
        ],
      },
    })
    expect(guide?.primaryAction).toBe('promote_weight')
    expect(guide?.primaryLabel).toContain('0%')
    expect(guide?.currentStep).toBe(3)
  })

  it('金丝雀：主槽已升版且权重已收回 0% 时引导确认验证，而不是退回抽检', () => {
    const guide = resolveReleaseSessionNextStep({
      session: {
        ...baseSession,
        session_type: 'canary',
        progress: { verified: false, canary_weight: 0 },
      },
      deployRows: [
        { id: 'd1', status: 'success', deploy_unit_id: 'u-b' },
        { id: 'd2', status: 'success', deploy_unit_id: 'u-a' },
      ],
      operationalActions: ['deploy.roll', 'promote_weight', 'ack_verify', 'complete'],
      extras: {
        laneUnits: [
          { id: 'u-b', slot_role: 'slot_b', phase: 'running', artifactOnLive: true },
          { id: 'u-a', slot_role: 'slot_a', phase: 'running', artifactOnLive: true },
        ],
      },
    })
    expect(guide?.primaryAction).toBe('ack_verify')
    expect(guide?.title).toContain('确认验证')
    expect(guide?.currentStep).toBe(4)
    expect(guide?.title).not.toContain('抽检')
  })

  it('蓝绿：引导先部署对侧（green），而不是主侧', () => {
    const guide = resolveReleaseSessionNextStep({
      session: {
        ...baseSession,
        session_type: 'blue_green',
        progress: { verified: false, baseline_primary_slot_role: 'blue' },
      },
      deployRows: [],
      operationalActions: ['deploy.roll', 'switch_traffic', 'ack_verify', 'complete'],
      extras: {
        laneUnits: [
          {
            id: 'u-blue',
            name: 'svc-blue',
            slot_role: 'blue',
            phase: 'running',
            is_active: true,
            artifactOnLive: false,
            ready_replicas: 4,
            desired_replicas: 4,
          },
          {
            id: 'u-green',
            name: 'svc-green',
            slot_role: 'green',
            phase: 'stopped',
            is_active: false,
            artifactOnLive: false,
            ready_replicas: 0,
            desired_replicas: 0,
          },
        ],
      },
    })
    expect(guide?.unitId).toBe('u-green')
    expect(guide?.title).toContain('蓝绿')
    expect(guide?.title).toContain('第 1 步')
    expect(guide?.primaryLabel).toContain('+N')
    expect(guide?.blueGreenBatch).toBe('expand_opposite')
    expect(guide?.steps?.length).toBe(5)
  })

  it('蓝绿：权重已翻到对侧后，缩主侧仍指向开场主侧（旧侧）', () => {
    const guide = resolveReleaseSessionNextStep({
      session: {
        ...baseSession,
        session_type: 'blue_green',
        progress: {
          verified: false,
          active_slot_role: 'green',
          baseline_primary_slot_role: 'blue',
        },
      },
      deployRows: [{ id: 'd1', status: 'success', deploy_unit_id: 'u-green' }],
      operationalActions: ['deploy.roll', 'switch_traffic', 'ack_verify'],
      extras: {
        laneUnits: [
          {
            id: 'u-blue',
            name: 'svc-blue',
            slot_role: 'blue',
            phase: 'running',
            is_active: false,
            artifactOnLive: false,
            ready_replicas: 3,
            desired_replicas: 3,
          },
          {
            id: 'u-green',
            name: 'svc-green',
            slot_role: 'green',
            phase: 'running',
            is_active: true,
            artifactOnLive: true,
            ready_replicas: 3,
            desired_replicas: 3,
          },
        ],
      },
    })
    expect(guide?.unitId).toBe('u-blue')
    expect(guide?.blueGreenBatch).toBe('shrink_primary')
    expect(guide?.primaryLabel).toContain('缩主侧')
  })

  it('蓝绿：对侧已部署但仍小于主侧时优先继续 +N', () => {
    const guide = resolveReleaseSessionNextStep({
      session: {
        ...baseSession,
        session_type: 'blue_green',
        progress: {
          verified: false,
          active_slot_role: 'green',
          baseline_primary_slot_role: 'green',
        },
      },
      deployRows: [{ id: 'd1', status: 'success', deploy_unit_id: 'u-blue' }],
      operationalActions: ['deploy.roll', 'ack_verify'],
      extras: {
        laneUnits: [
          {
            id: 'u-green',
            name: 'svc-green',
            slot_role: 'green',
            phase: 'running',
            is_active: true,
            artifactOnLive: true,
            ready_replicas: 3,
            desired_replicas: 3,
          },
          {
            id: 'u-blue',
            name: 'svc-blue',
            slot_role: 'blue',
            phase: 'running',
            is_active: false,
            artifactOnLive: true,
            ready_replicas: 1,
            desired_replicas: 1,
          },
        ],
      },
    })
    expect(guide?.unitId).toBe('u-blue')
    expect(guide?.blueGreenBatch).toBe('expand_opposite')
    expect(guide?.primaryLabel).toContain('+N')
    expect(guide?.secondaryLabel).toContain('缩主侧')
    expect(guide?.secondaryUnitId).toBe('u-green')
    expect(guide?.secondaryBlueGreenBatch).toBe('shrink_primary')
  })

	it('蓝绿：对侧 Desired 未全部 Ready 时停在观察步，不引导缩主侧', () => {
    const guide = resolveReleaseSessionNextStep({
      session: {
        ...baseSession,
        session_type: 'blue_green',
        progress: {
          verified: false,
          active_slot_role: 'green',
          baseline_primary_slot_role: 'green',
        },
      },
      deployRows: [{ id: 'd1', status: 'success', deploy_unit_id: 'u-blue' }],
      operationalActions: ['deploy.roll', 'deploy.scale', 'ack_verify', 'sync_capacity_weights', 'sync_live', 'sync_unit_runtime'],
      extras: {
        laneUnits: [
          {
            id: 'u-green',
            name: 'svc-green',
            slot_role: 'green',
            phase: 'running',
            is_active: true,
            artifactOnLive: true,
            ready_replicas: 1,
            desired_replicas: 1,
          },
          {
            id: 'u-blue',
            name: 'svc-blue',
            slot_role: 'blue',
            phase: 'running',
            is_active: false,
            artifactOnLive: true,
            ready_replicas: 2,
            desired_replicas: 3,
          },
        ],
      },
    })
    expect(guide?.title).toContain('等待')
    expect(guide?.currentStep).toBe(1)
    expect(guide?.primaryLabel).toContain('立即同步')
    expect(guide?.primaryAction).toBe('sync_live')
    expect(guide?.blueGreenBatch).toBeUndefined()
  })

  it('蓝绿：主侧缩容未降完时停在观察步', () => {
    const guide = resolveReleaseSessionNextStep({
      session: {
        ...baseSession,
        session_type: 'blue_green',
        progress: {
          verified: false,
          baseline_primary_slot_role: 'green',
        },
      },
      deployRows: [{ id: 'd1', status: 'success', deploy_unit_id: 'u-blue' }],
      operationalActions: ['deploy.scale', 'sync_live', 'sync_unit_runtime'],
      extras: {
        laneUnits: [
          {
            id: 'u-green',
            name: 'svc-green',
            slot_role: 'green',
            phase: 'running',
            artifactOnLive: true,
            ready_replicas: 2,
            desired_replicas: 1,
          },
          {
            id: 'u-blue',
            name: 'svc-blue',
            slot_role: 'blue',
            phase: 'running',
            artifactOnLive: true,
            ready_replicas: 2,
            desired_replicas: 2,
          },
        ],
      },
    })
    expect(guide?.title).toContain('缩容')
    expect(guide?.primaryAction).toBe('sync_live')
  })

  it('蓝绿：对侧已对齐后引导缩主版本侧', () => {
    const guide = resolveReleaseSessionNextStep({
      session: {
        ...baseSession,
        session_type: 'blue_green',
        progress: { verified: false, baseline_primary_slot_role: 'blue' },
      },
      deployRows: [{ id: 'd1', status: 'success', deploy_unit_id: 'u-green' }],
      operationalActions: ['deploy.roll', 'switch_traffic', 'ack_verify'],
      extras: {
        laneUnits: [
          {
            id: 'u-blue',
            slot_role: 'blue',
            phase: 'running',
            is_active: true,
            artifactOnLive: false,
            ready_replicas: 2,
            desired_replicas: 2,
          },
          {
            id: 'u-green',
            slot_role: 'green',
            phase: 'running',
            artifactOnLive: true,
            ready_replicas: 2,
            desired_replicas: 2,
          },
        ],
      },
    })
    expect(guide?.unitId).toBe('u-blue')
    expect(guide?.primaryLabel).toContain('缩主侧')
    expect(guide?.blueGreenBatch).toBe('shrink_primary')
  })

  it('灰度阶段：引导部署候选后配置白名单', () => {
    const guide = resolveReleaseSessionNextStep({
      session: {
        ...baseSession,
        session_type: 'gray',
        release_phase: 'gray',
        progress: {
          verified: false,
          whitelist_applied: false,
          ephemeral_gray_unit_id: 'u-gray',
        },
      },
      deployRows: [{ id: 'd1', status: 'success', deploy_unit_id: 'u-gray' }],
      operationalActions: ['deploy.roll', 'apply_whitelist', 'ack_verify', 'complete'],
      extras: {
        laneUnits: [
          {
            id: 'u-gray',
            name: 'tmp-gray',
            slot_role: 'gray',
            phase: 'running',
            artifactOnLive: true,
            _ephemeral: true,
          },
          { id: 'u-a', slot_role: 'slot_a', phase: 'running', artifactOnLive: false },
        ],
      },
    })
    expect(guide?.primaryAction).toBe('apply_whitelist')
    expect(guide?.title).toContain('白名单')
    expect(guide?.steps?.[0]).toContain('灰度')
  })

  it('灰度：白名单已生效后引导确认验证，更早的 ack 不算', () => {
    const guide = resolveReleaseSessionNextStep({
      session: {
        ...baseSession,
        session_type: 'gray',
        release_phase: 'gray',
        progress: {
          verified: true,
          gray_verified: false,
          whitelist_applied: true,
          admit_status: 'effective',
          ephemeral_gray_unit_id: 'u-gray',
        },
      },
      deployRows: [{ id: 'd1', status: 'success', deploy_unit_id: 'u-gray' }],
      operationalActions: ['deploy.roll', 'apply_whitelist', 'ack_verify', 'complete'],
      extras: {
        laneUnits: [
          {
            id: 'u-gray',
            name: 'tmp-gray',
            slot_role: 'gray',
            phase: 'running',
            artifactOnLive: true,
            _ephemeral: true,
          },
        ],
      },
    })
    expect(guide?.primaryAction).toBe('ack_verify')
    expect(guide?.title).toContain('确认验证')
    expect(guide?.currentStep).toBe(2)
  })

  it('灰度：验证完成后去部署主版本，不在这一步关闭会话', () => {
    const guide = resolveReleaseSessionNextStep({
      session: {
        ...baseSession,
        session_type: 'gray',
        release_phase: 'gray',
        progress: {
          verified: true,
          gray_verified: true,
          whitelist_applied: true,
          admit_status: 'effective',
          ephemeral_gray_unit_id: 'u-gray',
        },
      },
      deployRows: [{ id: 'd1', status: 'success', deploy_unit_id: 'u-gray' }],
      operationalActions: ['deploy.roll', 'ack_verify', 'complete'],
      extras: {
        admitStatus: 'effective',
        laneUnits: [
          {
            id: 'u-gray',
            name: 'tmp-gray',
            slot_role: 'gray',
            phase: 'running',
            artifactOnLive: true,
            _ephemeral: true,
          },
        ],
      },
    })
    expect(guide?.primaryAction).toBe('complete_session')
    expect(guide?.primaryLabel).toBe('完成灰度')
    expect(guide?.title).toContain('主版本')
    expect(guide?.steps?.at(-1)).toBe('完成灰度')
  })

  it('灰度：验证完成后规则已删除，仍去部署主版本，不再配置白名单', () => {
    const guide = resolveReleaseSessionNextStep({
      session: {
        ...baseSession,
        session_type: 'gray',
        release_phase: 'gray',
        progress: {
          verified: true,
          gray_verified: true,
          whitelist_applied: false,
          admit_status: 'deleted',
          ephemeral_gray_unit_id: 'u-gray',
        },
      },
      deployRows: [{ id: 'd1', status: 'success', deploy_unit_id: 'u-gray' }],
      operationalActions: ['deploy.roll', 'apply_whitelist', 'ack_verify', 'complete'],
      extras: {
        admitStatus: 'deleted',
        laneUnits: [
          {
            id: 'u-gray',
            name: 'tmp-gray',
            slot_role: 'gray',
            phase: 'running',
            artifactOnLive: true,
            _ephemeral: true,
          },
        ],
      },
    })
    expect(guide?.primaryAction).toBe('complete_session')
    expect(guide?.primaryLabel).toBe('完成灰度')
    expect(guide?.title).toContain('主版本')
  })

  it('灰度：验证完成后引导部署主版本，再切流量，全部切完才发布成功', () => {
    const slots = [
      {
        id: 'u-gray',
        name: 'tmp-gray',
        slot_role: 'gray',
        artifactOnLive: true,
        _ephemeral: true,
      },
      { id: 'u-a', name: 'slot-a', slot_role: 'slot_a', artifactOnLive: false, is_active: false, weight: 0 },
      { id: 'u-b', name: 'slot-b', slot_role: 'slot_b', artifactOnLive: false, is_active: true, weight: 100 },
    ]
    const session = {
      ...baseSession,
      session_type: 'gray',
      release_phase: 'gray',
      progress: {
        verified: true,
        gray_verified: true,
        admit_status: 'deleted',
        ephemeral_gray_unit_id: 'u-gray',
      },
    }
    const deploy = resolveReleaseSessionNextStep({
      session,
      deployRows: [{ id: 'd1', status: 'success', deploy_unit_id: 'u-gray' }],
      operationalActions: ['deploy.roll', 'apply_whitelist', 'ack_verify', 'complete'],
      extras: { laneUnits: slots },
    })
    expect(deploy?.primaryAction).toBe('redeploy_unit')
    expect(deploy?.primaryLabel).toBe('部署主版本')
    expect(deploy?.unitId).toBe('u-a')
    expect(deploy?.steps).toEqual([
      '部署灰度候选',
      '配置白名单',
      '确认验证',
      '部署主版本',
      '切流量观察',
      '主版本完成',
      '发布成功',
    ])
    expect(deploy?.currentStep).toBe(3)

    const shifting = resolveReleaseSessionNextStep({
      session,
      deployRows: [{ id: 'd1', status: 'success', deploy_unit_id: 'u-a' }],
      operationalActions: ['deploy.roll', 'promote_weight', 'complete'],
      extras: {
        laneUnits: slots.map((unit) => (unit.id === 'u-a' ? { ...unit, artifactOnLive: true, weight: 20 } : unit)),
      },
    })
    expect(shifting?.primaryAction).toBe('promote_weight')
    expect(shifting?.primaryLabel).toBe('切流量观察')
    expect(shifting?.currentStep).toBe(4)

    const done = resolveReleaseSessionNextStep({
      session,
      deployRows: [{ id: 'd1', status: 'success', deploy_unit_id: 'u-a' }],
      operationalActions: ['complete'],
      extras: {
        laneUnits: slots.map((unit) =>
          unit.id === 'u-a' ? { ...unit, artifactOnLive: true, weight: 100, is_active: true } : { ...unit, weight: 0, is_active: false },
        ),
      },
    })
    expect(done?.primaryAction).toBe('complete_session')
    expect(done?.primaryLabel).toBe('发布成功')
    expect(done?.finishRelease).toBe(true)
    expect(done?.currentStep).toBe(6)
  })

  it('逐台：暂停部署时引导继续下一批', () => {
    const guide = resolveReleaseSessionNextStep({
      session: {
        ...baseSession,
        session_type: 'sequential',
        progress: { verified: false },
      },
      deployRows: [
        { id: 'd1', status: 'paused', deploy_unit_id: 'unit-1', strategy: 'sequential' },
      ],
      operationalActions: ['deploy.roll', 'deploy.continue_batch', 'ack_verify'],
      extras: { artifactOnLive: false, unitId: 'unit-1' },
    })
    // common paused handler may catch first — either continue_batch path is OK
    expect(guide?.primaryAction).toBe('deploy.continue_batch')
    expect(guide?.primaryLabel).toMatch(/下一批/)
  })

  it('直发：全程带步骤条', () => {
    const guide = resolveReleaseSessionNextStep({
      session: { ...baseSession, session_type: 'direct' },
      deployRows: [],
      operationalActions: ['deploy.roll', 'ack_verify', 'complete'],
      extras: { artifactOnLive: false, unitId: 'unit-1' },
    })
    expect(guide?.steps).toEqual(['部署目标版本', '确认验证', '发布成功'])
    expect(guide?.currentStep).toBe(0)
  })

  it('正式阶段还留着 gray 类型时，不再引导配置白名单', () => {
    const guide = resolveReleaseSessionNextStep({
      session: {
        ...baseSession,
        session_type: 'gray',
        release_phase: 'formal',
        progress: { verified: false, whitelist_applied: false, required_phases: ['gray', 'formal'], finished_phases: ['gray'] },
      },
      deployRows: [{ id: 'd1', status: 'success', deploy_unit_id: 'u-gray' }],
      operationalActions: ['deploy.roll', 'apply_whitelist', 'switch_traffic', 'ack_verify', 'complete'],
      extras: { artifactOnLive: false },
    })
    expect(guide?.title).toBe('正式方式未开')
    expect(guide?.primaryAction).toBeUndefined()
  })

  it('进入正式但还没选方式时，不按直发引导', () => {
    const guide = resolveReleaseSessionNextStep({
      session: {
        ...baseSession,
        session_type: '',
        release_phase: 'formal',
        progress: { required_phases: ['pre', 'gray', 'formal'], finished_phases: ['pre', 'gray'] },
      },
      deployRows: [],
      operationalActions: [],
      extras: { artifactOnLive: false },
    })
    expect(guide?.title).toBe('正式方式未开')
    expect(guide?.primaryAction).toBeUndefined()
  })
})
