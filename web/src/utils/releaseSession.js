import { reactive } from 'vue'
import API from '@/api'
import { deployUnitSlotRoleLabel } from '@/utils/deployUnit'
import { colorOf, createCatalogLoader, labelOf, replaceArray } from '@/utils/catalogLoader'

/** @type {Array<{ value: string, label: string, hint?: string, description?: string, color?: string }>} */
export const RELEASE_SESSION_TYPE_OPTIONS = reactive([])
/** @type {Array<{ value: string, label: string, hint?: string, color?: string }>} */
export const RELEASE_SESSION_STATUS_OPTIONS = reactive([])
/** @type {Array<{ value: string, label: string, hint?: string }>} */
export const RELEASE_SESSION_ACTION_OPTIONS = reactive([])
/** @type {import('vue').Reactive<Array<Record<string, unknown>>>} */
export const RELEASE_SESSION_TYPE_GUIDES = reactive([])

export let RELEASE_SESSION_TOOLTIP =
  '一次发布完成服务升级；正式方式为直发、蓝绿分批、金丝雀或逐台。灰度是会话阶段，不在这里单选。'

export let RELEASE_SESSION_SCOPE =
  '作用域：服务 + 环境 + 泳道（直发可绑单单元）。'

const loader = createCatalogLoader(
  () => API.mdeploy.ReleaseSessionCatalog(),
  (data) => {
    replaceArray(RELEASE_SESSION_TYPE_OPTIONS, data.session_types)
    replaceArray(RELEASE_SESSION_STATUS_OPTIONS, data.session_statuses)
    replaceArray(RELEASE_SESSION_ACTION_OPTIONS, data.session_actions)
    replaceArray(RELEASE_SESSION_TYPE_GUIDES, data.session_type_guides || [])
    if (data.session_tooltip) {
      RELEASE_SESSION_TOOLTIP = data.session_tooltip
    }
    if (data.session_scope) {
      RELEASE_SESSION_SCOPE = data.session_scope
    }
  },
)

export async function ensureReleaseSessionCatalog(force = false) {
  return loader.ensure(force)
}

export function releaseSessionTypeLabel(type) {
  return labelOf(RELEASE_SESSION_TYPE_OPTIONS, type, type || '-')
}

export function releaseSessionActionLabel(action) {
  return labelOf(RELEASE_SESSION_ACTION_OPTIONS, action, action || '-')
}

export function releaseSessionStatusLabel(status) {
  return labelOf(RELEASE_SESSION_STATUS_OPTIONS, status, status || '-')
}

export function releaseSessionStatusColor(status) {
  return colorOf(RELEASE_SESSION_STATUS_OPTIONS, status, 'gray')
}

const SESSION_MESSAGE_LABEL = {
  'awaiting user actions': '等待你推进下一步',
  'verification acknowledged': '验证已确认',
  completed: '发布成功',
  '已办结': '发布成功',
  cancelled: '已取消',
  '办结后回滚中': '办结后回滚中',
  '已回滚到开场基线': '已回滚到开场基线',
  'ephemeral gray validation unit provisioned': '已自动创建灰度验证单元',
}

const SESSION_PHASE_HINT_LABEL = {
  verified: '验证已通过',
  'awaiting user actions': '等待你推进下一步',
}

export function releaseSessionMessageLabel(message) {
  const key = String(message || '').trim()
  if (!key) return ''
  if (SESSION_MESSAGE_LABEL[key]) return SESSION_MESSAGE_LABEL[key]
  if (key.startsWith('deploy ')) return '已创建部署记录'
  return key
}

export function releaseSessionPhaseHintLabel(hint) {
  const key = String(hint || '').trim()
  if (!key) return ''
  if (SESSION_PHASE_HINT_LABEL[key]) return SESSION_PHASE_HINT_LABEL[key]
  if (key.startsWith('deployed ')) return '已创建部署记录'
  if (key.startsWith('traffic switched to ')) {
    const role = key.replace('traffic switched to ', '').trim()
    return `流量已切至 ${deployUnitSlotRoleLabel(role)}`
  }
  if (key.startsWith('weight ')) return `金丝雀权重 ${key.replace('weight ', '').trim()}`
  if (key.startsWith('batch advanced on ')) return '批次已推进'
  if (key.startsWith('ephemeral gray unit ')) return '灰度验证单元已就绪'
  return key
}

/** 列表/详情展示的进度摘要（中文） */
export function releaseSessionProgressLabel(record) {
  if (!record) return '-'
  const hint = releaseSessionPhaseHintLabel(record.progress?.phase_hint)
  if (hint) return hint
  const msg = releaseSessionMessageLabel(record.message)
  if (msg) return msg
  if (record.progress?.last_action) {
    return `最近：${releaseSessionActionLabel(record.progress.last_action)}`
  }
  if (record.status === 'awaiting_user') return '等待你推进下一步'
  if (record.status === 'open') return '发布进行中'
  if (record.status === 'rolling_back') return '办结后回滚中'
  if (record.status === 'rolled_back') return '已回滚到开场基线'
  if (record.status === 'rollback_failed') return '办结后回滚失败'
  return '-'
}

/**
 * 列表行账本摘要：切流次数 / 部署次数 / 快照 / 权重·活跃槽（读 progress，无需水合）。
 */
export function releaseSessionLedgerSummary(record) {
  if (!record) return ''
  const p = record.progress || {}
  const parts = []
  if (record.session_type === 'canary' && (p.canary_weight === 0 || p.canary_weight)) {
    parts.push(`金丝雀 ${p.canary_weight}%`)
  }
  const role = String(p.active_slot_role || '').trim()
  if (role) parts.push(`活跃 ${role}`)
  const ops = Array.isArray(record.traffic_ops)
    ? record.traffic_ops.length
    : (p.traffic_op_ids || []).length
  if (ops > 0) parts.push(`${ops} 次切流`)
  const deploys = Array.isArray(record.deploys)
    ? record.deploys.length
    : (p.deploy_ids || []).length
  if (deploys > 0) parts.push(`${deploys} 次部署`)
  const snaps = (p.unit_snapshots || []).length
  if (snaps > 0) parts.push(`${snaps} 快照`)
  return parts.join(' · ')
}

export function formatReleaseSessionTime(time) {
  if (!time) return '-'
  const d = new Date(time)
  if (Number.isNaN(d.getTime())) return String(time)
  return d.toLocaleString('zh-CN', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
  })
}

export function sessionTypeNeedsLane(sessionType) {
  return sessionType && sessionType !== 'direct'
}

export function getSessionTypeGuide(sessionType) {
  return RELEASE_SESSION_TYPE_GUIDES.find((g) => g.session_type === sessionType) || null
}

export function sessionTypeDeployUnitSummary(sessionType) {
  return getSessionTypeGuide(sessionType)?.deploy_unit_spec?.count_summary || ''
}

/**
 * 直发会话关联的部署单元：无泳道标准槽 + 预发/验证槽（可有 validate lane_id）。
 * @param {{ lane_id?: string, release_shape?: string, capacity_class?: string }} unit
 */
export function isDirectAssociatedUnit(unit) {
  if (!unit) return false
  const laneId = String(unit.lane_id || '').trim()
  const shape = String(unit.release_shape || '').trim()
  const cls = String(unit.capacity_class || '').trim()
  if (!laneId) return true
  if (shape === 'pre_release') return true
  if (cls === 'validation' && shape !== 'gray') return true
  return false
}

/** @param {Array<Record<string, unknown>>} units */
export function filterDirectAssociatedUnits(units = []) {
  return units
    .filter(isDirectAssociatedUnit)
    .sort((a, b) => {
      const rank = (u) => (String(u?.release_shape || '') === 'pre_release' ? 1 : 0)
      return rank(a) - rank(b)
    })
}

/** 一条生产会话要带上预发槽、灰度槽和正式槽（A/B、蓝绿、单槽）。 */
export function sessionHasWavePhases(session) {
  return (session?.progress?.required_phases || []).some((item) => {
    const key = String(item || '').toLowerCase()
    return key === 'pre' || key === 'gray'
  })
}

export function isWaveAssociatedUnit(unit) {
  const shape = String(unit?.release_shape || unit?.shape || '').toLowerCase()
  const slot = String(unit?.slot_role || unit?.slot || '').toLowerCase()
  if (shape === 'pre_release' || slot === 'pre_release') return true
  if (shape === 'gray' || slot === 'gray') return true
  if (shape === 'single' || shape === 'blue_green' || shape === 'multi_slot') return true
  return ['stable', 'blue', 'green', 'slot_a', 'slot_b', 'slot_c'].includes(slot)
}

export function waveUnitRank(unit) {
  const shape = String(unit?.release_shape || unit?.shape || '').toLowerCase()
  const slot = String(unit?.slot_role || unit?.slot || '').toLowerCase()
  if (shape === 'pre_release' || slot === 'pre_release') return 0
  if (shape === 'gray' || slot === 'gray') return 1
  return 2
}

export function filterWaveAssociatedUnits(units = []) {
  return (units || [])
    .filter(isWaveAssociatedUnit)
    .sort((a, b) => {
      const d = waveUnitRank(a) - waveUnitRank(b)
      if (d !== 0) return d
      return String(a?.name || '').localeCompare(String(b?.name || ''))
    })
}

/** 泳道是否含标准 A/B 双槽。灰度槽在初始化时按正式槽克隆，不跟 A/B 混在同一套正式槽位。 */
export function laneHasSlotABPair(units = []) {
  let hasA = false
  let hasB = false
  for (const u of units) {
    const cls = String(u?.capacity_class || '').trim()
    const shape = String(u?.release_shape || '').trim()
    if (cls === 'validation' || shape === 'gray' || shape === 'pre_release') {
      continue
    }
    const role = String(u?.slot_role || '').trim()
    if (role === 'slot_a') hasA = true
    if (role === 'slot_b') hasB = true
  }
  return hasA && hasB
}

/** @deprecated 使用 laneHasSlotABPair */
export function laneHasGrayPair(units = []) {
  return laneHasSlotABPair(units)
}

/**
 * 根据服务+环境下已有部署单元，推荐可匹配的会话类型。
 * @param {Array<{ lane_id?: string, release_shape?: string, capacity_class?: string, platform?: string, kind?: string }>} units
 */
export function recommendSessionTypes(units = []) {
  const rec = new Set()
  const laneMap = new Map()

  for (const u of units) {
    const lid = String(u?.lane_id || '').trim()
    if (lid) {
      if (!laneMap.has(lid)) laneMap.set(lid, [])
      laneMap.get(lid).push(u)
    }
    if (isDirectAssociatedUnit(u)) {
      rec.add('direct')
    }
    const platform = String(u?.platform || '').toLowerCase()
    const kind = String(u?.kind || '').toLowerCase()
    if (platform === 'vm' || kind.includes('vm') || kind.includes('instance')) {
      rec.add('sequential')
    }
  }

  for (const laneUnits of laneMap.values()) {
    const shapes = new Set(laneUnits.map((u) => String(u?.release_shape || '').trim()).filter(Boolean))
    const classes = new Set(laneUnits.map((u) => String(u?.capacity_class || '').trim()).filter(Boolean))
    if (shapes.has('blue_green')) rec.add('blue_green')
    if (shapes.has('multi_slot') && laneHasSlotABPair(laneUnits)) {
      rec.add('canary')
    }
    if (shapes.size === 0 && laneUnits.length >= 2) {
      rec.add('blue_green')
      rec.add('canary')
    }
  }

  if (rec.size === 0 && units.length > 0) rec.add('direct')
  return [...rec]
}

export function isSessionTypeRecommended(sessionType, units = []) {
  return recommendSessionTypes(units).includes(sessionType)
}

export function isReleaseSessionActive(status) {
  return status === 'open' || status === 'awaiting_user'
}

/** 办结后回滚进行中（计入活跃锁，但主按钮不是取消/办结） */
export function isReleaseSessionRollingBack(status) {
  return status === 'rolling_back'
}

export function canPostCompleteRollback(status) {
  return status === 'completed' || status === 'rollback_failed'
}

/** 查找服务+环境下进行中的工作台直发会话（无 lane / deploy_unit 钉死） */
export async function findActiveWorkbenchReleaseSession({ serviceId, environmentId, sessionType = 'direct' }) {
  if (!serviceId || !environmentId) return null
  const resp = await API.mdeploy.ReleaseSessionList({
    service_id: serviceId,
    environment_id: environmentId,
    session_type: sessionType,
    page_size: 20,
    page_number: 1,
  })
  const items = resp?.items || []
  return (
    items.find(
      (s) =>
        isReleaseSessionActive(s.status) &&
        !String(s.lane_id || '').trim() &&
        !String(s.deploy_unit_id || '').trim(),
    ) || null
  )
}

/**
 * 快速部署：直发发布会话（单 deploy_unit_id）+ deploy.roll。
 * 替代部署单元页直接 CreateServiceDeploy，统一走 release_session 模型。
 */
export async function quickDeployViaSession({
  unit,
  artifactId,
  artifactTag,
  artifactRef,
  deploySource = 'direct',
  breakglassReason,
  strategy = 'rolling',
  strategySpec = { rolling: { auto_approve: true } },
  remark,
}) {
  if (!unit?.id || !unit?.service_id || !unit?.environment_id) {
    throw new Error('部署单元信息不完整')
  }
  if (!artifactId?.trim()) {
    throw new Error('请选择要上线的版本')
  }
  const session = await API.mdeploy.CreateReleaseSession({
    session_type: 'direct',
    service_id: unit.service_id,
    environment_id: unit.environment_id,
    deploy_unit_id: unit.id,
    artifact_id: artifactId.trim(),
    artifact_tag: artifactTag?.trim() || undefined,
    artifact_ref: artifactRef?.trim() || undefined,
    remark: remark || (deploySource === 'breakglass' ? '快速部署（紧急上线）' : '快速部署'),
  })
  const out = await API.mdeploy.ReleaseSessionAction(session.id, {
    action: 'deploy.roll',
    deploy_unit_id: unit.id,
    artifact_id: artifactId.trim(),
    artifact_tag: artifactTag?.trim() || undefined,
    artifact_ref: artifactRef?.trim() || undefined,
    strategy,
    strategy_spec: strategySpec,
    deploy_source: deploySource,
    breakglass_reason: breakglassReason?.trim() || undefined,
  })
  return {
    session: out?.session || session,
    serviceDeploy: out?.service_deploy,
  }
}
