import API from '@/api'
import { createCatalogLoader, labelOf, replaceArray } from '@/utils/catalogLoader'

export const TASK_STATUS_OPTIONS = []
export const TASK_WAIT_REASON_OPTIONS = []
export const TASK_CANCEL_MODE_OPTIONS = []
export const TASK_HOP_OPTIONS = []

const loader = createCatalogLoader(
  () => API.flow.TaskCatalog(),
  (data) => {
    replaceArray(TASK_STATUS_OPTIONS, data.statuses || [])
    replaceArray(TASK_WAIT_REASON_OPTIONS, data.wait_reasons || [])
    replaceArray(TASK_CANCEL_MODE_OPTIONS, data.cancel_modes || [])
    replaceArray(TASK_HOP_OPTIONS, data.hops || [])
  },
)

export async function ensureTaskCatalog(force = false) {
  return loader.ensure(force)
}

export function taskStatusLabel(status) {
  return labelOf(TASK_STATUS_OPTIONS, status, status || '-')
}

export function taskWaitReasonLabel(reason) {
  return labelOf(TASK_WAIT_REASON_OPTIONS, reason, reason || '-')
}

export function taskCancelModeLabel(mode) {
  return labelOf(TASK_CANCEL_MODE_OPTIONS, mode, mode || '-')
}

export function taskHopLabel(hop) {
  return labelOf(TASK_HOP_OPTIONS, hop, hop || '-')
}

/** 任务是否处于活跃态（日志 SSE 应持续） */
export function isTaskLogStreamingStatus(status) {
  return ['等待处理', '排队中', '调度中', '已下发', '运行中'].includes(String(status || ''))
}

export function isTaskCompleteStatus(status) {
  return ['成功', '失败', '取消', '忽略执行'].includes(String(status || ''))
}

export function parseDispatchHops(extras) {
  const raw = extras?.dispatch_trace
  if (!raw) return []
  if (Array.isArray(raw)) return raw
  try {
    const parsed = JSON.parse(raw)
    return Array.isArray(parsed) ? parsed : []
  } catch {
    return []
  }
}
