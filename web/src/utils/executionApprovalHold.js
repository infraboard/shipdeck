/** 站内来源页。拒绝协议相对路径和外链。 */
export function sanitizeExecutionOriginPath(raw) {
  const s = String(raw || '').trim()
  if (!s || s.length > 512) return ''
  if (!s.startsWith('/') || s.startsWith('//')) return ''
  if (s.includes('://') || s.includes('..') || /[\r\n\t\\]/.test(s)) return ''
  return s
}

/** 审批单链回发起现场。优先用服务端记下的 origin_path。 */
export function executionApprovalOriginPath(item) {
  const stored = sanitizeExecutionOriginPath(item?.origin_path)
  if (stored) return stored
  const path = String(item?.path || '')
  const unit = path.match(/\/instance_ops\/unit\/([0-9a-fA-F-]{8,})\/execute/)
  if (unit) return `/ops/deploy-units/${unit[1]}?tab=instances`
  const rollback = path.match(/\/deploy_unit\/([0-9a-fA-F-]{8,})\/rollback/)
  if (rollback) return `/ops/deploy-units/${rollback[1]}/rollback`
  const session = path.match(/\/release_session\/([0-9a-fA-F-]{8,})\/action/)
  if (session) return `/ops/release-sessions/${session[1]}`
  return ''
}

/** 发起页审批条文案。phase: pending | approved | rejected | expired */

export function holdCopy(phase, label) {
  const name = label || '该操作'
  if (phase === 'approved') {
    return {
      title: '已批准 — 请你执行或放弃',
      message: `「${name}」已批准，但还没有执行。点「执行」会按刚才提交的内容落地；点「放弃」则不执行。执行失败在本页处理。`,
      block: `「${name}」已批准，请在页面上方点「执行」或「放弃」`,
    }
  }
  if (phase === 'abandoned') {
    return {
      title: '已放弃',
      message: `「${name}」已放弃，没有执行。可以重新发起。`,
      block: '',
    }
  }
  if (phase === 'rejected') {
    return {
      title: '审批已拒绝',
      message: `「${name}」已被拒绝，没有执行。可以重新发起。`,
      block: '',
    }
  }
  if (phase === 'expired') {
    return {
      title: '审批已过期',
      message: `「${name}」的审批已过期，没有执行。请重新发起。`,
      block: '',
    }
  }
  return {
    title: '正在等待审批',
    message: `「${name}」已提交审批。批准前请不要重复点击。审批人只负责批准，不会替你执行。通过后回到本页，点「执行」或「放弃」。`,
    block: `「${name}」正在等待审批，批准后再点一次执行`,
  }
}

export function holdAlertType(phase) {
  if (phase === 'approved') return 'success'
  if (phase === 'rejected') return 'error'
  return 'warning'
}
