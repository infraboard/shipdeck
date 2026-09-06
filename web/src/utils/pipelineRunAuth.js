/**
 * 模板运行权限（与后端 run_auth.go 对齐：enabled + run_roles；空 run_roles 则空间成员即可）。
 * 另叠加平台能力 flow.pipeline:run。
 */
import { useAuthzStore } from '@/stores/authz'
import { hasPerm, permDenyReason } from '@/utils/perm'

export function canRunTemplate(template, profile) {
  if (!template) {
    return { ok: false, reason: '模板加载中' }
  }
  if (template.enabled === false) {
    return { ok: false, reason: '该模板未启用，请先在编排页开启后再运行' }
  }
  if (!hasPerm('flow.pipeline:run')) {
    return { ok: false, reason: permDenyReason('flow.pipeline:run') }
  }
  return canActWithRunRoles(template.run_roles, profile, '无权运行该模板')
}

/** 人审角色：audit_roles 优先，空则回退 run_roles（与后端 EffectiveAuditRoles 对齐）。 */
export function effectiveAuditRoles(pipelineRun) {
  const audit = (pipelineRun?.audit_roles || []).filter((r) => String(r || '').trim())
  if (audit.length) return audit
  return (pipelineRun?.run_roles || []).filter((r) => String(r || '').trim())
}

/** 人工审核（放行/重试/终止）。 */
export function canAuditPipelineRun(pipelineRun, profile) {
  if (!pipelineRun) {
    return { ok: false, reason: '运行记录未加载' }
  }
  return canActWithRunRoles(
    effectiveAuditRoles(pipelineRun),
    profile,
    '无权审核该流水线步骤',
  )
}

/** 手动唤醒等待中：仅 run_roles。 */
export function canOperatePipelineRun(pipelineRun, profile) {
  if (!pipelineRun) {
    return { ok: false, reason: '运行记录未加载' }
  }
  return canActWithRunRoles(pipelineRun.run_roles, profile, '无权操作该流水线步骤')
}

export function templateRunBlockReason(template, profile, extraReason = '') {
  const auth = canRunTemplate(template, profile)
  if (!auth.ok) return auth.reason
  return extraReason || ''
}

export function auditRunBlockReason(pipelineRun, profile, extraReason = '') {
  const auth = canAuditPipelineRun(pipelineRun, profile)
  if (!auth.ok) return auth.reason
  return extraReason || ''
}

export function operateRunBlockReason(pipelineRun, profile, extraReason = '') {
  const auth = canOperatePipelineRun(pipelineRun, profile)
  if (!auth.ok) return auth.reason
  return extraReason || ''
}

function canActWithRunRoles(runRoles, profile, denyPrefix) {
  const roles = (runRoles || []).filter((r) => String(r || '').trim())
  if (!roles.length) {
    return { ok: true, reason: '' }
  }
  let authz
  try {
    authz = useAuthzStore()
  } catch {
    authz = null
  }
  if (profile?.is_admin || authz?.isAdmin) {
    return { ok: true, reason: '' }
  }
  if (!authz?.loaded) {
    return { ok: false, reason: '权限加载中，请稍后重试' }
  }
  const names = currentRoleNameSet(profile, authz)
  if (roles.some((r) => names.has(r))) {
    return { ok: true, reason: '' }
  }
  return {
    ok: false,
    reason: `${denyPrefix}，需要以下角色之一：${roles.join('、')}`,
  }
}

/** 优先当前空间 /authz/me；未加载则视为暂不可判定（不再回退跨空间 /user/me.roles）。 */
function currentRoleNameSet(profile, authz) {
  const names = new Set()
  if (!authz?.loaded) {
    return names
  }
  for (const r of authz.roles || []) {
    if (typeof r === 'string' && r) names.add(r)
    else if (r?.name) names.add(r.name)
  }
  for (const r of authz.roleDetails || []) {
    if (r?.name) names.add(r.name)
  }
  return names
}

/** 待审核原因产品化文案 */
export function auditReasonLabel(reason) {
  const r = String(reason || '').trim()
  if (r === 'manual_gate') return '人工门禁'
  if (r === 'failure_review') return '失败待审'
  if (!r) return '待人工审核'
  return r
}

/** 步骤是否已触发超时前 escalation */
export function taskEscalationHint(task) {
  const extras = task?.status_extras || {}
  const msg = String(extras.escalation_msg || '').trim()
  if (msg) return msg
  if (extras.escalation_at) {
    const kind = extras.escalation_kind === 'audit' ? '待审核' : '等待中'
    return `${kind}即将超时，请尽快处理`
  }
  return ''
}
