/**
 * Secret 展示工具：枚举从 GET /secret/catalog 加载，禁止前后端各维护一份。
 * 页面 onMounted 先 await ensureSecretCatalog()
 */
import { reactive } from 'vue'
import API from '@/api'
import { createCatalogLoader, labelOf, replaceArray } from '@/utils/catalogLoader'
import { SYSTEM_NS_CODE } from '@/utils/namespace'

/** 兼容页面使用的 desc 字段（后端为 description） */
function mapOpts(list) {
  return (list || []).map((o) => ({
    ...o,
    desc: o.description || o.desc || '',
  }))
}

export const SECRET_DOMAIN_OPTIONS = reactive([])
export const SECRET_KIND_OPTIONS = reactive([])
export const SECRET_SECURITY_LEVEL_OPTIONS = reactive([])
export const SECRET_RESOURCE_KIND_OPTIONS = reactive([])
export const SECRET_ACCESS_MODE_OPTIONS = reactive([])
export const SECRET_SHARE_MODE_OPTIONS = reactive([])
export const SECRET_ROTATION_MODE_OPTIONS = reactive([])
export const SECRET_ENCRYPT_TYPE_OPTIONS = reactive([])
export const SECRET_STATUS_OPTIONS = reactive([])
export const SECRET_LIFECYCLE_EXPIRY_STATE_OPTIONS = reactive([])
export const SECRET_NOTIFY_CHANNEL_OPTIONS = reactive([])
export const SECRET_NOTIFY_EVENT_TYPE_OPTIONS = reactive([])

/** 新建 Secret 默认存储引擎（来自 catalog.default_engine） */
export const SECRET_DEFAULT_ENGINE = reactive({ value: 'application' })
/** 进程是否已配置 Vault（catalog.vault_configured） */
export const SECRET_VAULT_CONFIGURED = reactive({ value: false })
/** Vault 最近健康探测是否成功 */
export const SECRET_VAULT_HEALTHY = reactive({ value: false })
/** Vault 地址（仅 host:port） */
export const SECRET_VAULT_ADDRESS = reactive({ value: '' })

const loader = createCatalogLoader(
  () => API.flow.SecretCatalog(),
  (data) => {
    replaceArray(SECRET_DOMAIN_OPTIONS, mapOpts(data.domains))
    replaceArray(SECRET_KIND_OPTIONS, mapOpts(data.kinds))
    replaceArray(SECRET_SECURITY_LEVEL_OPTIONS, mapOpts(data.security_levels))
    replaceArray(SECRET_RESOURCE_KIND_OPTIONS, mapOpts(data.resource_kinds))
    replaceArray(SECRET_ACCESS_MODE_OPTIONS, mapOpts(data.access_modes))
    replaceArray(SECRET_SHARE_MODE_OPTIONS, mapOpts(data.share_modes))
    replaceArray(SECRET_ROTATION_MODE_OPTIONS, mapOpts(data.rotation_modes))
    replaceArray(SECRET_ENCRYPT_TYPE_OPTIONS, mapOpts(data.storage_engines))
    replaceArray(SECRET_STATUS_OPTIONS, mapOpts(data.statuses))
    replaceArray(SECRET_LIFECYCLE_EXPIRY_STATE_OPTIONS, mapOpts(data.lifecycle_expiry_states))
    replaceArray(SECRET_NOTIFY_CHANNEL_OPTIONS, mapOpts(data.notify_channels))
    replaceArray(SECRET_NOTIFY_EVENT_TYPE_OPTIONS, mapOpts(data.notify_event_types))
    SECRET_DEFAULT_ENGINE.value = String(data.default_engine || 'application').toLowerCase() || 'application'
    SECRET_VAULT_CONFIGURED.value = !!data.vault_configured
    SECRET_VAULT_HEALTHY.value = !!data.vault_healthy
    SECRET_VAULT_ADDRESS.value = String(data.vault_address || '').trim()
  },
)

export async function ensureSecretCatalog(force = false) {
  return loader.ensure(force)
}

export function secretKindLabel(kind) {
  const k = String(kind || '').trim() || 'general'
  return labelOf(SECRET_KIND_OPTIONS, k, k)
}

export function secretDomainLabel(domain) {
  const d = String(domain || '').trim().toLowerCase() || 'delivery'
  return labelOf(SECRET_DOMAIN_OPTIONS, d, d)
}

export function secretStatusLabel(status) {
  const s = String(status || '').trim().toLowerCase()
  return labelOf(SECRET_STATUS_OPTIONS, s, s || '-')
}

export function secretStatusBadge(status) {
  const s = String(status || '').trim().toLowerCase()
  if (s === 'active') return 'success'
  if (s === 'pending') return 'warning'
  if (s === 'inactive') return 'default'
  return 'default'
}

export function secretExpiryStateLabel(state) {
  const s = String(state || '').trim().toLowerCase()
  return labelOf(SECRET_LIFECYCLE_EXPIRY_STATE_OPTIONS, s, s || '-')
}

export function secretNotifyEventLabel(eventType) {
  const t = String(eventType || '').trim()
  return labelOf(SECRET_NOTIFY_EVENT_TYPE_OPTIONS, t, t || '-')
}

export function secretExpiryStateColor(state) {
  const s = String(state || '').trim().toLowerCase()
  if (s === 'overdue') return 'red'
  if (s === 'remind') return 'orangered'
  if (s === 'ok') return 'green'
  return 'gray'
}

export function secretStatusColor(status) {
  const s = String(status || '').trim().toLowerCase()
  if (s === 'active') return 'green'
  if (s === 'pending') return 'orangered'
  if (s === 'inactive') return 'gray'
  return 'gray'
}

export function isSecretReference(secretOrKind) {
  const kind =
    typeof secretOrKind === 'string'
      ? secretOrKind
      : secretOrKind?.secret_kind || secretOrKind?.secret_label?.kind
  return String(kind || '').trim().toLowerCase() === 'reference'
}

/** 是否托管平台 CI 引用（secret_label.managed + source=platform_ci） */
export function isManagedPlatformCiRef(secret) {
  if (!secret || !isSecretReference(secret)) return false
  const labels = secret.secret_label || {}
  const managed = String(labels.managed || '').trim().toLowerCase()
  const source = String(labels.source || '').trim().toLowerCase()
  return managed === 'true' && source === 'platform_ci'
}

export function secretShareModeLabel(mode) {
  const k = String(mode || '').trim() || 'none'
  return labelOf(SECRET_SHARE_MODE_OPTIONS, k, k)
}

export function secretSecurityLevelLabel(level) {
  const k = String(level || '').trim() || 'l1'
  return labelOf(SECRET_SECURITY_LEVEL_OPTIONS, k, k)
}

export function secretSecurityLevelHint(level) {
  const k = String(level || '').trim() || 'l1'
  return SECRET_SECURITY_LEVEL_OPTIONS.find((o) => o.value === k)?.hint || ''
}

export function secretSecurityLevelColor(level) {
  const k = String(level || '').trim() || 'l1'
  return SECRET_SECURITY_LEVEL_OPTIONS.find((o) => o.value === k)?.color || 'gray'
}

/** 从 Secret 记录读取用途类型（列优先，兼容标签） */
export function resolveSecretKind(secret) {
  if (!secret) return 'general'
  const fromCol = String(secret.secret_kind || '').trim()
  if (fromCol) return fromCol
  const fromLabel = String(secret.secret_label?.kind || '').trim()
  return fromLabel || 'general'
}

/** K8s 公共设施可引用的 Secret 用途类型 */
export const K8S_CREDENTIAL_SECRET_KINDS = new Set(['kubeconfig', 'token', 'certificate'])

export function isK8sCredentialSecret(secret) {
  return K8S_CREDENTIAL_SECRET_KINDS.has(resolveSecretKind(secret))
}

/**
 * 加载可供 K8s 公共设施选择的 Secret（优先 ops 域；空则回退全 system 空间）。
 */
export async function listK8sCredentialSecrets() {
  const base = { page_size: 200, page_number: 1, namespace: SYSTEM_NS_CODE }
  const resp = await API.flow.SecretList({ ...base, domain: 'ops' })
  let items = (resp?.items || []).filter(isK8sCredentialSecret)
  if (items.length) return items
  const fallback = await API.flow.SecretList(base)
  return (fallback?.items || []).filter(isK8sCredentialSecret)
}

export function isGatewayCredentialSecret(secret) {
  const kind = resolveSecretKind(secret)
  return kind === 'token' || kind === 'password' || kind === 'other'
}

/** APISIX Admin API Key：优先 token 类型。 */
export async function listGatewayCredentialSecrets() {
  const base = { page_size: 200, page_number: 1, namespace: SYSTEM_NS_CODE }
  const resp = await API.flow.SecretList({ ...base, domain: 'ops' })
  const all = resp?.items || []
  const tokens = all.filter((s) => resolveSecretKind(s) === 'token')
  if (tokens.length) return tokens
  const filtered = all.filter(isGatewayCredentialSecret)
  if (filtered.length) return filtered
  const fallback = await API.flow.SecretList(base)
  const fb = fallback?.items || []
  const fbTokens = fb.filter((s) => resolveSecretKind(s) === 'token')
  return fbTokens.length ? fbTokens : fb.filter(isGatewayCredentialSecret)
}

/** 确保已选 Secret 出现在下拉选项中（编辑态常见：类型/域与筛选不一致时仅显示 UUID）。 */
export async function ensureSecretInList(items, secretId) {
  const list = Array.isArray(items) ? [...items] : []
  const id = String(secretId || '').trim()
  if (!id || list.some((s) => s.id === id)) return list
  try {
    const detail = await API.flow.SecretDetail(id)
    if (detail) return [detail, ...list]
  } catch {
    // ignore
  }
  return list
}

export function secretOptionLabel(secret) {
  if (!secret) return ''
  const name = String(secret.secret_name || '').trim()
  if (name) return name
  return String(secret.id || '').slice(0, 8)
}

export function encryptTypeLabel(type) {
  const t = String(type || 'application').toLowerCase() || 'application'
  return labelOf(SECRET_ENCRYPT_TYPE_OPTIONS, t, t || '-')
}

/** 存储引擎与加密类型共用同一套枚举展示 */
export function storageEngineLabel(engine) {
  return encryptTypeLabel(engine)
}

/**
 * 解析 Secret 引用：标准 `${secret:name}` / `${secret:name.value}` / `${secret:name.metadata.key}`；
 * 兼容旧 Job 方言 `${name.value}` / `${name.metadata.key}`。
 * @returns {{ secretName: string, field: string, legacy?: boolean } | null}
 */
export function parseSecretRef(raw) {
  const s = String(raw || '').trim()
  let m = s.match(/^\$\{secret:([a-z0-9_]+)(?:\.(value|metadata\.([a-zA-Z0-9_]+)))?\}$/)
  if (m) {
    return { secretName: m[1], field: m[2] || 'value', legacy: false }
  }
  m = s.match(/^\$\{([a-z0-9_]+)\.(value|metadata\.([a-zA-Z0-9_]+))\}$/)
  if (!m) return null
  return { secretName: m[1], field: m[2], legacy: true }
}

/** 组装标准 Secret 引用（写入路径只产出新语法） */
export function formatSecretRef(secretName, field) {
  const name = String(secretName || '').trim()
  if (!name) return ''
  const f = String(field || '').trim()
  if (!f || f === 'value') return `\${secret:${name}}`
  return `\${secret:${name}.${f}}`
}

/**
 * 某 Secret 可选字段：value + metadata.*
 * @param {object|null} secret
 * @returns {{ value: string, label: string }[]}
 */
export function secretRefFieldOptions(secret) {
  const opts = [{ value: 'value', label: 'value（密钥值）' }]
  const meta = secret?.metadata || {}
  Object.keys(meta)
    .filter((k) => String(k || '').trim())
    .sort()
    .forEach((key) => {
      opts.push({
        value: `metadata.${key}`,
        label: `metadata.${key}`,
      })
    })
  return opts
}

/**
 * L4 建议配置自动轮转；未配置时前端持续提醒，不强制。
 * @param {string|object} secretOrLevel 等级字符串，或含 security_level / rotation_policy 的 Secret
 * @param {object} [rotationPolicy] 显式传入的轮转策略（优先于 secretOrLevel.rotation_policy）
 */
export function secretNeedsRotationReminder(secretOrLevel, rotationPolicy) {
  const level =
    typeof secretOrLevel === 'string'
      ? String(secretOrLevel || '').toLowerCase()
      : String(secretOrLevel?.security_level || '').toLowerCase()
  if (level !== 'l4') return false
  const rp =
    rotationPolicy ||
    (typeof secretOrLevel === 'object' && secretOrLevel ? secretOrLevel.rotation_policy : null) ||
    {}
  return String(rp.mode || '').toLowerCase() !== 'automatic'
}

export function defaultAccessPolicy(level = 'l1') {
  const lv = String(level || 'l1').toLowerCase()
  if (lv === 'l1') {
    return { mode: 'open', rules: [] }
  }
  // L2+：空 allowlist = 默认全部拒绝，需在访问策略页添加规则后才可取用
  return {
    mode: 'allowlist',
    rules: [],
  }
}

export function defaultStoragePolicy() {
  const engine = String(SECRET_DEFAULT_ENGINE.value || 'application').toLowerCase() || 'application'
  return {
    engine,
    engine_ref: '',
    max_versions: 5,
  }
}

/** 存储引擎是否在 catalog 中可用（未 disabled） */
export function isStorageEngineEnabled(engine) {
  const e = String(engine || '').toLowerCase()
  const opt = SECRET_ENCRYPT_TYPE_OPTIONS.find((o) => o.value === e)
  if (!opt) return e === 'application'
  return !opt.disabled
}

export function defaultRotationPolicy() {
  return {
    mode: 'manual',
    job_id: '',
    schedule_id: '',
    note: '',
    delete_old_credential: false,
  }
}

function asStringList(value) {
  if (Array.isArray(value)) {
    return value.map((s) => String(s || '').trim()).filter(Boolean)
  }
  return String(value || '')
    .split(',')
    .map((s) => s.trim())
    .filter(Boolean)
}

export function normalizeAccessPolicy(raw, level = 'l1') {
  const base = defaultAccessPolicy(level)
  if (!raw || typeof raw !== 'object') return base
  const mode = String(raw.mode || base.mode).toLowerCase() || base.mode
  const rules = Array.isArray(raw.rules)
    ? raw.rules.map((r) => ({
        resource_kind: String(r?.resource_kind || 'job').toLowerCase(),
        // 兼容旧表单字段 resource_*_text
        resource_ids: asStringList(r?.resource_ids ?? r?.resource_ids_text),
        resource_names: asStringList(r?.resource_names ?? r?.resource_names_text),
      }))
    : []
  return { mode, rules: rules.length ? rules : mode === 'allowlist' ? base.rules : [] }
}

export function accessPolicyToPayload(formPolicy) {
  const mode = String(formPolicy?.mode || 'open').toLowerCase()
  const rules = (formPolicy?.rules || []).map((r) => ({
    resource_kind: String(r.resource_kind || 'job').toLowerCase(),
    resource_ids: asStringList(r.resource_ids ?? r.resource_ids_text),
    resource_names: asStringList(r.resource_names ?? r.resource_names_text),
  }))
  return { mode, rules: mode === 'open' ? [] : rules }
}

export function normalizeStoragePolicy(raw) {
  const base = defaultStoragePolicy()
  if (!raw || typeof raw !== 'object') return base
  return {
    engine: String(raw.engine || base.engine).toLowerCase() || base.engine,
    engine_ref: String(raw.engine_ref || ''),
    max_versions: Number(raw.max_versions) > 0 ? Number(raw.max_versions) : base.max_versions,
  }
}

export function normalizeRotationPolicy(raw) {
  const base = defaultRotationPolicy()
  if (!raw || typeof raw !== 'object') return base
  return {
    mode: String(raw.mode || base.mode).toLowerCase() || base.mode,
    job_id: String(raw.job_id || ''),
    schedule_id: String(raw.schedule_id || ''),
    note: String(raw.note || ''),
    delete_old_credential: !!raw.delete_old_credential,
    last_rotated_at: raw.last_rotated_at || null,
    last_rotation_status: String(raw.last_rotation_status || ''),
    last_rotation_task_id: String(raw.last_rotation_task_id || ''),
    last_rotation_result: String(raw.last_rotation_result || ''),
  }
}

export function rotationStatusLabel(status) {
  const s = String(status || '').toLowerCase()
  if (s === 'succeeded') return '成功'
  if (s === 'failed') return '失败'
  if (s === 'incomplete') return '空转未完成'
  return s || '-'
}

export function rotationStatusColor(status) {
  const s = String(status || '').toLowerCase()
  if (s === 'succeeded') return 'green'
  if (s === 'failed') return 'red'
  if (s === 'incomplete') return 'orangered'
  return 'gray'
}

export function accessModeLabel(mode) {
  const m = String(mode || '').toLowerCase()
  return SECRET_ACCESS_MODE_OPTIONS.find((o) => o.value === m)?.label || m || '-'
}

export function resourceKindLabel(kind) {
  const k = String(kind || '').toLowerCase()
  return SECRET_RESOURCE_KIND_OPTIONS.find((o) => o.value === k)?.label || k || '-'
}

export function rotationModeLabel(mode) {
  const m = String(mode || '').toLowerCase()
  return SECRET_ROTATION_MODE_OPTIONS.find((o) => o.value === m)?.label || m || '-'
}

export function secretVersionStatusLabel(status) {
  const s = String(status || '').toLowerCase()
  if (s === 'current') return '当前'
  if (s === 'previous') return '历史'
  if (s === 'retired') return '已归档'
  return s || '-'
}

export function secretVersionStatusColor(status) {
  const s = String(status || '').toLowerCase()
  if (s === 'current') return 'green'
  if (s === 'previous') return 'gray'
  if (s === 'retired') return 'orangered'
  return 'gray'
}

/** 将版本备注码映射为可读文案（兼容历史英文码） */
export function secretVersionNoteLabel(note) {
  const raw = String(note || '').trim()
  if (!raw) return ''
  const key = raw.toLowerCase()
  const map = {
    initial: '创建时写入',
    backfill: '系统补齐历史版本',
    legacy: '历史数据迁移',
    update: '更新密钥值',
    rotate: '自动轮转回写',
    rotation: '自动轮转回写',
  }
  if (map[key]) return map[key]
  if (/^rollback\b/i.test(raw)) return '从历史版本回滚生成'
  return raw
}

/**
 * 按用途推荐的标签 / 元数据（最佳实践）。
 * - labels：筛选与关联用，勿放敏感明文
 * - metadata：可回显的明文标识；真正密钥放 secret_value
 * - secretValueHint：密钥值填写提示
 * - valueInput：密钥值输入形态 password（单行密文）| textarea（多行，如 kubeconfig / PEM）
 */
export const SECRET_KIND_RECOMMENDATIONS = {
  general: {
    valueInput: 'password',
    secretValueHint: '任意敏感字符串；无法归类时用此项',
    labels: [
      { key: 'owner', example: 'platform', tip: '责任团队或系统' },
      { key: 'env', example: 'dev', tip: '适用环境：dev / staging / prod' },
    ],
    metadata: [
      { key: 'usage', example: 'ci_cache', tip: '用途说明（明文）' },
    ],
  },
  cloud_account: {
    valueInput: 'password',
    secretValueHint: '仅放 AccessKey Secret / SK；AK、账号 ID 放元数据',
    labels: [
      { key: 'provider', example: 'aliyun', tip: '云厂商：aliyun / tencent / aws / huawei' },
      { key: 'account_type', example: 'ram_user', tip: 'root / ram_user / sts_role 等' },
      { key: 'env', example: 'prod', tip: '适用环境' },
    ],
    metadata: [
      { key: 'provider', example: 'aliyun', tip: '云厂商（与标签可重复，便于详情直读）' },
      { key: 'account_id', example: '123456789012', tip: '云账号 ID / UID' },
      { key: 'ak', example: 'LTAI...', tip: 'AccessKey ID（明文标识，非 Secret）' },
      { key: 'username', example: 'devops-deploy', tip: 'RAM/IAM 用户名' },
      { key: 'region', example: 'cn-hangzhou', tip: '默认地域（可选）' },
    ],
  },
  kubeconfig: {
    valueInput: 'textarea',
    secretValueHint: '完整 kubeconfig YAML，或 ServiceAccount Token',
    labels: [
      { key: 'cluster', example: 'prod-k8s', tip: '集群逻辑名' },
      { key: 'auth', example: 'sa_token', tip: 'kubeconfig / sa_token / cert' },
      { key: 'env', example: 'prod', tip: '适用环境' },
    ],
    metadata: [
      { key: 'cluster_name', example: 'prod-k8s', tip: '集群名称' },
      { key: 'api_server', example: 'https://x.x.x.x:6443', tip: 'API Server 地址' },
      { key: 'context', example: 'prod-admin', tip: 'kubeconfig context 名' },
      { key: 'namespace', example: 'default', tip: '默认命名空间（可选）' },
    ],
  },
  token: {
    valueInput: 'password',
    secretValueHint: 'Token / PAT / Webhook Secret 本体',
    labels: [
      { key: 'issuer', example: 'github', tip: '签发方：github / gitlab / harbor 等' },
      { key: 'scope', example: 'api', tip: '用途范围：api / webhook / registry' },
      { key: 'env', example: 'prod', tip: '适用环境' },
    ],
    metadata: [
      { key: 'issuer', example: 'github', tip: '签发方' },
      { key: 'username', example: 'bot-ci', tip: '关联用户或机器人账号' },
      { key: 'server_url', example: 'http://host.docker.internal:8080', tip: '平台服务根地址（资源同步 Job 的 server_url）' },
      { key: 'endpoint', example: 'https://api.github.com', tip: '兼容旧字段；优先用 server_url' },
      { key: 'expires_hint', example: '2027-01-01', tip: '人工备注的过期日（策略 TTL 另配）' },
    ],
  },
  password: {
    valueInput: 'password',
    secretValueHint: '仅放密码口令；用户名放元数据',
    labels: [
      { key: 'system', example: 'ldap', tip: '目标系统：ldap / basic_auth 等' },
      { key: 'env', example: 'prod', tip: '适用环境' },
    ],
    metadata: [
      { key: 'username', example: 'app_user', tip: '登录用户名' },
      { key: 'host', example: 'auth.internal', tip: '主机或连接串主机段' },
      { key: 'port', example: '443', tip: '端口（可选）' },
    ],
  },
  database: {
    valueInput: 'password',
    secretValueHint: '仅放数据库密码；账号、连接信息放元数据',
    labels: [
      { key: 'engine', example: 'mysql', tip: '数据库类型：mysql / postgres / redis / mongodb 等' },
      { key: 'env', example: 'prod', tip: '适用环境' },
    ],
    metadata: [
      { key: 'engine', example: 'mysql', tip: '数据库类型：mysql / postgres / redis / mongodb 等' },
      { key: 'username', example: 'app_rw', tip: '数据库用户名' },
      { key: 'host', example: 'db.internal', tip: '主机地址' },
      { key: 'port', example: '3306', tip: '端口' },
      { key: 'database', example: 'app', tip: '库名 / schema' },
      { key: 'charset', example: 'utf8mb4', tip: '字符集（可选）' },
    ],
  },
  certificate: {
    valueInput: 'textarea',
    secretValueHint: '私钥或「证书+私钥」整包 PEM；公钥证书可放元数据或同包',
    labels: [
      { key: 'cert_type', example: 'tls_server', tip: 'tls_server / tls_client / ca / mTLS' },
      { key: 'env', example: 'prod', tip: '适用环境' },
    ],
    metadata: [
      { key: 'cn', example: 'api.example.com', tip: '证书 CN / 主域名' },
      { key: 'sans', example: 'api.example.com,*.example.com', tip: 'SAN 列表（可选）' },
      { key: 'not_after', example: '2027-06-01', tip: '证书过期日备注' },
      { key: 'issuer', example: 'LetsEncrypt', tip: '签发 CA（可选）' },
    ],
  },
  other: {
    valueInput: 'textarea',
    secretValueHint: '专用凭证原文；请在描述与元数据写清用途',
    labels: [
      { key: 'purpose', example: 'vendor_sdk', tip: '自定义用途标识' },
      { key: 'vendor', example: 'acme', tip: '供应商或系统名' },
      { key: 'env', example: 'prod', tip: '适用环境' },
    ],
    metadata: [
      { key: 'purpose', example: 'vendor_sdk', tip: '用途说明' },
      { key: 'endpoint', example: 'https://vendor.example/api', tip: '关联端点（可选）' },
      { key: 'username', example: 'client_id', tip: '非敏感标识（可选）' },
    ],
  },
}

export function secretKindRecommendation(kind) {
  const k = String(kind || '').trim() || 'general'
  return SECRET_KIND_RECOMMENDATIONS[k] || SECRET_KIND_RECOMMENDATIONS.general
}

/** 密钥值是否用多行文本框（kubeconfig / 证书等） */
export function secretKindValueUsesTextarea(kind) {
  return secretKindRecommendation(kind).valueInput === 'textarea'
}

/**
 * CI 流水线常用 Secret 快捷创建预设（打开新建表单并预填 name/kind/metadata）。
 * 用户仍需粘贴 secret_value（及确认 server_url / username）。
 */
export const CI_SECRET_PRESETS = [
  {
    id: 'devops_api_token',
    title: '制品上报凭据',
    hint: 'devops_api_token · API Token + metadata.server_url',
    query: {
      kind: 'token',
      name: 'devops_api_token',
      desc: '制品登记与证据上报（流水线 CI）',
      server_url: 'http://host.docker.internal:8080',
      issuer: 'shipdeck',
      scope: 'api',
    },
  },
  {
    id: 'registry',
    title: '镜像仓库凭据',
    hint: 'registry · 密码 + metadata.username（供 image_push）',
    query: {
      kind: 'password',
      name: 'registry',
      desc: 'image_push 登录 Registry',
      username: '',
      system: 'registry',
    },
  },
]

/** 平台 CI 凭据约定名（与流水线模板 ${}、IMPORT.md 一致） */
export const PLATFORM_CI_SECRET_NAMES = CI_SECRET_PRESETS.map((p) =>
  String(p.query?.name || p.id).trim(),
).filter(Boolean)

/**
 * 从可引用列表中为约定名挑选最佳目标（优先系统空间）。
 * @param {object[]} shareableItems
 * @param {string} secretName
 */
export function pickShareableCiTarget(shareableItems, secretName) {
  const name = String(secretName || '').trim()
  if (!name) return null
  const hits = (shareableItems || []).filter(
    (s) => String(s?.secret_name || '').trim() === name,
  )
  if (!hits.length) return null
  const systemHit = hits.find(
    (s) => String(s?.namespace || '').trim() === SYSTEM_NS_CODE,
  )
  return systemHit || hits[0]
}

/**
 * 业务空间一键开通托管平台 CI 引用（后端 Provision API；幂等）。
 * @param {object} [opts]
 * @param {string} [opts.domain] delivery|ops
 * @returns {Promise<{
 *   created: string[],
 *   skipped: string[],
 *   missing: string[],
 *   upgraded: string[],
 *   failed: { name: string, message: string }[],
 * }>}
 */
export async function provisionPlatformCiCredentialRefs(opts = {}) {
  const domain = String(opts.domain || 'delivery').trim() || 'delivery'
  try {
    const res = await API.flow.ProvisionPlatformCI({ domain })
    return {
      created: res?.created || [],
      skipped: res?.skipped || [],
      missing: res?.missing || [],
      upgraded: res?.upgraded || [],
      failed: res?.failed || [],
    }
  } catch (err) {
    throw new Error(err?.response?.data?.message || err?.message || '开通平台 CI 凭据失败')
  }
}

/**
 * 查询平台 CI 开通状态（需 provision 权限；403 时返回 null）。
 * @param {object} [opts]
 * @param {string} [opts.domain]
 */
export async function fetchPlatformCiStatus(opts = {}) {
  const domain = String(opts.domain || 'delivery').trim() || 'delivery'
  try {
    return await API.flow.PlatformCIStatus({ domain })
  } catch (err) {
    const status = err?.response?.status
    if (status === 403 || status === 401) return null
    throw new Error(err?.response?.data?.message || err?.message || '查询平台 CI 状态失败')
  }
}

/** @param {object|null} status */
export function platformCiMissingNames(status) {
  if (!status) return []
  if (Array.isArray(status.missing) && status.missing.length) {
    return status.missing.map((n) => String(n).trim()).filter(Boolean)
  }
  return (status.items || [])
    .filter((it) => !it?.ready)
    .map((it) => String(it?.name || '').trim())
    .filter(Boolean)
}

