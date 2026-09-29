/**
 * 定时调度展示工具：枚举从 GET /crontab/catalog 加载。
 * 页面 onMounted 先 await ensureCrontabCatalog()
 */
import { reactive } from 'vue'
import API from '@/api'
import { createCatalogLoader, labelOf, replaceArray } from '@/utils/catalogLoader'

export const TARGET_TYPE_OPTIONS = reactive([])
export const OVERLAP_POLICY_OPTIONS = reactive([])
export const MISFIRE_POLICY_OPTIONS = reactive([])
export const HISTORY_FAILED_PRIORITY_OPTIONS = reactive([])
export const RECORD_STATUS_OPTIONS = reactive([])
export const TRIGGER_SOURCE_OPTIONS = reactive([])

const loader = createCatalogLoader(
  () => API.flow.CrontabCatalog(),
  (data) => {
    replaceArray(TARGET_TYPE_OPTIONS, data.target_types)
    replaceArray(OVERLAP_POLICY_OPTIONS, data.overlap_policies)
    replaceArray(MISFIRE_POLICY_OPTIONS, data.misfire_policies)
    replaceArray(HISTORY_FAILED_PRIORITY_OPTIONS, data.history_failed_priorities)
    replaceArray(RECORD_STATUS_OPTIONS, data.record_statuses)
    replaceArray(TRIGGER_SOURCE_OPTIONS, data.trigger_sources)
  },
)

export async function ensureCrontabCatalog(force = false) {
  return loader.ensure(force)
}

export function targetTypeLabel(v) {
  return labelOf(TARGET_TYPE_OPTIONS, v)
}

export function overlapPolicyLabel(v) {
  return labelOf(OVERLAP_POLICY_OPTIONS, v, '禁止重叠')
}

export function misfirePolicyLabel(v) {
  return labelOf(MISFIRE_POLICY_OPTIONS, v, '跳过漏跑')
}

export function historyFailedPriorityLabel(v) {
  return labelOf(HISTORY_FAILED_PRIORITY_OPTIONS, v, '优先清理失败')
}

export function recordStatusLabel(v) {
  return labelOf(RECORD_STATUS_OPTIONS, v)
}

export function recordStatusColor(v) {
  switch (v) {
    case 'success':
      return 'green'
    case 'failed':
      return 'red'
    case 'skipped':
      return 'orangered'
    case 'received':
      return 'arcoblue'
    default:
      return 'gray'
  }
}

export function recordStatusBadge(v) {
  switch (v) {
    case 'success':
      return 'success'
    case 'failed':
      return 'danger'
    case 'skipped':
      return 'warning'
    case 'received':
      return 'processing'
    default:
      return 'default'
  }
}

export function triggerSourceLabel(v) {
  return labelOf(TRIGGER_SOURCE_OPTIONS, v, v === 'manual' ? '手动' : v === 'cron' ? '定时' : v || '-')
}

export function formatScheduleTime(time) {
  if (!time) return '-'
  return new Date(time).toLocaleString('zh-CN')
}

export function defaultScheduleForm() {
  return {
    name: '',
    description: '',
    enabled: true,
    is_public: false,
    cron_expr: '0 */5 * * *',
    timezone: 'Asia/Shanghai',
    target_type: 'job',
    overlap_policy: 'forbid',
    misfire_policy: 'skip',
    max_catch_up: 5,
    target: {
      job_id: '',
      job_name: '',
      namespace: '',
      env_name: '',
      template_id: '',
      policy_id: '',
      service_id: '',
      params: {},
      agent_label: {},
      input_params: {},
      runner_values: {},
      timeout_second: 3600,
      description: '',
    },
    labels: {},
  }
}

export function hydrateScheduleForm(detail) {
  const base = defaultScheduleForm()
  if (!detail) return base
  const target = detail.target && typeof detail.target === 'object' ? { ...detail.target } : {}
  return {
    ...base,
    name: detail.name || '',
    description: detail.description || '',
    enabled: detail.enabled !== false,
    is_public: !!detail.is_public,
    cron_expr: detail.cron_expr || base.cron_expr,
    timezone: detail.timezone || 'UTC',
    target_type: detail.target_type || 'job',
    overlap_policy: detail.overlap_policy || 'forbid',
    misfire_policy: detail.misfire_policy || 'skip',
    max_catch_up: detail.max_catch_up > 0 ? detail.max_catch_up : 5,
    target: {
      ...base.target,
      ...target,
      job_id: target.job_id || '',
      job_name: target.job_name || '',
      namespace: target.namespace || '',
      env_name: target.env_name || target.agent_label?.env_name || '',
      template_id: target.template_id || '',
      policy_id: target.policy_id || '',
      service_id: target.service_id || '',
      params: target.params || {},
      agent_label: target.agent_label || {},
      input_params: target.input_params || {},
      runner_values: target.runner_values || {},
      timeout_second: target.timeout_second || 3600,
      description: target.description || '',
    },
    labels: detail.labels || {},
  }
}

export function buildSchedulePayload(form, opts = {}) {
  const targetType = form.target_type
  let target = {}
  if (targetType === 'job') {
    target = {
      job_id: form.target.job_id || undefined,
      job_name: form.target.job_name || undefined,
      namespace: form.target.namespace || undefined,
      env_name: form.target.env_name,
      timeout_second: form.target.timeout_second || undefined,
      description: form.target.description || undefined,
      input_params: form.target.input_params || {},
      runner_values: form.target.runner_values || {},
      agent_label: { env_name: form.target.env_name },
    }
  } else if (targetType === 'trigger_policy') {
    target = {
      policy_id: form.target.policy_id,
      service_id: form.target.service_id || undefined,
      env_name: form.target.env_name || undefined,
      event_params: form.target.event_params || form.target.params || {},
    }
  } else {
    target = {
      template_id: form.target.template_id,
      env_name: form.target.env_name || undefined,
      params: form.target.params || {},
      agent_label: form.target.env_name
        ? { ...(form.target.agent_label || {}), env_name: form.target.env_name }
        : form.target.agent_label || {},
    }
  }
  const payload = {
    name: form.name,
    description: form.description,
    enabled: !!form.enabled,
    is_public: !!form.is_public,
    cron_expr: form.cron_expr,
    timezone: form.timezone || 'UTC',
    target_type: targetType,
    target,
    labels: { ...(form.labels || {}) },
    overlap_policy: form.overlap_policy || 'forbid',
    misfire_policy: form.misfire_policy || 'skip',
    max_catch_up: Number(form.max_catch_up) || 5,
  }

  // 资源同步 Job → 系统空间公开定时任务（与系统 Job 同层）
  if (isResourceSyncJobTarget(form, opts.job)) {
    payload.namespace = 'system'
    payload.is_public = true
    payload.labels = {
      ...payload.labels,
      purpose: 'resource_sync',
      plugin:
        opts.job?.labels?.plugin ||
        opts.job?.name ||
        form.target?.job_name ||
        payload.labels.plugin ||
        '',
      environment_namespace:
        opts.agentNamespace ||
        payload.labels.environment_namespace ||
        'default',
    }
    if (!payload.labels.plugin) delete payload.labels.plugin
    if (payload.target && !payload.target.namespace) {
      payload.target.namespace = 'system'
    }
  }

  return payload
}

/** 系统空间 resource_sync Job（域名/资产同步） */
export function isResourceSyncJobTarget(form, job) {
  const purpose =
    job?.labels?.purpose ||
    form?.labels?.purpose ||
    ''
  if (String(purpose).trim() === 'resource_sync') return true
  const jobNS = String(job?.namespace || form?.target?.namespace || '').trim()
  const name = String(job?.name || form?.target?.job_name || '')
  return jobNS === 'system' && /_sync$/.test(name)
}
