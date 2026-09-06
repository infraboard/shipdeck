<script setup>
/**
 * VueFlow 子树内：坐标换算 / 视口 / 聚焦。
 * 结构变更由父级 + graphEpoch 负责；不要在此 setNodes。
 */
import { nextTick } from 'vue'
import { useVueFlow } from '@vue-flow/core'

const {
  screenToFlowCoordinate,
  setCenter,
  fitView,
  getViewport,
  setViewport,
  getNodes,
} = useVueFlow()

const NODE_W = 240
const NODE_H = 72

async function focusNode(id) {
  if (!id) return false
  await nextTick()
  await new Promise((resolve) =>
    requestAnimationFrame(() => requestAnimationFrame(resolve)),
  )
  const node = getNodes.value.find((n) => n.id === id)
  if (!node) return false
  const w = node.dimensions?.width || NODE_W
  const h = node.dimensions?.height || NODE_H
  const cx = node.position.x + w / 2
  const cy = node.position.y + h / 2
  if (getNodes.value.length <= 1) {
    fitView({ padding: 0.35, duration: 280, maxZoom: 1, minZoom: 0.45 })
  } else {
    const { zoom } = getViewport()
    const targetZoom = Math.min(Math.max(zoom || 0.9, 0.7), 1)
    setCenter(cx, cy, { zoom: targetZoom, duration: 280 })
  }
  return true
}

defineExpose({
  screenToFlowCoordinate,
  focusNode,
  fitView,
  getViewport,
  setViewport,
  getNodes,
})
</script>

<template>
  <span aria-hidden="true" class="pipeline-flow-bridge" />
</template>

<style scoped>
.pipeline-flow-bridge {
  display: none;
}
</style>
