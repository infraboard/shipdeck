/**
 * Webhook 触发字典：枚举从 GET /trigger/catalog 加载。
 * 页面 onMounted 先 await ensureTriggerCatalog()
 */
import { reactive } from 'vue'
import API from '@/api'
import { createCatalogLoader, labelOf, replaceArray } from '@/utils/catalogLoader'

export const EVENT_PROVIDER_OPTIONS = reactive([])
export const EVENT_TYPE_OPTIONS = reactive([])
export const SUB_EVENT_TYPE_OPTIONS = reactive([])
export const TRIGGER_TYPE_OPTIONS = reactive([])
export const TRIGGER_RECORD_STATUS_OPTIONS = reactive([])

const loader = createCatalogLoader(
  () => API.flow.TriggerCatalog(),
  (data) => {
    replaceArray(EVENT_PROVIDER_OPTIONS, data.event_providers)
    replaceArray(EVENT_TYPE_OPTIONS, data.event_types)
    replaceArray(SUB_EVENT_TYPE_OPTIONS, data.sub_event_types)
    replaceArray(TRIGGER_TYPE_OPTIONS, data.trigger_types)
    replaceArray(TRIGGER_RECORD_STATUS_OPTIONS, data.record_statuses)
  },
)

export async function ensureTriggerCatalog(force = false) {
  return loader.ensure(force)
}

export function eventProviderLabel(v) {
  return labelOf(EVENT_PROVIDER_OPTIONS, v)
}

export function eventTypeLabel(v) {
  return labelOf(EVENT_TYPE_OPTIONS, v)
}

export function subEventTypeLabel(v) {
  return labelOf(SUB_EVENT_TYPE_OPTIONS, v)
}

export function triggerTypeLabel(v) {
  return labelOf(TRIGGER_TYPE_OPTIONS, v)
}

export function triggerRecordStatusLabel(v) {
  return labelOf(TRIGGER_RECORD_STATUS_OPTIONS, v)
}

export function triggerRecordStatusBadge(v) {
  switch (v) {
    case 'dispatched':
      return 'success'
    case 'failed':
      return 'danger'
    case 'unmatched':
    case 'skipped':
      return 'warning'
    case 'matched':
    case 'received':
      return 'processing'
    default:
      return 'default'
  }
}

export function formatTriggerTime(time) {
  if (!time) return '-'
  return new Date(time).toLocaleString('zh-CN')
}

export function defaultTriggerPolicyForm() {
  return {
    name: '',
    description: '',
    enabled: true,
    is_public: false,
    priority: 0,
    event_provider: 'gitlab',
    event_type: 'push_request',
    sub_event_types: [],
    pipeline_template_id: '',
    service_ids: [],
    branch_patterns: [],
    tag_patterns: [],
    path_patterns: [],
    path_ignore_patterns: [],
    custom_labels: {},
  }
}

export function webhookIngressURL(provider, namespace) {
  const base = `${window.location.origin}/api/devops-server/v1/trigger/webhook`
  const p = encodeURIComponent(provider || 'gitlab')
  const ns = encodeURIComponent(namespace || 'default')
  return `${base}/${p}?namespace=${ns}`
}
