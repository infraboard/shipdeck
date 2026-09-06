<template>
  <WorkloadConfigViewShell
    :updated-at="unit.update_at"
    :detail-rows="detailRows"
    @edit="emit('edit')"
  >
    <template #metrics>
      <WorkloadConfigMetric :label="'实例数量'" :value="`${view.replicas} 台`" highlight>
        <template #icon><icon-storage /></template>
      </WorkloadConfigMetric>
      <WorkloadConfigMetric
        :label="'软件包'"
        :value="view.image === '-' ? '未设置' : view.image"
        :mono="view.image !== '-'"
      >
        <template #icon><icon-cloud /></template>
      </WorkloadConfigMetric>
      <WorkloadConfigMetric :label="'机器配置'" :value="resourceText">
        <template #icon><icon-thunderbolt /></template>
      </WorkloadConfigMetric>
      <WorkloadConfigMetric :label="'健康检查'" :value="view.healthcheck.summary">
        <template #icon><icon-safe /></template>
      </WorkloadConfigMetric>
    </template>
  </WorkloadConfigViewShell>
</template>

<script setup>
import { computed } from 'vue'
import { IconCloud, IconSafe, IconStorage, IconThunderbolt } from '@arco-design/web-vue/es/icon'
import WorkloadConfigMetric from '../shared/WorkloadConfigMetric.vue'
import WorkloadConfigViewShell from '../shared/WorkloadConfigViewShell.vue'
import { extractVmInstanceGroupView, formatResourceSummary } from '@/utils/vmInstanceGroupConfig'

const props = defineProps({
  unit: { type: Object, required: true },
})

const emit = defineEmits(['edit'])

const view = computed(() => extractVmInstanceGroupView(props.unit) || {})
const resourceText = computed(() => formatResourceSummary(view.value.resources))

const detailRows = computed(() => [
  { label: '主机组', value: view.value.hostGroupId, mono: true },
  { label: '对外访问', value: view.value.exposure?.summary || '-' },
  ...(view.value.cpuArch ? [{ label: 'CPU 架构', value: view.value.cpuArch }] : []),
])
</script>
