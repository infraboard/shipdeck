import API from '@/api'

let catalogCache = null

export function shortPipelineId(id) {
  const s = String(id || '')
  if (!s) return '-'
  return s.length > 10 ? `${s.slice(0, 8)}…` : s
}

export function catalogToMap(options = []) {
  const map = {}
  ;(options || []).forEach((item) => {
    if (item?.value != null) map[String(item.value)] = item.label || item.value
  })
  return map
}

export async function ensurePipelineTaskCatalog() {
  if (catalogCache) return catalogCache
  const resp = await API.flow.PipelineTaskCatalog()
  catalogCache = {
    statuses: resp?.statuses || [],
    triggerSources: resp?.trigger_sources || [],
    statusMap: catalogToMap(resp?.statuses),
    triggerMap: catalogToMap(resp?.trigger_sources),
  }
  return catalogCache
}

const ACTIVE_STATUS_FALLBACK = ['pending', 'running']

export function activePipelineStatusValues(catalog = catalogCache) {
  const grouped = (catalog?.statuses || [])
    .filter((item) => String(item?.group || '') === 'active')
    .map((item) => String(item.value || '').toLowerCase())
    .filter(Boolean)
  return grouped.length ? grouped : ACTIVE_STATUS_FALLBACK
}

export function isPipelineRunning(status) {
  const s = String(status || '').toLowerCase()
  return activePipelineStatusValues().includes(s)
}

/** 是否可取消（等待中 / 运行中） */
export function isPipelineCancelable(status) {
  return isPipelineRunning(status)
}
