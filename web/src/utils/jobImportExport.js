const IMPORT_DRAFT_KEY = 'devops.job.import.draft'

/**
 * 将 Job 详情/列表记录转为可导入的 JSON 对象（去掉运行时字段）
 */
export function toJobExportPayload(job) {
  if (!job || typeof job !== 'object') {
    throw new Error('无效的 Job 数据')
  }
  return {
    name: job.name || '',
    display_name: job.display_name || '',
    purpose: job.purpose || 'general',
    category: job.category || 'utility',
    subcategory: job.subcategory || '',
    runner_type: job.runner_type || 'docker_runner',
    is_public: !!job.is_public || job.visiable_mode === 'GLOBAL' || job.visiable_mode === 2,
    description: job.description || '',
    icon: job.icon || '',
    logo: job.logo || '',
    document_url: job.document_url || '',
    readme: job.readme || '',
    runner_spec: Array.isArray(job.runner_spec) ? job.runner_spec : [],
    input_params: Array.isArray(job.input_params) ? job.input_params : [],
    output_result: Array.isArray(job.output_result) ? job.output_result : [],
    max_retry: Number(job.max_retry) >= 0 ? Number(job.max_retry) : 0,
    on_failure_policy: job.on_failure_policy || 'block',
    default_poll_interval_sec:
      Number(job.default_poll_interval_sec) >= 0 ? Number(job.default_poll_interval_sec) : 0,
    labels: job.labels && typeof job.labels === 'object' ? job.labels : {},
    extension: job.extension && typeof job.extension === 'object' ? job.extension : {},
  }
}

/**
 * 解析导入 JSON，支持直接对象或 { job: {...} } 包装
 */
export function parseJobImportJson(text) {
  let data
  try {
    data = JSON.parse(text)
  } catch {
    throw new Error('JSON 解析失败，请检查文件格式')
  }
  if (data && typeof data === 'object' && data.job && typeof data.job === 'object') {
    data = data.job
  }
  if (!data || typeof data !== 'object' || Array.isArray(data)) {
    throw new Error('导入内容必须是 Job JSON 对象')
  }
  const name = String(data.name || '').trim()
  if (!name) {
    throw new Error('缺少必填字段 name')
  }
  const runnerType = String(data.runner_type || '').trim()
  if (!runnerType) {
    throw new Error('缺少必填字段 runner_type')
  }
  return toJobExportPayload({ ...data, name, runner_type: runnerType })
}

export function saveJobImportDraft(payload) {
  sessionStorage.setItem(IMPORT_DRAFT_KEY, JSON.stringify(payload))
}

export function takeJobImportDraft() {
  const raw = sessionStorage.getItem(IMPORT_DRAFT_KEY)
  if (!raw) return null
  sessionStorage.removeItem(IMPORT_DRAFT_KEY)
  try {
    return JSON.parse(raw)
  } catch {
    return null
  }
}

export function downloadJobJson(payload, filename) {
  const name = filename || `${payload.name || 'job'}.json`
  const blob = new Blob([JSON.stringify(payload, null, 2)], {
    type: 'application/json;charset=utf-8',
  })
  const url = URL.createObjectURL(blob)
  const link = document.createElement('a')
  link.href = url
  link.download = name
  link.click()
  URL.revokeObjectURL(url)
}
