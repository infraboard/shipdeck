/**
 * 部署统计：窗口 / 排序 / 异常档来自 GET /deploy_stats/catalog。
 */

import { reactive } from 'vue'
import API from '@/api'
import { createCatalogLoader, labelOf, colorOf, replaceArray } from '@/utils/catalogLoader'

export const DEPLOY_STATS_WINDOW_OPTIONS = []
export const DEPLOY_STATS_SORT_OPTIONS = []
export const DEPLOY_STATS_HEALTH_OPTIONS = []

export const deployStatsCatalogMeta = reactive({
  default_window: '30d',
  default_sort: 'deploys',
  idle_after_days: 14,
  ranking_limit: 100,
  apps_top_limit: 5,
  compare_trend_limit: 5,
})

const loader = createCatalogLoader(
  () => API.mdeploy.DeployStatsCatalog(),
  (data) => {
    replaceArray(DEPLOY_STATS_WINDOW_OPTIONS, data.windows || [])
    replaceArray(DEPLOY_STATS_SORT_OPTIONS, data.sorts || [])
    replaceArray(DEPLOY_STATS_HEALTH_OPTIONS, data.health || [])
    if (data.default_window) deployStatsCatalogMeta.default_window = data.default_window
    if (data.default_sort) deployStatsCatalogMeta.default_sort = data.default_sort
    if (data.idle_after_days) deployStatsCatalogMeta.idle_after_days = data.idle_after_days
    if (data.ranking_limit) deployStatsCatalogMeta.ranking_limit = data.ranking_limit
    if (data.apps_top_limit) deployStatsCatalogMeta.apps_top_limit = data.apps_top_limit
    if (data.compare_trend_limit) deployStatsCatalogMeta.compare_trend_limit = data.compare_trend_limit
  },
)

export function ensureDeployStatsCatalog(force = false) {
  return loader.ensure(force)
}

export function deployStatsWindowLabel(v) {
  return labelOf(DEPLOY_STATS_WINDOW_OPTIONS, v, v || '-')
}

export function deployStatsHealthLabel(v) {
  return labelOf(DEPLOY_STATS_HEALTH_OPTIONS, v, v || '-')
}

export function deployStatsHealthColor(v) {
  return colorOf(DEPLOY_STATS_HEALTH_OPTIONS, v, 'gray')
}

export function formatRate(v) {
  if (v == null || Number.isNaN(Number(v))) return '-'
  return `${(Number(v) * 100).toFixed(1)}%`
}

export function formatCount(v) {
  const n = Number(v)
  if (!Number.isFinite(n)) return '0'
  return String(n)
}

export function formatRelativeTime(time) {
  if (!time) return '—'
  const t = new Date(time).getTime()
  if (Number.isNaN(t)) return '—'
  const diff = Date.now() - t
  if (diff < 60_000) return '刚刚'
  if (diff < 3600_000) return `${Math.floor(diff / 60_000)} 分钟前`
  if (diff < 86400_000) return `${Math.floor(diff / 3600_000)} 小时前`
  if (diff < 86400_000 * 7) return `${Math.floor(diff / 86400_000)} 天前`
  return new Date(time).toLocaleString('zh-CN')
}
