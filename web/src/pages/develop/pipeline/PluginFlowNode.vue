<template>
  <div class="plugin-flow-node" :class="{ selected, 'just-added': data.just_added }">
    <Handle
      v-if="showTarget"
      type="target"
      :position="targetPosition"
      class="flow-handle"
      :class="{ 'is-tb': isTb }"
    />
    <div class="plugin-flow-node-avatar" :style="{ background: avatarBg }">
      {{ letter }}
    </div>
    <div class="plugin-flow-node-body">
      <div class="plugin-flow-node-title" :title="data.display_name">
        {{ data.display_name || data.ref_job_name || data.node_name }}
      </div>
      <code class="plugin-flow-node-code">{{ data.ref_job_name || data.node_name }}</code>
      <div class="plugin-flow-node-tags">
        <span v-if="data.frozen" class="mini-tag frozen">平台冻结 · 使用平台 CI Runner</span>
        <span v-else-if="data.local_runner" class="mini-tag local">仅本空间 Runner</span>
        <span v-if="categoryLabel" class="mini-tag">{{ categoryLabel }}</span>
        <span v-if="data.env_name" class="mini-tag env">{{ data.env_name }}</span>
        <span v-else class="mini-tag warn">未设环境</span>
      </div>
    </div>
    <Handle
      v-if="showSource"
      type="source"
      :position="sourcePosition"
      class="flow-handle"
      :class="{ 'is-tb': isTb }"
    />
  </div>
</template>

<script setup>
import { computed } from 'vue'
import { Handle, Position } from '@vue-flow/core'
import { jobCategoryLabel } from '@/utils/job'

const props = defineProps({
  id: { type: String, required: true },
  data: { type: Object, default: () => ({}) },
  selected: { type: Boolean, default: false },
})

/** 编辑器默认展示 Handle；只读预览可通过 show_*=false 隐藏悬空端点 */
const showTarget = computed(() => props.data.show_target !== false)

const showSource = computed(() => props.data.show_source !== false)

/** 预览 TB：上入下出；编辑器默认 LR */
const isTb = computed(() => String(props.data.handle_orientation || '').toLowerCase() === 'tb')
const targetPosition = computed(() => (isTb.value ? Position.Top : Position.Left))
const sourcePosition = computed(() => (isTb.value ? Position.Bottom : Position.Right))

const letter = computed(() => {
  const t = String(props.data.display_name || props.data.ref_job_name || 'P')
  return t.slice(0, 1).toUpperCase()
})

const categoryLabel = computed(() =>
  props.data.category ? jobCategoryLabel(props.data.category) : '',
)

const avatarBg = computed(() => {
  const map = {
    source: '#e8f3ff',
    artifact: '#f0f5ff',
    build: '#f5e8ff',
    test: '#e8fffb',
    security: '#fff3e8',
    deploy: '#e8ffea',
    notify: '#f9f0ff',
    ops: '#fffbe6',
    utility: '#f5f5f5',
  }
  return map[props.data.category] || '#f5f5f5'
})
</script>

<style scoped>
.plugin-flow-node {
  display: flex;
  align-items: center;
  gap: 10px;
  min-width: 220px;
  max-width: 260px;
  padding: 10px 12px;
  background: #fff;
  border: 1px solid var(--color-border-2);
  border-radius: 0;
  box-shadow: 0 1px 2px rgba(0, 0, 0, 0.04);
}

.plugin-flow-node.selected {
  border-color: rgb(var(--primary-6));
  box-shadow: 0 0 0 2px rgb(var(--primary-1));
}

.plugin-flow-node.just-added {
  animation: plugin-node-pulse 0.6s ease-out 2;
}

@keyframes plugin-node-pulse {
  0% {
    box-shadow: 0 0 0 0 rgb(var(--primary-6) / 0.35);
    border-color: rgb(var(--primary-6));
  }
  70% {
    box-shadow: 0 0 0 10px rgb(var(--primary-6) / 0);
  }
  100% {
    box-shadow: 0 0 0 0 rgb(var(--primary-6) / 0);
  }
}

.plugin-flow-node-avatar {
  width: 36px;
  height: 36px;
  flex-shrink: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  font-weight: 600;
  color: rgb(var(--primary-6));
  border: 1px solid var(--color-border-2);
}

.plugin-flow-node-body {
  min-width: 0;
  flex: 1;
}

.plugin-flow-node-title {
  font-size: 13px;
  font-weight: 600;
  line-height: 20px;
  color: var(--color-text-1);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.plugin-flow-node-code {
  display: block;
  font-size: 11px;
  color: var(--color-text-3);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.plugin-flow-node-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
  margin-top: 6px;
}

.mini-tag {
  font-size: 11px;
  line-height: 18px;
  padding: 0 6px;
  color: var(--color-text-2);
  background: var(--color-fill-2);
  border: 1px solid var(--color-border-1);
}

.mini-tag.env {
  color: rgb(var(--primary-6));
  background: rgb(var(--primary-1));
  border-color: transparent;
}

.mini-tag.frozen {
  color: #722ed1;
  background: #f5e8ff;
  border-color: #d3adf7;
}

.mini-tag.local {
  color: var(--color-text-2);
  background: var(--color-fill-2);
  border-color: var(--color-border-2);
}

.mini-tag.warn {
  color: rgb(var(--warning-6));
  background: rgb(var(--warning-1));
  border-color: transparent;
}

.flow-handle {
  width: 10px !important;
  height: 10px !important;
  background: rgb(var(--primary-6)) !important;
  border: 2px solid #fff !important;
}

.flow-handle.is-tb {
  width: 8px !important;
  height: 8px !important;
}
</style>
