/**
 * 应用/服务字典：GET /application/catalog
 * criticality 等枚举只从后端加载，禁止前端写死 OPTIONS。
 */
import { reactive } from 'vue'
import API from '@/api'
import { createCatalogLoader, labelOf, replaceArray } from '@/utils/catalogLoader'

export const SERVICE_CRITICALITY_OPTIONS = reactive([])
export const SUITE_LOCATION_OPTIONS = reactive([])

const loader = createCatalogLoader(
  () => API.flow.ApplicationCatalog(),
  (data) => {
    replaceArray(
      SERVICE_CRITICALITY_OPTIONS,
      (data.criticalities || []).map((o) => ({
        ...o,
        desc: o.description || o.desc || '',
      })),
    )
    replaceArray(SUITE_LOCATION_OPTIONS, data.suite_locations || [])
  },
)

export async function ensureApplicationCatalog(force = false) {
  return loader.ensure(force)
}

export function criticalityLabel(value) {
  const v = String(value || '').trim().toLowerCase() || 'medium'
  return labelOf(SERVICE_CRITICALITY_OPTIONS, v, v)
}

export function criticalityColor(value) {
  const v = String(value || '').trim().toLowerCase() || 'medium'
  const hit = SERVICE_CRITICALITY_OPTIONS.find((o) => o.value === v)
  return hit?.color || 'arcoblue'
}

export function suiteLocationOptions(group) {
  return SUITE_LOCATION_OPTIONS.filter((item) => item.group === group)
}

export function strictestCriticality(levels) {
  const rank = { low: 1, medium: 2, high: 3, critical: 4 }
  let best = ''
  for (const raw of levels || []) {
    const level = String(raw || '').trim().toLowerCase()
    if ((rank[level] || 0) > (rank[best] || 0)) best = level
  }
  return best || 'medium'
}

export function criticalityDesc(value) {
  const v = String(value || '').trim().toLowerCase() || 'medium'
  const hit = SERVICE_CRITICALITY_OPTIONS.find((o) => o.value === v)
  return hit?.desc || hit?.description || ''
}
