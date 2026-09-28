import { dump as yamlDump, load as yamlLoad } from 'js-yaml'

const IMPORT_DRAFT_KEY = 'devops.pipeline.import.draft'

/**
 * 将模板详情/列表记录转为可导入对象（去掉运行时字段）
 */
export function toPipelineExportPayload(tpl) {
  if (!tpl || typeof tpl !== 'object') {
    throw new Error('无效的流水线模板数据')
  }
  const tasks = Array.isArray(tpl.tasks) ? tpl.tasks : []
  return {
    name: String(tpl.name || '').trim(),
    description: String(tpl.description || '').trim(),
    enabled: tpl.enabled !== false,
    catalog: tpl.catalog || '*',
    strict: !!tpl.strict,
    run_roles: Array.isArray(tpl.run_roles) ? [...tpl.run_roles] : [],
    audit_roles: Array.isArray(tpl.audit_roles) ? [...tpl.audit_roles] : [],
    notify_webhook_url: String(tpl.notify_webhook_url || '').trim(),
    timeout_second: Number(tpl.timeout_second) > 0 ? Number(tpl.timeout_second) : 0,
    concurrency_group: String(tpl.concurrency_group || '').trim(),
    lock_scope: String(tpl.lock_scope || '').trim(),
    overlap_policy: String(tpl.overlap_policy || 'forbid').trim() || 'forbid',
    workspace_backend: String(tpl.workspace_backend || 'local').trim() || 'local',
    workspace_gc: String(tpl.workspace_gc || 'on_success').trim() || 'on_success',
    workspace_object_uri: String(tpl.workspace_object_uri || '').trim(),
    workspace_affinity: String(tpl.workspace_affinity || 'none').trim() || 'none',
    tasks: tasks.map((t) => ({ ...t })),
    labels: tpl.labels && typeof tpl.labels === 'object' ? { ...tpl.labels } : {},
    extras: tpl.extras && typeof tpl.extras === 'object' ? { ...tpl.extras } : {},
    sub_catalog: Array.isArray(tpl.sub_catalog)
      ? tpl.sub_catalog.map((s) => String(s || '').trim()).filter(Boolean)
      : [],
    params: Array.isArray(tpl.params) ? tpl.params.map((p) => ({ ...p })) : [],
  }
}

function detectFormat(text, filename = '') {
  const lower = String(filename || '').toLowerCase()
  if (lower.endsWith('.yaml') || lower.endsWith('.yml')) return 'yaml'
  if (lower.endsWith('.json')) return 'json'
  const trimmed = String(text || '').trim()
  if (trimmed.startsWith('{') || trimmed.startsWith('[')) return 'json'
  return 'yaml'
}

function parseRawObject(text, filename = '') {
  const format = detectFormat(text, filename)
  let data
  if (format === 'json') {
    try {
      data = JSON.parse(text)
    } catch {
      throw new Error('JSON 解析失败，请检查文件格式')
    }
  } else {
    try {
      data = yamlLoad(text)
    } catch (err) {
      throw new Error(`YAML 解析失败：${err?.message || '请检查文件格式'}`)
    }
  }
  return data
}

/**
 * 解析导入文本（JSON / YAML），支持直接对象或 { pipeline / template: {...} } 包装
 */
export function parsePipelineImportText(text, filename = '') {
  let data = parseRawObject(text, filename)
  if (data && typeof data === 'object' && !Array.isArray(data)) {
    if (data.pipeline && typeof data.pipeline === 'object') data = data.pipeline
    else if (data.template && typeof data.template === 'object') data = data.template
  }
  if (!data || typeof data !== 'object' || Array.isArray(data)) {
    throw new Error('导入内容必须是流水线模板对象')
  }
  const name = String(data.name || '').trim()
  if (!name) {
    throw new Error('缺少必填字段 name')
  }
  const tasks = Array.isArray(data.tasks) ? data.tasks : []
  if (tasks.length === 0) {
    throw new Error('缺少必填字段 tasks（至少一个步骤）')
  }
  for (let i = 0; i < tasks.length; i += 1) {
    const t = tasks[i]
    if (!t || typeof t !== 'object') {
      throw new Error(`tasks[${i}] 无效`)
    }
    if (!String(t.ref_job_name || '').trim()) {
      throw new Error(`步骤「${t.node_name || t.name || i + 1}」缺少 ref_job_name`)
    }
  }
  return toPipelineExportPayload({ ...data, name, tasks })
}

export function savePipelineImportDraft(payload) {
  sessionStorage.setItem(IMPORT_DRAFT_KEY, JSON.stringify(payload))
}

export function takePipelineImportDraft() {
  const raw = sessionStorage.getItem(IMPORT_DRAFT_KEY)
  if (!raw) return null
  sessionStorage.removeItem(IMPORT_DRAFT_KEY)
  try {
    return JSON.parse(raw)
  } catch {
    return null
  }
}

/**
 * @param {object} payload
 * @param {'json'|'yaml'} format
 * @param {string} [filename]
 */
export function downloadPipelineExport(payload, format = 'json', filename) {
  const base = String(payload?.name || 'pipeline_template').replace(/[/\\?%*:|"<>]/g, '_')
  const fmt = format === 'yaml' ? 'yaml' : 'json'
  const name = filename || `${base}.${fmt === 'yaml' ? 'yaml' : 'json'}`
  let body
  let mime
  if (fmt === 'yaml') {
    body = yamlDump(payload, {
      indent: 2,
      lineWidth: 120,
      noRefs: true,
      sortKeys: false,
    })
    mime = 'application/x-yaml;charset=utf-8'
  } else {
    body = JSON.stringify(payload, null, 2)
    mime = 'application/json;charset=utf-8'
  }
  const blob = new Blob([body], { type: mime })
  const url = URL.createObjectURL(blob)
  const link = document.createElement('a')
  link.href = url
  link.download = name
  link.click()
  URL.revokeObjectURL(url)
}
