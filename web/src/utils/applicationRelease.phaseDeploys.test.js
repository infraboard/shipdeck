import { describe, expect, it } from 'vitest'
import {
  phaseDeployTagColor,
  resolvePhaseDeploys,
  sessionPhasesForDisplay,
} from './applicationReleasePhaseDeploys'

describe('sessionPhasesForDisplay', () => {
  it('dev/test empty list is formal only', () => {
    expect(sessionPhasesForDisplay([])).toEqual(['formal'])
  })

  it('prod keeps pre gray formal', () => {
    expect(sessionPhasesForDisplay(['pre', 'gray', 'formal'])).toEqual(['pre', 'gray', 'formal'])
  })
})

describe('resolvePhaseDeploys', () => {
  it('uses hydrated slot alignment', () => {
    const rows = resolvePhaseDeploys({
      requiredPhases: ['pre', 'gray', 'formal'],
      phaseDeploys: [
        { phase: 'pre', aligned: true },
        { phase: 'gray', aligned: false },
        { phase: 'formal', unknown: true },
      ],
    })
    expect(rows.map((r) => r.state)).toEqual(['aligned', 'pending', 'unknown'])
    expect(phaseDeployTagColor('aligned')).toBe('green')
  })

  it('dev only shows formal', () => {
    const rows = resolvePhaseDeploys({
      requiredPhases: ['formal'],
      liveAligned: true,
    })
    expect(rows).toEqual([{ phase: 'formal', state: 'aligned' }])
  })
})
