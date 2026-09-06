/** DAG 节点名，与后端 TaskSpec.DAGNodeName 一致 */
export function dagNodeName(task) {
  const node = String(task?.node_name || '').trim()
  if (node) return node
  return String(task?.name || '').trim()
}

/** 收集 nodeName 的所有直接/间接上游依赖节点名 */
export function collectAncestorNames(tasks = [], nodeName) {
  const target = String(nodeName || '').trim()
  if (!target) return new Set()

  const depsByNode = new Map()
  ;(tasks || []).forEach((task) => {
    const name = dagNodeName(task)
    if (!name) return
    depsByNode.set(
      name,
      (task.depends_tasks || []).map((dep) => String(dep || '').trim()).filter(Boolean),
    )
  })

  const result = new Set()
  const queue = [...(depsByNode.get(target) || [])]
  const visited = new Set()
  while (queue.length) {
    const cur = queue.shift()
    if (!cur || visited.has(cur)) continue
    visited.add(cur)
    result.add(cur)
    ;(depsByNode.get(cur) || []).forEach((dep) => queue.push(dep))
  }
  return result
}

export function findFailedTasks(tasks = []) {
  return (tasks || []).filter((task) => task?.status === '失败')
}

export function canRerunPipelineTask(task) {
  const status = String(task?.status || '')
  return status === '失败' || status === '取消'
}

/** 可作为检查点的上游节点（已成功或已跳过） */
export function checkpointOptions(tasks = [], failedTask) {
  const failedName = dagNodeName(failedTask)
  if (!failedName) return []
  const ancestors = collectAncestorNames(tasks, failedName)
  return (tasks || [])
    .filter((task) => {
      const name = dagNodeName(task)
      if (!name || name === failedName || !ancestors.has(name)) return false
      return task.status === '成功' || task.status === '忽略执行'
    })
    .map((task) => ({
      value: dagNodeName(task),
      label: `${dagNodeName(task)} · ${task.ref_job_name || task.description || ''}`.trim(),
      task,
    }))
}

/** template_id → 最近一次运行记录 */
export function latestRunByTemplate(runs = []) {
  const map = new Map()
  ;(runs || []).forEach((run) => {
    const tid = String(run?.template_id || '').trim()
    if (!tid || map.has(tid)) return
    map.set(tid, run)
  })
  return map
}

export function formatRelativeRunTime(time) {
  if (!time) return '暂无运行'
  const ts = new Date(time).getTime()
  if (!Number.isFinite(ts)) return '暂无运行'
  const diffSec = Math.floor((Date.now() - ts) / 1000)
  if (diffSec < 60) return '刚刚运行'
  if (diffSec < 3600) return `${Math.floor(diffSec / 60)} 分钟前`
  if (diffSec < 86400) return `${Math.floor(diffSec / 3600)} 小时前`
  if (diffSec < 86400 * 7) return `${Math.floor(diffSec / 86400)} 天前`
  return new Date(time).toLocaleString('zh-CN')
}
