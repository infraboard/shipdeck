/** 通用存储等级 */

export const STORAGE_PRIORITY = {
  LOW: 0,
  MEDIUM: 1,
  HIGH: 2,
  PERMANENT: 3,
}

export const STORAGE_PRIORITY_OPTIONS = [
  { value: 0, label: 'Low', hint: '短期，适合调试/噪声日志' },
  { value: 1, label: 'Medium', hint: '默认，常规运行记录' },
  { value: 2, label: 'High', hint: '较长保留，重要发布' },
  { value: 3, label: 'Permanent', hint: '永久保留，不按时间清理' },
]

export function storagePriorityLabel(v) {
  const n = Number(v)
  return STORAGE_PRIORITY_OPTIONS.find((o) => o.value === n)?.label || 'Medium'
}

export function defaultRetentionForm() {
  return {
    low: { retention_days: 7 },
    medium: { retention_days: 30 },
    high: { retention_days: 180 },
    permanent: { retention_days: -1 },
    purge_cron: '@every 6h',
    purge_batch: 5000,
  }
}
