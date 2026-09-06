/**
 * 资产同步：通道（云账号 Secret / K8s 设施）对接 labels.purpose=resource_sync 的 Job。
 */
import { JOB_STATUS_DEPRECATED, JOB_STATUS_PUBLISHED } from '@/utils/job'

/** 是否为资源同步 Job（以 labels.purpose 为准） */
export function isResourceSyncJob(job) {
  if (!job) return false
  const purpose = String(job.labels?.purpose || '').trim().toLowerCase()
  return purpose === 'resource_sync'
}

export function jobVendor(job) {
  return String(job?.labels?.vendor || '').trim().toLowerCase()
}

export function jobCategory(job) {
  return String(job?.labels?.category || '').trim().toLowerCase()
}

/**
 * 通道与 Job 是否匹配。
 * - 云账号：Job.vendor 空则通配；否则对齐 Secret.metadata.provider / 环境 provider
 * - K8s 设施：Job.category=kubernetes 或 vendor=k8s / kubernetes
 */
export function jobMatchesSyncChannel(job, channel, env) {
  if (!isResourceSyncJob(job)) return false
  const status = String(job.status || '').toLowerCase()
  if (status === JOB_STATUS_DEPRECATED) return false

  const vendor = jobVendor(job)
  const category = jobCategory(job)

  if (channel?.source === 'facility') {
    return (
      category === 'kubernetes' ||
      vendor === 'k8s' ||
      vendor === 'kubernetes'
    )
  }

  if (channel?.source !== 'secret') return false

  if (!vendor) return true
  const secretProvider = String(channel.provider || '').trim().toLowerCase()
  const envProvider = String(env?.provider || '').trim().toLowerCase()
  if (secretProvider && vendor === secretProvider) return true
  if (envProvider && vendor === envProvider) return true
  // 云账号未声明厂商时：挂载非 K8s 的资源同步 Job（由用户在弹窗勾选）
  if (!secretProvider) {
    return category !== 'kubernetes' && vendor !== 'k8s' && vendor !== 'kubernetes'
  }
  return false
}

/** 同步产物展示名 */
export function syncJobYieldLabel(job) {
  if (!job) return ''
  const cat = jobCategory(job)
  if (cat === 'lighthouse') return '轻量应用服务器'
  if (cat === 'cvm') return 'CVM'
  if (cat === 'kubernetes') return 'K8s 工作负载'
  return job.display_name || job.name || cat || '资源'
}

/**
 * 为资源同步 RunTask 组装入参：写入环境编码 / region，并把云账号引用改写到当前通道 Secret。
 * @param {object} job
 * @param {{ env?: object, secretName?: string, secretMeta?: Record<string,string>, dryRun?: boolean }} [opts]
 */
export function buildResourceSyncInputValues(job, { env, secretName, secretMeta, dryRun } = {}) {
  const values = {}
  ;(job?.input_params || []).forEach((item) => {
    if (!item?.name) return
    values[item.name] = item.value == null ? '' : String(item.value)
  })

  const envCode = String(env?.name || '').trim()
  if (envCode && Object.prototype.hasOwnProperty.call(values, 'environment')) {
    values.environment = envCode
  }

  const region = String(env?.region || '').trim()
  if (region && Object.prototype.hasOwnProperty.call(values, 'region')) {
    values.region = region
  }

  const sn = String(secretName || '').trim()
  if (sn) {
    if (Object.prototype.hasOwnProperty.call(values, 'secret_id')) {
      values.secret_id = `\${${sn}.metadata.${pickCloudAccountAkMetaKey(secretMeta)}}`
    }
    if (Object.prototype.hasOwnProperty.call(values, 'secret_key')) {
      values.secret_key = `\${${sn}.value}`
    }
  }

  if (dryRun != null && Object.prototype.hasOwnProperty.call(values, 'dry_run')) {
    values.dry_run = dryRun ? 'true' : 'false'
  }

  return values
}

/** 云账号 AK 元数据键：优先 ak，其次 secret_id（与后端 resolveCloudAccount 一致） */
export function pickCloudAccountAkMetaKey(meta) {
  const m = meta && typeof meta === 'object' ? meta : {}
  if (String(m.ak || '').trim()) return 'ak'
  if (String(m.secret_id || '').trim()) return 'secret_id'
  // 均无值时仍用 ak，便于错误信息指向约定字段
  return 'ak'
}

export function isJobRunnableForSync(job) {
  if (!job) return false
  const status = String(job.status || '').toLowerCase()
  return status !== JOB_STATUS_DEPRECATED
}

export function preferPublishedJobs(jobs) {
  const list = (jobs || []).filter(isJobRunnableForSync)
  const published = list.filter((j) => String(j.status || '').toLowerCase() === JOB_STATUS_PUBLISHED)
  return published.length ? published : list
}
