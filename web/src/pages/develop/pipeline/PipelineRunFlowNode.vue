<template>
  <div
    ref="nodeRef"
    class="pipeline-run-flow-node"
    :class="[
      `status-${data.run_status || 'pending'}`,
      { selected, dimmed: data.dimmed, 'search-hit': data.search_hit },
    ]"
    @mouseenter="showTooltip"
    @mouseleave="hideTooltip"
    @mousemove="onMouseMove"
  >
    <Handle
      v-if="showTarget"
      type="target"
      :position="targetPosition"
      class="flow-handle"
      :class="{ 'is-tb': isTb }"
      :connectable="false"
    />
    <div class="pipeline-run-flow-node-avatar" :style="{ background: avatarBg }">
      {{ letter }}
    </div>
    <div class="pipeline-run-flow-node-body">
      <div class="pipeline-run-flow-node-title" :title="title">
        {{ title }}
      </div>
      <code class="pipeline-run-flow-node-code">{{ data.ref_job_name || data.node_name }}</code>
      <div class="pipeline-run-flow-node-tags">
        <span class="mini-tag status">{{ statusText }}</span>
        <span v-if="data.progress" class="mini-tag progress">{{ data.progress }}</span>
        <span v-if="data.escalation_hint" class="mini-tag escalation">即将超时</span>
        <span v-if="data.duration_text && data.duration_text !== '-'" class="mini-tag duration">
          {{ data.duration_text }}
        </span>
        <span v-if="data.env_name" class="mini-tag env">{{ data.env_name }}</span>
      </div>
    </div>
    <Handle
      v-if="showSource"
      type="source"
      :position="sourcePosition"
      class="flow-handle"
      :class="{ 'is-tb': isTb }"
      :connectable="false"
    />
  </div>

  <Teleport to="body">
    <div
      v-if="tooltipVisible"
      class="pipeline-run-node-tooltip"
      :style="tooltipStyle"
      @mouseenter="showTooltip"
      @mouseleave="hideTooltip"
    >
      <div class="node-tooltip-title">{{ title }}</div>
      <div class="node-tooltip-row"><span>状态</span><span>{{ rawStatus }}</span></div>
      <div v-if="data.progress" class="node-tooltip-row"><span>进度</span><span>{{ data.progress }}</span></div>
      <div v-if="data.escalation_hint" class="node-tooltip-row"><span>告警</span><span>{{ data.escalation_hint }}</span></div>
      <div v-if="auditReasonText" class="node-tooltip-row"><span>审核</span><span>{{ auditReasonText }}</span></div>
      <div v-if="wakeAtText" class="node-tooltip-row"><span>下次检查</span><span>{{ wakeAtText }}</span></div>
      <div v-if="data.attempt" class="node-tooltip-row"><span>轮次</span><span>{{ data.attempt }}</span></div>
      <div v-if="data.env_name" class="node-tooltip-row"><span>环境</span><span>{{ data.env_name }}</span></div>
      <div v-if="data.start_at" class="node-tooltip-row"><span>开始</span><span>{{ startText }}</span></div>
      <div class="node-tooltip-row"><span>耗时</span><span>{{ data.duration_text || '-' }}</span></div>
    </div>
  </Teleport>
</template>

<script setup>
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { Handle, Position } from '@vue-flow/core'
import { runStatusLabel } from '@/utils/pipelineRunDag'
import { auditReasonLabel } from '@/utils/pipelineRunAuth'

const props = defineProps({
  id: { type: String, required: true },
  data: { type: Object, default: () => ({}) },
  selected: { type: Boolean, default: false },
})

const nodeRef = ref(null)
const tooltipVisible = ref(false)
const tooltipStyle = ref({})

let hideTimer = null

const showTarget = computed(() => props.data.show_target === true)

const showSource = computed(() => props.data.show_source === true)

/** 运行 DAG：TB 上入下出，同层并排即并行 */
const isTb = computed(() => String(props.data.handle_orientation || '').toLowerCase() === 'tb')
const targetPosition = computed(() => (isTb.value ? Position.Top : Position.Left))
const sourcePosition = computed(() => (isTb.value ? Position.Bottom : Position.Right))

const title = computed(
  () => props.data.display_name || props.data.ref_job_name || props.data.node_name || '步骤',
)

const letter = computed(() => String(title.value).slice(0, 1).toUpperCase())

const statusText = computed(() => runStatusLabel(props.data.run_status))

const rawStatus = computed(() => props.data.raw_status || statusText.value)

const startText = computed(() => {
  if (!props.data.start_at) return '-'
  return new Date(props.data.start_at).toLocaleString('zh-CN')
})

const wakeAtText = computed(() => {
  if (!props.data.wake_at) return ''
  try {
    return new Date(props.data.wake_at).toLocaleString('zh-CN')
  } catch {
    return String(props.data.wake_at)
  }
})

const auditReasonText = computed(() => {
  if (props.data.run_status !== 'audit') return ''
  return auditReasonLabel(props.data.audit_reason)
})

const avatarBg = computed(() => {
  const map = {
    pending: '#f2f3f5',
    queued: '#f7f8fa',
    scheduling: '#e8f3ff',
    dispatched: '#d4e8ff',
    running: '#e8f3ff',
    waiting: '#f5e8ff',
    audit: '#fff3e8',
    success: '#e8ffea',
    failed: '#ffece8',
    canceled: '#f2f3f5',
    skipped: '#fff7e8',
  }
  return map[props.data.run_status] || '#f2f3f5'
})

const updateTooltipPosition = () => {
  const el = nodeRef.value
  if (!el) return
  const rect = el.getBoundingClientRect()
  tooltipStyle.value = {
    position: 'fixed',
    left: `${rect.left + rect.width / 2}px`,
    top: `${rect.top - 10}px`,
    transform: 'translate(-50%, -100%)',
    zIndex: 10000,
  }
}

const showTooltip = () => {
  if (hideTimer) {
    clearTimeout(hideTimer)
    hideTimer = null
  }
  updateTooltipPosition()
  tooltipVisible.value = true
}

const onMouseMove = () => {
  if (tooltipVisible.value) updateTooltipPosition()
}

const hideTooltipImmediate = () => {
  if (hideTimer) {
    clearTimeout(hideTimer)
    hideTimer = null
  }
  tooltipVisible.value = false
}

const hideTooltip = () => {
  hideTimer = window.setTimeout(() => {
    tooltipVisible.value = false
  }, 80)
}

onMounted(() => {
  window.addEventListener('wheel', hideTooltipImmediate, { passive: true, capture: true })
})

onBeforeUnmount(() => {
  window.removeEventListener('wheel', hideTooltipImmediate, { capture: true })
  if (hideTimer) clearTimeout(hideTimer)
})
</script>

<style scoped>
.pipeline-run-flow-node {
  display: flex;
  align-items: center;
  gap: 10px;
  min-width: 220px;
  max-width: 260px;
  padding: 10px 12px;
  background: #fff;
  border: 2px solid var(--color-border-2);
  cursor: pointer;
}

.pipeline-run-flow-node.status-running {
  border-color: rgb(var(--primary-6));
  animation: run-node-pulse 1.4s ease-in-out infinite;
}

.pipeline-run-flow-node.status-waiting {
  border-color: #722ed1;
}

.pipeline-run-flow-node.status-audit {
  border-color: rgb(var(--orange-6));
}

.pipeline-run-flow-node.status-success {
  border-color: rgb(var(--green-6));
}

.pipeline-run-flow-node.status-failed {
  border-color: rgb(var(--danger-6));
}

.pipeline-run-flow-node.status-skipped {
  border-color: rgb(var(--orange-6));
}

.pipeline-run-flow-node.selected {
  box-shadow: 0 0 0 2px rgb(var(--primary-1));
}

.pipeline-run-flow-node.dimmed {
  opacity: 0.38;
  filter: grayscale(0.35);
}

.pipeline-run-flow-node.search-hit:not(.selected) {
  box-shadow: 0 0 0 2px rgb(var(--orange-3));
}

@keyframes run-node-pulse {
  0%,
  100% {
    box-shadow: 0 0 0 0 rgb(var(--primary-6) / 0.25);
  }
  50% {
    box-shadow: 0 0 0 6px rgb(var(--primary-6) / 0);
  }
}

.pipeline-run-flow-node-avatar {
  width: 36px;
  height: 36px;
  flex-shrink: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  font-weight: 600;
  color: var(--color-text-1);
  border: 1px solid var(--color-border-2);
}

.pipeline-run-flow-node-body {
  min-width: 0;
  flex: 1;
}

.pipeline-run-flow-node-title {
  font-size: 13px;
  font-weight: 600;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.pipeline-run-flow-node-code {
  display: block;
  font-size: 11px;
  color: var(--color-text-3);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.pipeline-run-flow-node-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
  margin-top: 6px;
}

.mini-tag {
  font-size: 11px;
  line-height: 18px;
  padding: 0 6px;
  background: var(--color-fill-2);
  border: 1px solid var(--color-border-1);
}

.mini-tag.status {
  color: var(--color-text-2);
}

.mini-tag.progress {
  background: #f5e8ff;
  color: #722ed1;
  border-color: #e5d0ff;
}

.mini-tag.escalation {
  background: #fff3e8;
  color: rgb(var(--orange-6));
  border-color: #ffe4c2;
}

.mini-tag.duration {
  color: var(--color-text-3);
}

.mini-tag.env {
  color: rgb(var(--primary-6));
  background: rgb(var(--primary-1));
  border-color: transparent;
}

.flow-handle {
  width: 10px !important;
  height: 10px !important;
  background: rgb(var(--primary-6)) !important;
  border: 2px solid #fff !important;
}

/* 无入/出边时彻底隐藏（防止 Vue Flow 默认句柄残留） */
.flow-handle.is-hidden {
  opacity: 0 !important;
  pointer-events: none !important;
  width: 0 !important;
  height: 0 !important;
  min-width: 0 !important;
  min-height: 0 !important;
  border: none !important;
  background: transparent !important;
}
</style>

<style>
/* Teleport 到 body，不能 scoped */
.pipeline-run-node-tooltip {
  min-width: 200px;
  max-width: 320px;
  padding: 10px 12px;
  background: rgb(29 33 41 / 0.92);
  color: #fff;
  border-radius: 4px;
  box-shadow: 0 4px 16px rgb(0 0 0 / 0.18);
  pointer-events: none;
  font-size: 12px;
  line-height: 1.6;
}

.pipeline-run-node-tooltip .node-tooltip-title {
  font-weight: 600;
  margin-bottom: 6px;
}

.pipeline-run-node-tooltip .node-tooltip-row {
  display: flex;
  justify-content: space-between;
  gap: 12px;
}

.pipeline-run-node-tooltip .node-tooltip-row span:first-child {
  color: rgba(255, 255, 255, 0.65);
}
</style>
