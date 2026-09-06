import { dagNodeName } from '@/utils/pipelineCheckpoint'
import { normalizeRunStatus } from '@/utils/pipelineRunDag'

/** 判断 DAG 节点是否命中搜索词 */
export function nodeMatchesDagQuery(node, query = '') {
  const q = String(query || '').trim().toLowerCase()
  if (!q) return true
  const data = node?.data || {}
  const parts = [
    data.display_name,
    data.node_name,
    data.ref_job_name,
    data.task_id,
    data.raw_status,
  ]
    .map((v) => String(v || '').toLowerCase())
    .filter(Boolean)
  return parts.some((part) => part.includes(q))
}

/** 判断任务是否命中状态筛选 */
export function nodeMatchesStatusFilter(status, filter = '') {
  const f = String(filter || '').trim()
  if (!f) return true
  return normalizeRunStatus(status) === f
}

/** 从 tasks 找第一个失败步骤 id */
export function findFirstFailedTaskId(tasks = []) {
  const failed = (tasks || []).find((t) => t?.status === '失败')
  return failed?.id || ''
}

/** 从 tasks 找当前活跃步骤 id（执行/调度优先于等待） */
export function findFirstRunningTaskId(tasks = []) {
  const list = tasks || []
  const order = ['运行中', '已下发', '调度中', '排队中', '等待处理']
  for (const st of order) {
    const hit = list.find((t) => t?.status === st)
    if (hit?.id) return hit.id
  }
  return ''
}

/** 是否有活跃步骤 */
export function hasRunningTask(tasks = []) {
  return (tasks || []).some((t) =>
    ['运行中', '已下发', '调度中', '排队中', '等待处理'].includes(t?.status),
  )
}

/** 任务是否命中 DAG 搜索 */
export function taskMatchesDagQuery(task, query = '') {
  const q = String(query || '').trim().toLowerCase()
  if (!q) return true
  const parts = [
    dagNodeName(task),
    task?.ref_job_name,
    task?.name,
    task?.id,
    task?.status,
  ]
    .map((v) => String(v || '').toLowerCase())
    .filter(Boolean)
  return parts.some((part) => part.includes(q))
}
