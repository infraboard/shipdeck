/**
 * 域名 / DNS 展示工具：枚举从 GET /domain/catalog 加载，禁止前后端各维护一份。
 */
import API from '@/api'

/** @type {null | Record<string, Array<{ value: string, label: string, description?: string }>>} */
let catalogCache = null
let catalogPromise = null

const emptyCatalog = () => ({
  providers: [],
  sync_status: [],
  record_types: [],
  record_phase: [],
  host_check_status: [],
})

export async function ensureDomainCatalog(force = false) {
  if (catalogCache && !force) return catalogCache
  if (catalogPromise && !force) return catalogPromise
  catalogPromise = (async () => {
    try {
      const resp = await API.cmdb.DomainCatalog()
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

export function getDomainCatalog() {
  return catalogCache || emptyCatalog()
}

const labelOf = (options, value, fallback = '-') => {
  const hit = (options || []).find((o) => o.value === value)
  return hit?.label || value || fallback
}

export const domainProviderOptions = () => getDomainCatalog().providers
export const domainSyncStatusOptions = () => getDomainCatalog().sync_status
export const domainRecordTypeOptions = () => getDomainCatalog().record_types
export const domainRecordPhaseOptions = () => getDomainCatalog().record_phase
export const domainHostCheckOptions = () => getDomainCatalog().host_check_status

export const domainProviderLabel = (v) => labelOf(domainProviderOptions(), v)
export const domainSyncStatusLabel = (v) => labelOf(domainSyncStatusOptions(), v)
export const domainRecordTypeLabel = (v) => labelOf(domainRecordTypeOptions(), v)
export const domainRecordPhaseLabel = (v) => labelOf(domainRecordPhaseOptions(), v)
export const domainHostCheckLabel = (v) => labelOf(domainHostCheckOptions(), v)

/** Zone 同步状态 → a-tag color */
export const domainSyncStatusColor = (status) => {
  switch (status) {
    case 'ok':
      return 'green'
    case 'failed':
      return 'red'
    case 'running':
      return 'arcoblue'
    case 'never':
    default:
      return 'gray'
  }
}

/** 解析相位 → a-tag color */
export const domainRecordPhaseColor = (phase) => {
  switch (phase) {
    case 'active':
      return 'green'
    case 'missing':
      return 'orangered'
    default:
      return 'gray'
  }
}

/**
 * 网关路由 dns_status / HostCheck → a-tag color
 * @param {string} status ok|missing|drift|no_zone|unknown|mixed
 */
export const domainHostCheckColor = (status) => {
  switch (status) {
    case 'ok':
      return 'green'
    case 'missing':
    case 'drift':
    case 'mixed':
      return 'orangered'
    case 'no_zone':
    case 'unknown':
    default:
      return 'gray'
  }
}

/** 网关 RouteDnsStatus 展示文案（优先 message，否则 catalog） */
export const routeDnsStatusLabel = (dns) => {
  if (!dns) return '-'
  if (dns.message) return dns.message
  return domainHostCheckLabel(dns.status)
}

export const isRouteDnsOk = (dns) => !dns || dns.status === 'ok'

export const formatDomainTime = (t) => {
  if (!t) return '-'
  try {
    return new Date(t).toLocaleString('zh-CN')
  } catch {
    return String(t)
  }
}
