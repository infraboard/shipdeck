/**
 * 从历史 Task 取入参模板（优先含 ${...} 的 template，便于重跑保留 Secret 引用）。
 */
export function taskInputParamsSource(task) {
  if (!task || typeof task !== 'object') return {}
  const tmpl = task.input_params_template
  if (tmpl && typeof tmpl === 'object' && Object.keys(tmpl).length > 0) {
    return { ...tmpl }
  }
  const params = task.input_params
  if (params && typeof params === 'object') {
    return { ...params }
  }
  return {}
}

/**
 * 从历史 Task.runner_spec 解析出执行器字段值（与 Job.runner_spec 表单对齐）。
 */
export function taskRunnerValuesSource(task, job) {
  const runnerType = String(job?.runner_type || task?.name || '').trim()
  if (!runnerType || !task?.runner_spec || typeof task.runner_spec !== 'object') {
    return {}
  }
  const raw = task.runner_spec[`${runnerType}_spec`]
  if (raw == null || raw === '') return {}
  try {
    const obj = typeof raw === 'string' ? JSON.parse(raw) : raw
    if (!obj || typeof obj !== 'object') return {}
    const out = {}
    Object.keys(obj).forEach((key) => {
      const v = obj[key]
      if (typeof v === 'boolean') {
        out[key] = v ? 'true' : 'false'
      } else {
        out[key] = v == null ? '' : String(v)
      }
    })
    return out
  } catch {
    return {}
  }
}

/**
 * 将 Job 定义打包为 RunTask 请求体
 * - name = runner_type（Agent 侧 TaskRunner 名）
 * - ref_job_name = job.name
 * - input_params: 用户填写的入参 map
 * - runner_spec: { "<runner_type>_spec": JSON.stringify(runnerObj) }
 * - agent_lable.env_name 必填
 */
export function buildRunTaskPayload({
  job,
  inputValues = {},
  runnerValues = {},
  envName,
  description = '',
  timeoutSecond = 3600,
  storagePriority = 1,
  label = null,
}) {
  if (!job) {
    throw new Error('Job 不能为空')
  }
  const runnerType = String(job.runner_type || '').trim()
  if (!runnerType) {
    throw new Error('Job 缺少 runner_type')
  }
  const env = String(envName || '').trim()
  if (!env) {
    throw new Error('请选择 Agent 环境 (env_name)')
  }

  const inputParams = {}
  ;(job.input_params || []).forEach((item) => {
    if (!item?.name) return
    const raw = Object.prototype.hasOwnProperty.call(inputValues, item.name)
      ? inputValues[item.name]
      : item.value
    inputParams[item.name] = raw == null ? '' : String(raw)
  })

  const runnerObj = {}
  ;(job.runner_spec || []).forEach((item) => {
    if (!item?.name) return
    const raw = Object.prototype.hasOwnProperty.call(runnerValues, item.name)
      ? runnerValues[item.name]
      : item.value
    if (item.value_type === 'boolean') {
      const text = String(raw ?? '').trim().toLowerCase()
      if (text === 'true' || text === '1' || text === 'yes') {
        runnerObj[item.name] = true
      } else if (text === 'false' || text === '0' || text === 'no') {
        runnerObj[item.name] = false
      }
      return
    }
    const text = raw == null ? '' : String(raw)
    if (text !== '' || item.required) {
      runnerObj[item.name] = text
    }
  })

  const specKey = `${runnerType}_spec`
  return {
    name: runnerType,
    ref_job_name: job.name,
    namespace: job.namespace || 'default',
    description:
      description
      || `debug run: ${job.display_name || job.name}`,
    agent_lable: {
      env_name: env,
    },
    input_params: inputParams,
    runner_spec: {
      [specKey]: JSON.stringify(runnerObj),
    },
    timeout_second: Number(timeoutSecond) || 3600,
    storage_priority: Number(storagePriority) || 1,
    label: label && typeof label === 'object'
      ? { ...label }
      : { source: 'job_debug' },
  }
}
