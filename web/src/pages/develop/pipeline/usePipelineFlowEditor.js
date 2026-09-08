/**
 * 流水线模板 DAG 编辑状态
 *
 * ## 对照 Vue Flow 官方（@vue-flow/core ^1.48）
 * 官方推荐：
 * - 默认 applyDefault：交互变更由 store 应用
 * - v-model:nodes/edges：store ↔ 父级同步
 * - 结构变更走 addNodes / removeNodes / addEdges
 *
 * ## 本仓库实测结论（编辑页）
 * v-model / :nodes + addNodes 会出现「父级步骤数已 +1，画布 DOM 仍少节点」；
 * applyDefault + @nodes-change 回写父级会递归更新；syncNodes 与父级双写会让已删节点复活。
 *
 * ## 稳定约定（强制）
 * 1. 父级 `nodes` / `edges` 为唯一业务真相（保存只读它们）。
 * 2. 画布用单向 `:nodes` / `:edges`（不要 v-model，不要 @nodes-change 回写）。
 * 3. 结构变更（加载落盘后的挂载、添加、删除）：先改父级，再 `graphEpoch++` 重挂，
 *    让 VueFlow 以最新 props 初始化（这是当前版本下唯一稳定的刷新手段）。
 * 4. 拖拽坐标：`@node-drag-stop` 写回父级（不依赖 store 回读）。
 * 5. 连线：`@connect` 只改父级 `edges`；随后 bump 一次以保证边进画布。
 * 6. 右侧配置改 data：只改父级对应 node.data。
 * 7. Bridge 仅做坐标换算 / 视口 / 手动 fit，禁止 setNodes 抢状态。
 * 8. **不自动 fit / 不自动聚焦节点**；重挂时恢复上一视口，避免增删时画面晃动。
 *    用户通过工具栏「适应画布」自行调整。
 */

import { nextTick } from 'vue'
import { addEdge } from '@vue-flow/core'
import {
  createPluginNodeFromJob,
  findEmptyNodePosition,
} from '@/utils/pipelineTemplate'

export function toPlainEditorNode(node) {
  return {
    id: node.id,
    type: node.type || 'plugin',
    position: {
      x: Number(node.position?.x) || 0,
      y: Number(node.position?.y) || 0,
    },
    selected: !!node.selected,
    data: {
      ...(node.data || {}),
      handle_orientation: 'tb',
      job_snapshot: null,
    },
  }
}

/**
 * @param {object} options
 * @param {import('vue').Ref} options.nodes
 * @param {import('vue').Ref} options.edges
 * @param {import('vue').Ref} options.selectedNodeId
 * @param {import('vue').Ref} options.graphEpoch
 * @param {import('vue').Ref} [options.configCollapsed]
 * @param {() => any} [options.getBridge]
 */
export function usePipelineFlowEditor({
  nodes,
  edges,
  selectedNodeId,
  graphEpoch,
  configCollapsed,
  getBridge,
  /** 与 VueFlow :default-viewport 绑定，重挂时沿用 */
  defaultViewport,
}) {
  let pulseTimer = null
  let bumping = false

  const existingNames = () => new Set((nodes.value || []).map((n) => n.id))

  const clearNodePulse = () => {
    if (pulseTimer) {
      clearTimeout(pulseTimer)
      pulseTimer = null
    }
  }

  const readViewport = () => {
    try {
      return getBridge?.()?.getViewport?.() || null
    } catch {
      return null
    }
  }

  /** 结构变更后重挂画布，并恢复视口（不自动 fit） */
  const bumpCanvas = async () => {
    if (bumping) {
      await nextTick()
      return
    }
    bumping = true
    try {
      const vp = readViewport()
      if (vp && defaultViewport) {
        defaultViewport.value = {
          x: Number(vp.x) || 0,
          y: Number(vp.y) || 0,
          zoom: Number(vp.zoom) || 0.9,
        }
      }
      graphEpoch.value += 1
      await nextTick()
      await nextTick()
      if (vp) {
        getBridge?.()?.setViewport?.(vp)
      }
    } finally {
      bumping = false
    }
  }

  const markNodePulse = (id) => {
    clearNodePulse()
    const paint = (active) => {
      nodes.value = nodes.value.map((n) => {
        if (n.id !== id) return n
        return {
          ...n,
          data: { ...n.data, just_added: active },
        }
      })
    }
    paint(true)
    pulseTimer = window.setTimeout(() => {
      paint(false)
      pulseTimer = null
    }, 1400)
  }

  /** 选中并展开配置，不移动相机 */
  const selectAddedNode = async (nodeId) => {
    selectedNodeId.value = nodeId
    if (configCollapsed && configCollapsed.value) {
      configCollapsed.value = false
    }
    await nextTick()
    markNodePulse(nodeId)
  }

  const addPlugin = async (job, position) => {
    const pos = position || findEmptyNodePosition(nodes.value)
    const node = toPlainEditorNode(
      createPluginNodeFromJob(job, pos, existingNames()),
    )
    node.selected = true
    nodes.value = [
      ...nodes.value.map((n) => (n.selected ? { ...n, selected: false } : n)),
      node,
    ]
    selectedNodeId.value = node.id
    await bumpCanvas()
    await selectAddedNode(node.id)
  }

  const removeNode = async (id) => {
    if (!id) return
    nodes.value = nodes.value.filter((n) => n.id !== id)
    edges.value = edges.value.filter(
      (e) => e.source !== id && e.target !== id,
    )
    if (selectedNodeId.value === id) selectedNodeId.value = null
    await bumpCanvas()
  }

  const onConnect = async (connection) => {
    if (
      !connection?.source ||
      !connection?.target ||
      connection.source === connection.target
    ) {
      return
    }
    edges.value = addEdge(
      {
        ...connection,
        type: 'smoothstep',
        pathOptions: { borderRadius: 14 },
        animated: false,
      },
      edges.value,
    )
    await bumpCanvas()
  }

  const onNodeDragStop = ({ node }) => {
    if (!node?.id) return
    nodes.value = nodes.value.map((n) => {
      if (n.id !== node.id) return n
      return {
        ...n,
        position: {
          x: Number(node.position?.x) || 0,
          y: Number(node.position?.y) || 0,
        },
      }
    })
  }

  const updateNodeData = (id, partial) => {
    nodes.value = nodes.value.map((n) => {
      if (n.id !== id) return n
      const nextPartial = { ...partial }
      if (Object.prototype.hasOwnProperty.call(partial, 'env_name')) {
        nextPartial.agent_lable = {
          ...(n.data.agent_lable || {}),
          ...(partial.agent_lable || {}),
          env_name: String(partial.env_name || '').trim(),
        }
      }
      return {
        ...n,
        data: {
          ...n.data,
          ...nextPartial,
          input_params: nextPartial.input_params
            ? { ...nextPartial.input_params }
            : n.data.input_params,
          agent_lable: nextPartial.agent_lable
            ? { ...nextPartial.agent_lable }
            : n.data.agent_lable,
        },
      }
    })
  }

  const onNodeClick = ({ node }) => {
    selectedNodeId.value = node.id
    if (configCollapsed && configCollapsed.value) {
      configCollapsed.value = false
    }
  }

  const dropAtClientPoint = (job, clientX, clientY) => {
    const api = getBridge?.()
    let position
    if (api?.screenToFlowCoordinate) {
      try {
        const flowPos = api.screenToFlowCoordinate({
          x: clientX,
          y: clientY,
        })
        position = {
          x: Math.round(flowPos.x - 110),
          y: Math.round(flowPos.y - 40),
        }
      } catch {
        position = findEmptyNodePosition(nodes.value)
      }
    } else {
      position = findEmptyNodePosition(nodes.value)
    }
    return addPlugin(job, position)
  }

  const fitCanvas = (options = {}) => {
    getBridge?.()?.fitView?.({
      padding: 0.2,
      duration: 200,
      maxZoom: 1,
      minZoom: 0.45,
      ...options,
    })
  }

  /** 按依赖分层重新排布（TB 并发并排） */
  const autoLayoutCanvas = async ({ fit = true } = {}) => {
    const { relayoutEditorFlow } = await import('@/utils/pipelineTemplate')
    const next = relayoutEditorFlow(nodes.value, edges.value)
    nodes.value = next.nodes
    edges.value = next.edges
    await bumpCanvas()
    if (fit) {
      await nextTick()
      requestAnimationFrame(() => {
        fitCanvas({ padding: 0.16, duration: 260 })
      })
    }
  }

  const dispose = () => {
    clearNodePulse()
  }

  return {
    bumpCanvas,
    addPlugin,
    removeNode,
    onConnect,
    onNodeDragStop,
    updateNodeData,
    onNodeClick,
    dropAtClientPoint,
    fitCanvas,
    autoLayoutCanvas,
    dispose,
  }
}
