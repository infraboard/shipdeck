/**
 * 资源展示工具：枚举选项从后端 GET /resource/catalog 加载，禁止前后端各维护一份。
 * 用法：页面 onMounted 先 await ensureResourceCatalog()
 */
import API from '@/api'

/** @type {null | Record<string, Array<{ value: string, label: string, description?: string }>>} */
let catalogCache = null
let catalogPromise = null

const emptyCatalog = () => ({
  vendors: [],
  types: [],
  categories: [],
  phases: [],
  phase_tooltip: '',
  restricts: [],
  charge_types: [],
  renew_flags: [],
  sources: [],
  alloc_modes: [],
  usage_modes: [],
  address_scopes: [],
  address_families: [],
})

/** 拉取并缓存资源字典（进程内单例）。 */
export async function ensureResourceCatalog(force = false) {
  if (catalogCache && !force) return catalogCache
  if (catalogPromise && !force) return catalogPromise
  catalogPromise = (async () => {
    try {
      const resp = await API.cmdb.ResourceCatalog()
      catalogCache = {
        ...emptyCatalog(),
        ...(resp || {}),
      }
    } catch {
      catalogCache = emptyCatalog()
    } finally {
      catalogPromise = null
    }
    return catalogCache
  })()
  return catalogPromise
}

export function getResourceCatalog() {
  return catalogCache || emptyCatalog()
}

const labelOf = (options, value, fallback = '-') => {
  const hit = (options || []).find((o) => o.value === value)
  return hit?.label || value || fallback
}

export const resourceVendorOptions = () => getResourceCatalog().vendors
export const resourceTypeOptions = () => getResourceCatalog().types
export const resourceCategoryOptions = () => getResourceCatalog().categories
export const resourcePhaseOptions = () => getResourceCatalog().phases
export const resourceRestrictOptions = () => getResourceCatalog().restricts
export const resourceChargeOptions = () => getResourceCatalog().charge_types
export const resourceRenewOptions = () => getResourceCatalog().renew_flags
export const resourceSourceOptions = () => getResourceCatalog().sources
export const resourceAllocOptions = () => getResourceCatalog().alloc_modes

export const resourceVendorLabel = (v) => labelOf(resourceVendorOptions(), v)
export const resourceTypeLabel = (v) => labelOf(resourceTypeOptions(), v)
export const resourceCategoryLabel = (v) => labelOf(resourceCategoryOptions(), v)
export const resourcePhaseLabel = (v) => labelOf(resourcePhaseOptions(), v)
export const resourceRestrictLabel = (v) => labelOf(resourceRestrictOptions(), v)
export const resourceChargeLabel = (v) => labelOf(resourceChargeOptions(), v)
export const resourceRenewLabel = (v) => labelOf(resourceRenewOptions(), v)
export const resourceSourceLabel = (v) => labelOf(resourceSourceOptions(), v)
export const resourceAllocLabel = (v) => labelOf(resourceAllocOptions(), v)

/** 运行态 a-badge status（列表用；勿当作 a-tag color） */
export const resourcePhaseBadge = (phase) => {
  switch (phase) {
    case 'running':
      return 'success'
    case 'stopped':
    case 'unknown':
      return 'default'
    case 'failed':
    case 'deleted':
      return 'danger'
    case 'pending':
    case 'starting':
    case 'stopping':
    case 'rebooting':
    case 'terminating':
    case 'freezing':
    case 'rescue':
      return 'processing'
    default:
      return 'default'
  }
}

/** 运行态 a-tag color（详情 Hero / 字段用） */
export const resourcePhaseTagColor = (phase) => {
  switch (phase) {
    case 'running':
      return 'green'
    case 'stopped':
    case 'unknown':
      return 'gray'
    case 'failed':
    case 'deleted':
      return 'red'
    case 'freezing':
    case 'rescue':
      return 'orangered'
    case 'pending':
    case 'starting':
    case 'stopping':
    case 'rebooting':
    case 'terminating':
      return 'arcoblue'
    default:
      return 'gray'
  }
}

export const resourcePhaseTooltip = () => getResourceCatalog().phase_tooltip || ''

export const resourceDisplayName = (r) => {
  if (!r) return '-'
  return r.name || r.external_id || r.id || '-'
}

export const resourcePrimaryIP = (r) => {
  const addrs = r?.addresses || []
  const primary = addrs.find((a) => a.primary)
  if (primary?.address) return primary.address
  const priv = addrs.find((a) => a.scope === 'private')
  if (priv?.address) return priv.address
  return addrs[0]?.address || ''
}

export const formatResourceTime = (t) => {
  if (!t) return '-'
  try {
    return new Date(t).toLocaleString('zh-CN')
  } catch {
    return String(t)
  }
}

/** 是否支持单资源云侧同步（当前：腾讯轻量） */
export const canSyncResource = (r) => {
  if (!r) return false
  if (!String(r.external_id || '').trim()) return false
  return String(r.vendor || '').toLowerCase() === 'tencent' &&
    String(r.category || '').toLowerCase() === 'lighthouse'
}

/** 是否已分配到空间（namespace 非空） */
export const isResourceAssigned = (r) => Boolean(String(r?.namespace || '').trim())

/** 地址作用域 / 协议族中文 */
export const resourceAddressScopeLabel = (scope) =>
  labelOf(getResourceCatalog().address_scopes, scope, scope || '-')
export const resourceAddressFamilyLabel = (family) =>
  labelOf(getResourceCatalog().address_families, family, family || '-')

/** 动态属性：已知 key → 中文标签（未知 key 原样展示） */
const RESOURCE_ATTR_META = {
  cpu: { label: 'CPU', group: 'compute', unit: '核' },
  memory_gb: { label: '内存', group: 'compute', unit: 'GB' },
  system_disk_id: { label: '系统盘 ID', group: 'storage' },
  system_disk_type: { label: '系统盘类型', group: 'storage' },
  system_disk_size_gb: { label: '系统盘容量', group: 'storage', unit: 'GB' },
  internet_charge_type: { label: '网络计费', group: 'network' },
  internet_max_bandwidth_out: { label: '出带宽上限', group: 'network', unit: 'Mbps' },
  public_ip_assigned: { label: '已分配公网 IP', group: 'network', kind: 'bool' },
  ipv6_support: { label: 'IPv6 支持', group: 'network', kind: 'bool' },
  ipv6_support_detail: { label: 'IPv6 详情', group: 'network' },
  ipv6_support_message: { label: 'IPv6 说明', group: 'network' },
  os_name: { label: '操作系统', group: 'system' },
  platform: { label: '平台', group: 'system' },
  platform_type: { label: '平台类型', group: 'system' },
  blueprint_id: { label: '镜像 Blueprint', group: 'system' },
  bundle_id: { label: '套餐 Bundle', group: 'system' },
  init_invocation_id: { label: '初始化调用 ID', group: 'system' },
  isolated_time: { label: '隔离时间', group: 'system', kind: 'time' },
  latest_operation: { label: '最近操作', group: 'operation' },
  latest_operation_state: { label: '操作状态', group: 'operation', kind: 'op_state' },
  latest_operation_request_id: { label: '操作请求 ID', group: 'operation' },
  latest_operation_started_time: { label: '操作开始时间', group: 'operation', kind: 'time' },
  violation_source: { label: '违规来源', group: 'violation' },
  violation_state: { label: '违规状态', group: 'violation' },
  violation_reason: { label: '违规原因', group: 'violation' },
  violation_content: { label: '违规内容', group: 'violation' },
}

const ATTR_GROUP_ORDER = [
  { key: 'compute', title: '计算规格' },
  { key: 'storage', title: '存储' },
  { key: 'network', title: '网络扩展' },
  { key: 'system', title: '系统与镜像' },
  { key: 'operation', title: '最近操作' },
  { key: 'violation', title: '合规与违规' },
  { key: 'other', title: '其它属性' },
]

const INTERNET_CHARGE_LABEL = {
  TRAFFIC_POSTPAID_BY_HOUR: '按流量计费',
  BANDWIDTH_POSTPAID_BY_HOUR: '按带宽计费',
  BANDWIDTH_PREPAID_BY_MONTH: '包月带宽',
}

const DISK_TYPE_LABEL = {
  CLOUD_SSD: 'SSD 云硬盘',
  CLOUD_PREMIUM: '高性能云硬盘',
  CLOUD_HSSD: '增强型 SSD',
  LOCAL_BASIC: '本地盘',
}

const BOOL_TRUE = new Set(['true', '1', 'yes', 'on'])
const BOOL_FALSE = new Set(['false', '0', 'no', 'off'])

export const resourceAttrLabel = (key) => RESOURCE_ATTR_META[key]?.label || key

export const formatResourceAttrValue = (key, raw) => {
  if (raw == null || raw === '') return { text: '-', muted: true }
  const meta = RESOURCE_ATTR_META[key] || {}
  const s = String(raw)

  if (meta.kind === 'bool' || BOOL_TRUE.has(s.toLowerCase()) || BOOL_FALSE.has(s.toLowerCase())) {
    if (BOOL_TRUE.has(s.toLowerCase())) return { text: '是', tag: 'green' }
    if (BOOL_FALSE.has(s.toLowerCase())) return { text: '否', tag: 'gray' }
  }
  if (meta.kind === 'time') {
    return { text: formatResourceTime(s), muted: false }
  }
  if (meta.kind === 'op_state') {
    const upper = s.toUpperCase()
    if (upper === 'SUCCESS') return { text: '成功', tag: 'green' }
    if (upper === 'FAILED' || upper === 'FAIL') return { text: '失败', tag: 'red' }
    if (upper === 'RUNNING' || upper === 'PROCESSING') return { text: '进行中', tag: 'arcoblue' }
    return { text: s }
  }
  if (key === 'internet_charge_type' && INTERNET_CHARGE_LABEL[s]) {
    return { text: INTERNET_CHARGE_LABEL[s] }
  }
  if (key === 'system_disk_type' && DISK_TYPE_LABEL[s]) {
    return { text: DISK_TYPE_LABEL[s] }
  }
  if (meta.unit) {
    return { text: `${s} ${meta.unit}` }
  }
  return { text: s }
}

/**
 * 将 attrs 按产品化分组，返回 [{ key, title, fields: [{ key, label, ...format }] }]
 * 空分组不返回。
 */
export const groupResourceAttrs = (attrs = {}) => {
  const buckets = Object.fromEntries(ATTR_GROUP_ORDER.map((g) => [g.key, []]))
  Object.entries(attrs || {}).forEach(([key, value]) => {
    const meta = RESOURCE_ATTR_META[key]
    const group = meta?.group || 'other'
    const formatted = formatResourceAttrValue(key, value)
    buckets[group].push({
      key,
      label: resourceAttrLabel(key),
      raw: value,
      ...formatted,
      full: key === 'latest_operation_request_id' ||
        key === 'ipv6_support_message' ||
        key === 'violation_content' ||
        key === 'bundle_id' ||
        key === 'os_name',
    })
  })
  return ATTR_GROUP_ORDER
    .map((g) => ({ key: g.key, title: g.title, fields: buckets[g.key] }))
    .filter((g) => g.fields.length > 0)
}
