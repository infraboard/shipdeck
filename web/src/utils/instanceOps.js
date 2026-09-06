import API from '@/api'
import { createCatalogLoader, replaceArray } from '@/utils/catalogLoader'

export const INSTANCE_STATUS_OPTIONS = []

const loader = createCatalogLoader(
  () => API.instanceOps.InstanceOpsCatalog(),
  (data) => {
    replaceArray(INSTANCE_STATUS_OPTIONS, data.instance_statuses || [])
  },
)

export const ensureInstanceOpsCatalog = loader.ensure
export const getInstanceOpsCatalog = loader.get

export function instanceStatusLabel(value) {
  const hit = INSTANCE_STATUS_OPTIONS.find((o) => o.value === value)
  return hit?.label || value || '-'
}

export function instanceStatusColor(value) {
  const hit = INSTANCE_STATUS_OPTIONS.find((o) => o.value === value)
  return hit?.color || 'gray'
}

export function unitOpLabel(action, catalog) {
  const hit = (catalog?.unit_actions || []).find((o) => o.value === action)
  return hit?.label || action
}

export function instanceOpLabel(action, catalog) {
  const hit = (catalog?.instance_actions || []).find((o) => o.value === action)
  return hit?.label || action
}
