import {
  tasksToFlow,
  layoutFlowByDependencyRank,
} from '@/utils/pipelineTemplate'
import { formatDuration } from '@/utils/pipelineRun'
import { Position } from '@vue-flow/core'

const RUN_STATUS_CLASS = {
  等待处理: 'pending',
  排队中: 'queued',
  调度中: 'scheduling',
  已下发: 'dispatched',
  运行中: 'running',
  等待中: 'waiting',
  待审核: 'audit',
  成功: 'success',
  失败: 'failed',
  取消: 'canceled',
  忽略执行: 'skipped',
  pending: 'pending',
  queued: 'queued',
  scheduling: 'scheduling',
  dispatched: 'dispatched',
  running: 'running',
  waiting: 'waiting',
  audit: 'audit',
  success: 'success',
  failed: 'failed',
  canceled: 'canceled',
  skipped: 'skipped',
}

/** 将 PipelineTask 子 Task 转为 vue-flow 图（含运行状态） */
export function pipelineTasksToFlow(tasks = []) {
  const normalized = (tasks || []).filter(Boolean).map((task, index) => ({
    node_name: task.node_name || task.name || `step_${index + 1}`,
    name: task.name || '',
    ref_job_name: task.ref_job_name || '',
    description: task.description || task.ref_job_name || task.node_name,
    depends_tasks: task.depends_tasks || [],
    agent_lable: task.agent_lable || {},
    input_params: task.input_params || {},
    ignore_error: task.ignore_error,
    when_condition: task.when_condition || '',
    label: task.label || {},
    extras: task.extras || {},
    run_status: normalizeRunStatus(task.status),
    task_id: task.id || '',
    start_at: task.start_at || '',
    end_at: task.end_at || '',
    duration_text: formatDuration(task.start_at, task.end_at),
    raw_status: task.status || '',
      progress: task.status_extras?.progress || task.output?._progress || '',
    wake_at: task.wake_at || '',
    attempt: task.status_extras?.attempt || '',
    audit_reason: task.status_extras?.audit_reason || '',
    escalation_hint:
      task.status_extras?.escalation_msg ||
      (task.status_extras?.escalation_at ? '即将超时' : ''),
    env_name: task.agent_lable?.env_name || task.scheduled_agent || '',
  }))

  const byNodeName = new Map()
  normalized.forEach((item) => {
    const key = String(item.node_name || '').trim()
    if (key) byNodeName.set(key, item)
  })

  const { nodes: rawNodes, edges: rawEdges } = tasksToFlow(normalized)
  const nodeIds = new Set(rawNodes.map((n) => n.id))

  // 仅保留两端都存在的边；去掉自环（会画出奇怪的回勾线）
  const edges = (rawEdges || [])
    .filter(
      (edge) =>
        edge?.source &&
        edge?.target &&
        edge.source !== edge.target &&
        nodeIds.has(edge.source) &&
        nodeIds.has(edge.target),
    )
    .map((edge) => ({
      ...edge,
      type: 'smoothstep',
      pathOptions: edge.pathOptions || { borderRadius: 14 },
    }))

  // 忽略模板 extras.ui_* 散点：按依赖最长路径分层（TB）。
  // 同层并排 = 并行，层间自上而下 = 串行，读图才清楚。
  const laid = layoutFlowByDependencyRank(rawNodes, edges, {
    direction: 'TB',
    nodeWidth: 248,
    nodeHeight: 92,
    rankGap: 72,
    nodeGap: 28,
  })

  const incoming = new Set(edges.map((e) => e.target))
  const outgoing = new Set(edges.map((e) => e.source))

  const nodes = laid.map((node) => {
    const src = byNodeName.get(node.id)
    const hasIn = incoming.has(node.id)
    const hasOut = outgoing.has(node.id)
    return {
      ...node,
      type: 'pipelineRun',
      sourcePosition: Position.Bottom,
      targetPosition: Position.Top,
      // 供 CSS 兜底隐藏起终外侧 Handle
      class: [!hasIn ? 'dag-node-root' : '', !hasOut ? 'dag-node-leaf' : '']
        .filter(Boolean)
        .join(' '),
      data: {
        ...(node.data || {}),
        handle_orientation: 'tb',
        run_status: src?.run_status || 'pending',
        task_id: src?.task_id || '',
        start_at: src?.start_at || '',
        end_at: src?.end_at || '',
        duration_text: src?.duration_text || '',
        raw_status: src?.raw_status || '',
        progress: src?.progress || '',
        wake_at: src?.wake_at || '',
        attempt: src?.attempt || '',
        audit_reason: src?.audit_reason || '',
        escalation_hint: src?.escalation_hint || '',
        env_name: src?.env_name || node.data?.env_name || '',
        // 起点无入边、终点无出边：不渲染对应 Handle
        show_target: hasIn,
        show_source: hasOut,
      },
    }
  })
  return { nodes, edges }
}

export function normalizeRunStatus(status) {
  const s = String(status || '').trim()
  return RUN_STATUS_CLASS[s] || 'pending'
}

export function runStatusLabel(className) {
  const map = {
    pending: '等待',
    queued: '排队',
    scheduling: '调度中',
    dispatched: '已下发',
    running: '运行中',
    waiting: '等待中',
    audit: '待审核',
    success: '成功',
    failed: '失败',
    canceled: '已取消',
    skipped: '已跳过',
  }
  return map[className] || className || '-'
}

/** 步骤是否处于活跃态（含排队/调度/执行/等待/审核，用于日志 SSE） */
export function isTaskActiveStatus(status) {
  const cls = normalizeRunStatus(status)
  return ['queued', 'scheduling', 'dispatched', 'running', 'pending', 'waiting', 'audit'].includes(
    cls,
  )
}

export function isTaskWaitingStatus(status) {
  return normalizeRunStatus(status) === 'waiting'
}

export function isTaskAuditStatus(status) {
  return normalizeRunStatus(status) === 'audit'
}
