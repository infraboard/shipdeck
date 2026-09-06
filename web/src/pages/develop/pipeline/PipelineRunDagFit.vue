<script setup>
import { onMounted, watch } from 'vue'
import { useVueFlow } from '@vue-flow/core'

const props = defineProps({
  nodeCount: { type: Number, default: 0 },
  fitTrigger: { type: Number, default: 0 },
  focusNodeId: { type: String, default: '' },
  /** 筛选后仅适应可见节点 */
  fitVisibleTrigger: { type: Number, default: 0 },
  visibleNodeIds: { type: Array, default: () => [] },
  /** 节点数量变化时自动 fit；编辑器加节点时应关闭，避免视口被拉飞 */
  fitOnCountChange: { type: Boolean, default: true },
  /** nodesInitialized 时自动 fit；编辑器仅靠 fitTrigger / 首次挂载 */
  fitOnInitialized: { type: Boolean, default: true },
})

const { fitView, setCenter, getViewport, getNodes, onNodesInitialized } = useVueFlow()

const NODE_W = 240
const NODE_H = 72

const refit = (nodeIds = null) => {
  if (!props.nodeCount) return
  requestAnimationFrame(() => {
    requestAnimationFrame(() => {
      const options = {
        padding: 0.2,
        duration: 220,
        maxZoom: props.nodeCount <= 4 ? 1 : 0.95,
        minZoom: 0.45,
      }
      if (nodeIds?.length) {
        fitView({ ...options, nodes: nodeIds })
      } else {
        fitView(options)
      }
    })
  })
}

const fitVisible = () => {
  const ids = (props.visibleNodeIds || []).filter(Boolean)
  if (ids.length && ids.length < props.nodeCount) {
    refit(ids)
  } else {
    refit()
  }
}

const focusNode = async (id) => {
  if (!id || !props.nodeCount) return
  await new Promise((resolve) => requestAnimationFrame(() => requestAnimationFrame(resolve)))
  const node = getNodes.value.find((n) => n.id === id)
  if (!node) return

  const w = node.dimensions?.width || NODE_W
  const h = node.dimensions?.height || NODE_H
  const cx = node.position.x + w / 2
  const cy = node.position.y + h / 2
  const { zoom } = getViewport()
  const targetZoom = props.nodeCount <= 6 ? Math.min(zoom, 1) : Math.max(zoom, 0.85)
  setCenter(cx, cy, { zoom: targetZoom, duration: 220 })
}

onNodesInitialized(() => {
  if (props.fitOnInitialized) refit()
})

onMounted(() => {
  refit()
  window.setTimeout(() => refit(), 80)
  window.setTimeout(() => refit(), 240)
})

watch(
  () => props.nodeCount,
  () => {
    if (props.fitOnCountChange) refit()
  },
)

watch(
  () => props.fitTrigger,
  () => {
    if (props.fitTrigger > 0) refit()
  },
)

watch(
  () => props.fitVisibleTrigger,
  () => {
    if (props.fitVisibleTrigger > 0) fitVisible()
  },
)

watch(
  () => props.focusNodeId,
  (id) => {
    if (id) focusNode(id)
  },
)
</script>

<template>
  <span aria-hidden="true" class="pipeline-run-dag-fit" />
</template>

<style scoped>
.pipeline-run-dag-fit {
  display: none;
}
</style>
