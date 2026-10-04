import { isReleaseSessionActive, releaseSessionLedgerSummary } from '@/utils/releaseSession'
import {
  ENTRY_TEST_GRAY,
  ENTRY_TEST_PRE,
  ENTRY_TEST_SERVING,
  entryTestLabel,
} from '@/utils/entryTest'
import {
  canRetryDeploy,
  deployAttentionMessage,
  diagnoseDeployIssue,
  isNativeDeployExecution,
  isTerminalDeployStatus,
} from '@/utils/serviceDeploy'

export {
  canAdvanceDeploy,
  canRedeployAfterFailure,
  canRetryDeploy,
  canSyncDeploy,
  deployAttentionMessage,
  isNativeDeployExecution,
  isTerminalDeployStatus,
} from '@/utils/serviceDeploy'

const EXIT_HINT =
  '若无法继续，可点「发布失败」结束本场（关联流水线按失败继续），或「取消发布」放弃。'

function withExitOptions(guide, { includeCancel = false } = {}) {
  if (!guide) return guide
  const out = { ...guide }
  if (!out.tertiaryLabel) {
    out.tertiaryLabel = '发布失败'
    out.tertiaryAction = 'fail_session'
  }
  if (includeCancel && !out.quaternaryLabel) {
    out.quaternaryLabel = '取消发布'
    out.quaternaryAction = 'cancel_session'
  }
  if (out.description && !out.description.includes('发布失败')) {
    out.description = `${out.description} ${EXIT_HINT}`
  }
  return out
}

function withSteps(guide, steps, currentStep) {
  if (!guide || !steps?.length) return guide
  return { ...guide, steps, currentStep: Math.max(0, currentStep) }
}

/**
 * 已结束的发布会话顶部指引。
 * 规则：有可行动作（流水线回跳）或非空结论摘要才展示；纯「已办结」空横幅不展示（Hero + 过程 Tab 已覆盖）。
 */
export function resolveSessionEndedGuide(session, extras = {}) {
  if (!session || isReleaseSessionActive(session.status)) return null
  const status = session.status
  const msg = String(session.message || '').trim()
  const hasPipeline = Boolean(session.task_id || session.pipeline_task_id)
  const summary = buildSessionEndedSummary(session)
  const hasVisibility = Boolean(summary)
  const genericCompletedMsg = !msg || msg === '已办结' || msg === 'completed'
  const fromRelease = Boolean(session.application_release_id)
  const unitId = extras.unitId || session.deploy_unit_id || ''

  if (status === 'completed') {
    if (!hasPipeline && !hasVisibility && genericCompletedMsg && !fromRelease && !unitId) return null
    const fromReleaseDesc =
      '本场发布已结束。请回发版单标记验证 / 通过并推进；再打开部署单元看「这次发布」和访问地址。'
    return {
      type: 'success',
      title: fromRelease
        ? '本场已成功，回发版单继续'
        : hasPipeline
          ? '发布已成功，可回到流水线'
          : '本场发布已成功',
      description: fromRelease
        ? [summary, !genericCompletedMsg ? msg : '', fromReleaseDesc].filter(Boolean).join('。')
        : [summary, !genericCompletedMsg ? msg : ''].filter(Boolean).join('。') ||
          summary ||
          (hasPipeline ? '本场发布已成功结束，可回到流水线继续后续步骤。' : msg),
      showPipelineLink: hasPipeline,
      showTimelineLink: hasVisibility,
      showBackLink: !fromRelease,
      showReleaseLink: fromRelease,
      showUnitLink: Boolean(unitId),
      unitId,
      applicationReleaseId: session.application_release_id || '',
    }
  }
  if (status === 'failed') {
    return {
      type: 'error',
      title: '本场已标为发布失败',
      description: [summary, msg || '本场未成功完成，关联流水线已按失败策略继续。']
        .filter(Boolean)
        .join('。'),
      showPipelineLink: hasPipeline,
      showTimelineLink: hasVisibility,
      showBackLink: true,
      showReleaseLink: fromRelease,
      showUnitLink: Boolean(unitId),
      unitId,
      applicationReleaseId: session.application_release_id || '',
    }
  }
  if (status === 'cancelled') {
    return {
      type: 'warning',
      title: '本场发布已取消',
      description: [summary, msg || '本场已取消，关联流水线已按失败策略处理。']
        .filter(Boolean)
        .join('。'),
      showPipelineLink: hasPipeline,
      showTimelineLink: hasVisibility,
      showBackLink: true,
      showReleaseLink: fromRelease,
      showUnitLink: Boolean(unitId),
      unitId,
      applicationReleaseId: session.application_release_id || '',
    }
  }
  return null
}

export function buildSessionEndedSummary(session) {
  return releaseSessionLedgerSummary(session)
}

function findUnitByRoles(units, roles) {
  const set = new Set(roles)
  return (units || []).find((u) => set.has(String(u?.slot_role || '').trim())) || null
}

function unitHasTarget(unit) {
  return Boolean(unit?.artifactOnLive)
}

function unitLooksRunning(unit) {
  if (!unit) return false
  const phase = String(unit.phase || '').toLowerCase()
  if (phase === 'running' || phase === 'ready' || phase === 'available') return true
  const ready = Number(unit.ready_replicas)
  return Number.isFinite(ready) && ready > 0
}

function hasDeploySuccessOn(deploys, unitId) {
  if (!unitId) return false
  return (deploys || []).some((d) => d?.deploy_unit_id === unitId && d.status === 'success')
}

function fromReleaseSession(session) {
  return Boolean(session?.application_release_id)
}

function completeGuide(session, { steps, currentStep, title, description } = {}) {
  const defaultDesc = fromReleaseSession(session)
    ? '可以把本场标为发布成功并结束。结束后回发版单继续推进下一环境。'
    : '可以把本场标为发布成功并结束。'
  return withSteps(
    {
      type: 'success',
      title: title || '本场已部署并验证通过',
      description: description || defaultDesc,
      primaryLabel: '发布成功',
      primaryAction: 'complete_session',
      secondaryLabel: '查看部署记录',
      secondaryAction: 'tab_deploys',
    },
    steps,
    currentStep,
  )
}

function unitLabel(unit, fallback) {
  if (!unit) return fallback
  return unit.name || unit.slot_role || fallback
}

/** 蓝绿：主流量侧 vs 对侧（先扩新版本的一侧）。capacityPrimaryRole 为开场钉死的旧侧，不随接流翻转。 */
export function pickBlueGreenSides(units, capacityPrimaryRole, activeRole) {
  const blue = findUnitByRoles(units, ['blue'])
  const green = findUnitByRoles(units, ['green'])
  const slotA = findUnitByRoles(units, ['slot_a'])
  const slotB = findUnitByRoles(units, ['slot_b'])
  const pair = [blue, green].filter(Boolean)
  const slots = pair.length >= 2 ? pair : [slotA, slotB].filter(Boolean)
  if (!slots.length) return { primary: null, opposite: null }

  const pinned = String(capacityPrimaryRole || '').trim()
  const role = pinned || String(activeRole || '').trim()
  const primary =
    (pinned ? slots.find((u) => String(u.slot_role || '').trim() === pinned) : null) ||
    (!pinned ? slots.find((u) => u?.is_active) : null) ||
    (role ? slots.find((u) => String(u.slot_role || '').trim() === role) : null) ||
    blue ||
    slotA ||
    slots[0]
  const opposite = slots.find((u) => u && u.id !== primary?.id) || null
  return { primary, opposite }
}

/**
 * 发布会话详情页「下一步」指引（按优先级返回一条）。
 * extras.laneUnits：泳道单元摘要（slot_role / artifactOnLive / phase），供多槽类型定制引导。
 */
export function resolveReleaseSessionNextStep({ session, deployRows, operationalActions, extras = {} }) {
  if (!session) return null
  const status = session.status
  if (!['open', 'awaiting_user'].includes(status)) return null

  const actions = operationalActions || []
  const deploys = (deployRows || []).filter(Boolean)
  const activeDeploys = deploys.filter((d) => !isTerminalDeployStatus(d.status))
  const hasSessionSuccess = deploys.some((d) => d.status === 'success')
  const artifactOnLive = extras.artifactOnLive === true
  const primaryUnitId =
    String(extras.unitId || session.deploy_unit_id || '').trim() ||
    deploys.find((d) => d.deploy_unit_id)?.deploy_unit_id ||
    ''

  const common = resolveCommonDeployGuides({
    session,
    actions,
    deploys,
    activeDeploys,
  })
  if (common) return rewritePhaseAdvance(common, session)

  const phase = String(session.release_phase || '').trim().toLowerCase()
  const type = String(session.session_type || '').trim()
  if (phase === 'formal' && !isFormalMode(type)) {
    return {
      type: 'info',
      title: '正式方式未开',
      description:
        '回到发版单，在这一服务行点「选择正式方式」。方式按部署单元档案写入，选定后不再改。多个服务可以在正式阶段走全链路。',
    }
  }

  const resolvedType = type || 'direct'
  const ctx = {
    session,
    actions,
    deploys,
    activeDeploys,
    hasSessionSuccess,
    artifactOnLive,
    primaryUnitId,
    extras,
    status,
  }

  if (phase === 'gray') return rewritePhaseAdvance(resolveGrayNextStep(ctx), session)
  if (resolvedType === 'canary') return rewritePhaseAdvance(resolveCanaryNextStep(ctx), session)
  if (resolvedType === 'blue_green') return rewritePhaseAdvance(resolveBlueGreenNextStep(ctx), session)
  if (resolvedType === 'sequential') return rewritePhaseAdvance(resolveSequentialNextStep(ctx), session)
  return rewritePhaseAdvance(resolveDirectNextStep(ctx), session)
}

function isFormalMode(type) {
  const value = String(type || '').trim()
  return value !== '' && value !== 'gray'
}

function sessionPhaseName(phase) {
  const key = String(phase || '').trim().toLowerCase()
  if (key === 'pre') return '预发'
  if (key === 'gray') return '灰度'
  if (key === 'formal') return '正式'
  return ''
}

function nextRequiredPhase(session) {
  const phases = session?.progress?.required_phases || []
  const cur = String(session?.release_phase || '').trim().toLowerCase()
  const idx = phases.findIndex((item) => String(item).toLowerCase() === cur)
  if (idx >= 0 && idx + 1 < phases.length) return String(phases[idx + 1]).toLowerCase()
  // 预发、灰度不是会话的结束。列表没写出下一步时，仍进入正式去发主版本。
  if (cur === 'pre' || cur === 'gray') return 'formal'
  return ''
}

function rewritePhaseAdvance(guide, session) {
  if (guide?.finishRelease) return guide
  const next = nextRequiredPhase(session)
  const currentName = sessionPhaseName(session?.release_phase)
  if (!guide || !next || !currentName) return guide
  const nextName = sessionPhaseName(next)
  const out = { ...guide }
  const advancing = out.primaryAction === 'complete_session' || out.primaryLabel === '发布成功'
  if (advancing) {
    out.primaryLabel = `完成${currentName}`
    out.title = `${currentName}完成，进入${nextName}`
    if (String(session?.release_phase || '').toLowerCase() === 'gray' && next === 'formal') {
      out.title = '灰度完成，去部署主版本'
      out.primaryLabel = '完成灰度'
      out.description =
        '白名单验证已经做完。主版本还没发。完成灰度后进入正式，把承接流量的槽升到本场版本。全部发完才关闭会话。'
    } else {
      out.description = `${currentName}结束后进入${nextName}。其他服务或这一步的必选验证没齐时，会话会停在${currentName}等待。`
    }
    if (Array.isArray(out.steps)) {
      out.steps = out.steps.map((step) => (step === '发布成功' ? `完成${currentName}` : step))
    }
  }
  return out
}

function resolveCommonDeployGuides({ session, actions, deploys, activeDeploys }) {
  const failedDeploy = deploys.find((d) => d.status === 'failed')
  if (failedDeploy) {
    const diag = diagnoseDeployIssue(failedDeploy)
    const retryable = canRetryDeploy(failedDeploy)
    const unitId = failedDeploy.deploy_unit_id
    if (retryable) {
      return {
        type: 'error',
        title: diag?.title || '部署失败',
        description:
          diag?.description ||
          failedDeploy.message ||
          '部署未成功。可重试，或将本场标为「发布失败」结束。',
        primaryLabel: '重试部署',
        primaryAction: 'retry_deploy',
        deployId: failedDeploy.id,
        secondaryLabel: '查看失败原因',
        secondaryAction: 'deploy_detail',
        unitId,
        tertiaryLabel: '发布失败',
        tertiaryAction: 'fail_session',
      }
    }
    return {
      type: 'error',
      title: diag?.title || '部署失败',
      description:
        diag?.description ||
        failedDeploy.message ||
        '部署失败。可对该单元重新部署，或将本场标为「发布失败」。',
      primaryLabel: unitId ? '重新部署' : '查看失败原因',
      primaryAction: unitId ? 'redeploy_unit' : 'deploy_detail',
      deployId: failedDeploy.id,
      unitId,
      secondaryLabel: unitId ? '查看失败原因' : '打开部署单元',
      secondaryAction: unitId ? 'deploy_detail' : 'unit_detail',
      tertiaryLabel: '发布失败',
      tertiaryAction: 'fail_session',
    }
  }

  const pendingDeploy = activeDeploys.find((d) => d.status === 'pending')
  if (pendingDeploy) {
    const hasPipelineTask = Boolean(pendingDeploy.pipeline_task_id)
    const base = !hasPipelineTask
      ? {
          type: 'warning',
          title: '部署待启动',
          description: isNativeDeployExecution(pendingDeploy)
            ? '当前将通过 K8s 原生执行器直接发布（无需 Pipeline）。请点击「同步并启动」。'
            : 'K8s 部署默认可直连集群执行，无需 Pipeline。请点击「同步并启动」；若长时间无进展，可标为发布失败。',
          primaryLabel: '同步并启动',
          primaryAction: 'sync_deploy',
          deployId: pendingDeploy.id,
          secondaryLabel: '查看部署详情',
          secondaryAction: 'deploy_detail',
          unitId: pendingDeploy.deploy_unit_id,
        }
      : {
          type: 'info',
          title: '部署等待流水线执行',
          description:
            deployAttentionMessage(pendingDeploy) ||
            '流水线任务已创建，可同步部署状态或打开流水线任务查看进度。',
          primaryLabel: '同步部署状态',
          primaryAction: 'sync_deploy',
          deployId: pendingDeploy.id,
          secondaryLabel: pendingDeploy.pipeline_task_id ? '打开流水线' : '查看部署详情',
          secondaryAction: pendingDeploy.pipeline_task_id ? 'pipeline_task' : 'deploy_detail',
          unitId: pendingDeploy.deploy_unit_id,
        }
    return withExitOptions(base)
  }

  const runningDeploy = activeDeploys.find((d) => d.status === 'running')
  if (runningDeploy) {
    return withExitOptions({
      type: 'info',
      title: '部署进行中',
      description:
        deployAttentionMessage(runningDeploy) ||
        '正在发布到目标环境。页面约每 5 秒自动同步现场（子部署 + 单元运行态）；也可手动点同步。若长时间卡住，可标为发布失败。',
      primaryLabel: '同步进度',
      primaryAction: 'sync_deploy',
      deployId: runningDeploy.id,
      secondaryLabel: runningDeploy.pipeline_task_id ? '打开流水线' : '查看部署详情',
      secondaryAction: runningDeploy.pipeline_task_id ? 'pipeline_task' : 'deploy_detail',
      unitId: runningDeploy.deploy_unit_id,
    })
  }

  const pausedDeploy = activeDeploys.find((d) => d.status === 'paused')
  if (pausedDeploy) {
    if (actions.includes('deploy.continue_batch')) {
      return withExitOptions({
        type: 'warning',
        title: '分批部署已暂停',
        description:
          deployAttentionMessage(pausedDeploy) ||
          '上一批实例已升完。点「继续下一批」把下一批实例升到新版本（不是结束本场）。',
        primaryLabel: '继续下一批',
        primaryAction: 'deploy.continue_batch',
        deployId: pausedDeploy.id,
        secondaryLabel: '查看部署详情',
        secondaryAction: 'deploy_detail',
        unitId: pausedDeploy.deploy_unit_id,
      })
    }
    if (actions.includes('switch_traffic')) {
      return withExitOptions({
        type: 'warning',
        title: '部署已暂停，等待切流',
        description: pausedDeploy.message || '新版本已就绪，请切换流量完成发布。',
        primaryLabel: '切换流量',
        primaryAction: 'switch_traffic',
        secondaryLabel: '查看部署详情',
        secondaryAction: 'deploy_detail',
        unitId: pausedDeploy.deploy_unit_id,
      })
    }
    if (actions.includes('promote_weight')) {
      return withExitOptions({
        type: 'warning',
        title: '部署已暂停，等待调权',
        description: pausedDeploy.message || '请调整金丝雀权重后继续放量。',
        primaryLabel: '调权',
        primaryAction: 'promote_weight',
        secondaryLabel: '查看部署详情',
        secondaryAction: 'deploy_detail',
        unitId: pausedDeploy.deploy_unit_id,
      })
    }
    return withExitOptions({
      type: 'warning',
      title: '部署已暂停',
      description:
        deployAttentionMessage(pausedDeploy) ||
        '部署等待人工处理。请查看详情或在泳道级操作区推进；无法继续时可结束本场发布。',
      primaryLabel: '查看部署详情',
      primaryAction: 'deploy_detail',
      deployId: pausedDeploy.id,
      secondaryLabel: '同步部署状态',
      secondaryAction: 'sync_deploy',
      unitId: pausedDeploy.deploy_unit_id,
    })
  }

  return null
}

const CANARY_STEPS = ['部署金丝雀槽', '小流量抽检', '升级主版本槽', '收回流量', '发布成功']

function resolveCanaryNextStep(ctx) {
  const { session, actions, deploys, hasSessionSuccess, extras } = ctx
  const units = extras.laneUnits || []
  const canary = findUnitByRoles(units, ['slot_b', 'canary'])
  const stable = findUnitByRoles(units, ['slot_a', 'stable'])
  const weight = Number(session.progress?.canary_weight ?? 0)
  const verified = Boolean(session.progress?.verified)
  const canaryName = unitLabel(canary, 'slot_b（金丝雀）')
  const stableName = unitLabel(stable, 'slot_a（主版本）')

  const canaryOnTarget =
    unitHasTarget(canary) || hasDeploySuccessOn(deploys, canary?.id)
  const stableOnTarget =
    unitHasTarget(stable) || hasDeploySuccessOn(deploys, stable?.id)

  if (actions.includes('deploy.roll') && canary && !canaryOnTarget) {
    return withExitOptions(
      withSteps(
        {
          type: 'info',
          title: '金丝雀第 1 步：部署金丝雀槽',
          description: `先把本场目标版本部署到「${canaryName}」。主版本槽先别动；部署就绪后再用少部分流量抽检。`,
          primaryLabel: '部署金丝雀槽',
          primaryAction: 'redeploy_unit',
          unitId: canary.id,
          secondaryLabel: '查看部署单元',
          secondaryAction: 'tab_units',
        },
        CANARY_STEPS,
        0,
      ),
      { includeCancel: true },
    )
  }

  if (actions.includes('deploy.roll') && !canary && !hasSessionSuccess) {
    return withExitOptions(
      withSteps(
        {
          type: 'info',
          title: '金丝雀第 1 步：部署金丝雀槽',
          description: '请打开部署单元，把本场目标版本部署到 slot_b（金丝雀）。主版本槽先不动。',
          primaryLabel: '查看部署单元',
          primaryAction: 'tab_units',
        },
        CANARY_STEPS,
        0,
      ),
      { includeCancel: true },
    )
  }

  // 尚未放量：先小流量抽检（不必到 100%）
  // 主槽已是本场版本时，权重 0% 表示已收回流量，不是「还没开始抽检」
  if (actions.includes('promote_weight') && weight <= 0 && canaryOnTarget && !stableOnTarget) {
    return withExitOptions(
      withSteps(
        {
          type: 'info',
          title: '金丝雀第 2 步：小流量抽检',
          description:
            '金丝雀槽已就绪。建议先调到 5%～20% 做抽检（看错误率与延迟）。通过后升级主版本槽，再把权重调回 0%——不必把金丝雀放到 100%。',
          primaryLabel: '调权抽检',
          primaryAction: 'promote_weight',
          secondaryLabel: '查看部署单元',
          secondaryAction: 'tab_units',
        },
        CANARY_STEPS,
        1,
      ),
    )
  }

  // 已有小流量、主槽未升版：升级主槽
  if (weight > 0 && actions.includes('deploy.roll') && stable && !stableOnTarget) {
    return withExitOptions(
      withSteps(
        {
          type: 'info',
          title: '金丝雀第 3 步：升级主版本槽',
          description: `当前金丝雀权重 ${weight}%。抽检正常后，把「${stableName}」升到本场目标版本，再把权重调回 0% 由主槽承接全量。`,
          primaryLabel: '部署主版本槽',
          primaryAction: 'redeploy_unit',
          unitId: stable.id,
          secondaryLabel: actions.includes('promote_weight') ? '继续调权' : '查看部署单元',
          secondaryAction: actions.includes('promote_weight') ? 'promote_weight' : 'tab_units',
        },
        CANARY_STEPS,
        2,
      ),
    )
  }

  // 主槽已升版、金丝雀仍接流：收回流量
  if (stableOnTarget && weight > 0 && actions.includes('promote_weight')) {
    return withExitOptions(
      withSteps(
        {
          type: 'info',
          title: '金丝雀第 4 步：收回流量到主槽',
          description: `主版本槽已是本场版本。请把金丝雀权重调回 0%，让「${stableName}」承接全量，再确认验证并发布成功。`,
          primaryLabel: '调权到 0%',
          primaryAction: 'promote_weight',
          secondaryLabel: '查看部署单元',
          secondaryAction: 'tab_units',
        },
        CANARY_STEPS,
        3,
      ),
    )
  }

  // 流量已收回：确认验证
  if (actions.includes('ack_verify') && !verified && weight <= 0 && (stableOnTarget || canaryOnTarget)) {
    return withExitOptions(
      withSteps(
        {
          type: 'info',
          title: '金丝雀第 5 步：确认验证',
          description: stableOnTarget
            ? '主槽已承接新版本全量。确认运行正常后点「确认验证」，再标发布成功。'
            : '确认抽检与主槽状态无误后点「确认验证」。发布成功前请保证权重为 0%、主槽已升版。',
          primaryLabel: '确认验证',
          primaryAction: 'ack_verify',
          secondaryLabel: '查看部署记录',
          secondaryAction: 'tab_deploys',
        },
        CANARY_STEPS,
        4,
      ),
    )
  }

  if (verified && weight <= 0) {
    return completeGuide(session, {
      steps: CANARY_STEPS,
      currentStep: 4,
      title: '金丝雀：发布成功',
      description: fromReleaseSession(session)
        ? '流量已在主版本槽。可以把本场标为发布成功并结束；结束后回发版单继续。'
        : '流量已在主版本槽。可以把本场标为发布成功并结束。',
    })
  }

  if (actions.includes('ack_verify') && !verified && weight > 0) {
    return withExitOptions(
      withSteps(
        {
          type: 'info',
          title: '金丝雀：请先收回流量',
          description: `当前权重 ${weight}%。抽检通过后请升级主版本槽，再把权重调回 0%，然后确认验证。`,
          primaryLabel: stableOnTarget ? '调权到 0%' : '部署主版本槽',
          primaryAction: stableOnTarget ? 'promote_weight' : 'redeploy_unit',
          unitId: stableOnTarget ? undefined : stable?.id,
          secondaryLabel: '继续调权',
          secondaryAction: 'promote_weight',
        },
        CANARY_STEPS,
        stableOnTarget ? 3 : 2,
      ),
    )
  }

  return withExitOptions(
    withSteps(
      {
        type: 'info',
        title: '金丝雀发布进行中',
        description:
          '步骤：部署金丝雀 → 小流量抽检（约 5%～20%）→ 升级主版本槽 → 权重调回 0% → 确认验证 → 发布成功。',
        primaryLabel: '查看部署单元',
        primaryAction: 'tab_units',
      },
      CANARY_STEPS,
      weight > 0 ? (stableOnTarget ? 3 : 2) : stableOnTarget ? 4 : 1,
    ),
  )
}

/** 蓝绿：对侧 +N → 自动权重 → 观察 → 主侧 -N；用户不手填切流% */
const BLUE_GREEN_STEPS = ['对侧 +N', '观察（自动权重）', '缩主侧 -N', '确认验证', '发布成功']

function resolveBlueGreenNextStep(ctx) {
  const { session, actions, deploys, hasSessionSuccess, extras } = ctx
  const units = extras.laneUnits || []
  const verified = Boolean(session.progress?.verified)
  const activeRole = String(session.progress?.active_slot_role || '').trim()
  const baselinePrimary = String(session.progress?.baseline_primary_slot_role || '').trim()
  const { primary, opposite } = pickBlueGreenSides(units, baselinePrimary, activeRole)
  const primaryName = unitLabel(primary, '主版本侧')
  const oppositeName = unitLabel(opposite, '对侧')

  const oppositeOnTarget =
    unitHasTarget(opposite) || hasDeploySuccessOn(deploys, opposite?.id)
  const oppositeReady = oppositeOnTarget || unitLooksRunning(opposite)
  const oppReadyN = Number(opposite?.ready_replicas)
  const priReadyN = Number(primary?.ready_replicas)
  const oppReady = Number.isFinite(oppReadyN) ? oppReadyN : 0
  const priReady = Number.isFinite(priReadyN) ? priReadyN : 0
  const oppDesiredN = Number(opposite?.desired_replicas)
  const oppDesired = Number.isFinite(oppDesiredN) ? oppDesiredN : 0
  const priDesiredN = Number(primary?.desired_replicas)
  const priDesired = Number.isFinite(priDesiredN) ? priDesiredN : 0
  const unitSettled = (ready, desired) => ready === desired
  const oppositeSettled = opposite ? unitSettled(oppReady, oppDesired) : false
  const primarySettled = primary ? unitSettled(priReady, priDesired) : false
  const canCapacity =
    actions.includes('deploy.roll') || actions.includes('deploy.scale')
  const canSyncRuntime = actions.includes('sync_unit_runtime')
  const canSyncLive = actions.includes('sync_live')
  const syncNowLabel = canSyncLive ? '立即同步' : canSyncRuntime ? '同步运行态' : ''
  const syncNowAction = canSyncLive ? 'sync_live' : canSyncRuntime ? 'sync_unit_runtime' : ''

  // 1) 对侧尚未本场版本或仍为 0 副本：先 +N
  if (canCapacity && opposite && (!oppositeOnTarget || (oppReady <= 0 && oppDesired <= 0))) {
    return withExitOptions(
      withSteps(
        {
          type: 'info',
          title: '蓝绿第 1 步：对侧 +N',
          description: `在「${oppositeName}」部署本场版本并扩容本批副本（+N）。主侧「${primaryName}」先别缩。Ready 后平台会按就绪占比自动改网关权重，无需手填切流%。`,
          primaryLabel: '对侧 +N',
          primaryAction: 'redeploy_unit',
          unitId: opposite.id,
          secondaryLabel: '查看部署单元',
          secondaryAction: 'tab_units',
          blueGreenBatch: 'expand_opposite',
        },
        BLUE_GREEN_STEPS,
        0,
      ),
      { includeCancel: true },
    )
  }

  if (canCapacity && !opposite && !hasSessionSuccess) {
    return withExitOptions(
      withSteps(
        {
          type: 'info',
          title: '蓝绿第 1 步：对侧 +N',
          description: '请打开部署单元：对空闲/对侧先 +N 拉起本场版本。Ready 后权重会自动同步。',
          primaryLabel: '查看部署单元',
          primaryAction: 'tab_units',
        },
        BLUE_GREEN_STEPS,
        0,
      ),
      { includeCancel: true },
    )
  }

  // 1.5) 任一侧副本未沉降（扩未齐 / 缩未降完）：等待；页面自动 sync_live，「立即同步」仅兜底
  if ((opposite && !oppositeSettled) || (primary && !primarySettled && priDesired >= 0)) {
    const waitingShrink = primary && !primarySettled && priReady > priDesired
    const waitingExpand = opposite && !oppositeSettled && oppReady < oppDesired
    const lines = []
    if (waitingExpand || (opposite && !oppositeSettled)) {
      lines.push(`对侧「${oppositeName}」Ready ${oppReady}/${oppDesired}`)
    }
    if (waitingShrink || (primary && !primarySettled)) {
      lines.push(`主侧「${primaryName}」Ready ${priReady}/${priDesired}`)
    }
    const detail = lines.join('；')
    return withExitOptions(
      withSteps(
        {
          type: 'warning',
          title: waitingShrink && !waitingExpand
            ? '蓝绿第 2 步：等待主侧缩容完成'
            : '蓝绿第 2 步：等待副本稳定',
          description: waitingShrink && !waitingExpand
            ? `${detail}。旧节点尚未降到期望副本。页面会自动同步现场；也可点「立即同步」。稳定后再继续 +N/-N。`
            : `${detail}。扩要等新节点 Ready，缩要等旧节点降完。页面会自动同步；也可点「立即同步」。`,
          primaryLabel: syncNowLabel || '刷新部署单元',
          primaryAction: syncNowAction || 'tab_units',
          secondaryLabel: actions.includes('sync_capacity_weights') ? '同步副本权重' : '查看部署单元',
          secondaryAction: actions.includes('sync_capacity_weights')
            ? 'sync_capacity_weights'
            : 'tab_units',
        },
        BLUE_GREEN_STEPS,
        1,
      ),
    )
  }

  // 2) 双侧已稳定、主侧仍有容量：可继续 +N，也可观察后 -N
  const priCapacity = Math.max(priReady, priDesired)
  if (oppositeReady && primary && oppReady > 0 && priCapacity > 0 && canCapacity) {
    const needMoreOpposite = oppReady < priCapacity
    return withExitOptions(
      withSteps(
        {
          type: 'info',
          title: needMoreOpposite
            ? '蓝绿分批：对侧继续 +N，或缩主侧 -N'
            : '蓝绿第 3 步：观察后缩主侧 -N',
          description: needMoreOpposite
            ? `「${oppositeName}」已稳定 Ready ${oppReady}/${oppDesired || oppReady}，主侧「${primaryName}」仍有容量 ${priCapacity}。可先对对侧 +N 追齐容量，或观察通过后对主侧 -N。入口权重按就绪占比自动分配。`
            : `「${oppositeName}」已稳定（${oppReady}）。确认观察通过后，对「${primaryName}」-N（或一次性缩到 0）。禁止扩主侧；缩主侧只改副本、不换本场制品。`,
          primaryLabel: needMoreOpposite ? '对侧 +N' : '缩主侧 -N',
          primaryAction: 'redeploy_unit',
          unitId: needMoreOpposite ? opposite.id : primary.id,
          blueGreenBatch: needMoreOpposite ? 'expand_opposite' : 'shrink_primary',
          secondaryLabel: needMoreOpposite ? '缩主侧 -N' : '查看部署单元',
          secondaryAction: needMoreOpposite ? 'redeploy_unit' : 'tab_units',
          secondaryUnitId: needMoreOpposite ? primary.id : undefined,
          secondaryBlueGreenBatch: needMoreOpposite ? 'shrink_primary' : undefined,
        },
        BLUE_GREEN_STEPS,
        needMoreOpposite ? 1 : 2,
      ),
    )
  }

  // 主侧已缩完且对侧有 Ready：确认验证
  const migrationDone = opposite && oppReady > 0 && priCapacity <= 0
  if (actions.includes('ack_verify') && !verified && migrationDone) {
    return withExitOptions(
      withSteps(
        {
          type: 'info',
          title: '蓝绿第 4 步：确认验证',
          description: activeRole
            ? `主侧已缩完，流量侧「${activeRole}」。确认运行正常后点「确认验证」，再标发布成功。`
            : '主侧已缩完、对侧承接流量。确认验证后可标发布成功。',
          primaryLabel: '确认验证',
          primaryAction: 'ack_verify',
          secondaryLabel: '查看部署记录',
          secondaryAction: 'tab_deploys',
        },
        BLUE_GREEN_STEPS,
        3,
      ),
    )
  }

  if (verified) {
    if (!activeRole && actions.includes('switch_traffic')) {
      return withExitOptions(
        withSteps(
          {
            type: 'warning',
            title: '蓝绿：活跃槽未标记（可纠偏切流）',
            description: '副本驱动权重应已切到新侧。若活跃槽为空，可用逃生「切流」纠偏后再发布成功。',
            primaryLabel: '切流纠偏',
            primaryAction: 'switch_traffic',
            secondaryLabel: '仍要发布成功',
            secondaryAction: 'complete_session',
          },
          BLUE_GREEN_STEPS,
          4,
        ),
      )
    }
    return completeGuide(session, {
      steps: BLUE_GREEN_STEPS,
      currentStep: 4,
      title: '蓝绿第 5 步：发布成功',
    })
  }

  // 对侧已 Ready、主侧仍有容量但暂不可 deploy：提示观察 + 同步
  if (oppositeReady && oppReady > 0 && priCapacity > 0) {
    const settled = oppositeSettled && primarySettled
    return withExitOptions(
      withSteps(
        {
          type: settled ? 'info' : 'warning',
          title: settled ? '蓝绿：观察中（自动权重）' : '蓝绿：等待副本稳定',
          description: settled
            ? `「${oppositeName}」Ready ${oppReady}，主侧「${primaryName}」仍有容量 ${priCapacity}。可「${entryTestLabel(ENTRY_TEST_SERVING, extras.envType)}」；通过后缩主侧 -N。`
            : `副本未稳定：对侧 ${oppReady}/${oppDesired}，主侧 ${priReady}/${priDesired}。页面会自动同步；也可点「立即同步」。`,
          primaryLabel: settled && canCapacity
            ? '缩主侧 -N'
            : syncNowLabel || '查看部署单元',
          primaryAction: settled && canCapacity
            ? 'redeploy_unit'
            : syncNowAction || 'tab_units',
          unitId: settled && canCapacity ? primary?.id : undefined,
          blueGreenBatch: settled && canCapacity ? 'shrink_primary' : undefined,
          secondaryLabel: actions.includes('sync_capacity_weights') ? '同步副本权重' : '查看部署单元',
          secondaryAction: actions.includes('sync_capacity_weights')
            ? 'sync_capacity_weights'
            : 'tab_units',
        },
        BLUE_GREEN_STEPS,
        1,
      ),
    )
  }

  return withExitOptions(
    withSteps(
      {
        type: 'info',
        title: '蓝绿分批进行中',
        description: `节奏：对侧「${oppositeName}」+N → 自动权重 → 观察 → 主侧「${primaryName}」-N。不要手填切流百分比。`,
        primaryLabel: '查看部署单元',
        primaryAction: 'tab_units',
        secondaryLabel: actions.includes('sync_capacity_weights') ? '同步副本权重' : undefined,
        secondaryAction: actions.includes('sync_capacity_weights')
          ? 'sync_capacity_weights'
          : undefined,
      },
      BLUE_GREEN_STEPS,
      oppositeOnTarget ? 2 : 0,
    ),
  )
}

const GRAY_STEPS_TRACK = [
  '部署灰度候选',
  '配置白名单',
  '确认验证',
  '部署主版本',
  '切流量观察',
  '主版本完成',
  '发布成功',
]

function standardSlots(units) {
  return (units || []).filter((unit) => {
    if (!unit || unit._ephemeral) return false
    const role = String(unit.slot_role || '').trim()
    return role === 'slot_a' || role === 'slot_b'
  })
}

function slotWeight(unit) {
  const weight = Number(unit?.weight)
  if (Number.isFinite(weight)) return Math.min(100, Math.max(0, Math.round(weight)))
  return unit?.is_active ? 100 : 0
}

/** 灰度验证之后，主版本落在 slot_a，再把流量从 slot_b 切过来。 */
function grayMainCutover(units, deploys) {
  const slots = standardSlots(units)
  const main = slots.find((unit) => unit.slot_role === 'slot_a') || null
  const live = slots.find((unit) => unit.slot_role === 'slot_b') || null
  const mainOnTarget = Boolean(main) && (unitHasTarget(main) || hasDeploySuccessOn(deploys, main.id))
  const mainWeight = main ? slotWeight(main) : 0
  return {
    main,
    live,
    mainOnTarget,
    mainWeight,
    done: Boolean(main && mainOnTarget && mainWeight >= 100),
  }
}

function resolveGrayNextStep(ctx) {
  const { session, actions, deploys, hasSessionSuccess, extras } = ctx
  const units = extras.laneUnits || []
  const ephemeralId = String(session.progress?.ephemeral_gray_unit_id || '').trim()
  const gray =
    (ephemeralId && units.find((u) => u.id === ephemeralId)) ||
    findUnitByRoles(units, ['gray', 'pre_release']) ||
    units.find((u) => u?._ephemeral) ||
    null

  const verified = Boolean(session.progress?.verified)
  const grayVerified = Boolean(session.progress?.gray_verified)
  const whitelist = Boolean(session.progress?.whitelist_applied)
  const admitEffective =
    whitelist ||
    String(session.progress?.admit_status || extras.admitStatus || '').toLowerCase() === 'effective'
  const phase = String(session.release_phase || '').toLowerCase()
  const steps = GRAY_STEPS_TRACK
  const grayName = unitLabel(gray, '灰度验证槽')
  const grayOnTarget = unitHasTarget(gray) || hasDeploySuccessOn(deploys, gray?.id)

  if (actions.includes('deploy.roll') && gray && !grayOnTarget) {
    return withExitOptions(
      withSteps(
        {
          type: 'info',
          title: '灰度第 1 步：部署候选槽',
          description: `先把本场目标版本部署到「${grayName}」（会话自动创建的临时槽）。标准 A/B 槽先不动；部署后再配白名单。`,
          primaryLabel: '部署灰度槽',
          primaryAction: 'redeploy_unit',
          unitId: gray.id,
          secondaryLabel: '查看部署单元',
          secondaryAction: 'tab_units',
        },
        steps,
        0,
      ),
      { includeCancel: true },
    )
  }

  if (actions.includes('deploy.roll') && !gray && !hasSessionSuccess && !grayOnTarget) {
    return withExitOptions(
      withSteps(
        {
          type: 'info',
          title: '灰度第 1 步：部署候选槽',
          description:
            '请打开部署单元，把本场目标版本部署到临时灰度槽；若尚未出现灰度槽，可刷新页面后重试。',
          primaryLabel: '查看部署单元',
          primaryAction: 'tab_units',
        },
        steps,
        0,
      ),
      { includeCancel: true },
    )
  }

  if (phase === 'gray' && grayVerified) {
    const cut = grayMainCutover(units, deploys)
    if (cut.main && !cut.mainOnTarget) {
      const liveName = unitLabel(cut.live, '当前接流槽')
      return withExitOptions(
        withSteps(
          {
            type: 'info',
            title: '第 4 步：部署主版本',
            description: `灰度验证已经做完。把本场版本部署到主版本槽「${unitLabel(cut.main, 'slot_a')}」。当前接流的「${liveName}」先保持旧版本。部署完成后切流量并观察，直到新版本承接全部流量，再标发布成功。`,
            primaryLabel: '部署主版本',
            primaryAction: 'redeploy_unit',
            unitId: cut.main.id,
            secondaryLabel: '查看部署单元',
            secondaryAction: 'tab_units',
          },
          steps,
          3,
        ),
      )
    }
    if (cut.main && cut.mainOnTarget && !cut.done) {
      const liveName = unitLabel(cut.live, '当前接流槽')
      return withExitOptions(
        withSteps(
          {
            type: 'info',
            title: '第 5 步：切流量观察',
            description: `主版本槽「${unitLabel(cut.main, 'slot_a')}」已是本场版本，当前流量 ${cut.mainWeight}%。把「${liveName}」上的流量逐步切过来，每一档先看错误率和延迟。新版本承接全部流量后，主版本发布才算完成，然后才能发布成功。`,
            primaryLabel: '切流量观察',
            primaryAction: 'promote_weight',
            secondaryLabel: '查看部署单元',
            secondaryAction: 'tab_units',
          },
          steps,
          4,
        ),
      )
    }
    if (cut.done) {
      const guide = completeGuide(session, {
        steps,
        currentStep: 6,
        title: '主版本已承接全部流量',
        description: '新版本已经承接全部流量，主版本发布完成。可以标发布成功，结束这场会话。',
      })
      guide.finishRelease = true
      return guide
    }
    return completeGuide(session, {
      steps,
      currentStep: 3,
      title: '灰度第 4 步：部署主版本',
      description:
        '灰度验证已完成。主版本还没发。完成灰度后，在这一场会话里把承接流量的槽升到本场版本，切流量观察，全部切完才关闭。',
    })
  }

  if (phase === 'gray' && actions.includes('apply_whitelist') && !admitEffective) {
    return withExitOptions(
      withSteps(
        {
          type: 'info',
          title: '灰度第 2 步：配置白名单',
          description: `候选「${grayName}」就绪后，按网关已启用的模式选择 key 并填写这次的放行值。保存并已生效后，到这个临时槽点「${entryTestLabel(ENTRY_TEST_GRAY)}」，带上同一个头。不带头留在当前线上。`,
          primaryLabel: '配置白名单',
          primaryAction: 'apply_whitelist',
          secondaryLabel: '查看部署单元',
          secondaryAction: 'tab_units',
        },
        steps,
        1,
      ),
    )
  }

  if (actions.includes('ack_verify') && !grayVerified && admitEffective) {
    return withExitOptions(
      withSteps(
        {
          type: 'info',
          title: '灰度第 3 步：确认验证',
          description:
            `白名单已生效。临时槽「${entryTestLabel(ENTRY_TEST_GRAY)}」带同一个头能进候选后，点「确认验证」。确认之后完成灰度，同一场会话进入正式去部署主版本。这一步不切主流量，也不关闭会话。`,
          primaryLabel: '确认验证',
          primaryAction: 'ack_verify',
          secondaryLabel: '查看部署记录',
          secondaryAction: 'tab_deploys',
        },
        steps,
        2,
      ),
    )
  }

  if (actions.includes('ack_verify') && !verified) {
    return withExitOptions(
      withSteps(
        {
          type: 'info',
          title: '灰度：请先完成候选验证准备',
          description: whitelist
            ? '白名单已配置。确认候选运行正常后点「确认验证」。'
            : '请先部署灰度候选并配置白名单，再确认验证。',
          primaryLabel: whitelist ? '确认验证' : phase === 'gray' && actions.includes('apply_whitelist') ? '配置白名单' : '查看部署单元',
          primaryAction: whitelist
            ? 'ack_verify'
            : phase === 'gray' && actions.includes('apply_whitelist')
              ? 'apply_whitelist'
              : 'tab_units',
        },
        steps,
        whitelist ? 2 : 1,
      ),
    )
  }

  return withExitOptions(
    withSteps(
      {
        type: 'info',
        title: '灰度阶段进行中',
        description: '步骤：部署灰度候选 → 白名单 → 确认验证 → 完成灰度，去部署主版本。全部发完才关闭会话。',
        primaryLabel: '查看部署单元',
        primaryAction: 'tab_units',
      },
      steps,
      whitelist ? 2 : grayOnTarget ? 1 : 0,
    ),
  )
}

const SEQUENTIAL_STEPS = ['启动逐台部署', '继续下一批', '确认验证', '发布成功']

function resolveSequentialNextStep(ctx) {
  const { session, actions, deploys, hasSessionSuccess, artifactOnLive, primaryUnitId, activeDeploys } =
    ctx
  const verified = Boolean(session.progress?.verified)
  const pausedDeploy = activeDeploys.find((d) => d.status === 'paused')
  const unitId = primaryUnitId || deploys.find((d) => d.deploy_unit_id)?.deploy_unit_id || ''

  if (actions.includes('deploy.roll') && !hasSessionSuccess && !artifactOnLive && !pausedDeploy) {
    return withExitOptions(
      withSteps(
        {
          type: 'info',
          title: '逐台第 1 步：启动逐台部署',
          description:
            '在绑定单元上启动逐台/分批升级。每批实例升完后点「继续下一批」，直到全部实例为新版本。',
          primaryLabel: unitId ? '快速部署' : '查看部署单元',
          primaryAction: unitId ? 'redeploy_unit' : 'tab_units',
          unitId,
          secondaryLabel: '查看部署单元',
          secondaryAction: 'tab_units',
        },
        SEQUENTIAL_STEPS,
        0,
      ),
      { includeCancel: true },
    )
  }

  if (pausedDeploy && actions.includes('deploy.continue_batch')) {
    return withExitOptions(
      withSteps(
        {
          type: 'warning',
          title: '逐台第 2 步：继续下一批',
          description:
            deployAttentionMessage(pausedDeploy) ||
            '上一批已完成。确认该批实例正常后，点「继续下一批」把下一组实例升到新版本。',
          primaryLabel: '继续下一批',
          primaryAction: 'deploy.continue_batch',
          deployId: pausedDeploy.id,
          unitId: pausedDeploy.deploy_unit_id,
          secondaryLabel: '查看部署记录',
          secondaryAction: 'tab_deploys',
        },
        SEQUENTIAL_STEPS,
        1,
      ),
    )
  }

  if (actions.includes('ack_verify') && !verified && (hasSessionSuccess || artifactOnLive)) {
    return withExitOptions(
      withSteps(
        {
          type: 'info',
          title: '逐台第 3 步：确认验证',
          description: '全部实例已升级完成后，确认运行正常，再标发布成功结束本场。',
          primaryLabel: '确认验证',
          primaryAction: 'ack_verify',
          secondaryLabel: '查看部署记录',
          secondaryAction: 'tab_deploys',
        },
        SEQUENTIAL_STEPS,
        2,
      ),
    )
  }

  if (verified && (hasSessionSuccess || artifactOnLive)) {
    return completeGuide(session, {
      steps: SEQUENTIAL_STEPS,
      currentStep: 3,
      title: '逐台第 4 步：发布成功',
    })
  }

  if (actions.includes('ack_verify') && !verified) {
    return withExitOptions(
      withSteps(
        {
          type: 'info',
          title: '逐台：请先完成全部批次',
          description: '还有实例未升到新版本时，请继续下一批；全部完成后再确认验证。',
          primaryLabel: actions.includes('deploy.continue_batch') ? '继续下一批' : '快速部署',
          primaryAction: actions.includes('deploy.continue_batch')
            ? 'deploy.continue_batch'
            : 'redeploy_unit',
          unitId,
          secondaryLabel: '查看部署记录',
          secondaryAction: 'tab_deploys',
        },
        SEQUENTIAL_STEPS,
        pausedDeploy ? 1 : 0,
      ),
    )
  }

  return withExitOptions(
    withSteps(
      {
        type: 'info',
        title: '逐台发布进行中',
        description: '步骤：启动部署 → 继续下一批（直至全量）→ 确认验证 → 发布成功。',
        primaryLabel: '查看部署记录',
        primaryAction: 'tab_deploys',
      },
      SEQUENTIAL_STEPS,
      hasSessionSuccess ? 2 : 0,
    ),
  )
}

const PRE_STEPS = ['部署预发槽', entryTestLabel(ENTRY_TEST_PRE), '确认验证', '完成预发']
const DIRECT_STEPS = ['部署目标版本', '确认验证', '发布成功']

function resolveDirectNextStep(ctx) {
  const {
    session,
    actions,
    deploys,
    activeDeploys,
    hasSessionSuccess,
    artifactOnLive,
    primaryUnitId,
  } = ctx
  const verified = Boolean(session.progress?.verified)
  const isPre = String(session.release_phase || '').toLowerCase() === 'pre'
  const faceSteps = isPre ? PRE_STEPS : DIRECT_STEPS

  const needsDeploy =
    actions.includes('deploy.roll') &&
    !hasSessionSuccess &&
    !artifactOnLive &&
    activeDeploys.length === 0
  if (needsDeploy) {
    return withExitOptions(
      withSteps(
        {
          type: 'info',
          title: isPre ? '预发第 1 步：部署预发槽' : '直发第 1 步：部署目标版本',
          description: isPre
            ? `把本场目标版本部署到预发槽。这一步不接主流量。部署成功后到预发卡点「${entryTestLabel(ENTRY_TEST_PRE)}」。`
            : '把本场目标版本滚动部署到绑定单元。部署成功并确认副本健康后，再点「确认验证」。',
          primaryLabel: primaryUnitId ? '快速部署' : '查看部署单元',
          primaryAction: primaryUnitId ? 'redeploy_unit' : 'tab_units',
          unitId: primaryUnitId,
          secondaryLabel: '查看部署单元',
          secondaryAction: 'tab_units',
        },
        faceSteps,
        0,
      ),
      { includeCancel: true },
    )
  }

  if (actions.includes('ack_verify') && !verified) {
    if (artifactOnLive && !hasSessionSuccess) {
      return withExitOptions(
        withSteps(
          {
            type: 'success',
            title: isPre ? `预发第 2 步：${entryTestLabel(ENTRY_TEST_PRE)}` : '直发第 2 步：线上已是目标版本',
            description: isPre
              ? `预发槽已是本场制品。在预发卡点「${entryTestLabel(ENTRY_TEST_PRE)}」打开独立 Host。网关未通时可「打 Pod」。通过后点「确认验证」。发版单若有预发验证轨，到环境卡底部跑。`
              : '主承接单元当前运行的就是本场制品，可直接确认验证；若还需再发一遍，可在部署单元重新部署。',
            primaryLabel: isPre ? entryTestLabel(ENTRY_TEST_PRE) : '确认验证',
            primaryAction: isPre ? 'tab_units' : 'ack_verify',
            secondaryLabel: isPre ? '确认验证' : (primaryUnitId ? '重新部署' : '查看部署单元'),
            secondaryAction: isPre ? 'ack_verify' : (primaryUnitId ? 'redeploy_unit' : 'tab_units'),
            unitId: primaryUnitId,
          },
          faceSteps,
          1,
        ),
      )
    }
    if (hasSessionSuccess || artifactOnLive) {
      return withExitOptions(
        withSteps(
          {
            type: 'info',
            title: isPre ? `预发第 2 步：${entryTestLabel(ENTRY_TEST_PRE)}` : '直发第 2 步：确认验证',
            description: isPre
              ? `预发槽已部署。在预发卡点「${entryTestLabel(ENTRY_TEST_PRE)}」确认独立 Host 可达，再点「确认验证」，然后完成预发。不接主流量。`
              : '部署已完成。请确认运行正常后点「确认验证」，再标发布成功结束本场。',
            primaryLabel: isPre ? entryTestLabel(ENTRY_TEST_PRE) : '确认验证',
            primaryAction: isPre ? 'tab_units' : 'ack_verify',
            secondaryLabel: isPre ? '确认验证' : '查看部署记录',
            secondaryAction: isPre ? 'ack_verify' : 'tab_deploys',
          },
          faceSteps,
          1,
        ),
      )
    }
    return withExitOptions(
      withSteps(
        {
          type: 'info',
          title: '直发第 1 步：请先部署',
          description: '线上还不是本场目标版本。请先快速部署，成功后再确认验证。',
          primaryLabel: primaryUnitId ? '快速部署' : '查看部署单元',
          primaryAction: primaryUnitId ? 'redeploy_unit' : 'tab_units',
          unitId: primaryUnitId,
          secondaryLabel: '查看部署单元',
          secondaryAction: 'tab_units',
        },
        faceSteps,
        0,
      ),
      { includeCancel: true },
    )
  }

  const releaseGoalMet =
    verified && activeDeploys.length === 0 && (artifactOnLive || hasSessionSuccess)
  if (releaseGoalMet) {
    return completeGuide(session, {
      steps: faceSteps,
      currentStep: isPre ? 3 : 2,
      title: isPre ? '预发第 4 步：完成预发' : '直发第 3 步：发布成功',
    })
  }

  if (hasSessionSuccess && activeDeploys.length === 0) {
    return withSteps(
      {
        type: 'success',
        title: verified ? '直发第 3 步：发布成功' : '直发第 2 步：确认验证',
        description: verified
          ? '请点「发布成功」结束本场。'
          : '目标版本已发布。请先「确认验证」，再点「发布成功」结束本场。',
        primaryLabel: verified ? '发布成功' : '确认验证',
        primaryAction: verified ? 'complete_session' : 'ack_verify',
        secondaryLabel: '查看部署记录',
        secondaryAction: 'tab_deploys',
      },
      faceSteps,
      verified ? 2 : 1,
    )
  }

  if (activeDeploys.length === 0 && deploys.length > 0) {
    return withExitOptions(
      withSteps(
        {
          type: 'info',
          title: '直发：部署记录已结束',
          description: '当前无进行中的部署。若目标已达成请标「发布成功」；否则可重新部署或标「发布失败」。',
          primaryLabel: verified ? '发布成功' : '确认验证',
          primaryAction: verified ? 'complete_session' : 'ack_verify',
          secondaryLabel: '查看部署记录',
          secondaryAction: 'tab_deploys',
        },
        faceSteps,
        verified ? 2 : 1,
      ),
    )
  }

  return withExitOptions(
    withSteps(
      {
        type: 'info',
        title: '直发进行中',
        description: '步骤：部署目标版本 → 确认验证 → 发布成功。',
        primaryLabel: '查看部署记录',
        primaryAction: 'tab_deploys',
      },
      faceSteps,
      hasSessionSuccess ? 1 : 0,
    ),
  )
}

export function notifyServiceDeployCreated(deploy) {
  if (!deploy) return
  const id = String(deploy.id || '').slice(0, 8)
  if (deploy.status === 'failed') {
    return { level: 'warning', text: `部署 ${id} 失败，可重试部署或标「发布失败」` }
  }
  if (deploy.status === 'pending') {
    return {
      level: 'warning',
      text: '部署已创建。K8s 将直连集群执行，请按页面「下一步」同步并启动。',
    }
  }
  if (deploy.status === 'paused') {
    return {
      level: 'info',
      text: '部署已创建并暂停，请按页面顶部指引推进下一步。',
    }
  }
  return { level: 'success', text: `部署 ${id} 已创建并启动` }
}

