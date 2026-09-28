import { releaseSessionActionLabel, isReleaseSessionActive, releaseSessionLedgerSummary } from '@/utils/releaseSession'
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

const EXIT_HINT = '若无法继续，可使用页头「标记失败」结束会话（Pipeline 按失败继续），或「取消」放弃本场发布。'

function withExitOptions(guide, { includeCancel = false } = {}) {
  if (!guide) return guide
  const out = { ...guide }
  if (!out.tertiaryLabel) {
    out.tertiaryLabel = '标记失败并结束会话'
    out.tertiaryAction = 'fail_session'
  }
  if (includeCancel && !out.quaternaryLabel) {
    out.quaternaryLabel = '取消发布会话'
    out.quaternaryAction = 'cancel_session'
  }
  if (out.description && !out.description.includes('标记失败')) {
    out.description = `${out.description} ${EXIT_HINT}`
  }
  return out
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
    // 无发版单、无流水线、无账本、描述也只是「已办结」→ 不占版面
    if (!hasPipeline && !hasVisibility && genericCompletedMsg && !fromRelease && !unitId) return null
    const fromReleaseDesc =
      '本场发布已结束。请回发版单标记验证 / 通过并推进；再打开部署单元看「这次发布」和访问地址。'
    return {
      type: 'success',
      title: fromRelease
        ? '会话已办结，回发版单继续验证'
        : hasPipeline
          ? '发布已办结，可回到流水线'
          : '发布会话已办结',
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
      title: '发布会话已标记失败',
      description: [summary, msg || '本场发布未成功完成，Pipeline 已按失败策略继续。']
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
      title: '发布会话已取消',
      description: [summary, msg || '本场发布已取消，Pipeline 已按失败策略处理。']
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

/** 办结横幅用的一行账本/快照摘要；无实质内容则返回空串 */
export function buildSessionEndedSummary(session) {
  return releaseSessionLedgerSummary(session)
}

/**
 * 发布会话详情页「下一步」指引（按优先级返回一条）。
 */
export function resolveReleaseSessionNextStep({ session, deployRows, operationalActions }) {
  if (!session) return null
  const status = session.status
  if (!['open', 'awaiting_user'].includes(status)) return null

  const actions = operationalActions || []
  const deploys = (deployRows || []).filter(Boolean)
  const activeDeploys = deploys.filter((d) => !isTerminalDeployStatus(d.status))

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
          '部署未成功。可重试同一条部署记录，或标记发布会话失败以结束本场发布。',
        primaryLabel: '重试部署',
        primaryAction: 'retry_deploy',
        deployId: failedDeploy.id,
        secondaryLabel: '查看失败原因',
        secondaryAction: 'deploy_detail',
        unitId,
        tertiaryLabel: '标记失败并结束会话',
        tertiaryAction: 'fail_session',
      }
    }
    return {
      type: 'error',
      title: diag?.title || '部署失败',
      description:
        diag?.description ||
        failedDeploy.message ||
        '流水线部署失败。可对该单元重新发起部署，或标记发布会话失败以结束本场发布。',
      primaryLabel: unitId ? '重新部署' : '查看失败原因',
      primaryAction: unitId ? 'redeploy_unit' : 'deploy_detail',
      deployId: failedDeploy.id,
      unitId,
      secondaryLabel: unitId ? '查看失败原因' : '打开部署单元',
      secondaryAction: unitId ? 'deploy_detail' : 'unit_detail',
      tertiaryLabel: '标记失败并结束会话',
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
            : 'K8s 部署默认可直连集群执行，无需 Pipeline。请点击「同步并启动」；若长时间无进展，可标记失败结束会话。',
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
        '正在发布到目标环境。可同步进度查看是否完成；若长时间卡住，可标记失败结束会话。',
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
        title: '部署已暂停，等待推进',
        description: deployAttentionMessage(pausedDeploy) || '请推进下一批或继续执行部署计划。',
        primaryLabel: '推进下一批',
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
        description: pausedDeploy.message || '请调整金丝雀/灰度权重后继续发布。',
        primaryLabel: '调整权重',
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
        '部署等待人工处理。请查看详情或在泳道级操作区推进；无法继续时可结束会话。',
      primaryLabel: '查看部署详情',
      primaryAction: 'deploy_detail',
      deployId: pausedDeploy.id,
      secondaryLabel: '同步部署状态',
      secondaryAction: 'sync_deploy',
      unitId: pausedDeploy.deploy_unit_id,
    })
  }

  if (actions.includes('ack_verify') && !session.progress?.verified) {
    return withExitOptions({
      type: 'info',
      title: '等待验证确认',
      description: '请确认新版本验证通过后，再推进后续发布步骤（泳道级操作 → 确认验证）。',
      primaryLabel: '确认验证',
      primaryAction: 'ack_verify',
    })
  }

  if (status === 'awaiting_user') {
    const preferred = ['deploy.continue_batch', 'switch_traffic', 'promote_weight', 'apply_whitelist', 'ack_verify']
    const nextAction = preferred.find((act) => actions.includes(act))
    if (nextAction) {
      return withExitOptions({
        type: 'info',
        title: '会话等待您操作',
        description: `当前进度已暂停，建议下一步：${releaseSessionActionLabel(nextAction)}。可在「泳道级操作」或下方按钮执行。`,
        primaryLabel: releaseSessionActionLabel(nextAction),
        primaryAction: nextAction,
      })
    }
  }

  const hasSuccessDeploy = deploys.some((d) => d.status === 'success')
  if (hasSuccessDeploy && activeDeploys.length === 0) {
    return {
      type: 'success',
      title: '部署已成功，可办结会话',
      description: '目标版本已发布成功。确认验证通过后，请点击「办结会话」结束本场发布并让 Pipeline 继续。',
      primaryLabel: '办结会话',
      primaryAction: 'complete_session',
      secondaryLabel: '查看部署记录',
      secondaryAction: 'tab_deploys',
    }
  }

  if (!deploys.length && actions.includes('deploy.roll')) {
    return withExitOptions(
      {
        type: 'info',
        title: '尚未发起部署',
        description:
          '在下方部署单元卡片点击「快速部署」开始本场发布；若不再继续，可取消发布会话。',
        primaryLabel: null,
        primaryAction: null,
      },
      { includeCancel: true },
    )
  }

  if (activeDeploys.length === 0 && deploys.length > 0) {
    return withExitOptions({
      type: 'info',
      title: '部署记录已结束',
      description: '当前无进行中的部署。若发布目标已达成请办结；否则可重新部署或结束会话。',
      primaryLabel: '办结会话',
      primaryAction: 'complete_session',
      secondaryLabel: '查看部署记录',
      secondaryAction: 'tab_deploys',
    })
  }

  return withExitOptions({
    type: 'info',
    title: '发布会话进行中',
    description: '请按页面指引推进发布，或使用页头按钮结束本场会话。',
    primaryLabel: '查看部署记录',
    primaryAction: 'tab_deploys',
  })
}

export function notifyServiceDeployCreated(deploy) {
  if (!deploy) return
  const id = String(deploy.id || '').slice(0, 8)
  if (deploy.status === 'failed') {
    return { level: 'warning', text: `部署 ${id} 失败，可重试部署或标记发布会话失败` }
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
