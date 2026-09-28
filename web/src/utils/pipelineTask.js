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

export async function ensurePipelineTaskCatalog(force = false) {
  if (catalogCache && !force) return catalogCache
  const resp = await API.flow.PipelineTaskCatalog()
  catalogCache = {
    statuses: resp?.statuses || [],
    triggerSources: resp?.trigger_sources || [],
    workspaceAffinities: resp?.workspace_affinities || [],
    workspaceGcPolicies: resp?.workspace_gc_policies || [],
    workspaceBackends: resp?.workspace_backends || [],
    lockScopes: resp?.lock_scopes || [],
    overlapPolicies: resp?.overlap_policies || [],
    coalescePolicies: resp?.coalesce_policies || [],
    admissionStates: resp?.admission_states || [],
    admissionPresets: resp?.admission_presets || [],
    coalesceDimPresets: resp?.coalesce_dim_presets || [],
    durationWindows: resp?.duration_windows || [],
    slowFilters: resp?.slow_filters || [],
    durationSorts: resp?.duration_sorts || [],
    durationHist: resp?.duration_hist || [],
    anomalyKinds: resp?.anomaly_kinds || [],
    statusMap: catalogToMap(resp?.statuses),
    triggerMap: catalogToMap(resp?.trigger_sources),
    workspaceAffinityMap: catalogToMap(resp?.workspace_affinities),
    workspaceGcMap: catalogToMap(resp?.workspace_gc_policies),
    workspaceBackendMap: catalogToMap(resp?.workspace_backends),
    lockScopeMap: catalogToMap(resp?.lock_scopes),
    overlapPolicyMap: catalogToMap(resp?.overlap_policies),
    coalescePolicyMap: catalogToMap(resp?.coalesce_policies),
    admissionStateMap: catalogToMap(resp?.admission_states),
    anomalyMap: catalogToMap(resp?.anomaly_kinds),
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
