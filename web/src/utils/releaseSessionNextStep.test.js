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
const { releaseSessionProgressLabel, releaseSessionBlockReason } = await import('./releaseSession')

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
            name: 'demo-canary',
            slot_role: 'canary',
            phase: 'running',
            artifactOnLive: false,
            artifactBehind: true,
            ready_replicas: 2,
          },
          {
            id: 'u-a',
            name: 'demo-stable',
            slot_role: 'stable',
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
            name: 'demo-canary',
            slot_role: 'canary',
            phase: 'running',
            artifactOnLive: true,
            ready_replicas: 2,
          },
          {
            id: 'u-a',
            name: 'demo-stable',
            slot_role: 'stable',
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
            slot_role: 'canary',
            phase: 'running',
            artifactOnLive: true,
          },
          {
            id: 'u-a',
            slot_role: 'stable',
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
          { id: 'u-b', slot_role: 'canary', phase: 'running', artifactOnLive: true },
          { id: 'u-a', slot_role: 'stable', phase: 'running', artifactOnLive: true },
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
          { id: 'u-b', slot_role: 'canary', phase: 'running', artifactOnLive: true },
          { id: 'u-a', slot_role: 'stable', phase: 'running', artifactOnLive: true },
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

  it('灰度：验证完成后本阶段即结束，引导里不再出现正式阶段的操作', () => {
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
          { id: 'u-gray', name: 'tmp-gray', slot_role: 'gray', phase: 'running', artifactOnLive: true, _ephemeral: true },
        ],
      },
    })
    // 灰度的 DoD = 候选已验证；确认后本阶段结束（正式发布属于「正式」阶段）
    expect(guide?.primaryAction).toBe('complete_session')
    expect(guide?.primaryLabel).toBe('完成灰度白名单验证')
    expect(guide?.title).toContain('进入正式')
    expect(guide?.steps?.at(-1)).toBe('灰度白名单验证完成')
    // 不得把正式阶段的操作当成灰度本阶段的步骤
    expect(guide?.steps || []).not.toContain('部署主版本')
    expect(guide?.steps || []).not.toContain('发布成功')
  })

  it('灰度：白名单规则被删也不改变"本阶段结束"，且不出现正式阶段操作', () => {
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
          { id: 'u-gray', name: 'tmp-gray', slot_role: 'gray', phase: 'running', artifactOnLive: true, _ephemeral: true },
        ],
      },
    })
    expect(guide?.primaryAction).toBe('complete_session')
    expect(guide?.primaryLabel).toBe('完成灰度白名单验证')
    expect(guide?.title).toContain('进入正式')
    expect(guide?.description || '').not.toContain('部署主版本')
  })

  it('回归守卫：预发阶段在任何进度下都不得出现灰度/正式阶段的操作', () => {
    // 预发阶段（PRE_STEPS）本就应该只包含预发自己的事，并以「完成预发」收尾；
    // 灰度阶段曾经被污染（把正式阶段的操作写进本阶段），所以这里同样用守卫钉住。
    const laterTokens = ['部署灰度候选', '配置白名单', '灰度白名单验证完成', '部署主版本', '切流量观察', '主版本完成', '发布成功', '新版本槽']
    const progressStates = [
      {},
      { verified: true },
      { verified: true, pre_verified: true },
    ]
    for (const progress of progressStates) {
      const guide = resolveReleaseSessionNextStep({
        session: {
          ...baseSession,
          session_type: 'gray',
          release_phase: 'pre',
          progress,
        },
        deployRows: [{ id: 'd1', status: 'success', deploy_unit_id: 'u-pre' }],
        operationalActions: ['deploy.roll', 'ack_verify', 'complete'],
        extras: {
          laneUnits: [
            { id: 'u-pre', name: 'pre-slot', slot_role: 'gray', artifactOnLive: true, _ephemeral: true },
          ],
        },
      })
      const visible = [guide?.title || '', guide?.description || '', ...(guide?.steps || [])].join(' | ')
      for (const token of laterTokens) {
        expect(visible, `预发阶段的引导里出现了后续阶段的操作「${token}」：${visible}`).not.toContain(token)
      }
      // 预发的出口必须是"完成预发"（阶段结束），而不是发布成功
      if (guide?.steps?.length) {
        expect(guide.steps.at(-1)).toBe('完成预发')
      }
    }
  })

  it('正式阶段：蓝绿次序必须表达"新槽扩起来 → 全量切流并关闭旧槽 → 验证 → 发布成功"', () => {
    // 行业惯例：正式发布先让新版本进空闲槽（旧槽继续接流量 = 回滚窗口），
    // 再把流量全量切到新版本并把旧槽缩到 0（= 关闭旧槽），验证后才算发布成功。
    // 这里钉住"旧槽关闭"这一语义必须在步骤里可见，且发布成功必须是最后一步。
    const session = {
      ...baseSession,
      session_type: 'gray',
      release_phase: 'formal',
      progress: { active_slot_role: 'slot_b', baseline_primary_slot_role: 'slot_a' },
    }
    const guide = resolveReleaseSessionNextStep({
      session,
      deployRows: [],
      operationalActions: ['deploy.roll', 'ack_verify', 'complete', 'sync_capacity_weights'],
      extras: {
        laneUnits: [
          { id: 'u-a', name: 'slot-a', slot_role: 'slot_a', artifactOnLive: true, is_active: false, weight: 0, desired_replicas: 0, ready_replicas: 0 },
          { id: 'u-b', name: 'slot-b', slot_role: 'slot_b', artifactOnLive: true, is_active: true, weight: 100, desired_replicas: 2, ready_replicas: 2 },
        ],
      },
    })
    const steps = guide?.steps || []
    if (steps.length) {
      const closedIdx = steps.findIndex((s) => String(s).includes('旧槽关闭'))
      const releaseIdx = steps.findIndex((s) => String(s) === '发布成功')
      expect(closedIdx, `步骤里应体现"旧槽关闭"：${steps.join(' | ')}`).toBeGreaterThanOrEqual(0)
      expect(releaseIdx, '发布成功必须是最后一步').toBe(steps.length - 1)
      expect(closedIdx).toBeLessThan(releaseIdx)
    }
  })

  it('回归守卫：灰度阶段在任何进度下都不得出现正式阶段的操作', () => {
    const formalTokens = ['部署主版本', '切流量观察', '主版本完成', '发布成功', '新版本槽']
    const slots = [
      { id: 'u-gray', name: 'tmp-gray', slot_role: 'gray', artifactOnLive: true, _ephemeral: true },
      { id: 'u-a', name: 'slot-a', slot_role: 'slot_a', artifactOnLive: false, is_active: false, weight: 0 },
      { id: 'u-b', name: 'slot-b', slot_role: 'slot_b', artifactOnLive: false, is_active: true, weight: 100 },
    ]
    // 覆盖灰度阶段的关键进度组合：未部署 / 已部署未配白名单 / 白名单已生效 / 验证通过
    const progressStates = [
      {},
      { whitelist_applied: true, admit_status: 'effective' },
      { whitelist_applied: true, admit_status: 'effective', verified: true },
      { whitelist_applied: true, admit_status: 'effective', verified: true, gray_verified: true },
    ]
    for (const progress of progressStates) {
      const guide = resolveReleaseSessionNextStep({
        session: {
          ...baseSession,
          session_type: 'gray',
          release_phase: 'gray',
          progress: { ...progress, ephemeral_gray_unit_id: 'u-gray' },
        },
        deployRows: [{ id: 'd1', status: 'success', deploy_unit_id: 'u-gray' }],
        operationalActions: ['deploy.roll', 'apply_whitelist', 'ack_verify', 'complete'],
        extras: { laneUnits: slots, admitStatus: progress.admit_status },
      })
      const visible = [
        guide?.title || '',
        guide?.description || '',
        ...(guide?.steps || []),
      ].join(' | ')
      for (const token of formalTokens) {
        expect(visible, `灰度阶段的引导里出现了正式阶段的操作「${token}」：${visible}`).not.toContain(token)
      }
    }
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
    expect(guide?.title).toBe('待定正式方式')
    expect(guide?.primaryAction).toBeUndefined()
  })

  it('进入正式但部署单元档案不明确、还没选方式时，不按直发引导', () => {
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
    expect(guide?.title).toBe('待定正式方式')
    expect(guide?.primaryAction).toBeUndefined()
  })

  // 真实踩到：灰度做完点「完成灰度」，后端因为"等本环境其他服务完成灰度（0/7）"把会话留在灰度
  // （设计如此）。界面若继续渲染"完成灰度"，用户只会反复点同一个按钮，并得出"灰度流程走不通"的结论。
  it('灰度：被"等本环境其他服务"挡住时，下一步如实说在等谁，而不是继续让人点完成灰度', () => {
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
          required_phases: ['pre', 'gray', 'formal'],
          block_reason: '等待其他服务完成灰度（0/7）',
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
    expect(guide?.title).toContain('等本环境其他服务')
    expect(guide?.description).toContain('等待其他服务完成灰度（0/7）')
    expect(guide?.description).toContain('不要标「发布失败」')
    // 不能把"完成灰度"再摆到主按钮上：那一步用户已经做完了
    expect(guide?.primaryLabel).not.toBe('完成灰度白名单验证')
    expect(guide?.primaryAction).toBe('sync_live')
  })

  it('灰度：必选验证没齐时也按阻塞原因引导（不再显示本阶段步骤）', () => {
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
          required_phases: ['pre', 'gray', 'formal'],
          block_reason: '灰度的必选验证还没过（入口连通）',
        },
      },
      deployRows: [{ id: 'd1', status: 'success', deploy_unit_id: 'u-gray' }],
      operationalActions: ['deploy.roll', 'ack_verify', 'complete'],
      extras: { admitStatus: 'effective' },
    })
    expect(guide?.description).toContain('灰度的必选验证还没过（入口连通）')
    expect(guide?.primaryAction).toBe('sync_live')
  })

  it('部署失败比阶段阻塞更急：仍优先引导重试', () => {
    const guide = resolveReleaseSessionNextStep({
      session: {
        ...baseSession,
        session_type: 'gray',
        release_phase: 'gray',
        progress: { required_phases: ['pre', 'gray', 'formal'], block_reason: '等待其他服务完成灰度（0/7）' },
      },
      deployRows: [
        {
          id: 'd1',
          status: 'failed',
          deploy_unit_id: 'u-gray',
          message: 'native executor: 镜像拉取失败',
        },
      ],
      operationalActions: ['deploy.roll', 'retry_deploy'],
      extras: {},
    })
    expect(guide?.primaryAction).toBe('retry_deploy')
  })

  // 阶段提示会被灰度槽清理这类例行步骤改写，阻塞原因必须单独存放并优先展示，
  // 否则用户看不到真正卡在哪（实测：卡在"等待其他服务完成灰度（0/7）"，界面只显示"灰度规则已删除"）。
  it('进度摘要优先显示阻塞原因，而不是被例行步骤改写的阶段提示', () => {
    const record = {
      status: 'awaiting_user',
      message: '灰度规则已删除，带标请求不再进入临时槽',
      progress: {
        phase_hint: '灰度规则已删除，带标请求不再进入临时槽',
        block_reason: '等待其他服务完成灰度（0/7）',
      },
    }
    expect(releaseSessionBlockReason(record)).toBe('等待其他服务完成灰度（0/7）')
    expect(releaseSessionProgressLabel(record)).toBe('等待其他服务完成灰度（0/7）')
  })

  it('没有阻塞原因时进度摘要仍然读阶段提示', () => {
    const record = {
      status: 'awaiting_user',
      progress: { phase_hint: 'verified' },
    }
    expect(releaseSessionBlockReason(record)).toBe('')
    expect(releaseSessionProgressLabel(record)).toBe('验证已通过')
  })

  // 灰度（A/B 双槽交替，slot_rollout）。与金丝雀的区别：新槽先起整版，权重 0%→100%，旧槽退场。
  describe('灰度（slot_rollout，A/B 双槽）', () => {
    const slotUnits = [
      {
        id: 'u-a',
        name: 'svc-slot-a',
        slot_role: 'slot_a',
        phase: 'running',
        artifactOnLive: false,
        ready_replicas: 2,
        desired_replicas: 2,
      },
      {
        id: 'u-b',
        name: 'svc-slot-b',
        slot_role: 'slot_b',
        phase: 'running',
        artifactOnLive: false,
        ready_replicas: 0,
        desired_replicas: 0,
      },
    ]

    it('第 1 步：新槽未落地本场版本时先部署新槽', () => {
      const guide = resolveReleaseSessionNextStep({
        session: {
          ...baseSession,
          session_type: 'slot_rollout',
          progress: { verified: false, baseline_primary_slot_role: 'slot_a', canary_weight: 0 },
        },
        deployRows: [],
        operationalActions: ['deploy.roll', 'deploy.scale', 'promote_weight', 'ack_verify', 'complete'],
        extras: { laneUnits: slotUnits },
      })
      expect(guide?.unitId).toBe('u-b')
      expect(guide?.title).toContain('新槽部署')
      expect(guide?.primaryAction).toBe('redeploy_unit')
      expect(guide?.steps?.[0]).toContain('新槽')
    })

    it('第 2 步：新槽就绪后引导放量到 100%', () => {
      const guide = resolveReleaseSessionNextStep({
        session: {
          ...baseSession,
          session_type: 'slot_rollout',
          progress: { verified: false, baseline_primary_slot_role: 'slot_a', canary_weight: 25 },
        },
        deployRows: [{ id: 'd1', status: 'success', deploy_unit_id: 'u-b' }],
        operationalActions: ['deploy.roll', 'deploy.scale', 'promote_weight', 'ack_verify', 'complete'],
        extras: {
          laneUnits: [
            { ...slotUnits[0] },
            { ...slotUnits[1], artifactOnLive: true, ready_replicas: 2, desired_replicas: 2 },
          ],
        },
      })
      expect(guide?.primaryAction).toBe('promote_weight')
      expect(guide?.title).toContain('放量')
      expect(guide?.currentStep).toBe(1)
    })

    it('第 3 步：权重到 100% 后引导旧槽缩到 0', () => {
      const guide = resolveReleaseSessionNextStep({
        session: {
          ...baseSession,
          session_type: 'slot_rollout',
          progress: { verified: false, baseline_primary_slot_role: 'slot_a', canary_weight: 100 },
        },
        deployRows: [{ id: 'd1', status: 'success', deploy_unit_id: 'u-b' }],
        operationalActions: ['deploy.roll', 'deploy.scale', 'promote_weight', 'ack_verify', 'complete'],
        extras: {
          laneUnits: [
            { ...slotUnits[0] },
            { ...slotUnits[1], artifactOnLive: true, ready_replicas: 2, desired_replicas: 2 },
          ],
        },
      })
      expect(guide?.unitId).toBe('u-a')
      expect(guide?.title).toContain('旧槽缩到 0')
      expect(guide?.blueGreenBatch).toBe('shrink_primary')
    })

    it('第 5 步：权重 100% 且已验证时可直接发布成功', () => {
      const guide = resolveReleaseSessionNextStep({
        session: {
          ...baseSession,
          session_type: 'slot_rollout',
          progress: { verified: true, baseline_primary_slot_role: 'slot_a', canary_weight: 100 },
        },
        deployRows: [{ id: 'd1', status: 'success', deploy_unit_id: 'u-b' }],
        operationalActions: ['deploy.roll', 'deploy.scale', 'ack_verify', 'complete'],
        extras: {
          laneUnits: [
            { ...slotUnits[0], ready_replicas: 0, desired_replicas: 0 },
            { ...slotUnits[1], artifactOnLive: true, ready_replicas: 2, desired_replicas: 2 },
          ],
        },
      })
      expect(guide?.primaryAction).toBe('complete_session')
      expect(guide?.primaryLabel).toBe('发布成功')
      expect(guide?.currentStep).toBe(4)
    })
  })
})
