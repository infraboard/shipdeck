import API from '@/api'
import { createCatalogLoader, labelOf, replaceArray } from '@/utils/catalogLoader'

export const TASK_STATUS_OPTIONS = []
export const TASK_WAIT_REASON_OPTIONS = []
export const TASK_CANCEL_MODE_OPTIONS = []
export const TASK_HOP_OPTIONS = []
export const TASK_DURATION_WINDOW_OPTIONS = []
export const TASK_SLOW_FILTER_OPTIONS = []
export const TASK_SLOW_QUEUE_FILTER_OPTIONS = []
export const TASK_DURATION_SORT_OPTIONS = []
export const TASK_DURATION_HIST_OPTIONS = []

const loader = createCatalogLoader(
  () => API.flow.TaskCatalog(),
  (data) => {
    replaceArray(TASK_STATUS_OPTIONS, data.statuses || [])
    replaceArray(TASK_WAIT_REASON_OPTIONS, data.wait_reasons || [])
    replaceArray(TASK_CANCEL_MODE_OPTIONS, data.cancel_modes || [])
    replaceArray(TASK_HOP_OPTIONS, data.hops || [])
    replaceArray(TASK_DURATION_WINDOW_OPTIONS, data.duration_windows || [])
    replaceArray(TASK_SLOW_FILTER_OPTIONS, data.slow_filters || [])
    replaceArray(TASK_SLOW_QUEUE_FILTER_OPTIONS, data.slow_queue_filters || [])
    replaceArray(TASK_DURATION_SORT_OPTIONS, data.duration_sorts || [])
    replaceArray(TASK_DURATION_HIST_OPTIONS, data.duration_hist || [])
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

export { labelOf }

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

/** 毫秒墙钟，列表/分析统一展示 */
export function formatDurationMs(ms) {
  const n = Number(ms)
  if (!Number.isFinite(n) || n < 0) return '-'
  if (n === 0) return '0 秒'
  if (n < 1000) return `${Math.round(n)} 毫秒`
  const sec = Math.floor(n / 1000)
  if (sec < 60) return `${sec} 秒`
  const min = Math.floor(sec / 60)
  if (min < 60) return `${min} 分 ${sec % 60} 秒`
  const hr = Math.floor(min / 60)
  return `${hr} 时 ${min % 60} 分`
}

/** 图表轴：把毫秒收成短标签 */
export function formatAxisMs(ms) {
  const n = Number(ms)
  if (!Number.isFinite(n) || n < 0) return '0'
  if (n === 0) return '0'
  if (n < 1000) return `${Math.round(n)}ms`
  const sec = n / 1000
  if (sec < 60) return `${Math.round(sec)}秒`
  const min = sec / 60
  if (min < 60) return `${Math.round(min)}分`
  return `${(min / 60).toFixed(1)}时`
}

export function formatFailRate(rate) {
  const n = Number(rate)
  if (!Number.isFinite(n) || n < 0) return '0%'
  return `${(n * 100).toFixed(1)}%`
}

export function taskDurationTooltip(duration) {
  if (!duration) return '尚无可用耗时'
  const parts = [
    `排队 ${formatDurationMs(duration.queue_ms)}`,
    `执行 ${formatDurationMs(duration.run_ms)}`,
    `合计 ${formatDurationMs(duration.total_ms)}`,
  ]
  if (duration.live) parts.push('仍在进行')
  return parts.join(' · ')
}
