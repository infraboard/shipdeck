import { reactive } from 'vue'
import API from '@/api'
import { createCatalogLoader, labelOf, colorOf, replaceArray } from '@/utils/catalogLoader'

/** 发版业务错误 reason（ApiException.reason），前端按码引导。 */
export const APPRELEASE_REASON_NO_AVAILABLE_ARTIFACT = 'APPRELEASE_NO_AVAILABLE_ARTIFACT'

/** 从 axios 错误取出后端 ApiException 载荷。 */
export function getApiExceptionPayload(error) {
  const data = error?.response?.data
  return data && typeof data === 'object' ? data : null
}

/** 历史 Namespace.extras 键（仅迁移/strip；新配置走策略表） */
const APPRELEASE_EXTRA_KEYS = [
  'apprelease.default_promote_template_id',
  'apprelease.allowed_change_ref_patterns',
  'apprelease.require_critical_sod_disjoint',
  'apprelease.allow_auto_batch_remediation',
  'apprelease.approval_provider',
  'apprelease.approval_webhook_secret',
  'apprelease.approval_webhook_hint_url',
  'apprelease.notify_webhook_url',
]

/** 保存空间基础信息前剥离发版相关 extras，避免复活已迁出的键。 */
export function stripAppreleaseExtras(extras) {
  const src = extras && typeof extras === 'object' ? extras : {}
  const out = {}
  for (const [k, v] of Object.entries(src)) {
    if (APPRELEASE_EXTRA_KEYS.includes(k)) continue
    out[k] = v
  }
  return out
}

/** @type {Array<{ value: string, label: string }>} */
export const APPLICATION_RELEASE_STATUS_OPTIONS = reactive([])
/** @type {Array<{ value: string, label: string }>} */
export const APPLICATION_RELEASE_OUTCOME_OPTIONS = reactive([])
/** @type {Array<{ value: string, label: string }>} */
export const APPLICATION_RELEASE_STAGE_STATUS_OPTIONS = reactive([])
/** @type {Array<{ value: string, label: string, hint?: string }>} */
export const APPLICATION_RELEASE_PATH_PROFILE_OPTIONS = reactive([])
/** @type {Array<{ value: string, label: string, hint?: string }>} */
export const APPLICATION_RELEASE_CHANGE_KIND_OPTIONS = reactive([])
/** @type {Array<{ value: string, label: string, hint?: string }>} */
export const APPLICATION_RELEASE_TRACK_KEY_OPTIONS = reactive([])
/** @type {Array<{ value: string, label: string, hint?: string }>} */
export const APPLICATION_RELEASE_PHASE_OPTIONS = reactive([])
/** @type {Array<{ value: string, label: string }>} */
export const APPLICATION_RELEASE_TRACK_STATUS_OPTIONS = reactive([])
/** @type {Array<{ value: string, label: string }>} */
export const APPLICATION_RELEASE_EXECUTION_MODE_OPTIONS = reactive([])
/** @type {Array<{ value: string, label: string }>} */
export const APPLICATION_RELEASE_REMEDIATION_MODE_OPTIONS = reactive([])
/** @type {Array<{ value: string, label: string }>} */
export const APPLICATION_RELEASE_REMEDIATION_STATUS_OPTIONS = reactive([])
/** @type {Array<{ value: string, label: string, hint?: string, color?: string }>} */
export const APPLICATION_RELEASE_MEMBER_REMEDIATION_STATUS_OPTIONS = reactive([])
/** @type {Array<{ value: string, label: string }>} */
export const APPLICATION_RELEASE_ADMISSION_OPTIONS = reactive([])
/** @type {Array<{ value: string, label: string }>} */
export const APPLICATION_RELEASE_APPROVAL_STATUS_OPTIONS = reactive([])
/** @type {Array<{ value: string, label: string, hint?: string }>} */
export const APPLICATION_RELEASE_APPROVAL_PROVIDER_OPTIONS = reactive([])
/** @type {Array<{ value: string, label: string, hint?: string }>} */
export const APPLICATION_RELEASE_CD_BLOCKER_OPTIONS = reactive([])

const loader = createCatalogLoader(
  () => API.mdeploy.ApplicationReleaseCatalog(),
  (data) => {
    replaceArray(APPLICATION_RELEASE_STATUS_OPTIONS, data.statuses)
    replaceArray(APPLICATION_RELEASE_OUTCOME_OPTIONS, data.outcomes)
    replaceArray(APPLICATION_RELEASE_STAGE_STATUS_OPTIONS, data.stage_statuses)
    replaceArray(APPLICATION_RELEASE_PATH_PROFILE_OPTIONS, data.path_profiles)
    replaceArray(APPLICATION_RELEASE_CHANGE_KIND_OPTIONS, data.change_kinds)
    replaceArray(APPLICATION_RELEASE_TRACK_KEY_OPTIONS, data.track_keys)
    replaceArray(APPLICATION_RELEASE_PHASE_OPTIONS, data.release_phases)
    replaceArray(APPLICATION_RELEASE_TRACK_STATUS_OPTIONS, data.track_statuses)
    replaceArray(APPLICATION_RELEASE_EXECUTION_MODE_OPTIONS, data.execution_modes)
    replaceArray(APPLICATION_RELEASE_REMEDIATION_MODE_OPTIONS, data.remediation_modes)
    replaceArray(APPLICATION_RELEASE_REMEDIATION_STATUS_OPTIONS, data.remediation_statuses)
    replaceArray(
      APPLICATION_RELEASE_MEMBER_REMEDIATION_STATUS_OPTIONS,
      data.member_remediation_statuses,
    )
    replaceArray(APPLICATION_RELEASE_ADMISSION_OPTIONS, data.admissions)
    replaceArray(APPLICATION_RELEASE_APPROVAL_STATUS_OPTIONS, data.approval_statuses)
    replaceArray(APPLICATION_RELEASE_APPROVAL_PROVIDER_OPTIONS, data.approval_providers)
    replaceArray(APPLICATION_RELEASE_CD_BLOCKER_OPTIONS, data.cd_blockers)
  },
)

export async function ensureApplicationReleaseCatalog(force = false) {
  return loader.ensure(force)
}

export function applicationReleaseStatusLabel(status) {
  return labelOf(APPLICATION_RELEASE_STATUS_OPTIONS, status, status || '-')
}

export function applicationReleaseStatusColor(status) {
  switch (status) {
    case 'draft':
      return 'gray'
    case 'in_progress':
      return 'arcoblue'
    case 'completed':
      return 'green'
    case 'aborted':
      return 'orangered'
    case 'failed':
      return 'red'
    default:
      return 'gray'
  }
}

export function applicationReleaseOutcomeLabel(outcome) {
  return labelOf(APPLICATION_RELEASE_OUTCOME_OPTIONS, outcome, outcome || '-')
}

export function applicationReleaseStageStatusLabel(status) {
  return labelOf(APPLICATION_RELEASE_STAGE_STATUS_OPTIONS, status, status || '-')
}

export function applicationReleaseStageStatusHint(status) {
  const opt = (APPLICATION_RELEASE_STAGE_STATUS_OPTIONS || []).find(
    (o) => o && String(o.value) === String(status || ''),
  )
  return String(opt?.hint || opt?.detail || '').trim()
}

/** 阶段主轴流转一句话（气泡标题下路径）。 */
export const APPLICATION_RELEASE_STAGE_LIFECYCLE_PATH =
  '待开始 → 就绪 → 发布中 → 已验证 → 已通过；可打回至就绪。'

/** 阶段生命周期总览（纯文本兜底；优先用结构化 Popover）。 */
export function applicationReleaseStageLifecycleTip() {
  const lines = (APPLICATION_RELEASE_STAGE_STATUS_OPTIONS || [])
    .filter((o) => o?.value && o?.label)
    .map((o) => {
      const hint = String(o.hint || '').trim()
      return hint ? `${o.label}：${hint}` : o.label
    })
  if (!lines.length) {
    return APPLICATION_RELEASE_STAGE_LIFECYCLE_PATH
  }
  return [`流转：${APPLICATION_RELEASE_STAGE_LIFECYCLE_PATH}`, ...lines].join('\n')
}

export function applicationReleaseStageStatusColor(status) {
  switch (status) {
    case 'pending':
      return 'gray'
    case 'ready':
      return 'cyan'
    case 'releasing':
      return 'arcoblue'
    case 'verified':
      return 'purple'
    case 'passed':
      return 'green'
    case 'failed':
      return 'red'
    case 'skipped':
      return 'gray'
    case 'rolling_back':
      return 'orangered'
    default:
      return 'gray'
  }
}

export function applicationReleasePathProfileLabel(profile) {
  return labelOf(APPLICATION_RELEASE_PATH_PROFILE_OPTIONS, profile, profile || '-')
}

export function applicationReleaseChangeKindLabel(kind) {
  return labelOf(APPLICATION_RELEASE_CHANGE_KIND_OPTIONS, kind, kind || '-')
}

// 阶段中文名以后端 catalog（release_phases）为唯一来源，这里只是**加载前**的兜底；
// 「gray」是发布**阶段**的灰度白名单验证，与正式方式 slot_rollout（灰度滚动）不是一回事。
const phaseLabelUntilCatalog = { pre: '预发', gray: '灰度白名单验证', formal: '正式' }

export function applicationReleasePhaseLabel(phase) {
  const hit = APPLICATION_RELEASE_PHASE_OPTIONS.find((item) => item.value === phase)
  if (hit?.label) return hit.label
  return phaseLabelUntilCatalog[phase] || phase || '-'
}

export function applicationReleaseTrackKeyLabel(key) {
  return labelOf(APPLICATION_RELEASE_TRACK_KEY_OPTIONS, key, key || '-')
}

export function applicationReleaseTrackStatusLabel(status) {
  return labelOf(APPLICATION_RELEASE_TRACK_STATUS_OPTIONS, status, status || '-')
}

export function applicationReleaseTrackStatusColor(status) {
  switch (status) {
    case 'passed':
      return 'green'
    case 'failed':
      return 'red'
    case 'skipped':
      return 'gray'
    case 'pending':
      return 'orangered'
    default:
      return 'gray'
  }
}

export function applicationReleaseAdmissionLabel(admission) {
  return labelOf(APPLICATION_RELEASE_ADMISSION_OPTIONS, admission, admission || '-')
}

export function applicationReleaseApprovalStatusLabel(status) {
  return labelOf(APPLICATION_RELEASE_APPROVAL_STATUS_OPTIONS, status, status || '-')
}

export function applicationReleaseApprovalProviderLabel(provider) {
  return labelOf(APPLICATION_RELEASE_APPROVAL_PROVIDER_OPTIONS, provider, provider || '-')
}

export function applicationReleaseApprovalStatusColor(status) {
  switch (status) {
    case 'pending':
      return 'orangered'
    case 'approved':
      return 'green'
    case 'rejected':
      return 'red'
    case 'canceled':
      return 'gray'
    default:
      return 'gray'
  }
}

export function applicationReleaseRemediationStatusLabel(status) {
  return labelOf(APPLICATION_RELEASE_REMEDIATION_STATUS_OPTIONS, status, status || '-')
}

export function applicationReleaseMemberRemediationStatusLabel(status) {
  return labelOf(APPLICATION_RELEASE_MEMBER_REMEDIATION_STATUS_OPTIONS, status, status || '-')
}

export function applicationReleaseMemberRemediationStatusColor(status) {
  return colorOf(APPLICATION_RELEASE_MEMBER_REMEDIATION_STATUS_OPTIONS, status, 'orangered')
}

export function applicationReleaseRemediationModeLabel(mode) {
  return labelOf(APPLICATION_RELEASE_REMEDIATION_MODE_OPTIONS, mode, mode || '-')
}

export function applicationReleaseCdBlockerLabel(code) {
  return labelOf(APPLICATION_RELEASE_CD_BLOCKER_OPTIONS, code, code || '-')
}

export function applicationReleaseCdBlockerHint(code) {
  const opt = (APPLICATION_RELEASE_CD_BLOCKER_OPTIONS || []).find(
    (o) => o && String(o.value) === String(code || ''),
  )
  return String(opt?.hint || '').trim()
}

/** Hub / 去发布硬拦：access_unbound 只警告。 */
export function applicationReleaseOpenBlockers(row) {
  // session_type_ambiguous：去发布弹窗内手选正式方式（非生产默认直发），不挡打开弹窗
  return (row?.blockers || []).filter(
    (b) => b?.code && b.code !== 'access_unbound' && b.code !== 'session_type_ambiguous',
  )
}

export function applicationReleaseOpenBlockReason(row) {
  const first = applicationReleaseOpenBlockers(row)[0]
  if (!first?.code) return ''
  const label = applicationReleaseCdBlockerLabel(first.code)
  const hint = applicationReleaseCdBlockerHint(first.code)
  return hint ? `${label}：${hint}` : label
}

/**
 * 就绪（cd-readiness）的**按需范围**：只取本单「成员服务 × 阶段环境」。
 *
 * 后端 cd-readiness 默认按整个应用的「服务 × 环境」全量核算 ✗
 * （实测 3.2s / 3.2k 条 SQL；发版单页却只用本单涉及的那几格 ✓）
 * ⇒ 把范围当查询条件下发，后端按需加载 ✓，响应体也随之变小 ✓。
 *
 * 兜底：本单没记成员/阶段时返回空串，后端按「全量」处理（保持旧行为，不会算少）。
 */
export function applicationReleaseCdScope(rel) {
  const svcIds = new Set()
  const envIds = new Set()
  const add = (set) => (v) => {
    const id = String(v ?? '').trim()
    if (id) set.add(id)
  }
  const addSvc = add(svcIds)
  const addEnv = add(envIds)
  for (const m of rel?.members || []) addSvc(m?.service_id)
  for (const st of rel?.stages || []) {
    addEnv(st?.environment_id)
    for (const b of st?.bindings || []) addSvc(b?.service_id)
    for (const ph of st?.phases || []) {
      for (const m of ph?.members || []) addSvc(m?.service_id)
    }
  }
  return {
    service_ids: Array.from(svcIds).join(','),
    environment_ids: Array.from(envIds).join(','),
  }
}

/** 单元「回上一版」落地发版单补救区（?focus=remediation）。 */
export function applicationReleaseRemediationRoute(id) {
  return {
    name: 'ApplicationReleaseDetail',
    params: { id },
    query: { focus: 'remediation' },
  }
}

export {
  phaseDeployTagColor,
  phaseDeployTagHint,
  resolvePhaseDeploys,
  sessionPhasesForDisplay,
} from './applicationReleasePhaseDeploys'
