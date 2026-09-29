/**
 * 环境展示工具：枚举从 GET /environment/catalog 加载，禁止前后端各维护一份。
 * 页面 onMounted 先 await ensureEnvironmentCatalog()
 */
import { reactive } from 'vue'
import API from '@/api'
import { createCatalogLoader, labelOf, replaceArray } from '@/utils/catalogLoader'

/** @type {Array<{ value: string, label: string }>} */
export const ENV_TYPE_OPTIONS = reactive([])
/** @type {Array<{ value: string, label: string, hint?: string, group?: string }>} */
export const ENV_PURPOSE_OPTIONS = reactive([])
/** @type {Array<{ value: string, label: string }>} */
export const ENV_PROVIDER_OPTIONS = reactive([])
/** @type {Array<{ value: string, label: string, hint?: string, detail?: string }>} */
export const ENV_STATUS_OPTIONS = reactive([])
/** @type {Array<{ value: string, label: string }>} */
export const ENV_DEPRECATION_POLICY_OPTIONS = reactive([])
/** @type {Array<{ value: string, label: string }>} */
export const ENV_RESOURCE_RELEASE_OPTIONS = reactive([])
/** @type {Array<{ value: string, label: string }>} */
export const ENV_VISIBILITY_OPTIONS = reactive([])
/** @type {Array<{ value: string, label: string }>} */
export const ENV_SOD_ROLE_OPTIONS = reactive([])
/** 回归账号可绑定的环境类型，来自 catalog.verify_account_env_types */
export const VERIFY_ACCOUNT_ENV_OPTIONS = reactive([])

/** 合法下一跳（不含自身）；由 catalog.status_transitions 填充 */
export const ENV_STATUS_TRANSITIONS = reactive({
  setup: ['active', 'retired'],
  active: ['sunsetting', 'setup'],
  sunsetting: ['active', 'retired'],
  retired: ['sunsetting', 'archived'],
  archived: [],
})

/** @type {Record<string, { is_production: boolean, require_approval: boolean, allow_debug: boolean, lock_production?: boolean, hint?: string }>} */
export const ENV_GOVERNANCE_BY_TYPE = reactive({})

export let ENV_LIFECYCLE_TOOLTIP =
  '生产周期：筹备中 → 可用 → 即将关闭 → 已关闭 → 已归档；不可跳步。新建默认筹备中，完成准备后再切可用'

const loader = createCatalogLoader(
  () => API.cmdb.EnvironmentCatalog(),
  (data) => {
    replaceArray(ENV_TYPE_OPTIONS, data.types)
    replaceArray(ENV_PURPOSE_OPTIONS, data.purposes)
    replaceArray(ENV_PROVIDER_OPTIONS, data.providers)
    replaceArray(ENV_STATUS_OPTIONS, data.statuses)
    replaceArray(ENV_DEPRECATION_POLICY_OPTIONS, data.deprecation_policies)
    replaceArray(ENV_RESOURCE_RELEASE_OPTIONS, data.resource_releases)
    replaceArray(ENV_VISIBILITY_OPTIONS, data.visibilities)
    replaceArray(ENV_SOD_ROLE_OPTIONS, data.sod_roles)
    replaceArray(VERIFY_ACCOUNT_ENV_OPTIONS, data.verify_account_env_types)
    Object.keys(ENV_GOVERNANCE_BY_TYPE).forEach((k) => {
      delete ENV_GOVERNANCE_BY_TYPE[k]
    })
    if (data.governance_by_type && typeof data.governance_by_type === 'object') {
      Object.assign(ENV_GOVERNANCE_BY_TYPE, data.governance_by_type)
    }
    if (data.status_transitions && typeof data.status_transitions === 'object') {
      Object.keys(ENV_STATUS_TRANSITIONS).forEach((k) => {
        delete ENV_STATUS_TRANSITIONS[k]
      })
      Object.assign(ENV_STATUS_TRANSITIONS, data.status_transitions)
    }
    if (data.lifecycle_tooltip) {
      ENV_LIFECYCLE_TOOLTIP = data.lifecycle_tooltip
    }
  },
)

export async function ensureEnvironmentCatalog(force = false) {
  return loader.ensure(force)
}

/** 归一历史别名 */
export function normalizeEnvStatus(status) {
  if (status === 'deprecating') return 'sunsetting'
  if (status === 'disabled') return 'retired'
  return status || 'active'
}

export function envTypeLabel(type) {
  return labelOf(ENV_TYPE_OPTIONS, type)
}

export function envPurposeLabel(purpose) {
  return labelOf(ENV_PURPOSE_OPTIONS, purpose || 'general', purpose || '通用')
}

/** 当前环境下可选用途：通用（无 group）+ 与 type 匹配的 group */
export function envPurposeOptionsForType(type) {
  const t = String(type || '').trim()
  return (ENV_PURPOSE_OPTIONS || []).filter((opt) => {
    const g = String(opt.group || '').trim()
    return !g || g === t
  })
}

/** 按环境类型套用的治理默认（catalog.governance_by_type） */
export function envGovernanceDefaultsForType(type) {
  const t = String(type || '').trim() || 'dev'
  const fromCatalog = ENV_GOVERNANCE_BY_TYPE[t]
  if (fromCatalog) {
    return {
      is_production: !!fromCatalog.is_production,
      require_approval: !!fromCatalog.require_approval,
      allow_debug: fromCatalog.allow_debug !== false,
      lock_production: !!fromCatalog.lock_production,
      hint: fromCatalog.hint || '',
    }
  }
  // catalog 未就绪时的兜底（与后端 GovernancePresetForType 对齐）
  if (t === 'prod' || t === 'dr') {
    return {
      is_production: true,
      require_approval: true,
      allow_debug: false,
      lock_production: true,
      hint: t === 'dr' ? '灾备：按生产级治理' : '生产：强制生产级',
    }
  }
  if (t === 'pre') {
    return {
      is_production: true,
      require_approval: true,
      allow_debug: false,
      lock_production: false,
      hint: '预发：准生产治理',
    }
  }
  return {
    is_production: false,
    require_approval: false,
    allow_debug: true,
    lock_production: false,
    hint: '非生产环境：默认免审批、可调试',
  }
}

export function envProviderLabel(provider) {
  return labelOf(ENV_PROVIDER_OPTIONS, provider)
}

export function envStatusLabel(status) {
  const s = normalizeEnvStatus(status)
  return labelOf(ENV_STATUS_OPTIONS, s, s || '-')
}

export function envStatusDetail(status) {
  const s = normalizeEnvStatus(status)
  const opt = ENV_STATUS_OPTIONS.find((o) => o.value === s)
  return opt?.detail || ''
}

export function envStatusHint(status) {
  const s = normalizeEnvStatus(status)
  const opt = ENV_STATUS_OPTIONS.find((o) => o.value === s)
  return opt?.hint || ''
}

export function envVisibilityLabel(visibility) {
  return labelOf(ENV_VISIBILITY_OPTIONS, visibility)
}

export function sodRoleLabel(role) {
  return labelOf(ENV_SOD_ROLE_OPTIONS, role, role || '-')
}

export function envDeprecationPolicyLabel(policy) {
  return labelOf(ENV_DEPRECATION_POLICY_OPTIONS, policy)
}

export function envResourceReleaseLabel(status) {
  return labelOf(ENV_RESOURCE_RELEASE_OPTIONS, status)
}

export function envStatusBadge(status) {
  const s = normalizeEnvStatus(status)
  if (s === 'setup') return 'processing'
  if (s === 'active') return 'success'
  if (s === 'sunsetting') return 'warning'
  if (s === 'retired') return 'danger'
  if (s === 'archived') return 'default'
  return 'default'
}

export function envStatusTagColor(status) {
  const s = normalizeEnvStatus(status)
  if (s === 'setup') return 'cyan'
  if (s === 'active') return 'green'
  if (s === 'sunsetting') return 'orangered'
  if (s === 'retired') return 'red'
  if (s === 'archived') return 'gray'
  return 'gray'
}

export function envDisplayTitle(env) {
  if (!env) return '-'
  return env.display_name || env.name || '-'
}

/** 当前状态下可选的状态列表（含自身） */
export function envAllowedStatusOptions(currentStatus) {
  const cur = normalizeEnvStatus(currentStatus)
  const next = ENV_STATUS_TRANSITIONS[cur] || []
  const allowed = new Set([cur, ...next])
  return ENV_STATUS_OPTIONS.filter((o) => allowed.has(o.value))
}

/** 当前状态下合法下一跳（不含自身） */
export function envStatusTransitionTargets(currentStatus) {
  const cur = normalizeEnvStatus(currentStatus)
  return [...(ENV_STATUS_TRANSITIONS[cur] || [])]
}

/**
 * 是否为状态机允许的回退边：
 * active → setup、sunsetting → active、retired → sunsetting
 */
export function isEnvStatusRollback(from, to) {
  const f = normalizeEnvStatus(from)
  const t = normalizeEnvStatus(to)
  return (
    (f === 'active' && t === 'setup') ||
    (f === 'sunsetting' && t === 'active') ||
    (f === 'retired' && t === 'sunsetting')
  )
}

/**
 * Hero / 操作区用的流转动作元数据。
 * @returns {{ to: string, label: string, description: string, primary: boolean, rollback: boolean, danger: boolean, needs: ''|'sunsetting'|'archive' }[]}
 */
export function envStatusTransitionActions(currentStatus) {
  const from = normalizeEnvStatus(currentStatus)
  return envStatusTransitionTargets(from).map((to) => {
    const rollback = isEnvStatusRollback(from, to)
    let danger = to === 'retired' || to === 'archived'
    let label = `切换为${envStatusLabel(to)}`
    let description = `${envStatusLabel(from)} → ${envStatusLabel(to)}`
    let needs = ''
    let primary = false

    if (from === 'setup' && to === 'active') {
      label = '完成筹备'
      description = '筹备完成，设为可用，可正式接收部署'
      primary = true
    } else if (from === 'setup' && to === 'retired') {
      label = '放弃筹备'
      description = '筹备放弃，进入已关闭（资源默认保留）'
      danger = true
    } else if (from === 'active' && to === 'sunsetting') {
      label = '开始退役'
      description = '进入即将关闭，须填写公告与迁移目标'
      needs = 'sunsetting'
      primary = true
    } else if (from === 'active' && to === 'setup') {
      label = '退回筹备中'
      description = '回退到筹备中（暂不可正式部署）'
    } else if (from === 'sunsetting' && to === 'active') {
      label = '取消退役'
      description = '回退为可用，取消关闭过渡'
      primary = true
    } else if (from === 'sunsetting' && to === 'retired') {
      label = '确认关闭'
      description = '逻辑下线：禁止部署，资源默认仍保留'
      danger = true
    } else if (from === 'retired' && to === 'sunsetting') {
      label = '误关挽回'
      description = '回退到即将关闭，须保留/补齐公告与迁移目标'
      needs = 'sunsetting'
      primary = true
    } else if (from === 'retired' && to === 'archived') {
      label = '确认归档'
      description = '资源已释放或不托管后进入只读终点'
      needs = 'archive'
      danger = true
    }

    return { to, label, description, primary, rollback, danger, needs }
  })
}

export function isEnvSetup(env) {
  return !!env && normalizeEnvStatus(env.status) === 'setup'
}

export function isEnvSunsetting(env) {
  return !!env && normalizeEnvStatus(env.status) === 'sunsetting'
}

/** @deprecated 使用 isEnvSunsetting */
export function isEnvDeprecating(env) {
  return isEnvSunsetting(env)
}

export function envBlocksDeploy(env) {
  if (!env) return true
  const s = normalizeEnvStatus(env.status)
  if (s === 'setup' || s === 'retired' || s === 'archived') return true
  if (s === 'sunsetting') {
    const p = env.deprecation_policy || 'warn'
    return p === 'block_new' || p === 'block_all'
  }
  return false
}

export function envSelectableForDeploy(env) {
  if (!env) return false
  const s = normalizeEnvStatus(env.status)
  return s === 'active' || s === 'sunsetting'
}

/**
 * 构建选择即将关闭环境时的纯文本公告（Toast 等）。
 */
export function buildEnvDeprecationNotice(env, migrateEnv) {
  if (!isEnvSunsetting(env)) return ''
  const parts = []
  const title = envDisplayTitle(env)
  parts.push(`当前环境「${title}」即将关闭`)
  if (env.deprecation_notice) {
    parts.push(String(env.deprecation_notice).trim())
  }
  const migrateLabel = migrateEnv
    ? envDisplayTitle(migrateEnv)
    : env.migrate_to
      ? env.migrate_to
      : ''
  if (migrateLabel) {
    parts.push(`建议部署到环境「${migrateLabel}」`)
  }
  if (env.sunset_at) {
    const t = new Date(env.sunset_at)
    if (!Number.isNaN(t.getTime())) {
      parts.push(`计划关闭时间：${t.toLocaleString('zh-CN')}`)
    }
  }
  return parts.join('。') + '。'
}
