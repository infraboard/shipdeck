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

export function tasksToFlow(tasks = []) {
  const nodes = []
  const edges = []
  const list = Array.isArray(tasks) ? tasks.filter(Boolean) : []

  list.forEach((task, index) => {
    const id = String(task.node_name || task.name || `step_${index + 1}`).trim()
    if (!id) return
    const x = Number(task.extras?.ui_x)
    const y = Number(task.extras?.ui_y)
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
        env_name: task.agent_lable?.env_name || '',
        ignore_error: !!task.ignore_error,
        on_failure_policy: task.on_failure_policy || (task.ignore_error ? 'continue' : ''),
        when_condition: task.when_condition || '',
        input_params: { ...(task.input_params || {}) },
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

/** 运行页只读 DAG 预览（隐藏首尾悬空 Handle） */
export function templateTasksToPreviewFlow(tasks = []) {
  const { nodes, edges: rawEdges } = tasksToFlow(tasks)
  const nodeIds = new Set(nodes.map((n) => n.id))
  const edges = (rawEdges || []).filter(
    (edge) => edge?.source && edge?.target && nodeIds.has(edge.source) && nodeIds.has(edge.target),
  )
  const incoming = new Set(edges.map((e) => e.target))
  const outgoing = new Set(edges.map((e) => e.source))

  nodes.forEach((node) => {
    node.data = {
      ...node.data,
      show_target: incoming.has(node.id),
      show_source: outgoing.has(node.id),
    }
  })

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
    return {
      node_name: nodeName,
      name: data.runner_type || '',
      ref_job_name: String(data.ref_job_name || '').trim(),
      description: String(data.display_name || data.ref_job_name || nodeName).trim(),
      depends_tasks: depsMap.get(node.id) || depsMap.get(nodeName) || [],
      agent_lable: {
        env_name: String(data.env_name || '').trim(),
      },
      input_params: { ...(data.input_params || {}) },
      ignore_error: !!data.ignore_error || data.on_failure_policy === 'continue',
      on_failure_policy: String(data.on_failure_policy || '').trim() || undefined,
      when_condition: String(data.when_condition || '').trim(),
      label: {
        category: data.category || '',
        subcategory: data.subcategory || '',
        purpose: data.purpose || '',
      },
      extras: {
        ui_x: String(Math.round(node.position?.x || 0)),
        ui_y: String(Math.round(node.position?.y || 0)),
      },
    }
  })
}

/** 画布插件节点占位（与 PluginFlowNode 视觉尺寸对齐） */
const NODE_PLACEHOLDER = { w: 260, h: 96 }
const NODE_GAP = { x: 56, y: 48 }
const NODE_ORIGIN = { x: 80, y: 80 }
const NODE_GRID_COLS = 4

/**
 * 在已有节点旁找空白落点，避免点击添加时叠在一起。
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

  for (let row = 0; row < 40; row += 1) {
    for (let col = 0; col < NODE_GRID_COLS; col += 1) {
      const x = NODE_ORIGIN.x + col * (w + NODE_GAP.x)
      const y = NODE_ORIGIN.y + row * (h + NODE_GAP.y)
      if (!overlaps(x, y)) {
        return { x, y }
      }
    }
  }

  const maxY = Math.max(...boxes.map((b) => b.y))
  return { x: NODE_ORIGIN.x, y: maxY + h + NODE_GAP.y }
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
      input_params: Object.fromEntries(
        (job?.input_params || [])
          .filter((p) => p?.name)
          .map((p) => [p.name, p.value != null ? String(p.value) : '']),
      ),
      job_snapshot: job,
    },
  }
}
