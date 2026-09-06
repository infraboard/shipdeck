<template>
  <aside class="pipeline-run-step-rail">
    <div class="rail-head">
      <span class="rail-title">步骤</span>
      <span class="rail-count">{{ tasks.length }}</span>
    </div>
    <ul class="rail-list">
      <li
        v-for="(task, index) in orderedTasks"
        :key="task.id || index"
        class="rail-item"
        :class="[
          `status-${segmentClass(task.status)}`,
          { 'is-selected': task.id === selectedTaskId },
        ]"
        @click="$emit('select', task)"
      >
        <span class="rail-index">{{ index + 1 }}</span>
        <span class="rail-status-dot" />
        <div class="rail-body">
          <div class="rail-name" :title="dagNodeName(task)">{{ dagNodeName(task) }}</div>
          <div class="rail-meta">
            <span>{{ task.status || '-' }}</span>
            <span v-if="stepDuration(task)">{{ stepDuration(task) }}</span>
          </div>
        </div>
      </li>
    </ul>
  </aside>
</template>

<script setup>
import { computed } from 'vue'
import { dagNodeName } from '@/utils/pipelineCheckpoint'
import { formatDuration, taskStatusSegmentClass, topoSortPipelineTasks } from '@/utils/pipelineRun'

const props = defineProps({
  tasks: { type: Array, default: () => [] },
  selectedTaskId: { type: String, default: '' },
})

defineEmits(['select'])

const orderedTasks = computed(() => topoSortPipelineTasks(props.tasks || [], dagNodeName))

const segmentClass = (status) => taskStatusSegmentClass(status)

const stepDuration = (task) => {
  if (!task?.start_at) return ''
  return formatDuration(task.start_at, task.end_at)
}
</script>

<style scoped>
.pipeline-run-step-rail {
  width: 200px;
  flex-shrink: 0;
  border: 1px solid var(--color-border-2);
  background: #fff;
  display: flex;
  flex-direction: column;
  align-self: stretch;
  min-height: 0;
}

.rail-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 10px 12px;
  border-bottom: 1px solid var(--color-border-2);
  font-size: 12px;
  font-weight: 600;
  color: var(--color-text-2);
}

.rail-count {
  font-weight: 500;
  color: var(--color-text-3);
}

.rail-list {
  list-style: none;
  margin: 0;
  padding: 6px;
  overflow-y: auto;
  flex: 1;
}

.rail-item {
  display: flex;
  align-items: flex-start;
  gap: 8px;
  padding: 8px 10px;
  border-radius: 4px;
  cursor: pointer;
  border: 1px solid transparent;
}

.rail-item:hover {
  background: var(--color-fill-1);
}

.rail-item.is-selected {
  background: rgb(var(--primary-1));
  border-color: rgb(var(--primary-3));
}

.rail-index {
  width: 18px;
  font-size: 11px;
  color: var(--color-text-3);
  line-height: 18px;
  flex-shrink: 0;
  text-align: right;
}

.rail-status-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  margin-top: 5px;
  flex-shrink: 0;
  background: var(--color-fill-3);
}

.rail-item.status-success .rail-status-dot {
  background: rgb(var(--green-6));
}

.rail-item.status-failed .rail-status-dot {
  background: rgb(var(--danger-6));
}

.rail-item.status-running .rail-status-dot {
  background: rgb(var(--primary-6));
  animation: dot-pulse 1.2s ease-in-out infinite;
}

.rail-item.status-skipped .rail-status-dot {
  background: rgb(var(--orange-6));
}

.rail-body {
  min-width: 0;
  flex: 1;
}

.rail-name {
  font-size: 13px;
  font-weight: 600;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.rail-meta {
  display: flex;
  gap: 8px;
  margin-top: 2px;
  font-size: 11px;
  color: var(--color-text-3);
}

@keyframes dot-pulse {
  0%,
  100% {
    opacity: 1;
  }
  50% {
    opacity: 0.45;
  }
}

@media (max-width: 960px) {
  .pipeline-run-step-rail {
    width: 100%;
    max-height: 200px;
  }
}
</style>
