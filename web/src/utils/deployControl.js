export function shortId(id) {
  const s = String(id || '')
  if (s.length <= 14) return s || '-'
  return `${s.slice(0, 8)}…`
}

export function formatBreakglassTime(raw) {
  if (!raw) return '-'
  const s = String(raw).replace('T', ' ').replace(/\+08:00$/, '')
  return s.length > 19 ? s.slice(0, 19) : s
}

export function breakglassReasonText(record) {
  if (!record) return '（无原因说明）'
  return record.detail || record.message || '（无原因说明）'
}

export function breakglassDisplayName(name) {
  const text = String(name || '').trim()
  return text || '—'
}

/**
 * 为破窗审计列表补全部署单元 / 环境名称（后端未返回时前端兜底）。
 */
export async function enrichBreakglassEventNames(events, api) {
  const rows = Array.isArray(events) ? events : []
  const needUnit = new Set()
  const needEnv = new Set()
  for (const row of rows) {
    if (!row) continue
    if (row.deploy_unit_id && !row.deploy_unit_name) needUnit.add(row.deploy_unit_id)
    if (row.environment_id && !row.environment_name) needEnv.add(row.environment_id)
  }
  const unitMap = new Map()
  const envMap = new Map()
  await Promise.all([
    ...[...needUnit].map(async (id) => {
      try {
        const unit = await api.mdeploy.DeployUnitDetail(id)
        if (unit?.name) unitMap.set(id, unit.name)
      } catch {
        /* ignore */
      }
    }),
    ...[...needEnv].map(async (id) => {
      try {
        const env = await api.cmdb.EnvironmentDetail(id)
        if (env?.name) envMap.set(id, env.name)
      } catch {
        /* ignore */
      }
    }),
  ])
  return rows.map((row) => {
    if (!row) return row
    return {
      ...row,
      deploy_unit_name: row.deploy_unit_name || unitMap.get(row.deploy_unit_id) || '',
      environment_name: row.environment_name || envMap.get(row.environment_id) || '',
    }
  })
}
