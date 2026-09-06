<template>
  <div class="pipeline-run-progress-strip">
    <div class="progress-track" role="progressbar" :aria-valuenow="percent" aria-valuemin="0" aria-valuemax="100">
      <div
        v-for="(task, index) in orderedTasks"
        :key="task.id || index"
        class="progress-segment"
        :class="[
          `is-${segmentClass(task.status)}`,
          { 'is-selected': task.id === selectedTaskId },
        ]"
        :style="{ flex: '1 1 0' }"
        :title="segmentTitle(task)"
        @click="$emit('select', task)"
      />
    </div>
    <div class="progress-meta">
      <span>{{ done }} / {{ total }} 步骤完成</span>
      <span v-if="runningCount" class="meta-running">{{ runningCount }} 运行中</span>
      <span v-if="failedCount" class="meta-failed">{{ failedCount }} 失败</span>
      <span class="meta-percent">{{ percent }}%</span>
    </div>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import { dagNodeName } from '@/utils/pipelineCheckpoint'
import {
  computeProgressPercent,
  countTaskProgress,
  taskStatusSegmentClass,
  topoSortPipelineTasks,
} from '@/utils/pipelineRun'

const props = defineProps({
  tasks: { type: Array, default: () => [] },
  selectedTaskId: { type: String, default: '' },
})

defineEmits(['select'])

const orderedTasks = computed(() => topoSortPipelineTasks(props.tasks || [], dagNodeName))

const stats = computed(() => countTaskProgress(props.tasks || []))
const total = computed(() => stats.value.total)
const done = computed(() => stats.value.done)
const runningCount = computed(() => stats.value.running)
const failedCount = computed(() => stats.value.failed)
const percent = computed(() => computeProgressPercent(props.tasks || []))

const segmentClass = (status) => taskStatusSegmentClass(status)

const segmentTitle = (task) => {
  const name = dagNodeName(task)
  return `${name} · ${task?.status || '-'}`
}
</script>

<style scoped>
.pipeline-run-progress-strip {
  display: flex;
  flex-direction: column;
  gap: 8px;
  margin-bottom: 12px;
}

.progress-track {
  display: flex;
  gap: 3px;
  height: 8px;
  width: 100%;
}

.progress-segment {
  min-width: 8px;
  border-radius: 2px;
  background: var(--color-fill-3);
  cursor: pointer;
  transition: transform 0.12s ease, opacity 0.12s ease;
}

.progress-segment:hover {
  transform: scaleY(1.35);
  opacity: 0.92;
}

.progress-segment.is-selected {
  box-shadow: 0 0 0 2px rgb(var(--primary-6) / 0.35);
}

.progress-segment.is-success {
  background: rgb(var(--green-6));
}

.progress-segment.is-failed {
  background: rgb(var(--danger-6));
}

.progress-segment.is-running {
  background: rgb(var(--primary-6));
  animation: segment-pulse 1.2s ease-in-out infinite;
}

.progress-segment.is-pending {
  background: var(--color-fill-3);
}

.progress-segment.is-canceled {
  background: var(--color-text-4);
}

.progress-segment.is-skipped {
  background: rgb(var(--orange-6));
}

@keyframes segment-pulse {
  0%,
  100% {
    opacity: 1;
  }
  50% {
    opacity: 0.55;
  }
}

.progress-meta {
  display: flex;
  flex-wrap: wrap;
  gap: 8px 12px;
  font-size: 12px;
  color: var(--color-text-3);
}

.meta-running {
  color: rgb(var(--primary-6));
}

.meta-failed {
  color: rgb(var(--danger-6));
}

.meta-percent {
  margin-left: auto;
  font-variant-numeric: tabular-nums;
  color: var(--color-text-2);
}
</style>
