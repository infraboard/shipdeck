<script setup>
import { nextTick, watch } from 'vue'
import { useVueFlow } from '@vue-flow/core'

const props = defineProps({
  nodeId: { type: String, default: '' },
})

const emit = defineEmits(['done'])

/** 作为 VueFlow 子组件时注入当前画布 store */
const { setCenter, getViewport, fitView, getNodes } = useVueFlow()

const NODE_W = 240
const NODE_H = 72

async function focusNode(id) {
  await nextTick()
  await new Promise((resolve) => requestAnimationFrame(() => requestAnimationFrame(resolve)))

  const node = getNodes.value.find((n) => n.id === id)
  if (!node) {
    emit('done')
    return
  }

  const w = node.dimensions?.width || NODE_W
  const h = node.dimensions?.height || NODE_H
  const cx = node.position.x + w / 2
  const cy = node.position.y + h / 2

  const list = getNodes.value
  if (list.length <= 1) {
    fitView({ padding: 0.35, duration: 280, maxZoom: 1 })
  } else {
    const { zoom } = getViewport()
    setCenter(cx, cy, { zoom, duration: 280 })
  }

  emit('done')
}

watch(
  () => props.nodeId,
  (id) => {
    if (!id) return
    focusNode(id)
  },
)
</script>

<template>
  <span aria-hidden="true" class="pipeline-flow-focus-helper" />
</template>

<style scoped>
.pipeline-flow-focus-helper {
  display: none;
}
</style>
