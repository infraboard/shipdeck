/**
 * 流水线模板：vue-flow 节点/边 与后端 tasks[] 互转。
 * 布局坐标存于 task.extras.ui_x / ui_y。
 */

export function slugifyNodeName(base, existing = new Set()) {
  let raw = String(base || 'step')
    .trim()
    .toLowerCase()
    .replace(/[^a-z0-9_]+/g, '_')
    .replace(/^_+|_+$/g, '')
  if (!raw) raw = 'step'
  if (raw.length > 48) raw = raw.slice(0, 48)
  let name = raw
  let i = 2
  while (existing.has(name)) {
    name = `${raw}_${i}`
    i += 1
  }
  return name
}

/** fork_meta.frozen_steps → step_key 集合 */
export function frozenStepKeySet(forkMeta) {
  const set = new Set()
  const steps = forkMeta?.frozen_steps
  if (!Array.isArray(steps)) return set
  steps.forEach((s) => {
    const k = String(s?.step_key || '').trim()
    if (k) set.add(k)
  })
  return set
}

export function tasksToFlow(tasks = [], options = {}) {
  const nodes = []
  const edges = []
  const list = Array.isArray(tasks) ? tasks.filter(Boolean) : []
  const frozenKeys = frozenStepKeySet(options.forkMeta)

  list.forEach((task, index) => {
    const id = String(task.node_name || task.name || `step_${index + 1}`).trim()
    if (!id) return
    const x = Number(task.extras?.ui_x)
    const y = Number(task.extras?.ui_y)
    const agentLable =
      task.agent_lable && typeof task.agent_lable === 'object'
        ? { ...task.agent_lable }
        : {}
    const extras =
      task.extras && typeof task.extras === 'object' ? { ...task.extras } : {}
    nodes.push({
      id,
      type: 'plugin',
      position: {
        x: Number.isFinite(x) ? x : 80 + (index % 3) * 280,
        y: Number.isFinite(y) ? y : 80 + Math.floor(index / 3) * 140,
      },
      data: {
        node_name: id,
        ref_job_name: task.ref_job_name || '',
        display_name: task.description || task.ref_job_name || id,
        category: task.label?.category || '',
        subcategory: task.label?.subcategory || '',
        purpose: task.label?.purpose || '',
        runner_type: task.name || '',
        env_name: agentLable.env_name || '',
        agent_lable: agentLable,
        schedule_agent: task.schedule_agent || '',
        runner_spec:
          task.runner_spec && typeof task.runner_spec === 'object'
            ? { ...task.runner_spec }
            : {},
        ignore_error: !!task.ignore_error,
        on_failure_policy: task.on_failure_policy || (task.ignore_error ? 'continue' : ''),
        when_condition: task.when_condition || '',
        uses_workspace: !!task.uses_workspace,
        workspace_affinity: task.workspace_affinity || '',
        input_params: { ...(task.input_params || {}) },
        input_params_template:
          task.input_params_template && typeof task.input_params_template === 'object'
            ? { ...task.input_params_template }
            : {},
        label:
          task.label && typeof task.label === 'object' ? { ...task.label } : {},
        extras,
        frozen: frozenKeys.has(id),
        // Fork 副本中非冻结步：仅本空间 Runner（§5.x）
        local_runner: !!options.forkMeta && !frozenKeys.has(id),
        job_snapshot: null,
      },
    })
  })

  list.forEach((task) => {
    const target = String(task.node_name || '').trim()
    if (!target) return
    ;(task.depends_tasks || []).forEach((dep, i) => {
      const source = String(dep || '').trim()
      if (!source) return
      edges.push({
        id: `e-${source}-${target}-${i}`,
        source,
        target,
        type: 'smoothstep',
        animated: false,
      })
    })
  })

  return { nodes, edges }
}

/**
 * 按依赖最长路径分层排布：同层 = 可并发并排，层间 = 清晰流向。
 * TB：上→下；LR：左→右。预览默认 TB，忽略手工坐标以免左右连线把并发画成串联。
 */
export function layoutFlowByDependencyRank(nodes = [], edges = [], options = {}) {
  const {
    direction = 'TB',
    nodeWidth = 240,
    nodeHeight = 88,
    rankGap = 88,
    nodeGap = 36,
    originX = 64,
    originY = 48,
  } = options

  const list = Array.isArray(nodes) ? nodes.filter((n) => n?.id) : []
  if (!list.length) return []

  const ids = list.map((n) => n.id)
  const idSet = new Set(ids)
  const parents = new Map(ids.map((id) => [id, []]))

  ;(edges || []).forEach((edge) => {
    const source = edge?.source
    const target = edge?.target
    if (!source || !target || !idSet.has(source) || !idSet.has(target)) return
    parents.get(target).push(source)
  })

  const rank = new Map()
  const visiting = new Set()

  const resolveRank = (id) => {
    if (rank.has(id)) return rank.get(id)
    if (visiting.has(id)) return 0
    visiting.add(id)
    const deps = parents.get(id) || []
    const next = deps.length ? Math.max(...deps.map(resolveRank)) + 1 : 0
    visiting.delete(id)
    rank.set(id, next)
    return next
  }
  ids.forEach(resolveRank)

  const byRank = new Map()
  ids.forEach((id) => {
    const r = rank.get(id) || 0
    if (!byRank.has(r)) byRank.set(r, [])
    byRank.get(r).push(id)
  })

  const ranks = [...byRank.keys()].sort((a, b) => a - b)
  // 同层按父节点重心排序，减少交叉，并保持原始相对顺序作稳定键
  const orderIndex = new Map(ids.map((id, i) => [id, i]))
  ranks.forEach((r) => {
    const row = byRank.get(r)
    row.sort((a, b) => {
      const bary = (id) => {
        const deps = (parents.get(id) || []).filter((p) => orderIndex.has(p))
        if (!deps.length) return orderIndex.get(id) ?? 0
        return deps.reduce((s, p) => s + (orderIndex.get(p) ?? 0), 0) / deps.length
      }
      const d = bary(a) - bary(b)
      if (Math.abs(d) > 1e-9) return d
      return (orderIndex.get(a) ?? 0) - (orderIndex.get(b) ?? 0)
    })
    row.forEach((id, i) => orderIndex.set(id, i))
  })

  const maxCount = Math.max(1, ...ranks.map((r) => byRank.get(r).length))
  const maxSpan =
    direction === 'TB'
      ? maxCount * nodeWidth + (maxCount - 1) * nodeGap
      : maxCount * nodeHeight + (maxCount - 1) * nodeGap

  const pos = new Map()
  ranks.forEach((r) => {
    const row = byRank.get(r)
    const span =
      direction === 'TB'
        ? row.length * nodeWidth + Math.max(0, row.length - 1) * nodeGap
        : row.length * nodeHeight + Math.max(0, row.length - 1) * nodeGap
    const start = (maxSpan - span) / 2

    row.forEach((id, i) => {
      if (direction === 'TB') {
        pos.set(id, {
          x: originX + start + i * (nodeWidth + nodeGap),
          y: originY + r * (nodeHeight + rankGap),
        })
      } else {
        pos.set(id, {
          x: originX + r * (nodeWidth + rankGap),
          y: originY + start + i * (nodeHeight + nodeGap),
        })
      }
    })
  })

  return list.map((node) => ({
    ...node,
    position: pos.get(node.id) || node.position,
  }))
}

/**
 * 给节点打上 TB Handle，并按依赖分层排布（编辑器 / 预览共用）。
 * @param {object} [options]
 * @param {boolean} [options.previewHandles] 预览时隐藏悬空端点
 * @param {object} [options.layout] 传给 layoutFlowByDependencyRank
 */
export function applyTbDependencyLayout(nodes = [], edges = [], options = {}) {
  const { previewHandles = false, layout = {} } = options
  const laid = layoutFlowByDependencyRank(nodes, edges, {
    direction: 'TB',
    ...layout,
  })
  const incoming = new Set((edges || []).map((e) => e.target))
  const outgoing = new Set((edges || []).map((e) => e.source))

  return laid.map((node) => ({
    ...node,
    data: {
      ...node.data,
      handle_orientation: 'tb',
      ...(previewHandles
        ? {
            show_target: incoming.has(node.id),
            show_source: outgoing.has(node.id),
          }
        : {}),
    },
  }))
}

function normalizeDagEdges(edges = []) {
  return (edges || [])
    .filter((edge) => edge?.source && edge?.target)
    .map((edge) => ({
      ...edge,
      type: 'smoothstep',
      pathOptions: edge.pathOptions || { borderRadius: 14 },
      animated: !!edge.animated,
    }))
}

/** 编排编辑器：依赖分层 TB + 上下连线（导入/加载时忽略旧 ui 坐标） */
export function tasksToEditorFlow(tasks = [], options = {}) {
  const { nodes: rawNodes, edges: rawEdges } = tasksToFlow(tasks, options)
  const nodeIds = new Set(rawNodes.map((n) => n.id))
  const edges = normalizeDagEdges(
    (rawEdges || []).filter(
      (edge) => nodeIds.has(edge.source) && nodeIds.has(edge.target),
    ),
  )
  const nodes = applyTbDependencyLayout(rawNodes, edges)
  return { nodes, edges }
}

/** 编辑器内「自动排布」：保持节点 data，只重算坐标与连线样式 */
export function relayoutEditorFlow(nodes = [], edges = []) {
  const nodeIds = new Set((nodes || []).map((n) => n?.id).filter(Boolean))
  const nextEdges = normalizeDagEdges(
    (edges || []).filter(
      (edge) => nodeIds.has(edge?.source) && nodeIds.has(edge?.target),
    ),
  )
  const nextNodes = applyTbDependencyLayout(nodes || [], nextEdges)
  return { nodes: nextNodes, edges: nextEdges }
}

/** 运行页只读 DAG 预览：TB 分层 + 上下 Handle，并发同排 */
export function templateTasksToPreviewFlow(tasks = [], options = {}) {
  const { nodes: rawNodes, edges: rawEdges } = tasksToFlow(tasks, options)
  const nodeIds = new Set(rawNodes.map((n) => n.id))
  const edges = normalizeDagEdges(
    (rawEdges || []).filter(
      (edge) => nodeIds.has(edge.source) && nodeIds.has(edge.target),
    ),
  )
  const nodes = applyTbDependencyLayout(rawNodes, edges, { previewHandles: true })
  return { nodes, edges }
}

export function flowToTasks(nodes = [], edges = []) {
  const depsMap = new Map()
  edges.forEach((edge) => {
    if (!edge?.source || !edge?.target) return
    if (!depsMap.has(edge.target)) depsMap.set(edge.target, [])
    const list = depsMap.get(edge.target)
    if (!list.includes(edge.source)) list.push(edge.source)
  })

  return nodes.map((node) => {
    const data = node.data || {}
    const nodeName = String(data.node_name || node.id || '').trim()
    const agentLable =
      data.agent_lable && typeof data.agent_lable === 'object'
        ? { ...data.agent_lable }
        : {}
    agentLable.env_name = String(data.env_name || agentLable.env_name || '').trim()
    const extras =
      data.extras && typeof data.extras === 'object' ? { ...data.extras } : {}
    extras.ui_x = String(Math.round(node.position?.x || 0))
    extras.ui_y = String(Math.round(node.position?.y || 0))
    const label =
      data.label && typeof data.label === 'object'
        ? { ...data.label }
        : {
            category: data.category || '',
            subcategory: data.subcategory || '',
            purpose: data.purpose || '',
          }
    if (!label.category && data.category) label.category = data.category
    if (!label.subcategory && data.subcategory) label.subcategory = data.subcategory
    if (!label.purpose && data.purpose) label.purpose = data.purpose

    const task = {
      node_name: nodeName,
      name: data.runner_type || '',
      ref_job_name: String(data.ref_job_name || '').trim(),
      description: String(data.display_name || data.ref_job_name || nodeName).trim(),
      depends_tasks: depsMap.get(node.id) || depsMap.get(nodeName) || [],
      agent_lable: agentLable,
      schedule_agent: String(data.schedule_agent || '').trim(),
      runner_spec:
        data.runner_spec && typeof data.runner_spec === 'object'
          ? { ...data.runner_spec }
          : {},
      uses_workspace: !!data.uses_workspace,
      workspace_affinity: String(data.workspace_affinity || '').trim() || undefined,
      input_params: { ...(data.input_params || {}) },
      ignore_error: !!data.ignore_error || data.on_failure_policy === 'continue',
      on_failure_policy: String(data.on_failure_policy || '').trim() || undefined,
      when_condition: String(data.when_condition || '').trim(),
      label,
      extras,
    }
    if (
      data.input_params_template &&
      typeof data.input_params_template === 'object' &&
      Object.keys(data.input_params_template).length
    ) {
      task.input_params_template = { ...data.input_params_template }
    }
    return task
  })
}

/** 画布插件节点占位（与 PluginFlowNode 视觉尺寸对齐） */
const NODE_PLACEHOLDER = { w: 260, h: 96 }
const NODE_GAP = { x: 56, y: 48 }
const NODE_ORIGIN = { x: 80, y: 80 }
const NODE_GRID_COLS = 4

/**
 * 在已有节点旁找空白落点，避免点击添加时叠在一起。
 * 编辑器为 TB 流向：优先在最底下一行下方落点。
 */
export function findEmptyNodePosition(nodes = []) {
  const list = Array.isArray(nodes) ? nodes : []
  if (!list.length) {
    return { ...NODE_ORIGIN }
  }

  const { w, h } = NODE_PLACEHOLDER
  const boxes = list.map((n) => ({
    x: Number(n?.position?.x) || 0,
    y: Number(n?.position?.y) || 0,
  }))

  const overlaps = (x, y) =>
    boxes.some((b) => {
      const dx = Math.abs(x - b.x)
      const dy = Math.abs(y - b.y)
      return dx < w + NODE_GAP.x && dy < h + NODE_GAP.y
    })

  const maxY = Math.max(...boxes.map((b) => b.y))
  const bottomY = maxY + h + NODE_GAP.y
  for (let col = 0; col < NODE_GRID_COLS; col += 1) {
    const x = NODE_ORIGIN.x + col * (w + NODE_GAP.x)
    if (!overlaps(x, bottomY)) {
      return { x, y: bottomY }
    }
  }

  for (let row = 0; row < 40; row += 1) {
    for (let col = 0; col < NODE_GRID_COLS; col += 1) {
      const x = NODE_ORIGIN.x + col * (w + NODE_GAP.x)
      const y = NODE_ORIGIN.y + row * (h + NODE_GAP.y)
      if (!overlaps(x, y)) {
        return { x, y }
      }
    }
  }

  return { x: NODE_ORIGIN.x, y: bottomY + h + NODE_GAP.y }
}

export function createPluginNodeFromJob(job, position, existingNames = new Set()) {
  const ref = String(job?.name || '').trim()
  const nodeName = slugifyNodeName(ref || 'plugin', existingNames)
  return {
    id: nodeName,
    type: 'plugin',
    position: position || { x: 120, y: 120 },
    data: {
      node_name: nodeName,
      ref_job_name: ref,
      display_name: job?.display_name || ref,
      category: job?.category || '',
      subcategory: job?.subcategory || '',
      purpose: job?.purpose || '',
      runner_type: job?.runner_type || '',
      env_name: '',
      ignore_error: false,
      on_failure_policy: job?.on_failure_policy || '',
      when_condition: '',
      uses_workspace: String(job?.extension?.uses_workspace || '').toLowerCase() === 'true',
      workspace_affinity: '',
      handle_orientation: 'tb',
      input_params: Object.fromEntries(
        (job?.input_params || [])
          .filter((p) => p?.name)
          .map((p) => [p.name, p.value != null ? String(p.value) : '']),
      ),
      job_snapshot: job,
    },
  }
}
