/**
 * 操作记录展示：事件类型/资源种类从 GET /pipeline_events/catalog 加载。
 * 页面 onMounted 先 await ensureEventCatalog()
 */
import { reactive } from 'vue'
import API from '@/api'
import { createCatalogLoader, replaceArray } from '@/utils/catalogLoader'

/** @type {Record<string, string>} uid → 用户名 */
const OPERATOR_UID_LABELS = reactive({})
/** @type {Set<string>} */
const OPERATOR_UID_PENDING = new Set()

/** @type {Record<string, string>} */
export const TYPE_LABELS = reactive({})

export const EVENT_TYPE_OPTIONS = reactive([])

/** @type {Record<string, string>} */
const KIND_LABELS = reactive({})

const loader = createCatalogLoader(
  () => API.flow.EventCatalog(),
  (data) => {
    Object.keys(TYPE_LABELS).forEach((k) => delete TYPE_LABELS[k])
    Object.keys(KIND_LABELS).forEach((k) => delete KIND_LABELS[k])
    for (const o of data.types || []) {
      if (o?.value) TYPE_LABELS[o.value] = o.label || o.value
    }
    for (const o of data.resource_kinds || []) {
      if (o?.value) KIND_LABELS[o.value] = o.label || o.value
    }
    replaceArray(
      EVENT_TYPE_OPTIONS,
      (data.types || []).map((o) => ({ value: o.value, label: o.label })),
    )
  },
)

export async function ensureEventCatalog(force = false) {
  return loader.ensure(force)
}

export function eventTypeLabel(type) {
  if (!type) return '-'
  return TYPE_LABELS[type] || type
}

export function eventKindLabel(kind) {
  if (!kind) return '-'
  return KIND_LABELS[kind] || kind
}

export function eventOperator(record) {
  if (!record) return '-'
  const fromLabel = record.label?.operator
  const fromMeta = record.meta?.operator
  const fromSource = record.source
  const named =
    record.label?.operator_name ||
    record.meta?.operator_name ||
    record.label?.username ||
    record.meta?.username
  if (named && String(named).trim()) return String(named).trim()

  const raw = String(fromLabel || fromMeta || fromSource || '').trim()
  if (!raw) return '-'

  const uidMatch = /^uid:(\d+)$/i.exec(raw)
  if (uidMatch) {
    const id = uidMatch[1]
    if (OPERATOR_UID_LABELS[id]) return OPERATOR_UID_LABELS[id]
    return `用户 ${id}`
  }
  return raw
}

/** 批量把历史 uid:N 解析成用户名（写入缓存，驱动界面刷新） */
export async function resolveEventOperatorLabels(records) {
  const ids = []
  for (const record of records || []) {
    const raw = String(
      record?.label?.operator || record?.meta?.operator || record?.source || '',
    ).trim()
    const m = /^uid:(\d+)$/i.exec(raw)
    if (!m) continue
    const id = m[1]
    if (OPERATOR_UID_LABELS[id] || OPERATOR_UID_PENDING.has(id)) continue
    ids.push(id)
  }
  if (!ids.length) return

  await Promise.all(
    ids.map(async (id) => {
      OPERATOR_UID_PENDING.add(id)
      try {
        const u = await API.mcenter.UserDetail(id)
        const name = String(u?.user_name || u?.username || '').trim()
        OPERATOR_UID_LABELS[id] = name || `用户 ${id}`
      } catch {
        OPERATOR_UID_LABELS[id] = `用户 ${id}`
      } finally {
        OPERATOR_UID_PENDING.delete(id)
      }
    }),
  )
}

export function formatEventTime(time) {
  if (!time) return '-'
  return new Date(time).toLocaleString('zh-CN')
}

/** 一句话摘要：优先用事件 message（含「草案 → 已发布」等），否则拼装 */
export function eventSummary(record) {
  if (!record) return '-'
  const msg = String(record.message || '').trim()
  if (msg) return msg
  const who = eventOperator(record)
  const when = formatEventTime(record.time || record.created_at)
  const kind = eventKindLabel(record.resource_kind)
  const name = record.resource_name || '-'
  const action = eventTypeLabel(record.type)
  return `${who} 于 ${when} 对${kind}「${name}」执行了${action}`
}

/** 资源详情路由（可跳转时返回 vue-router location，否则 null） */
export function eventResourceRoute(record) {
  if (!record) return null
  const labels = record.label || {}
  const kind = record.resource_kind

  if (kind === 'job' && labels.job_id) {
    return { name: 'JobDetail', params: { id: labels.job_id }, query: { tab: 'events' } }
  }
  if (kind === 'agent' && labels.agent_id) {
    return { name: 'AgentDetail', params: { id: labels.agent_id }, query: { tab: 'events' } }
  }
  if (kind === 'cron_schedule' && labels.cron_schedule_id) {
    return { name: 'CronScheduleDetail', params: { id: labels.cron_schedule_id }, query: { tab: 'events' } }
  }
  if (kind === 'secret' && labels.secret_id) {
    return { name: 'SecretDetail', params: { id: labels.secret_id }, query: { tab: 'events' } }
  }
  if (kind === 'application' && labels.application_id) {
    return { name: 'AppDetail', params: { id: labels.application_id }, query: { tab: 'events' } }
  }
  if (kind === 'app_service' && labels.application_id && labels.service_id) {
    return {
      name: 'AppServiceDetail',
      params: { id: labels.application_id, serviceId: labels.service_id },
      query: { tab: 'events' },
    }
  }
  if (kind === 'environment' && labels.environment_id) {
    return { name: 'EnvDetail', params: { id: labels.environment_id }, query: { tab: 'events' } }
  }
  if (kind === 'facility' && labels.environment_id) {
    return { name: 'EnvDetail', params: { id: labels.environment_id }, query: { tab: 'facilities' } }
  }
  if (kind === 'deploy_template' && labels.environment_id) {
    return { name: 'EnvDetail', params: { id: labels.environment_id }, query: { tab: 'templates' } }
  }
  if (kind === 'deploy_spec' && labels.environment_id) {
    return { name: 'EnvDetail', params: { id: labels.environment_id }, query: { tab: 'specs' } }
  }
  if (
    (kind === 'deploy_unit' ||
      kind === 'deploy_config' ||
      kind === 'config_block' ||
      kind === 'service_deploy' ||
      kind === 'service_instance') &&
    labels.deploy_unit_id
  ) {
    return { name: 'DeployUnitDetail', params: { id: labels.deploy_unit_id }, query: { tab: 'events' } }
  }
  if (kind === 'cluster' && labels.environment_id) {
    return { name: 'EnvDetail', params: { id: labels.environment_id }, query: { tab: 'clusters' } }
  }
  if (kind === 'namespace' && labels.namespace_id) {
    return { name: 'ProjectDetail', params: { id: labels.namespace_id }, query: { tab: 'events' } }
  }
  if (
    (kind === 'space_build_policy' ||
      kind === 'space_release_policy' ||
      kind === 'space_quality_policy') &&
    labels.namespace_id
  ) {
    return { name: 'ProjectDetail', params: { id: labels.namespace_id }, query: { tab: 'delivery' } }
  }
  if (kind === 'service_account' && labels.namespace_id) {
    return {
      name: 'ProjectDetail',
      params: { id: labels.namespace_id },
      query: { tab: 'ai' },
      hash: '#ai-ide',
    }
  }
  if (kind === 'api_key' && labels.token_id) {
    // API Key 详情需 SA id；无则回空间凭证 Tab
    if (labels.service_account_id && labels.namespace_id) {
      return {
        name: 'ServiceAccountApiKeyDetail',
        params: {
          id: labels.namespace_id,
          saId: labels.service_account_id,
          keyId: labels.token_id,
        },
      }
    }
    if (labels.namespace_id) {
      return {
        name: 'ProjectDetail',
        params: { id: labels.namespace_id },
        query: { tab: 'credentials' },
      }
    }
  }
  return null
}

export function canOpenEventResource(record) {
  return !!eventResourceRoute(record)
}
