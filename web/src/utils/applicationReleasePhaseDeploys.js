/** 成员表制品列：按环境 required_phases 展示，空则只有正式。 */
export function sessionPhasesForDisplay(required = []) {
  const seen = new Set()
  for (const item of required || []) {
    const key = String(item || '').toLowerCase().trim()
    if (key === 'pre' || key === 'gray' || key === 'formal') seen.add(key)
  }
  const out = []
  for (const key of ['pre', 'gray', 'formal']) {
    if (seen.has(key) || key === 'formal') out.push(key)
  }
  return out
}

export function resolvePhaseDeploys({
  requiredPhases,
  phaseDeploys,
  liveAligned,
  finishedPhases,
  phaseDeployCount,
  releasePhase,
} = {}) {
  const phases = sessionPhasesForDisplay(requiredPhases)
  const byPhase = {}
  for (const item of phaseDeploys || []) {
    const key = String(item?.phase || '').toLowerCase()
    if (key) byPhase[key] = item
  }
  const finished = new Set((finishedPhases || []).map((p) => String(p).toLowerCase()))
  const current = String(releasePhase || '').toLowerCase()
  const rank = { pre: 0, gray: 1, formal: 2 }
  return phases.map((phase) => {
    const row = byPhase[phase]
    if (row) {
      let state = 'pending'
      if (row.aligned) state = 'aligned'
      else if (row.missing_slot) state = 'missing'
      else if (row.unknown) state = 'unknown'
      return { phase, state }
    }
    let state = 'pending'
    if (phase === 'formal' && liveAligned) state = 'aligned'
    else if (finished.has(phase)) state = 'aligned'
    else if (phase === 'pre' && (Number(phaseDeployCount) > 0 || (rank[current] ?? -1) > 0)) {
      state = 'aligned'
    } else if (phase === 'gray' && (current === 'formal' || finished.has('formal'))) {
      state = 'aligned'
    }
    return { phase, state }
  })
}

export function phaseDeployTagColor(state) {
  if (state === 'aligned') return 'green'
  if (state === 'missing') return 'orangered'
  return 'gray'
}

export function phaseDeployTagHint(state) {
  if (state === 'aligned') return '该阶段槽已是本单制品'
  if (state === 'missing') return '该阶段槽还不存在'
  if (state === 'unknown') return '未读到该阶段槽线上制品'
  return '该阶段槽还不是本单制品'
}
