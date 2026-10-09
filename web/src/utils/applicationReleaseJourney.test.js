import { describe, expect, it } from 'vitest'
import {
  decorateApplicationReleaseNextStep,
  resolveReleaseEnvJourney,
} from './applicationReleaseJourney'

describe('resolveReleaseEnvJourney', () => {
  it('draft starts at 启动发版', () => {
    const j = resolveReleaseEnvJourney({ ticketStatus: 'draft' })
    expect(j.steps[0]).toBe('启动发版')
    expect(j.currentStep).toBe(0)
  })

  it('prod highlights 初始化槽 when missing', () => {
    const j = resolveReleaseEnvJourney({
      ticketStatus: 'in_progress',
      envKind: 'prod',
      hasEarlyPhases: true,
      isLast: true,
      hasBindings: true,
      missingPreCount: 2,
      wavePhase: 'pre',
      stageStatus: 'ready',
    })
    expect(j.steps).toEqual(['初始化槽', '预发', '灰度白名单验证', '正式切流', '验证', '通过后关单'])
    expect(j.currentStep).toBe(0)
  })

  it('prod gray is step 灰度, not 去发布', () => {
    const j = resolveReleaseEnvJourney({
      ticketStatus: 'in_progress',
      envKind: 'prod',
      hasEarlyPhases: true,
      isLast: true,
      hasBindings: true,
      wavePhase: 'gray',
      stageStatus: 'releasing',
    })
    expect(j.steps[j.currentStep]).toBe('灰度白名单验证')
  })

  it('test path uses 验证轨 and 晋升 when not last', () => {
    const j = resolveReleaseEnvJourney({
      ticketStatus: 'in_progress',
      envKind: 'test',
      isLast: false,
      hasBindings: true,
      stageStatus: 'verified',
      pendingTracks: 1,
      needsPromote: true,
    })
    expect(j.steps).toEqual(['绑定制品', '去发布', '验证轨', '晋升制品', '通过并推进'])
    expect(j.steps[j.currentStep]).toBe('验证轨')
  })

  it('dev skips 预发/灰度/验证轨 chip', () => {
    const j = resolveReleaseEnvJourney({
      ticketStatus: 'in_progress',
      envKind: 'dev',
      isLast: false,
      hasBindings: true,
      stageStatus: 'ready',
    })
    expect(j.steps).toEqual(['绑定制品', '去发布', '验证', '通过并推进'])
    expect(j.steps[j.currentStep]).toBe('去发布')
  })

  it('prod without early phases stays on the short formal path', () => {
    const j = resolveReleaseEnvJourney({
      ticketStatus: 'in_progress',
      envKind: 'prod',
      hasEarlyPhases: false,
      isLast: true,
      hasBindings: true,
      stageStatus: 'ready',
    })
    expect(j.steps[0]).toBe('绑定制品')
    expect(j.steps).not.toContain('初始化槽')
    expect(j.steps).not.toContain('补预发槽')
  })
})

describe('decorateApplicationReleaseNextStep', () => {
  it('maps alertType/desc onto session panel fields and replaces ol with env chips', () => {
    const out = decorateApplicationReleaseNextStep(
      {
        alertType: 'warning',
        title: '先补预发槽',
        desc: '生产要独立预发槽',
        hint: '不会自动建槽',
        steps: ['长文步骤一', '长文步骤二'],
        cta: { label: '去建预发槽' },
      },
      {
        ticketStatus: 'in_progress',
        envKind: 'prod',
        hasEarlyPhases: true,
        isLast: true,
        hasBindings: true,
        missingPreCount: 1,
        wavePhase: 'pre',
        stageStatus: 'ready',
      },
    )
    expect(out.type).toBe('warning')
    expect(out.description).toBe('生产要独立预发槽')
    expect(out.hint).toBe('不会自动建槽')
    expect(out.steps[0]).toBe('初始化槽')
    expect(out.currentStep).toBe(0)
    expect(out.cta.label).toBe('去建预发槽')
  })
})
