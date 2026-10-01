<template>
  <div
    class="pipeline-run-dag-view"
    :class="{
      'is-primary': primary,
      'is-fullscreen': fullscreen,
      'is-locked': interactionLocked,
    }"
  >
    <VueFlow
      v-if="nodes.length"
      :nodes="nodes"
      :edges="edges"
      :node-types="nodeTypes"
      :nodes-draggable="false"
      :nodes-connectable="false"
      :elements-selectable="true"
      :zoom-on-scroll="!interactionLocked"
      :zoom-on-pinch="!interactionLocked"
      :zoom-on-double-click="!interactionLocked"
      :pan-on-drag="!interactionLocked"
      :prevent-scrolling="!interactionLocked"
      :min-zoom="0.15"
      :max-zoom="1.6"
      fit-view-on-init
      class="pipeline-run-vue-flow"
      @node-click="onNodeClick"
      @pane-click="onPaneClick"
    >
      <Background :gap="18" pattern-color="#e5e6eb" />
      <Controls position="bottom-left" :show-interactive="false">
        <ControlButton
          :title="interactionLocked ? '已锁定：滚轮不会缩放，点击解锁' : '已解锁：可滚轮缩放 / 拖拽平移，点击锁定'"
          :class="{ 'is-lock-active': interactionLocked }"
          @click="toggleInteractionLock"
        >
          <icon-lock v-if="interactionLocked" />
          <icon-unlock v-else />
        </ControlButton>
      </Controls>
      <MiniMap position="bottom-right" :pannable="!interactionLocked" :zoomable="!interactionLocked" />
      <PipelineRunDagFit
        :node-count="nodes.length"
        :fit-trigger="fitTrigger"
        :focus-node-id="focusNodeId"
        :fit-visible-trigger="fitVisibleTrigger"
        :visible-node-ids="visibleNodeIds"
      />
    </VueFlow>
    <PipelineRunDagLegend v-if="nodes.length" />
    <a-empty v-else description="暂无步骤数据" />
    <div v-if="nodes.length && interactionLocked" class="dag-lock-hint">画布已锁定</div>
  </div>
</template>

<script setup>
import { computed, markRaw, watch, ref } from 'vue'
import { VueFlow } from '@vue-flow/core'
import { Background } from '@vue-flow/background'
import { Controls, ControlButton } from '@vue-flow/controls'
import { MiniMap } from '@vue-flow/minimap'
import { IconLock, IconUnlock } from '@arco-design/web-vue/es/icon'
import '@vue-flow/core/dist/style.css'
import '@vue-flow/core/dist/theme-default.css'
import '@vue-flow/controls/dist/style.css'
import '@vue-flow/minimap/dist/style.css'
import PipelineRunFlowNode from './PipelineRunFlowNode.vue'
import PipelineRunDagFit from './PipelineRunDagFit.vue'
import PipelineRunDagLegend from './PipelineRunDagLegend.vue'
import { pipelineTasksToFlow } from '@/utils/pipelineRunDag'
import { nodeMatchesDagQuery, nodeMatchesStatusFilter } from '@/utils/pipelineDagSearch'

const props = defineProps({
  tasks: { type: Array, default: () => [] },
  selectedTaskId: { type: String, default: '' },
  clearSelectionOnPaneClick: { type: Boolean, default: true },
  /** 主视野模式：全宽 + 自适应高度，用于运行详情页 */
  primary: { type: Boolean, default: false },
  /** 父级全屏时铺满剩余高度 */
  fullscreen: { type: Boolean, default: false },
  height: { type: String, default: '' },
  fitTrigger: { type: Number, default: 0 },
  focusNodeId: { type: String, default: '' },
  /** 节点名/插件名搜索 */
  searchQuery: { type: String, default: '' },
  /** pending|running|success|failed|skipped|canceled */
  statusFilter: { type: String, default: '' },
})

const dagHeight = computed(() => {
  if (props.primary) return 'auto'
  return props.height || '280px'
})

const emit = defineEmits(['node-click', 'pane-click', 'update:selectedTaskId'])

const nodes = ref([])
const edges = ref([])
const fitVisibleTrigger = ref(0)
/** 默认锁定，避免页面滚动经过 DAG 时被滚轮误缩放（行业常见默认） */
const interactionLocked = ref(true)

const visibleNodeIds = computed(() =>
  nodes.value.filter((n) => !n.data?.dimmed).map((n) => n.id),
)

const nodeTypes = {
  pipelineRun: markRaw(PipelineRunFlowNode),
}

const toggleInteractionLock = () => {
  interactionLocked.value = !interactionLocked.value
}

const rebuild = () => {
  const flow = pipelineTasksToFlow(props.tasks || [])
  const q = String(props.searchQuery || '').trim()
  const hasFilter = Boolean(q || props.statusFilter)

  flow.nodes.forEach((node) => {
    const hitSearch = nodeMatchesDagQuery(node, props.searchQuery)
    const hitStatus = nodeMatchesStatusFilter(node.data?.run_status || node.data?.raw_status, props.statusFilter)
    const visible = hitSearch && hitStatus

    node.selected = String(node.data?.task_id || '') === String(props.selectedTaskId || '')
    node.data = {
      ...node.data,
      dimmed: hasFilter && !visible,
      search_hit: Boolean(q) && hitSearch && visible,
    }
  })

  const dimmedIds = new Set(flow.nodes.filter((n) => n.data?.dimmed).map((n) => n.id))

  flow.edges.forEach((edge) => {
    const dimmed = dimmedIds.has(edge.source) || dimmedIds.has(edge.target)
    const targetNode = flow.nodes.find((n) => n.id === edge.target)
    const targetRunning = targetNode?.data?.run_status === 'running'
    edge.hidden = false
    edge.animated = targetRunning
    // 明确接到默认左右 Handle，避免无 Handle 时画到节点中心产生「断头线」
    edge.sourceHandle = null
    edge.targetHandle = null
    edge.style = {
      ...(edge.style || {}),
      opacity: dimmed ? 0.22 : 1,
      strokeWidth: dimmed ? 1 : targetRunning ? 2.5 : 2,
      stroke: targetRunning ? 'rgb(var(--primary-6))' : undefined,
    }
  })

  nodes.value = flow.nodes
  edges.value = flow.edges
}

watch(
  () => [props.tasks, props.selectedTaskId, props.searchQuery, props.statusFilter],
  rebuild,
  { immediate: true, deep: true },
)

watch(
  () => [props.searchQuery, props.statusFilter],
  () => {
    const hasFilter = Boolean(String(props.searchQuery || '').trim() || props.statusFilter)
    if (hasFilter) {
      fitVisibleTrigger.value += 1
    }
  },
)

const onNodeClick = ({ node }) => {
  const taskId = node?.data?.task_id || ''
  emit('update:selectedTaskId', taskId)
  emit('node-click', node)
}

const onPaneClick = () => {
  if (!props.clearSelectionOnPaneClick) return
  emit('update:selectedTaskId', '')
  emit('pane-click')
}
</script>

<style scoped>
.pipeline-run-dag-view {
  width: 100%;
  min-height: 0;
  height: auto;
  background: #f7f8fa;
  min-width: 0;
  position: relative;
  display: flex;
  flex-direction: column;
}

.pipeline-run-dag-view.is-primary {
  border: none;
}

.pipeline-run-dag-view.is-primary.is-fullscreen {
  height: 100%;
  min-height: 0;
}

.pipeline-run-dag-view.is-locked {
  cursor: default;
}

.pipeline-run-vue-flow {
  width: 100%;
  height: v-bind(dagHeight);
  min-height: 200px;
  flex: 1 1 auto;
}

.pipeline-run-dag-view.is-primary .pipeline-run-vue-flow {
  height: clamp(380px, 50vh, 640px);
  min-height: 380px;
  flex: none;
}

.pipeline-run-dag-view.is-primary.is-fullscreen .pipeline-run-vue-flow {
  height: auto;
  min-height: 0;
  flex: 1 1 auto;
}

/* 起点无入 / 终点无出：隐藏外侧连接点（TB：顶/底；兼容旧 LR：左/右） */
.pipeline-run-dag-view :deep(.vue-flow__node.dag-node-root .vue-flow__handle-top),
.pipeline-run-dag-view :deep(.vue-flow__node.dag-node-root .vue-flow__handle-left),
.pipeline-run-dag-view :deep(.vue-flow__node.dag-node-leaf .vue-flow__handle-bottom),
.pipeline-run-dag-view :deep(.vue-flow__node.dag-node-leaf .vue-flow__handle-right) {
  display: none !important;
  opacity: 0 !important;
  pointer-events: none !important;
  width: 0 !important;
  height: 0 !important;
  min-width: 0 !important;
  min-height: 0 !important;
  border: none !important;
}

.dag-lock-hint {
  position: absolute;
  top: 10px;
  right: 12px;
  z-index: 5;
  padding: 2px 8px;
  font-size: 11px;
  line-height: 18px;
  color: var(--color-text-3);
  background: rgb(255 255 255 / 0.92);
  border: 1px solid var(--color-border-2);
  pointer-events: none;
}

.pipeline-run-dag-view :deep(.vue-flow__controls-button.is-lock-active) {
  background: rgb(var(--primary-1));
  color: rgb(var(--primary-6));
}

.pipeline-run-dag-view :deep(.vue-flow__controls-button svg) {
  width: 14px;
  height: 14px;
}
</style>
