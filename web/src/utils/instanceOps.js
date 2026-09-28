import API from '@/api'
import { createCatalogLoader, replaceArray } from '@/utils/catalogLoader'

export const INSTANCE_STATUS_OPTIONS = []
export const UNIT_ACTION_OPTIONS = []
export const INSTANCE_ACTION_OPTIONS = []

const loader = createCatalogLoader(
  () => API.instanceOps.InstanceOpsCatalog(),
  (data) => {
    replaceArray(INSTANCE_STATUS_OPTIONS, data.instance_statuses || [])
    replaceArray(UNIT_ACTION_OPTIONS, data.unit_actions || [])
    replaceArray(INSTANCE_ACTION_OPTIONS, data.instance_actions || [])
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
  const list = catalog?.unit_actions || UNIT_ACTION_OPTIONS
  const hit = (list || []).find((o) => o.value === action)
  return hit?.label || action
}

export function instanceOpLabel(action, catalog) {
  const list = catalog?.instance_actions || INSTANCE_ACTION_OPTIONS
  const hit = (list || []).find((o) => o.value === action)
  return hit?.label || action
}
