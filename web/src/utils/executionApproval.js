/** 通用执行审批 202 pending 载荷（与 mcenter InterceptRequiredApproval 对齐）。 */

import { instanceOpLabel, unitOpLabel } from '@/utils/instanceOps'

export function extractExecutionApproval(payload) {
  if (!payload || typeof payload !== 'object') return null
  const inner =
    payload.data && typeof payload.data === 'object' && payload.data.approval_id
      ? payload.data
      : payload
  if (!inner?.approval_id) return null
  return inner
}

export function isExecutionApprovalPending(payload) {
  return Boolean(extractExecutionApproval(payload))
}

export function executionApprovalFromAxiosError(error) {
  if (error?.executionApproval) return extractExecutionApproval(error.executionApproval)
  const resp = error?.response
  if (!resp) return null
  if (resp.status !== 202) return null
  return extractExecutionApproval(resp.data)
}

export function parseExecutionBodyPreview(preview) {
  const raw = String(preview || '').trim()
  if (!raw || raw === '[redacted]') return {}
  try {
    const parsed = JSON.parse(raw)
    if (parsed && typeof parsed === 'object') return parsed
  } catch {
    /* preview 可能被截断 */
  }
  return {}
}

export function shortApiPath(path) {
  return String(path || '')
    .replace(/^\/api\/devops-server\/v1/, '')
    .replace(/\{[^}]+\}/g, '…')
}

export function credentialKindLabel(kind) {
  const map = {
    session: '登录会话',
    pat: '个人访问令牌',
    api_key: 'API Key',
  }
  return map[String(kind || '').trim()] || kind || '凭证'
}

/** 铃铛 / 审批表：人能看懂的动作名，而不是路由模板 */
export function executionApprovalTitle(item) {
  const path = String(item?.path || '')
  const body = parseExecutionBodyPreview(item?.body_preview)
  const action = String(body.action || '').trim()
  if (path.includes('/instance_ops/unit/') && path.includes('/execute')) {
    const label = unitOpLabel(action) || '部署单元运维'
    if (action === 'scale' && Number.isFinite(Number(body.replicas))) {
      return `${label}到 ${Number(body.replicas)}`
    }
    return action ? label : '部署单元运维'
  }
  if (path.includes('/instance_ops/instance/') && path.includes('/execute')) {
    return instanceOpLabel(action) || '实例运维'
  }
  if (path.includes('/deploy_unit/') && path.endsWith('/rollback')) {
    return '回滚到某版'
  }
  if (path.includes('/release_session/') && path.includes('/action')) {
    if (action === 'promote_weight') {
      const w = Number(body.weight_percent)
      if (Number.isFinite(w)) return `金丝雀调权到 ${w}%`
      return '金丝雀调权'
    }
    if (action === 'switch_traffic') {
      const slot = String(body.to_slot_role || '').trim()
      return slot ? `切流到 ${slot}` : '切流'
    }
    if (action === 'apply_whitelist') return '应用灰度白名单'
    if (action === 'sync_gateway_tag') return '同步网关染色'
    if (action) return `发布场次 · ${action}`
    return '发布场次动作'
  }
  const method = String(item?.method || '').toUpperCase()
  const short = shortApiPath(path)
  return [method, short].filter(Boolean).join(' ') || '高危 API'
}

export function executionApprovalSubtitle(item) {
  const who = item?.actor_name || '调用方'
  return `${who} · ${credentialKindLabel(item?.credential_kind)}`
}
