<template>
  <div
    class="pipeline-template-dag-preview"
    :class="{
      'is-empty': !nodes.length,
      'is-interactive': interactive,
      'is-selectable': canSelect,
    }"
    :style="rootStyle"
  >
    <VueFlow
      v-if="nodes.length"
      :key="flowKey"
      :nodes="nodes"
      :edges="edges"
      :node-types="nodeTypes"
      :nodes-draggable="false"
      :nodes-connectable="false"
      :elements-selectable="canSelect"
      :zoom-on-scroll="interactive"
      :zoom-on-pinch="interactive"
      :zoom-on-double-click="false"
      :pan-on-drag="interactive"
      fit-view-on-init
      :min-zoom="0.15"
      :max-zoom="1.4"
      class="preview-vue-flow"
      @node-click="onNodeClick"
      @pane-click="onPaneClick"
    >
      <Background :gap="16" pattern-color="#e5e6eb" />
      <Controls v-if="interactive" position="bottom-left" :show-interactive="false" />
      <PipelineFlowBridge v-if="interactive" ref="bridgeRef" />
    </VueFlow>
    <a-empty v-else description="暂无编排步骤" />
  </div>
</template>

<script setup>
import { computed, markRaw, ref, watch } from 'vue'
import { VueFlow } from '@vue-flow/core'
import { Background } from '@vue-flow/background'
import { Controls } from '@vue-flow/controls'
import '@vue-flow/core/dist/style.css'
import '@vue-flow/core/dist/theme-default.css'
import '@vue-flow/controls/dist/style.css'
import PluginFlowNode from './PluginFlowNode.vue'
import PipelineFlowBridge from './PipelineFlowBridge.vue'
import { templateTasksToPreviewFlow } from '@/utils/pipelineTemplate'

const props = defineProps({
  tasks: { type: Array, default: () => [] },
  /** 画布高度，数字按 px；可用 '100%' */
  height: { type: [Number, String], default: 280 },
  /** 允许平移缩放；静态卡片预览保持 false */
  interactive: { type: Boolean, default: false },
  /** 是否可选中节点；默认跟随 interactive */
  selectable: { type: Boolean, default: undefined },
  /** 受控选中节点 id */
  selectedNodeId: { type: String, default: '' },
})

const emit = defineEmits(['node-click', 'pane-click', 'update:selectedNodeId'])

const nodes = ref([])
const edges = ref([])
const flowKey = ref(0)
const bridgeRef = ref(null)

const nodeTypes = {
  plugin: markRaw(PluginFlowNode),
}

const canSelect = computed(() =>
  props.selectable === undefined ? !!props.interactive : !!props.selectable,
)

const rootStyle = computed(() => ({
  height: typeof props.height === 'number' ? `${props.height}px` : props.height,
}))

const applySelection = (list, selectedId) =>
  (list || []).map((n) => ({
    ...n,
    selected: !!selectedId && n.id === selectedId,
  }))

const rebuild = () => {
  const flow = templateTasksToPreviewFlow(props.tasks || [])
  nodes.value = applySelection(
    flow.nodes,
    props.selectedNodeId,
  )
  edges.value = flow.edges.map((edge) => ({
    ...edge,
    animated: false,
    style: { strokeWidth: 2, stroke: 'var(--color-border-3)' },
  }))
  flowKey.value += 1
}

const syncSelectionOnly = () => {
  nodes.value = applySelection(nodes.value, props.selectedNodeId)
}

const onNodeClick = ({ node }) => {
  if (!canSelect.value || !node?.id) return
  emit('update:selectedNodeId', node.id)
  emit('node-click', {
    id: node.id,
    data: node.data || {},
  })
}

const onPaneClick = () => {
  if (!canSelect.value) return
  // 仅通知父级；是否清空由父级决定（避免与 node-click 竞态）
  emit('pane-click')
}

const fitView = (options = {}) => {
  bridgeRef.value?.fitView?.({
    padding: 0.2,
    duration: 200,
    maxZoom: 1,
    minZoom: 0.2,
    ...options,
  })
}

watch(() => props.tasks, rebuild, { immediate: true, deep: true })
watch(
  () => props.selectedNodeId,
  () => {
    syncSelectionOnly()
  },
)

defineExpose({ fitView })
</script>

<style scoped>
.pipeline-template-dag-preview {
  width: 100%;
  height: 280px;
  background: #f7f8fa;
  border: 1px solid var(--color-border-2);
}

.pipeline-template-dag-preview.is-empty {
  display: flex;
  align-items: center;
  justify-content: center;
}

.pipeline-template-dag-preview.is-interactive {
  min-height: 280px;
}

.pipeline-template-dag-preview.is-selectable :deep(.vue-flow__node) {
  cursor: pointer;
}

.preview-vue-flow {
  width: 100%;
  height: 100%;
}
</style>
