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
export const GATEWAY_ADMIT_MODE_OPTIONS = reactive([])
export const GATEWAY_ADMIT_STATUS_OPTIONS = reactive([])
export const GATEWAY_ADMIT_SOURCE_OPTIONS = reactive([])
export const GATEWAY_ADMIT_DESIRED_OPTIONS = reactive([])

const loader = createCatalogLoader(
  () => API.mdeploy.GatewayCatalog(),
  (data) => {
    replaceArray(GATEWAY_ENGINE_OPTIONS, mapOpts(data.engines))
    replaceArray(GATEWAY_SHARE_MODE_OPTIONS, mapOpts(data.share_modes))
    replaceArray(GATEWAY_ADMIT_MODE_OPTIONS, mapOpts(data.admit_modes))
    replaceArray(GATEWAY_ADMIT_STATUS_OPTIONS, mapOpts(data.admit_statuses))
    replaceArray(GATEWAY_ADMIT_SOURCE_OPTIONS, mapOpts(data.admit_sources))
    replaceArray(GATEWAY_ADMIT_DESIRED_OPTIONS, mapOpts(data.admit_desireds))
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

export function gatewayAdmitModeLabel(value) {
  return admitModeCopy(value)?.label || labelOf(GATEWAY_ADMIT_MODE_OPTIONS, value, value ? value : '未启用')
}

export function gatewayAdmitStatusLabel(value) {
  return labelOf(GATEWAY_ADMIT_STATUS_OPTIONS, value, value || '-')
}

export function gatewayAdmitStatusColor(value) {
  const hit = GATEWAY_ADMIT_STATUS_OPTIONS.find((item) => item.value === value)
  return hit?.color || 'gray'
}

export function gatewayAdmitSourceLabel(value) {
  return labelOf(GATEWAY_ADMIT_SOURCE_OPTIONS, value, value || '-')
}

export function gatewayAdmitDesiredLabel(value) {
  return labelOf(GATEWAY_ADMIT_DESIRED_OPTIONS, value, value || '-')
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

const ADMIT_MODE_COPY = {
  header: { label: '请求头', desc: '用请求头里的用户标识判断谁进灰度' },
  jwt: { label: '登录令牌', desc: '用登录令牌里的用户标识判断谁进灰度' },
  user_center: { label: '用户中心', desc: '用用户中心里的成员标识判断谁进灰度' },
}

export function admitModeCopy(value) {
  return ADMIT_MODE_COPY[value] || null
}

export function explainAdmitSyncError(raw) {
  const text = String(raw || '')
  if (text.includes('全部实例确认')) return '网关没有在规定时间内确认这次名单。'
  if (text.includes('回调地址')) return '网关还连不上平台，名单下发不了。请联系管理员检查连接。'
  if (text.includes('令牌') || text.includes('鉴权')) return '网关还没有访问凭证，确认不了这次名单。请联系管理员。'
  if (text.includes('部署单元')) return '这条入口还没有部署单元，名单下发不了。'
  if (text) return '名单没有下发到网关。'
  return ''
}

export function admitRuleSyncState({ status, syncing, lastError, missing } = {}) {
  const error = explainAdmitSyncError(lastError)
  const raw = String(lastError || '')
  const mountFailed = !!error && !raw.includes('全部实例确认')
  const ackFailed = raw.includes('全部实例确认')
  if (status === 'effective') {
    return { kind: 'ok', title: '已经生效', detail: '', next: '' }
  }
  if (status === 'deleted') {
    return { kind: 'ok', title: '已经删除', detail: '', next: '' }
  }
  if (mountFailed) {
    return {
      kind: 'failed',
      title: '名单没有下发到网关',
      detail: error,
      next: '不用一直等。先让管理员检查网关到平台的连接，修好后再点「同步这条规则」。',
    }
  }
  if (ackFailed) {
    const who = Array.isArray(missing) && missing.length ? `还没确认：${missing.join('、')}。` : '没有在线节点确认。'
    return {
      kind: 'failed',
      title: '网关没有确认这次名单',
      detail: error || who,
      next: '点刷新看最新结果。节点超过 2 分钟不回报就不再算在线。',
    }
  }
  if (syncing) {
    return {
      kind: 'syncing',
      title: '正在同步到网关',
      detail: '确认前不会生效。刷新只看结果，不会再开一轮。',
      next: '',
    }
  }
  if (status === 'pending' || status === 'update_pending' || status === 'delete_pending') {
    return {
      kind: 'waiting',
      title: '还没有生效',
      detail: '可以点「同步这条规则」。后台也会定时再试。',
      next: '',
    }
  }
  return { kind: 'idle', title: '', detail: '', next: '' }
}

export function buildAdmitSyncReadout(admit) {
  const mode = admit?.config?.mode || ''
  const generation = Number(admit?.config?.generation || 0)
  const syncing = !!admit?.syncing
  const lastError = String(admit?.last_error || '').trim()
  const missing = admit?.missing || []
  const effective = Number(admit?.effective || 0)
  const unsynced = Number(admit?.unsynced || 0)
  const mountFailed = lastError !== '' && !lastError.includes('全部实例确认')
  const ackFailed = lastError.includes('全部实例确认')
  const confirmed = mode && unsynced === 0 && !syncing && !lastError && (effective > 0 || generation > 0)
  let phase = 'waiting'
  let headline = '已开始同步，还在等网关确认。确认前名单不会生效。'
  if (!String(mode).trim()) {
    phase = 'idle'
    headline = '还没有设置识别方式，暂时不能同步。'
  } else if (mountFailed) {
    phase = 'mount_failed'
    headline = '名单没有下发到网关，所以还不会生效。'
  } else if (syncing) {
    phase = 'syncing'
    headline = '正在同步到网关。这一轮结束前，再点也只会提示正在同步。'
  } else if (ackFailed) {
    phase = 'ack_failed'
    headline = missing.length
      ? '还有在线节点没有确认这次名单。'
      : '名单没生效，是因为没有在线的网关节点确认。'
  } else if (confirmed) {
    phase = 'confirmed'
    headline = '网关已确认，名单可以生效。'
  } else if (unsynced > 0 && missing.length) {
    phase = 'waiting'
    headline = '还有网关节点没有确认这次名单。'
  } else if (unsynced > 0) {
    phase = 'waiting'
    headline = '网关还没有确认这次名单。'
  } else {
    phase = 'idle'
    headline = '还没有需要同步的名单。'
  }
  const started = !String(mode).trim() && generation === 0 && !syncing && !lastError
    ? { name: '开始同步', state: 'pending', text: '还没开始' }
    : { name: '开始同步', state: 'done', text: '已开始' }
  const mounted = phase === 'idle'
    ? { name: '下发网关', state: 'pending', text: '还没到这一步' }
    : phase === 'mount_failed'
      ? { name: '下发网关', state: 'failed', text: explainAdmitSyncError(lastError) }
      : { name: '下发网关', state: 'done', text: '已下发到网关入口' }
  const nodes = Array.isArray(admit?.nodes) ? admit.nodes : []
  const liveNodes = nodes.filter((node) => node.live)
  const latest = nodes[0]
  let ackText = '还没有节点确认。先访问一次网关入口，再点刷新。不用反复点立即同步。'
  if (missing.length) ackText = `这些在线节点还没确认这次名单：${missing.join('、')}`
  if (!liveNodes.length && (phase === 'ack_failed' || phase === 'waiting' || phase === 'syncing')) {
    ackText = latest
      ? `没有在线节点。最近一次回报是 ${latest.id}，已经超过 2 分钟，不再算在线。名单要等节点自己来拉并回报才会生效。点刷新看最新结果。`
      : '还没有任何节点回报。节点会自己来拉名单，回报前名单不会生效。点刷新看最新结果。'
  }
  if (phase === 'ack_failed' && liveNodes.length && !missing.length) {
    ackText = explainAdmitSyncError(lastError) || ackText
  }
  const ack = phase === 'idle' || phase === 'mount_failed'
    ? { name: '网关确认', state: 'pending', text: '还没到这一步' }
    : phase === 'ack_failed'
      ? { name: '网关确认', state: 'failed', text: ackText }
      : phase === 'confirmed'
        ? { name: '网关确认', state: 'done', text: '网关已确认' }
        : { name: '网关确认', state: 'current', text: ackText }
  const ruleText = `已生效 ${effective} 条，还有 ${unsynced} 条没生效`
  const rules = phase === 'confirmed'
    ? { name: '名单状态', state: 'done', text: ruleText }
    : phase === 'mount_failed' || phase === 'ack_failed'
      ? { name: '名单状态', state: 'failed', text: `${ruleText}。原因见上面一步` }
      : phase === 'syncing' || phase === 'waiting'
        ? { name: '名单状态', state: 'current', text: ruleText }
        : { name: '名单状态', state: 'pending', text: ruleText }
  return { phase, headline, steps: [started, mounted, ack, rules] }
}
