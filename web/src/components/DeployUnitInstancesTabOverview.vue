<template>
  <DetailTabOverviewShell
    title="运行实例"
    subtitle="当前环境观测到的 Pod / 虚拟机实例；可同步、终端与单实例运维"
  >
    <template #actions>
      <a-button :loading="syncing" @click="emit('sync')">
        <template #icon><icon-refresh /></template>
        同步实例
      </a-button>
    </template>

    <template #metrics>
      <DetailTabMetricChip label="观测实例" :value="totalCount" highlight>
        <template #icon><icon-storage /></template>
      </DetailTabMetricChip>
      <DetailTabMetricChip label="就绪实例" :value="readyCount">
        <template #icon><icon-check-circle /></template>
      </DetailTabMetricChip>
      <DetailTabMetricChip label="期望副本" :value="desiredReplicas">
        <template #icon><icon-desktop /></template>
      </DetailTabMetricChip>
      <DetailTabStatusPanel label="就绪比例">
        <a-tag size="small" :color="readinessTagColor">
          {{ readyCount }} / {{ desiredReplicas }}
        </a-tag>
        <a-tag v-if="notReadyCount > 0" size="small" color="orangered">
          NotReady {{ notReadyCount }}
        </a-tag>
        <span v-else-if="totalCount > 0 && readyCount === totalCount" class="is-muted dt-sync-hint">
          全部就绪
        </span>
      </DetailTabStatusPanel>
    </template>
  </DetailTabOverviewShell>
</template>

<script setup>
import { computed } from 'vue'
import {
  IconCheckCircle,
  IconDesktop,
  IconRefresh,
  IconStorage,
} from '@arco-design/web-vue/es/icon'
import DetailTabMetricChip from '@/components/shared/DetailTabMetricChip.vue'
import DetailTabOverviewShell from '@/components/shared/DetailTabOverviewShell.vue'
import DetailTabStatusPanel from '@/components/shared/DetailTabStatusPanel.vue'

const props = defineProps({
  instances: { type: Array, default: () => [] },
  desiredReplicas: { type: Number, default: 0 },
  syncing: { type: Boolean, default: false },
})

const emit = defineEmits(['sync'])

const totalCount = computed(() => props.instances.length)
const readyCount = computed(() => props.instances.filter((item) => item.ready).length)
const notReadyCount = computed(() => Math.max(0, totalCount.value - readyCount.value))

const readinessTagColor = computed(() => {
  if (!totalCount.value) return 'gray'
  if (readyCount.value >= props.desiredReplicas && props.desiredReplicas > 0) return 'green'
  if (readyCount.value > 0) return 'arcoblue'
  return 'orangered'
})
</script>

<style scoped>
.dt-sync-hint {
  font-size: 12px;
}
</style>
