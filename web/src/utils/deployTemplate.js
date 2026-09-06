/**
 * 部署模版：枚举 / starters / 变量均来自 GET /deploy_template/catalog
 */
import { reactive } from 'vue'
import API from '@/api'
import { createCatalogLoader, labelOf, replaceArray } from '@/utils/catalogLoader'
import { languageLabel, languageTechLabel } from '@/utils/serviceLanguage'

/** @type {Array<{ value: string, label: string, description?: string }>} */
export const DT_PLATFORM_OPTIONS = reactive([])
/** @type {Array<{ value: string, label: string, group?: string, description?: string }>} */
export const DT_KIND_OPTIONS = reactive([])
/** @type {Array<{ value: string, label: string }>} */
export const DT_SCOPE_OPTIONS = reactive([])
/** @type {Array<object>} */
export const DT_STARTERS = reactive([])
/** @type {Array<object>} */
export const DT_VARIABLES = reactive([])

const loader = createCatalogLoader(
  () => API.mdeploy.DeployTemplateCatalog(),
  (data) => {
    replaceArray(DT_PLATFORM_OPTIONS, data.platforms)
    replaceArray(DT_KIND_OPTIONS, data.kinds)
    replaceArray(DT_SCOPE_OPTIONS, data.scopes)
    replaceArray(DT_STARTERS, data.starters)
    replaceArray(DT_VARIABLES, data.variables)
  },
)

export async function ensureDeployTemplateCatalog(force = false) {
  return loader.ensure(force)
}

export function dtPlatformLabel(v) {
  return labelOf(DT_PLATFORM_OPTIONS, v, v || '-')
}

export function dtKindLabel(v) {
  return labelOf(DT_KIND_OPTIONS, v, v || '-')
}

export function dtKindOptionsForPlatform(platform) {
  const p = String(platform || '').trim()
  return (DT_KIND_OPTIONS || []).filter((o) => !p || o.group === p)
}

export function dtStartersFor(platform, kind) {
  return (DT_STARTERS || []).filter(
    (s) => s.platform === platform && s.kind === kind,
  )
}

const DT_VARIABLE_GROUP_ORDER = [
  'App',
  'Service',
  'Env',
  'Unit',
  'Target',
  'Workload',
  'Exposure',
  'Params',
  'Secrets',
]

const DT_VARIABLE_GROUP_LABELS = {
  App: '应用（归属）',
  Service: '服务（部署主体）',
  Env: '环境',
  Unit: '部署单元',
  Target: '投放目标',
  Workload: '工作负载',
  Exposure: '暴露 / 端口',
  Params: '模版参数',
  Secrets: 'Secret',
}

/** @returns {Array<{ key: string, label: string, items: object[] }>} */
export function dtVariableGroups() {
  const bucket = new Map()
  for (const item of DT_VARIABLES || []) {
    const key = String(item.group || 'Other').trim() || 'Other'
    if (!bucket.has(key)) bucket.set(key, [])
    bucket.get(key).push(item)
  }
  const ordered = DT_VARIABLE_GROUP_ORDER.filter((key) => bucket.has(key)).map((key) => ({
    key,
    label: DT_VARIABLE_GROUP_LABELS[key] || key,
    items: bucket.get(key),
  }))
  for (const [key, items] of bucket.entries()) {
    if (!DT_VARIABLE_GROUP_ORDER.includes(key)) {
      ordered.push({ key, label: DT_VARIABLE_GROUP_LABELS[key] || key, items })
    }
  }
  return ordered
}

export function dtScopeLabel(row) {
  if (!row) return '-'
  if (String(row.tech_stack || '').trim()) {
    return languageTechLabel(row.language, row.tech_stack) || `技术栈 · ${row.tech_stack}`
  }
  if (String(row.language || '').trim()) {
    return `${languageLabel(row.language) || row.language} · 全部技术栈`
  }
  return '所有语言 · 所有技术栈'
}

/**
 * 部署模版 Secret 引用：插槽键 + 字段 → Go template 片段
 * @param {string} slotKey 插槽键（建议与 secret_name 一致）
 * @param {string} field Value | Id | Name | Metadata.xxx
 */
export function formatDeployTemplateSecretRef(slotKey, field = 'Value') {
  const key = String(slotKey || '').trim()
  if (!key) return ''
  const raw = String(field || 'Value').trim()
  if (!raw || /^value$/i.test(raw)) return `{{ .Secrets.${key}.Value }}`
  if (/^id$/i.test(raw)) return `{{ .Secrets.${key}.Id }}`
  if (/^name$/i.test(raw)) return `{{ .Secrets.${key}.Name }}`
  const meta = raw.replace(/^metadata\./i, '')
  if (raw.toLowerCase().startsWith('metadata.') && meta) {
    return `{{ .Secrets.${key}.Metadata.${meta} }}`
  }
  return `{{ .Secrets.${key}.${raw} }}`
}

/** @returns {Array<{ value: string, label: string }>} */
export function deployTemplateSecretFieldOptions(secret) {
  const opts = [
    { value: 'Value', label: 'Value（密钥值，渲染注入；预览脱敏）' },
    { value: 'Id', label: 'Id（Secret 唯一标识）' },
    { value: 'Name', label: 'Name（Secret 名称）' },
  ]
  const meta = secret?.metadata || {}
  Object.keys(meta)
    .filter((k) => String(k || '').trim())
    .sort()
    .forEach((k) => {
      opts.push({ value: `Metadata.${k}`, label: `Metadata.${k}` })
    })
  return opts
}

/** 弹窗状态跨次打开保持（组件卸载后仍保留） */
export const deployTemplateSecretRefState = reactive({
  keyword: '',
  selectedName: '',
  selectedField: 'Value',
  slotKey: '',
  secretsLoaded: false,
})
