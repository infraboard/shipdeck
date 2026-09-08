<template>
  <div
    class="pipeline-template-dag-preview"
    :class="{
      'is-empty': !nodes.length,
      'is-interactive': interactive,
      'is-selectable': canSelect,
      'is-fullscreen': isFullscreen,
    }"
    :style="rootStyle"
  >
    <div v-if="showToolbar && interactive && nodes.length" class="preview-toolbar">
      <div class="preview-toolbar-title">
        <strong>{{ isFullscreen ? 'DAG 全屏预览' : 'DAG 预览' }}</strong>
        <a-tag size="small" color="arcoblue">{{ nodes.length }} 步骤</a-tag>
      </div>
      <div class="preview-toolbar-actions">
        <a-button size="small" @click="fitView()">
          <template #icon><icon-expand /></template>
          适应画布
        </a-button>
        <a-button size="small" type="primary" @click="toggleFullscreen">
          <template #icon>
            <icon-fullscreen-exit v-if="isFullscreen" />
            <icon-fullscreen v-else />
          </template>
          {{ isFullscreen ? '退出全屏' : '全屏' }}
        </a-button>
      </div>
    </div>

    <div class="preview-canvas">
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
  </div>
</template>

<script setup>
import { computed, markRaw, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { VueFlow } from '@vue-flow/core'
import { Background } from '@vue-flow/background'
import { Controls } from '@vue-flow/controls'
import { IconExpand, IconFullscreen, IconFullscreenExit } from '@arco-design/web-vue/es/icon'
import '@vue-flow/core/dist/style.css'
import '@vue-flow/core/dist/theme-default.css'
import '@vue-flow/controls/dist/style.css'
import PluginFlowNode from './PluginFlowNode.vue'
import PipelineFlowBridge from './PipelineFlowBridge.vue'
import { templateTasksToPreviewFlow } from '@/utils/pipelineTemplate'

const props = defineProps({
  tasks: { type: Array, default: () => [] },
  /** 画布高度，数字按 px；可用 '100%'；全屏时忽略 */
  height: { type: [Number, String], default: 280 },
  /** 允许平移缩放；静态卡片预览保持 false */
  interactive: { type: Boolean, default: false },
  /** 是否可选中节点；默认跟随 interactive */
  selectable: { type: Boolean, default: undefined },
  /** 顶部工具栏（适应画布 / 全屏）；父级自管全屏时关 */
  showToolbar: { type: Boolean, default: true },
  /** 受控选中节点 id */
  selectedNodeId: { type: String, default: '' },
  /** Fork 元数据：用于冻结 / 仅本空间徽章 */
  forkMeta: { type: Object, default: null },
})

const emit = defineEmits(['node-click', 'pane-click', 'update:selectedNodeId', 'fullscreen-change'])

const nodes = ref([])
const edges = ref([])
const flowKey = ref(0)
const bridgeRef = ref(null)
const isFullscreen = ref(false)

const nodeTypes = {
  plugin: markRaw(PluginFlowNode),
}

const canSelect = computed(() =>
  props.selectable === undefined ? !!props.interactive : !!props.selectable,
)

const rootStyle = computed(() => {
  if (isFullscreen.value) return { height: '100vh' }
  return {
    height: typeof props.height === 'number' ? `${props.height}px` : props.height,
  }
})

const applySelection = (list, selectedId) =>
  (list || []).map((n) => ({
    ...n,
    selected: !!selectedId && n.id === selectedId,
  }))

const rebuild = () => {
  const flow = templateTasksToPreviewFlow(props.tasks || [], {
    forkMeta: props.forkMeta || null,
  })
  nodes.value = applySelection(flow.nodes, props.selectedNodeId)
  edges.value = flow.edges.map((edge) => ({
    ...edge,
    animated: false,
    type: edge.type || 'smoothstep',
    pathOptions: edge.pathOptions || { borderRadius: 14 },
    style: {
      strokeWidth: 1.5,
      stroke: '#c9cdd4',
    },
    markerEnd: {
      type: 'arrowclosed',
      color: '#c9cdd4',
      width: 16,
      height: 16,
    },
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
  emit('pane-click')
}

const fitView = (options = {}) => {
  bridgeRef.value?.fitView?.({
    padding: 0.2,
    duration: 200,
    maxZoom: 1,
    minZoom: 0.15,
    ...options,
  })
}

/** 容器尺寸变化后 Vue Flow 视口常未就绪，需双 rAF + 短延迟重试 */
let fitTimers = []
const clearFitTimers = () => {
  fitTimers.forEach((id) => window.clearTimeout(id))
  fitTimers = []
}

const scheduleFitView = (options = {}) => {
  clearFitTimers()
  const run = () => fitView(options)
  nextTick(() => {
    requestAnimationFrame(() => {
      requestAnimationFrame(() => {
        run()
        fitTimers.push(window.setTimeout(run, 60))
        fitTimers.push(window.setTimeout(run, 180))
        fitTimers.push(window.setTimeout(run, 360))
      })
    })
  })
}

const setFullscreen = async (active) => {
  if (isFullscreen.value === active) return
  isFullscreen.value = active
  // 复用编排页全屏 body class，抬高 Arco 弹层
  document.body.classList.toggle('pipeline-editor-fullscreen', active)
  document.body.style.overflow = active ? 'hidden' : ''
  emit('fullscreen-change', active)
  // 全屏/退出后容器尺寸变了，自动适应画布，避免再手动点一次
  scheduleFitView({
    duration: active ? 280 : 220,
    padding: active ? 0.12 : 0.2,
    maxZoom: 1,
  })
}

const toggleFullscreen = () => {
  setFullscreen(!isFullscreen.value)
}

const onKeydown = (e) => {
  if (e.key === 'Escape' && isFullscreen.value) {
    setFullscreen(false)
  }
}

watch(() => props.tasks, rebuild, { immediate: true, deep: true })
watch(() => props.forkMeta, rebuild, { deep: true })
watch(
  () => props.selectedNodeId,
  () => {
    syncSelectionOnly()
  },
)

onMounted(() => {
  window.addEventListener('keydown', onKeydown)
})

onBeforeUnmount(() => {
  clearFitTimers()
  window.removeEventListener('keydown', onKeydown)
  if (isFullscreen.value) {
    document.body.classList.remove('pipeline-editor-fullscreen')
    document.body.style.overflow = ''
  }
})

defineExpose({ fitView, toggleFullscreen, setFullscreen, isFullscreen })
</script>

<style scoped>
.pipeline-template-dag-preview {
  display: flex;
  flex-direction: column;
  width: 100%;
  height: 280px;
  background: linear-gradient(180deg, #fafbfc 0%, #f2f3f5 100%);
  border: 1px solid var(--color-border-2);
  overflow: hidden;
}

.pipeline-template-dag-preview.is-empty {
  align-items: center;
  justify-content: center;
}

.pipeline-template-dag-preview.is-interactive {
  min-height: 280px;
}

.pipeline-template-dag-preview.is-selectable :deep(.vue-flow__node) {
  cursor: pointer;
}

.pipeline-template-dag-preview.is-fullscreen {
  position: fixed;
  inset: 0;
  z-index: 1100;
  width: 100vw;
  height: 100vh;
  min-height: 100vh;
  border: none;
  background: #fff;
  isolation: isolate;
}

.preview-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  flex-shrink: 0;
  padding: 8px 12px;
  border-bottom: 1px solid var(--color-border-2);
  background: linear-gradient(180deg, #ffffff 0%, #fafbfc 100%);
}

.preview-toolbar-title {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
  font-size: 13px;
  color: var(--color-text-1);
}

.preview-toolbar-actions {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-shrink: 0;
}

.preview-canvas {
  flex: 1;
  min-height: 0;
  position: relative;
}

.preview-vue-flow {
  width: 100%;
  height: 100%;
}
</style>
