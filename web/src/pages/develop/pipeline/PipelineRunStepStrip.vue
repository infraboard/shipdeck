<template>
  <div v-if="orderedTasks.length" class="pipeline-run-step-strip">
    <span class="strip-label">步骤</span>
    <div class="strip-scroll">
      <button
        v-for="(task, index) in orderedTasks"
        :key="task.id || index"
        type="button"
        class="strip-chip"
        :class="[
          `status-${segmentClass(task.status)}`,
          { 'is-selected': task.id === selectedTaskId },
        ]"
        @click="$emit('select', task)"
      >
        <span class="chip-index">{{ index + 1 }}</span>
        <span class="chip-name">{{ dagNodeName(task) }}</span>
        <span class="chip-status">{{ task.status || '-' }}</span>
      </button>
    </div>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import { dagNodeName } from '@/utils/pipelineCheckpoint'
import { taskStatusSegmentClass, topoSortPipelineTasks } from '@/utils/pipelineRun'

const props = defineProps({
  tasks: { type: Array, default: () => [] },
  selectedTaskId: { type: String, default: '' },
})

defineEmits(['select'])

const orderedTasks = computed(() => topoSortPipelineTasks(props.tasks || [], dagNodeName))

const segmentClass = (status) => taskStatusSegmentClass(status)
</script>

<style scoped>
.pipeline-run-step-strip {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 8px 0 10px;
  border-bottom: 1px solid var(--color-border-2);
  margin-bottom: 10px;
}

.strip-label {
  flex-shrink: 0;
  font-size: 12px;
  font-weight: 600;
  color: var(--color-text-3);
  width: 32px;
}

.strip-scroll {
  display: flex;
  gap: 8px;
  overflow-x: auto;
  flex: 1;
  min-width: 0;
  padding-bottom: 2px;
}

.strip-chip {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  flex-shrink: 0;
  padding: 4px 10px;
  border: 1px solid var(--color-border-2);
  background: #fff;
  cursor: pointer;
  font-size: 12px;
  line-height: 1.4;
  color: var(--color-text-2);
}

.strip-chip:hover {
  border-color: rgb(var(--primary-4));
  background: var(--color-fill-1);
}

.strip-chip.is-selected {
  border-color: rgb(var(--primary-6));
  background: rgb(var(--primary-1));
  color: rgb(var(--primary-6));
}

.strip-chip.status-failed {
  border-color: rgb(var(--danger-3));
}

.strip-chip.status-running.is-selected,
.strip-chip.status-running {
  border-color: rgb(var(--primary-6));
}

.chip-index {
  color: var(--color-text-3);
  font-variant-numeric: tabular-nums;
}

.chip-name {
  font-weight: 600;
  max-width: 140px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.chip-status {
  color: var(--color-text-3);
  font-size: 11px;
}

.strip-chip.is-selected .chip-status {
  color: rgb(var(--primary-6));
}
</style>
