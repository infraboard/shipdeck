/**
 * Job / 插件市场展示工具：状态/适用场景/分类从 GET /job/enum-catalog 加载。
 * 页面 onMounted 先 await ensureJobEnumCatalog()
 */
import { reactive } from 'vue'
import API from '@/api'
import { createCatalogLoader, labelOf, replaceArray } from '@/utils/catalogLoader'

export const JOB_STATUS_DRAFT = 'draft'
export const JOB_STATUS_PUBLISHED = 'published'
export const JOB_STATUS_DEPRECATED = 'deprecated'

export const JOB_PURPOSE_GENERAL = 'general'
export const JOB_PURPOSE_PIPELINE = 'pipeline'
export const JOB_PURPOSE_BLUEPRINT = 'blueprint'
export const JOB_PURPOSE_SECRET_ROTATION = 'secret_rotation'
export const JOB_PURPOSE_CRON = 'cron'

export const JOB_CATEGORY_UTILITY = 'utility'

export const JOB_STATUS_OPTIONS = reactive([])
export const JOB_PURPOSE_OPTIONS = reactive([])
/** @type {Array<{ value: string, label: string, hint?: string, children?: Array<{value:string,label:string}> }>} */
export const JOB_CATEGORY_OPTIONS = reactive([])
export const JOB_ON_FAILURE_POLICY_OPTIONS = reactive([])

/** @type {Record<string, string[]>} */
export const JOB_STATUS_TRANSITIONS = reactive({
  draft: ['published'],
  published: ['draft', 'deprecated'],
  deprecated: ['published'],
})

const loader = createCatalogLoader(
  () => API.flow.JobEnumCatalog(),
  (data) => {
    replaceArray(JOB_STATUS_OPTIONS, data.statuses)
    replaceArray(
      JOB_PURPOSE_OPTIONS,
      (data.purposes || []).map((o) => ({
        ...o,
        hint: o.hint || o.description || '',
      })),
    )
    replaceArray(
      JOB_CATEGORY_OPTIONS,
      (data.categories || []).map((o) => ({
        value: o.value,
        label: o.label,
        hint: o.hint || o.description || '',
        children: Array.isArray(o.children) ? o.children : [],
      })),
    )
    replaceArray(
      JOB_ON_FAILURE_POLICY_OPTIONS,
      (data.on_failure_policies || []).map((o) => ({
        ...o,
        hint: o.hint || o.description || '',
      })),
    )
    if (data.status_transitions && typeof data.status_transitions === 'object') {
      Object.keys(JOB_STATUS_TRANSITIONS).forEach((k) => delete JOB_STATUS_TRANSITIONS[k])
      Object.assign(JOB_STATUS_TRANSITIONS, data.status_transitions)
    }
  },
)

export async function ensureJobEnumCatalog(force = false) {
  return loader.ensure(force)
}

export function normalizeJobPurpose(purpose) {
  const v = String(purpose || JOB_PURPOSE_GENERAL).trim().toLowerCase()
  return JOB_PURPOSE_OPTIONS.some((o) => o.value === v) ? v : JOB_PURPOSE_GENERAL
}

export function jobPurposeLabel(purpose) {
  return labelOf(JOB_PURPOSE_OPTIONS, normalizeJobPurpose(purpose), '通用')
}

export function jobPurposeTagColor(purpose) {
  const p = normalizeJobPurpose(purpose)
  if (p === JOB_PURPOSE_PIPELINE) return 'arcoblue'
  if (p === JOB_PURPOSE_BLUEPRINT) return 'purple'
  if (p === JOB_PURPOSE_SECRET_ROTATION) return 'orangered'
  if (p === JOB_PURPOSE_CRON) return 'cyan'
  return 'gray'
}

export function normalizeJobCategory(category) {
  const v = String(category || JOB_CATEGORY_UTILITY).trim().toLowerCase()
  return JOB_CATEGORY_OPTIONS.some((o) => o.value === v) ? v : JOB_CATEGORY_UTILITY
}

export function jobCategoryLabel(category) {
  return labelOf(JOB_CATEGORY_OPTIONS, normalizeJobCategory(category), '通用工具')
}

export function jobCategoryChildren(category) {
  const cat = normalizeJobCategory(category)
  const node = JOB_CATEGORY_OPTIONS.find((o) => o.value === cat)
  return node?.children || []
}

export function normalizeJobSubcategory(subcategory) {
  return String(subcategory || '').trim()
}

export function jobSubcategoryLabel(category, subcategory) {
  const sub = normalizeJobSubcategory(subcategory)
  if (!sub) return ''
  const child = jobCategoryChildren(category).find((o) => o.value === sub)
  return child?.label || sub
}

export function jobCategoryTagColor(category) {
  const c = normalizeJobCategory(category)
  if (c === 'build') return 'arcoblue'
  if (c === 'deploy') return 'green'
  if (c === 'test') return 'cyan'
  if (c === 'security') return 'orangered'
  if (c === 'notify') return 'purple'
  if (c === 'ops') return 'gold'
  if (c === 'source') return 'blue'
  if (c === 'artifact') return 'arcoblue'
  return 'gray'
}

/**
 * 合并 catalog 预置与空间 distinct，供二级筛选 / 表单。
 * @param {string} category
 * @param {Array<{value:string,label?:string}>} [dynamicItems]
 */
export function mergeSubcategoryOptions(category, dynamicItems = []) {
  const map = new Map()
  for (const o of jobCategoryChildren(category)) {
    if (!o?.value) continue
    map.set(o.value, { value: o.value, label: o.label || o.value })
  }
  for (const o of dynamicItems || []) {
    const v = normalizeJobSubcategory(o?.value ?? o)
    if (!v || map.has(v)) continue
    map.set(v, { value: v, label: o?.label || v })
  }
  return Array.from(map.values())
}

export function normalizeJobStatus(status) {
  return String(status || JOB_STATUS_DRAFT).trim().toLowerCase() || JOB_STATUS_DRAFT
}

export function jobStatusLabel(status) {
  return labelOf(JOB_STATUS_OPTIONS, normalizeJobStatus(status), status || '草案')
}

export function jobStatusColor(status) {
  const s = normalizeJobStatus(status)
  if (s === JOB_STATUS_PUBLISHED) return 'green'
  if (s === JOB_STATUS_DEPRECATED) return 'orangered'
  return 'arcoblue'
}

export function jobStatusBadge(status) {
  const s = normalizeJobStatus(status)
  if (s === JOB_STATUS_PUBLISHED) return 'success'
  if (s === JOB_STATUS_DEPRECATED) return 'warning'
  return 'processing'
}

/** 合法下一跳（不含自身） */
export function jobNextStatuses(status) {
  const s = normalizeJobStatus(status)
  return JOB_STATUS_TRANSITIONS[s] || []
}

export function canEditJobDefinition(status) {
  return normalizeJobStatus(status) === JOB_STATUS_DRAFT
}

export function canDeleteJob(status) {
  const s = normalizeJobStatus(status)
  return s === JOB_STATUS_DRAFT || s === JOB_STATUS_DEPRECATED
}

export function isJobPublic(value) {
  return value === true || value === 'true' || value === 1 || value === '1'
}

export function jobPublicLabel(value) {
  return isJobPublic(value) ? '公开' : '仅本空间'
}

export function jobPublicTagColor(value) {
  return isJobPublic(value) ? 'green' : 'gray'
}
