/** 从模板 params 声明生成运行表单初始值 */
export function paramValuesFromTemplate(params = []) {
  const values = {}
  ;(params || []).forEach((item) => {
    if (!item?.name) return
    values[item.name] = item.value != null ? String(item.value) : ''
  })
  return values
}

export function formatDurationSeconds(sec) {
  const n = Number(sec)
  if (!n || n < 0) return ''
  if (n < 60) return `${n} 秒`
  if (n < 3600) {
    const m = Math.round(n / 60)
    return `${m} 分钟`
  }
  const h = Math.floor(n / 3600)
  const m = Math.round((n % 3600) / 60)
  return m ? `${h} 小时 ${m} 分钟` : `${h} 小时`
}

/** 构建 RunPipeline 请求体 */
export function buildRunPipelinePayload({
  templateId,
  namespace = '',
  description = '',
  paramValues = {},
  storagePriority = 1,
  timeoutSecond = 0,
}) {
  const params = Object.entries(paramValues || {})
    .filter(([name]) => String(name || '').trim())
    .map(([name, value]) => ({
      name: String(name).trim(),
      value: value != null ? String(value) : '',
    }))

  const payload = {
    template_id: String(templateId || '').trim(),
    description: String(description || '').trim(),
    params,
    storage_priority: Number(storagePriority ?? 1),
    trigger_source: 'manual',
  }
  const timeout = Number(timeoutSecond || 0)
  if (timeout > 0) payload.timeout_second = timeout
  const ns = String(namespace || '').trim()
  if (ns) payload.namespace = ns
  return payload
}

export function pipelineStatusBadge(status) {
  const normalized = String(status || '').toLowerCase()
  if (normalized === 'running') return 'processing'
  if (normalized === 'success') return 'success'
  if (normalized === 'failed') return 'danger'
  if (normalized === 'canceled') return 'default'
  return 'normal'
}

export function pipelineStatusLabel(status, catalogMap = {}) {
  const key = String(status || '').toLowerCase()
  return catalogMap[key] || status || '-'
}

/** 是否准入等待（等资源组锁，非 Agent 排队） */
export function pipelineRunIsAdmissionWaiting(record) {
  return String(record?.admission_state || '').toLowerCase() === 'waiting'
}

/** 是否获锁落步骤中（算持锁 / 进行中，非「等资源组」） */
export function pipelineRunIsAdmissionMaterializing(record) {
  return String(record?.admission_state || '').toLowerCase() === 'materializing'
}

/** 运行是否含「等待中」步骤（Agent/有状态等待） */
export function pipelineRunHasWaiting(record) {
  if (pipelineRunIsAdmissionWaiting(record)) return false
  return (record?.tasks || []).some((t) => t?.status === '等待中')
}

/** 运行是否含「待审核」步骤 */
export function pipelineRunHasAudit(record) {
  if ((record?.current_audit_task_ids || []).length > 0) return true
  return (record?.tasks || []).some((t) => t?.status === '待审核')
}

/** 列表/详情：有待审步骤时软展示为「暂停审核」（落库仍为 running） */
export function pipelineRunStatusLabel(record, catalogMap = {}, admissionStateMap = {}) {
  const adm = String(record?.admission_state || '').toLowerCase()
  if (pipelineRunIsAdmissionWaiting(record) || pipelineRunIsAdmissionMaterializing(record)) {
    return admissionStateMap[adm] || (adm === 'materializing' ? '落步骤中' : '等待资源组')
  }
  if (pipelineRunHasAudit(record) && String(record?.status || '').toLowerCase() === 'running') {
    return '暂停审核'
  }
  return pipelineStatusLabel(record?.status, catalogMap)
}

export function pipelineRunStatusBadge(record) {
  if (pipelineRunIsAdmissionWaiting(record)) {
    return 'processing'
  }
  if (pipelineRunIsAdmissionMaterializing(record)) {
    return 'processing'
  }
  if (pipelineRunHasAudit(record) && String(record?.status || '').toLowerCase() === 'running') {
    return 'warning'
  }
  return pipelineStatusBadge(record?.status)
}

export function pipelineTriggerLabel(source, catalogMap = {}) {
  const key = String(source || '').toLowerCase()
  return catalogMap[key] || source || '-'
}

export function countTaskProgress(tasks = []) {
  const total = tasks.length
  if (!total) return { total: 0, done: 0, failed: 0, running: 0 }
  let done = 0
  let failed = 0
  let running = 0
  const runningStatuses = new Set([
    '运行中',
    '排队中',
    '调度中',
    '已下发',
    '等待处理',
    '等待中',
    '待审核',
  ])
  tasks.forEach((task) => {
    const s = String(task?.status || '')
    if (s === '成功' || s === '忽略执行') done += 1
    else if (s === '失败' || s === '取消') failed += 1
    else if (runningStatuses.has(s)) running += 1
  })
  return { total, done, failed, running }
}

export function formatDuration(startAt, endAt) {
  if (!startAt) return '-'
  const start = new Date(startAt).getTime()
  const end = endAt ? new Date(endAt).getTime() : Date.now()
  if (!Number.isFinite(start) || !Number.isFinite(end) || end < start) return '-'
  const sec = Math.floor((end - start) / 1000)
  if (sec < 60) return `${sec} 秒`
  const min = Math.floor(sec / 60)
  if (min < 60) return `${min} 分 ${sec % 60} 秒`
  const hr = Math.floor(min / 60)
  // 长跑实例（部署单元实例列表的「运行时长」）会到天级，不能只报「98 时」✓
  if (hr < 24) return `${hr} 时 ${min % 60} 分`
  const day = Math.floor(hr / 24)
  return `${day} 天 ${hr % 24} 时`
}

/** DAG 拓扑序排列步骤（用于步骤导航 / 步骤轨） */
export function topoSortPipelineTasks(tasks = [], nameOf = defaultTaskNodeName) {
  const list = (tasks || []).filter(Boolean)
  if (!list.length) return []

  const nameToTask = new Map()
  list.forEach((task) => {
    const name = nameOf(task)
    if (name) nameToTask.set(name, task)
  })

  const inDegree = new Map()
  const adj = new Map()

  list.forEach((task) => {
    const name = nameOf(task)
    if (!name) return
    if (!inDegree.has(name)) inDegree.set(name, 0)
    if (!adj.has(name)) adj.set(name, [])
    const deps = Array.isArray(task.depends_tasks) ? task.depends_tasks : []
    deps.forEach((dep) => {
      const upstream = String(dep || '').trim()
      if (!upstream || !nameToTask.has(upstream)) return
      if (!inDegree.has(upstream)) inDegree.set(upstream, 0)
      if (!adj.has(upstream)) adj.set(upstream, [])
      adj.get(upstream).push(name)
      inDegree.set(name, (inDegree.get(name) || 0) + 1)
    })
  })

  const queue = []
  inDegree.forEach((deg, name) => {
    if (deg === 0) queue.push(name)
  })
  queue.sort()

  const sorted = []
  while (queue.length) {
    const cur = queue.shift()
    const task = nameToTask.get(cur)
    if (task) sorted.push(task)
    ;(adj.get(cur) || []).forEach((next) => {
      inDegree.set(next, inDegree.get(next) - 1)
      if (inDegree.get(next) === 0) queue.push(next)
    })
    queue.sort()
  }

  const seen = new Set(sorted.map((task) => task?.id))
  list.forEach((task) => {
    if (task?.id && !seen.has(task.id)) sorted.push(task)
  })
  return sorted
}

function defaultTaskNodeName(task) {
  const node = String(task?.node_name || '').trim()
  if (node) return node
  return String(task?.name || '').trim()
}

const ACTIVE_TASK_STATUSES = new Set([
  '运行中',
  '等待处理',
  '排队中',
  '调度中',
  '已下发',
  '等待中',
  '待审核',
])

/** 当前活跃步骤（含排队/调度/执行） */
export function findActivePipelineTask(tasks = []) {
  return (tasks || []).find((task) => ACTIVE_TASK_STATUSES.has(task?.status)) || null
}

/** 步骤状态 → 进度条分段样式 */
export function taskStatusSegmentClass(status) {
  const s = String(status || '')
  if (s === '成功') return 'success'
  if (s === '失败') return 'failed'
  if (s === '运行中' || s === '调度中' || s === '已下发' || s === '等待中' || s === '待审核')
    return 'running'
  if (s === '排队中') return 'queued'
  if (s === '等待处理') return 'pending'
  if (s === '取消') return 'canceled'
  if (s === '忽略执行') return 'skipped'
  return 'pending'
}

/** 完成百分比（成功 + 忽略执行） */
export function computeProgressPercent(tasks = []) {
  const { total, done } = countTaskProgress(tasks)
  if (!total) return 0
  return Math.round((done / total) * 100)
}

/** 列表页当前页统计 */
export function summarizePipelineListPage(items = []) {
  let running = 0
  let failed = 0
  let success = 0
  let waiting = 0
  let admissionWaiting = 0
  let audit = 0
  let escalation = 0
  let canceled = 0
  ;(items || []).forEach((item) => {
    const s = String(item?.status || '').toLowerCase()
    if (s === 'running') running += 1
    else if (s === 'failed') failed += 1
    else if (s === 'success') success += 1
    else if (s === 'canceled') canceled += 1
    if (pipelineRunIsAdmissionWaiting(item)) admissionWaiting += 1
    else if (pipelineRunHasWaiting(item)) waiting += 1
    if (pipelineRunHasAudit(item)) audit += 1
    if (pipelineRunHasEscalation(item)) escalation += 1
  })
  return { running, failed, success, waiting, admissionWaiting, audit, escalation, canceled, total: items.length }
}

/** 列表状态列副文案 */
export function pipelineRunParkedHint(record) {
  if (pipelineRunIsAdmissionWaiting(record)) {
    const pos = Number(record?.admission_queue_position || 0)
    return pos > 0 ? `等资源组 · 第 ${pos} 位` : '等资源组'
  }
  if (pipelineRunIsAdmissionMaterializing(record)) {
    return '落步骤中（已获锁）'
  }
  const esc = pipelineRunEscalationHint(record)
  if (pipelineRunHasAudit(record)) {
    return esc ? `待审核 · ${esc}` : '待审核'
  }
  if (pipelineRunHasWaiting(record)) {
    const w = (record?.tasks || []).find((t) => t?.status === '等待中')
    const progress = String(w?.status_extras?.progress || w?.output?._progress || '').trim()
    const base = progress ? `等执行节点 · ${progress}` : '等执行节点'
    return esc ? `${base} · ${esc}` : base
  }
  return esc
}

/** 运行是否含即将超时告警（步骤驻留或整单 timeout） */
export function pipelineRunHasEscalation(record) {
  if (record?.escalation_at) return true
  return (record?.tasks || []).some((t) => {
    const ex = t?.status_extras || {}
    return !!(ex.escalation_at || ex.escalation_msg)
  })
}

export function pipelineRunEscalationHint(record) {
  if (!pipelineRunHasEscalation(record)) return ''
  return '即将超时'
}

/** 展示用脱敏 webhook（隐藏 hook token） */
export function maskNotifyWebhookURL(raw) {
  const url = String(raw || '').trim()
  if (!url) return ''
  const idx = url.lastIndexOf('/')
  if (idx < 0 || idx + 1 >= url.length) return url
  const tail = url.slice(idx + 1)
  if (tail.length <= 6) return `${url.slice(0, idx + 1)}****`
  return `${url.slice(0, idx + 1)}${tail.slice(0, 4)}****`
}
