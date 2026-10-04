const TERMINAL_DEPLOY = new Set([
  'success',
  'failed',
  'cancelled',
  'canceled',
  'rolled_back',
  'rollback_success',
  'rollback_failed',
  'rollback_cancelled',
])

function deployNeedsSync(record) {
  if (!record || TERMINAL_DEPLOY.has(record.status)) return false
  if (record.pipeline_task_id) return true
  if (['pending', 'running', 'rollback_pending', 'rolling_back', 'paused', 'rollback_paused'].includes(record.status)) {
    return true
  }
  return false
}

export function unitReplicasSettled(unit) {
  if (!unit) return true
  const ready = Number(unit.ready_replicas)
  const desired = Number(unit.desired_replicas)
  const r = Number.isFinite(ready) ? ready : 0
  const d = Number.isFinite(desired) ? desired : 0
  return r === d
}

/**
 * 是否需要自动拉现场。
 * 触发：有进行中子部署，或本场任一部署单元 Ready≠Desired（不限会话类型）。
 */
export function sessionNeedsLiveSync({ session, deployRows, laneUnits } = {}) {
  if (!session?.id) return false
  const st = String(session.status || '')
  if (!['open', 'awaiting_user', 'rolling_back'].includes(st)) return false
  const deploys = deployRows || []
  if (deploys.some((d) => deployNeedsSync(d))) return true
  const units = laneUnits || []
  if (units.length && units.some((u) => !unitReplicasSettled(u))) return true
  return false
}
