/**
 * 权限申请字典：从 GET /access_request/catalog 加载。
 * 页面 onMounted 先 await ensureAccessRequestCatalog()
 */
import { reactive } from 'vue'
import API from '@/api'
import { createCatalogLoader, labelOf, replaceArray } from '@/utils/catalogLoader'

export const ACCESS_REQUEST_STATUS_OPTIONS = reactive([])
export const ACCESS_REQUEST_GRANT_TYPE_OPTIONS = reactive([])
export const ACCESS_REQUEST_VIEW_MODE_OPTIONS = reactive([])

const loader = createCatalogLoader(
  () => API.mcenter.AccessRequestCatalog(),
  (data) => {
    replaceArray(ACCESS_REQUEST_STATUS_OPTIONS, data.statuses || [])
    replaceArray(ACCESS_REQUEST_GRANT_TYPE_OPTIONS, data.grant_types || [])
    replaceArray(ACCESS_REQUEST_VIEW_MODE_OPTIONS, data.view_modes || [])
  },
)

export async function ensureAccessRequestCatalog(force = false) {
  return loader.ensure(force)
}

export function accessRequestStatusLabel(status) {
  return labelOf(ACCESS_REQUEST_STATUS_OPTIONS, status, status || '-')
}

export function accessRequestStatusColor(status) {
  const hit = (ACCESS_REQUEST_STATUS_OPTIONS || []).find((o) => o.value === status)
  return hit?.color || 'gray'
}

export function accessRequestGrantTypeLabel(type) {
  return labelOf(ACCESS_REQUEST_GRANT_TYPE_OPTIONS, type, type || '-')
}
