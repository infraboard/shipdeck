/**
 * 部署规格：modes / profiles / sizes / presets 来自 GET /deploy_spec/catalog
 */
import { reactive } from 'vue'
import API from '@/api'
import { createCatalogLoader, labelOf, replaceArray } from '@/utils/catalogLoader'

/** @type {Array<{ value: string, label: string, description?: string }>} */
export const DS_MODE_OPTIONS = reactive([])
/** @type {Array<{ value: string, label: string, description?: string }>} */
export const DS_PROFILE_OPTIONS = reactive([])
/** @type {Array<{ value: string, label: string, description?: string }>} */
export const DS_SIZE_OPTIONS = reactive([])
/** @type {Array<object>} */
export const DS_PRESETS = reactive([])

const PROFILE_FALLBACK = {
  general: '通用',
  cpu: 'CPU 型',
  memory: '内存型',
  io: 'IO 型',
  custom: '自定义',
}

const SIZE_FALLBACK = {
  tiny: '超小',
  small: '小',
  medium: '中',
  large: '大',
  xlarge: '超大',
}

const BUILTIN_PROFILE_ORDER = ['general', 'cpu', 'memory', 'io']

const loader = createCatalogLoader(
  () => API.mdeploy.DeploySpecCatalog(),
  (data) => {
    replaceArray(DS_MODE_OPTIONS, data.modes)
    replaceArray(DS_PROFILE_OPTIONS, data.profiles)
    replaceArray(DS_SIZE_OPTIONS, data.sizes)
    replaceArray(DS_PRESETS, data.presets)
  },
)

export async function ensureDeploySpecCatalog(force = false) {
  return loader.ensure(force)
}

export function dsModeLabel(v) {
  return labelOf(DS_MODE_OPTIONS, v, v || '-')
}

export function dsProfileLabel(v) {
  const key = String(v || '').trim()
  return labelOf(DS_PROFILE_OPTIONS, key, PROFILE_FALLBACK[key] || key || '-')
}

export function dsSizeLabel(v) {
  const key = String(v || '').trim()
  return labelOf(DS_SIZE_OPTIONS, key, SIZE_FALLBACK[key] || key || '-')
}

export function dsBuiltinProfiles() {
  const fromCatalog = (DS_PROFILE_OPTIONS || []).filter((p) => p.value && p.value !== 'custom')
  if (fromCatalog.length) return fromCatalog
  return BUILTIN_PROFILE_ORDER.map((value) => ({
    value,
    label: PROFILE_FALLBACK[value] || value,
  }))
}

export function dsPresetsFor(mode, profile) {
  return (DS_PRESETS || []).filter(
    (p) => p.deploy_mode === mode && (!profile || p.profile === profile),
  )
}

/** createType id → deploy_mode */
export function deployModeFromCreateType(createTypeId, platform) {
  const id = String(createTypeId || '').trim()
  if (id === 'aws-stack' || id === 'aws_stack') return 'aws_stack'
  if (id === 'lambda') return 'lambda'
  if (id === 'vm') return 'vm'
  if (id === 'k8s') return 'k8s'
  const p = String(platform || '').trim()
  if (p === 'vm') return 'vm'
  if (p === 'aws') return 'lambda'
  return 'k8s'
}

export function cloneSpec(spec) {
  return JSON.parse(JSON.stringify(spec || {}))
}

export function formatCostBar(costIndex) {
  const n = Number(costIndex) || 0
  const max = 16
  const filled = Math.max(1, Math.round((n / max) * 8))
  return '█'.repeat(filled) + '░'.repeat(8 - filled)
}

const SPEC_FIELD_LABELS = {
  cpu_request: 'CPU 请求',
  cpu_limit: 'CPU 上限',
  memory_request: '内存请求',
  memory_limit: '内存上限',
  ephemeral_storage_limit: '临时存储上限',
  vcpu: 'vCPU',
  memory_mb: '内存 (MB)',
  disk_gb: '磁盘 (GiB)',
  timeout_sec: '超时 (秒)',
  ephemeral_storage_mb: '临时存储 (MB)',
  hint_instance_class: '建议实例类型',
  instance_class: '实例类型',
  hint_storage_gb: '建议存储 (GiB)',
  storage_gb: '存储 (GiB)',
  recommended_replicas: '推荐副本数',
}

const SPEC_FIELD_READONLY = new Set(['cost_index', 'cost_label'])

export function dsSpecFieldLabel(key) {
  const k = String(key || '').trim()
  return SPEC_FIELD_LABELS[k] || k
}

export function dsEditableSpecKeys(spec) {
  return Object.keys(spec || {}).filter((k) => !SPEC_FIELD_READONLY.has(k))
}

function fmtMemMb(mb) {
  const n = Number(mb)
  if (!Number.isFinite(n) || n <= 0) return ''
  if (n >= 1024 && n % 1024 === 0) return `${n / 1024}Gi`
  if (n >= 1024) return `${(n / 1024).toFixed(1)}Gi`
  return `${n}Mi`
}

/**
 * 下拉/列表用的具体资源摘要（按 deploy_mode）。
 * @returns {{ primary: string, chips: string[], costLabel: string }}
 */
export function formatSpecSummary(spec, deployMode) {
  const s = spec || {}
  const mode = String(deployMode || '').trim()
  const costLabel = String(s.cost_label || '').trim()
  const chips = []

  if (mode === 'k8s' || s.cpu_request != null || s.memory_request != null) {
    if (s.cpu_request || s.cpu_limit) {
      chips.push(`CPU ${s.cpu_request || '-'}~${s.cpu_limit || '-'}`)
    }
    if (s.memory_request || s.memory_limit) {
      chips.push(`内存 ${s.memory_request || '-'}~${s.memory_limit || '-'}`)
    }
    if (s.ephemeral_storage_limit) {
      chips.push(`临时盘 ${s.ephemeral_storage_limit}`)
    }
  } else if (mode === 'vm' || s.vcpu != null) {
    if (s.vcpu != null) chips.push(`${s.vcpu} vCPU`)
    if (s.memory_mb != null) chips.push(`内存 ${fmtMemMb(s.memory_mb)}`)
    if (s.disk_gb != null) chips.push(`磁盘 ${s.disk_gb}Gi`)
  } else if (mode === 'lambda' || (s.memory_mb != null && s.timeout_sec != null)) {
    if (s.memory_mb != null) chips.push(`内存 ${fmtMemMb(s.memory_mb)}`)
    if (s.timeout_sec != null) chips.push(`超时 ${s.timeout_sec}s`)
    if (s.ephemeral_storage_mb != null) chips.push(`临时盘 ${fmtMemMb(s.ephemeral_storage_mb)}`)
  } else if (mode === 'aws_stack' || s.hint_instance_class || s.instance_class) {
    if (s.hint_instance_class || s.instance_class) {
      chips.push(String(s.hint_instance_class || s.instance_class))
    }
    if (s.hint_storage_gb != null || s.storage_gb != null) {
      chips.push(`存储 ${s.hint_storage_gb ?? s.storage_gb}Gi`)
    }
  } else {
    ;['cpu_request', 'cpu_limit', 'memory_request', 'memory_limit', 'vcpu', 'memory_mb'].forEach(
      (k) => {
        if (s[k] != null && s[k] !== '') chips.push(`${k}=${s[k]}`)
      },
    )
  }

  const primary = chips.slice(0, 2).join(' · ') || '未填写资源'
  return { primary, chips, costLabel }
}
