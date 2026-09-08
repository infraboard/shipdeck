/**
 * 公共设施展示工具：枚举从 GET /facility/catalog 加载，禁止前后端各维护一份。
 * 页面 onMounted 先 await ensureFacilityCatalog()
 */
import { reactive } from 'vue'
import API from '@/api'
import { createCatalogLoader, labelOf, replaceArray } from '@/utils/catalogLoader'

function mapOpts(list) {
  return (list || []).map((o) => ({
    ...o,
    desc: o.description || o.desc || '',
  }))
}

/** @type {Array<{ key: string, label: string, hint?: string, options: any[] }>} */
export const FACILITY_KIND_GROUPS = reactive([])
export const FACILITY_KIND_OPTIONS = reactive([])
export const FACILITY_RECOMMENDED_KINDS = reactive([])
export const FACILITY_OPTIONAL_KINDS = reactive([])
export const FACILITY_STATUS_OPTIONS = reactive([])
export const FACILITY_CRITICALITY_OPTIONS = reactive([])
export const FACILITY_PROTOCOL_OPTIONS = reactive([])
export const FACILITY_NETWORK_ZONE_OPTIONS = reactive([])
export const FACILITY_AUTH_TYPE_OPTIONS = reactive([])
export const FACILITY_ACCESS_LEVEL_OPTIONS = reactive([])
export const FACILITY_INJECT_FROM_OPTIONS = reactive([])

const loader = createCatalogLoader(
  () => API.cmdb.FacilityCatalog(),
  (data) => {
    const groups = (data.kind_groups || []).map((g) => ({
      ...g,
      options: mapOpts(g.options),
    }))
    replaceArray(FACILITY_KIND_GROUPS, groups)
    replaceArray(FACILITY_KIND_OPTIONS, mapOpts(data.kinds))
    replaceArray(FACILITY_RECOMMENDED_KINDS, data.recommended_kinds || [])
    replaceArray(FACILITY_OPTIONAL_KINDS, data.optional_kinds || [])
    replaceArray(FACILITY_STATUS_OPTIONS, mapOpts(data.statuses))
    replaceArray(FACILITY_CRITICALITY_OPTIONS, mapOpts(data.criticalities))
    replaceArray(FACILITY_PROTOCOL_OPTIONS, mapOpts(data.protocols))
    replaceArray(FACILITY_NETWORK_ZONE_OPTIONS, mapOpts(data.network_zones))
    replaceArray(FACILITY_AUTH_TYPE_OPTIONS, mapOpts(data.auth_types))
    replaceArray(FACILITY_ACCESS_LEVEL_OPTIONS, mapOpts(data.access_levels))
    replaceArray(FACILITY_INJECT_FROM_OPTIONS, mapOpts(data.inject_from))
  },
)

export async function ensureFacilityCatalog(force = false) {
  return loader.ensure(force)
}

/** 校验 kind 是否合法 */
export function isFacilityKind(kind) {
  return FACILITY_KIND_OPTIONS.some((o) => o.value === kind)
}

/**
 * 按指定 kind 列表统计已覆盖项（启用且非废弃）
 * @param {Array} items
 * @param {string[]} kinds
 */
export function computeFacilityKindCoverage(items, kinds) {
  const covered = new Set()
  const kindSet = new Set(kinds || [])
  for (const item of items || []) {
    if (!item || item.enabled === false) continue
    if (item.status === 'deprecated') continue
    if (kindSet.has(item.kind)) covered.add(item.kind)
  }
  const list = kinds || []
  const done = list.filter((k) => covered.has(k))
  return {
    total: list.length,
    covered: done.length,
    done,
    missing: list.filter((k) => !covered.has(k)),
  }
}

/**
 * 计算推荐设施覆盖完整度
 * @param {Array} items facility 列表
 */
export function computeFacilityCompleteness(items) {
  const coverage = computeFacilityKindCoverage(items, FACILITY_RECOMMENDED_KINDS)
  return {
    ...coverage,
    ratio: coverage.total ? coverage.covered / coverage.total : 0,
  }
}

function isUsableKubernetesFacility(item) {
  if (!item || item.kind !== 'kubernetes') return false
  if (item.enabled === false) return false
  if (item.status === 'deprecated') return false
  return true
}

/**
 * 生产环境 Kubernetes 设施建议（非阻断，仅用于页面提示）。
 * @param {Array} items facility 列表
 * @returns {{ warn: boolean, message: string }}
 */
export function assessProductionKubernetesFacilities(items) {
  const usable = (items || []).filter(isUsableKubernetesFacility)
  if (!usable.length) {
    return {
      warn: true,
      message:
        '生产环境建议登记至少 1 套可用的 Kubernetes 公共设施；成熟后可补充第二套同构集群以支持蓝绿与容灾。',
    }
  }
  if (usable.length < 2) {
    return {
      warn: true,
      message: `生产环境当前仅登记 ${usable.length} 套 Kubernetes（建议 ≥2 套同构并填相同调度池 pool，以支持蓝绿与容灾；可随业务成熟再补充）`,
    }
  }
  const byPool = {}
  for (const item of usable) {
    const pool = String(item.pool || '').trim() || '(未填 pool)'
    byPool[pool] = (byPool[pool] || 0) + 1
  }
  const hasPoolWithTwo = Object.values(byPool).some((n) => n >= 2)
  if (!hasPoolWithTwo) {
    return {
      warn: true,
      message:
        '生产环境已登记多套 Kubernetes，但尚无同构调度池覆盖 ≥2 套；建议为可互换调度的集群填写相同 pool（如 prod-default）。',
    }
  }
  return { warn: false, message: '' }
}

export function facilityKindLabel(kind) {
  return labelOf(FACILITY_KIND_OPTIONS, kind)
}

export function facilityStatusLabel(status) {
  return labelOf(FACILITY_STATUS_OPTIONS, status)
}

export function facilityCriticalityLabel(c) {
  return labelOf(FACILITY_CRITICALITY_OPTIONS, c)
}

export function facilityStatusTagColor(status) {
  if (status === 'active') return 'green'
  if (status === 'maintenance') return 'orangered'
  if (status === 'deprecated') return 'gray'
  return 'gray'
}

export function isHttpUrl(value) {
  return /^https?:\/\//i.test(String(value || '').trim())
}

export function facilityDisplayAddress(item) {
  if (!item) return '-'
  if (item.address) return item.address
  const host = item.host || ''
  if (!host) return '-'
  if (item.port) return `${host}:${item.port}`
  return host
}

export function emptyFacilityForm() {
  return {
    kind: 'dns',
    name: '',
    provider: '',
    status: 'active',
    criticality: 'medium',
    sort_order: 0,
    enabled: true,
    protocol: 'https',
    host: '',
    port: undefined,
    address: '',
    console_url: '',
    docs_url: '',
    usage_guide: '',
    note: '',
    region: '',
    zone: '',
    network_zone: undefined,
    vpc_id: '',
    auth_type: 'none',
    credential_secret_id: undefined,
    pool: 'default',
    access_level: 'authenticated',
    owners: [],
    owner_team: '',
    support_channel: '',
    inject_on_deploy: false,
    inject_as_env_key: '',
    inject_value_from: 'address',
    inject_custom_value: '',
    healthcheck_url: '',
    maintenance_window: '',
    version: '',
    labels: {},
  }
}
