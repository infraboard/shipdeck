/** 发版单「下一步」环境路径。芯片文案按环境类型定制，高亮当前卡住点。 */

export function releaseEnvKind(kind) {
  const k = String(kind || '').toLowerCase()
  if (k === 'prod' || k === 'production') return 'prod'
  if (k === 'test' || k === 'testing') return 'test'
  if (k === 'integration' || k === 'int' || k === 'sit' || k === 'uat') return 'integration'
  if (k === 'dev' || k === 'development' || k === 'develop') return 'dev'
  if (k === 'pre' || k === 'staging' || k === 'preprod') return 'pre'
  if (k === 'dr' || k === 'disaster') return 'disaster'
  return k || 'other'
}

export function resolveReleaseEnvJourney(ctx = {}) {
  const ticketStatus = String(ctx.ticketStatus || '')
  if (ticketStatus === 'draft') {
    return {
      steps: ['启动发版', '焦点环境绑定制品', '去发布', '验证推进'],
      currentStep: 0,
    }
  }
  if (ticketStatus === 'completed' || ticketStatus === 'aborted' || ticketStatus === 'failed') {
    return { steps: ['发版路径', '关单'], currentStep: 1 }
  }

  const kind = releaseEnvKind(ctx.envKind)
  const prodLike = !!ctx.hasEarlyPhases
  const isLast = ctx.isLast !== false
  const close = isLast ? '通过后关单' : '通过并推进'
  const stageStatus = String(ctx.stageStatus || '')
  const hasBindings = !!ctx.hasBindings
  const admissionPending = !!ctx.admissionPending
  const missingPreCount = Number(ctx.missingPreCount || 0)
  const wavePhase = String(ctx.wavePhase || '').toLowerCase()
  const pendingTracks = Number(ctx.pendingTracks || 0)
  const needsPromote = !!ctx.needsPromote
  const hasOpenSessions = !!ctx.hasOpenSessions

  if (prodLike) {
    const steps = ['初始化槽', '预发', '灰度白名单验证', '正式切流', '验证', close]
    let currentStep = 1
    if (!hasBindings || admissionPending) currentStep = 1
    if (missingPreCount > 0 && (wavePhase === 'pre' || !wavePhase)) currentStep = 0
    else if (wavePhase === 'pre') currentStep = 1
    else if (wavePhase === 'gray') currentStep = 2
    else if (wavePhase === 'formal') {
      if (stageStatus === 'passed') currentStep = 5
      else if (stageStatus === 'verified') currentStep = pendingTracks > 0 ? 4 : 5
      else currentStep = 3
    }
    if (stageStatus === 'passed') currentStep = 5
    return { steps, currentStep }
  }

  if (kind === 'test' || kind === 'integration') {
    const steps = isLast
      ? ['绑定制品', '去发布', '验证轨', close]
      : ['绑定制品', '去发布', '验证轨', '晋升制品', close]
    return { steps, currentStep: formalCurrentStep({
      stepsLen: steps.length,
      isLast,
      hasBindings,
      admissionPending,
      stageStatus,
      hasOpenSessions,
      pendingTracks,
      needsPromote,
      trackIndex: 2,
      promoteIndex: isLast ? -1 : 3,
    }) }
  }

  const steps = ['绑定制品', '去发布', '验证', close]
  return {
    steps,
    currentStep: formalCurrentStep({
      stepsLen: steps.length,
      isLast,
      hasBindings,
      admissionPending,
      stageStatus,
      hasOpenSessions,
      pendingTracks: 0,
      needsPromote: false,
      trackIndex: 2,
      promoteIndex: -1,
    }),
  }
}

function formalCurrentStep({
  stepsLen,
  isLast,
  hasBindings,
  admissionPending,
  stageStatus,
  hasOpenSessions,
  pendingTracks,
  needsPromote,
  trackIndex,
  promoteIndex,
}) {
  if (!hasBindings) return 0
  if (admissionPending) return 1
  if (stageStatus === 'passed') return stepsLen - 1
  if (stageStatus === 'verified') {
    if (pendingTracks > 0) return trackIndex
    if (needsPromote && promoteIndex >= 0) return promoteIndex
    return stepsLen - 1
  }
  if (stageStatus === 'releasing' || hasOpenSessions) return 1
  if (stageStatus === 'ready' || stageStatus === 'pending') return 1
  return Math.min(1, stepsLen - 1)
}

export function decorateApplicationReleaseNextStep(guide, ctx = {}) {
  if (!guide) return null
  const journey = resolveReleaseEnvJourney(ctx)
  return {
    type: guide.alertType || guide.type || 'info',
    title: guide.title || '',
    description: guide.desc || guide.description || '',
    hint: guide.hint || '',
    steps: journey.steps,
    currentStep: journey.currentStep,
    cta: guide.cta || null,
    secondaryCta: guide.secondaryCta || null,
  }
}
