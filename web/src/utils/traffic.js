/**
 * 流量控制：灰度 Header 等从 GET /traffic/catalog 加载。
 */
import { reactive } from 'vue'
import API from '@/api'
import { createCatalogLoader } from '@/utils/catalogLoader'

export const TRAFFIC_CATALOG = reactive({
  gray_uid_header: 'X-Gray-Uid',
  gray_account_header: 'X-Gray-Account',
  release_tag_header: 'x-release-tag',
  node_weight_total: 100,
})

const loader = createCatalogLoader(
  () => API.mdeploy.TrafficCatalog(),
  (data) => {
    TRAFFIC_CATALOG.gray_uid_header = data.gray_uid_header || 'X-Gray-Uid'
    TRAFFIC_CATALOG.gray_account_header = data.gray_account_header || 'X-Gray-Account'
    TRAFFIC_CATALOG.release_tag_header = data.release_tag_header || 'x-release-tag'
    TRAFFIC_CATALOG.node_weight_total = data.node_weight_total || 100
  },
)

export async function ensureTrafficCatalog(force = false) {
  return loader.ensure(force)
}

export function formatTrafficWeights(weights) {
  if (!weights || typeof weights !== 'object') return ''
  return Object.entries(weights)
    .map(([role, w]) => `${role}=${w}`)
    .join(' · ')
}

const TRAFFIC_OP_KIND_LABEL = {
  switch_traffic: '切流',
  promote_weight: '调权',
  apply_whitelist: '白名单',
  sync_gateway_tag: '网关染色',
}

export function trafficOpKindLabel(kind) {
  return TRAFFIC_OP_KIND_LABEL[kind] || kind || '-'
}

export function trafficOpSummary(op) {
  if (!op) return ''
  const msg = String(op.message || '')
  if (msg.includes('副本驱动') || msg.includes('sync capacity')) {
    const m = msg.match(/副本驱动权重[：:]([^\n]+)/)
    if (m) return `自动权重 · ${m[1].trim()}`
    // adapter: 副本驱动权重：green=100%（ready 3）· blue=0%（ready 0）
    const m2 = msg.match(/副本驱动权重[：:](.+?)(?:\s*\(|$)/)
    if (m2) return `自动权重 · ${m2[1].trim()}`
    return '自动权重（副本驱动）'
  }
  const kind = trafficOpKindLabel(op.kind)
  if (op.kind === 'promote_weight') {
    return `${kind} → ${op.weight_percent ?? 0}%`
  }
  if (op.kind === 'switch_traffic') {
    const to = op.to_slot_role || '-'
    const from = op.from_slot_role ? `${op.from_slot_role} → ` : ''
    return `${kind} ${from}${to}`
  }
  if (op.kind === 'sync_gateway_tag') {
    return `${kind}${op.release_tag ? ` · ${op.release_tag}` : ''}`
  }
  if (op.kind === 'apply_whitelist') {
    const n = (op.policy?.uids?.length || 0) + (op.policy?.accounts?.length || 0)
    return n > 0 ? `${kind} · ${n} 条` : kind
  }
  return kind
}

