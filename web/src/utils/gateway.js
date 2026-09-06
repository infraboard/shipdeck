/**
 * 网关管理：枚举从 GET /gateway/catalog 加载。
 */
import { reactive } from 'vue'
import API from '@/api'
import { createCatalogLoader, labelOf, replaceArray } from '@/utils/catalogLoader'

function mapOpts(list) {
  return (list || []).map((o) => ({
    ...o,
    desc: o.description || o.desc || '',
  }))
}

export const GATEWAY_ENGINE_OPTIONS = reactive([])
export const GATEWAY_SHARE_MODE_OPTIONS = reactive([])

const loader = createCatalogLoader(
  () => API.mdeploy.GatewayCatalog(),
  (data) => {
    replaceArray(GATEWAY_ENGINE_OPTIONS, mapOpts(data.engines))
    replaceArray(GATEWAY_SHARE_MODE_OPTIONS, mapOpts(data.share_modes))
  },
)

export async function ensureGatewayCatalog(force = false) {
  return loader.ensure(force)
}

export function gatewayEngineLabel(value) {
  return labelOf(GATEWAY_ENGINE_OPTIONS, value, value || '-')
}

export function gatewayShareModeLabel(value) {
  const v = value === 'dedicated' ? 'namespace' : value
  return labelOf(GATEWAY_SHARE_MODE_OPTIONS, v, v || '-')
}

export function gatewayShareModeColor(value) {
  if (value === 'namespace' || value === 'dedicated') return 'orangered'
  return 'arcoblue'
}

/** 公共全可见；空间独占仅当前工作空间可见（兼容历史 dedicated）。 */
export function gatewaysVisibleInNamespace(items, namespace) {
  const ns = String(namespace || '').trim()
  return (items || []).filter((g) => {
    const mode = String(g?.share_mode || 'shared')
    if (mode === 'shared' || !mode) return true
    if (mode === 'namespace' || mode === 'dedicated') {
      return Boolean(ns) && String(g?.namespace || '').trim() === ns
    }
    return true
  })
}

/** @deprecated 使用 gatewaysVisibleInNamespace */
export function gatewaysVisibleToApp(items, _appId) {
  return gatewaysVisibleInNamespace(items, '')
}

export function gatewaySelectLabel(g) {
  if (!g) return ''
  const mode =
    g.share_mode === 'namespace' || g.share_mode === 'dedicated' ? '空间独占' : '公共'
  const ns =
    (g.share_mode === 'namespace' || g.share_mode === 'dedicated') && g.namespace
      ? ` · ${g.namespace}`
      : ''
  return `${g.name}（${mode}${ns}）`
}

export function formatGatewayTime(value) {
  if (!value) return '-'
  const d = new Date(value)
  if (Number.isNaN(d.getTime())) return String(value)
  return d.toLocaleString('zh-CN')
}

export function formatGatewayMetricNumber(value) {
  if (value == null || Number.isNaN(Number(value))) return '-'
  const n = Number(value)
  if (n >= 1000) return n.toFixed(0)
  if (n >= 100) return n.toFixed(1)
  if (n >= 10) return n.toFixed(1)
  return n.toFixed(2)
}

export function formatGatewayMetricRate(value) {
  const text = formatGatewayMetricNumber(value)
  return text === '-' ? '-' : `${text} req/s`
}

export function formatGatewayMetricTotal(value) {
  const text = formatGatewayMetricNumber(value)
  return text === '-' ? '-' : `${text} 次`
}

export function formatGatewayMetricRatio(value) {
  if (value == null || Number.isNaN(Number(value))) return '-'
  return `${(Number(value) * 100).toFixed(2)}%`
}

export function gatewayMetricsSourceLabel(source) {
  if (source === 'prometheus') return 'Prometheus'
  if (source === 'apisix_scrape') return 'APISIX 导出'
  return source || '-'
}

export function emptyGatewayForm() {
  return {
    environment_id: '',
    name: '',
    engine: 'apisix',
    share_mode: 'shared',
    protocol: 'http',
    host: '',
    port: 9180,
    address: '',
    console_url: '',
    dataplane_url: '',
    metrics_url: '',
    auth_type: 'token',
    credential_secret_id: '',
    status: 'active',
    enabled: true,
    note: '',
    version: '',
    healthcheck_url: '',
  }
}
