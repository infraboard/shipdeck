<template>
  <WorkloadConfigViewShell
    :updated-at="unit.update_at"
    :detail-rows="detailRows"
    @edit="emit('edit')"
  >
    <template #metrics>
      <WorkloadConfigMetric :label="'函数'" :value="view.functionName" mono highlight>
        <template #icon><icon-code /></template>
      </WorkloadConfigMetric>
      <WorkloadConfigMetric :label="'运行时'" :value="view.runtime">
        <template #icon><icon-experiment /></template>
      </WorkloadConfigMetric>
      <WorkloadConfigMetric :label="'运行规格'" :value="summaryText">
        <template #icon><icon-thunderbolt /></template>
      </WorkloadConfigMetric>
      <WorkloadConfigMetric
        :label="'部署包'"
        :value="view.image === '-' ? '未设置' : view.image"
        :mono="view.image !== '-'"
      >
        <template #icon><icon-cloud /></template>
      </WorkloadConfigMetric>
    </template>
  </WorkloadConfigViewShell>
</template>

<script setup>
import { computed } from 'vue'
import { IconCloud, IconCode, IconExperiment, IconThunderbolt } from '@arco-design/web-vue/es/icon'
import WorkloadConfigMetric from '../shared/WorkloadConfigMetric.vue'
import WorkloadConfigViewShell from '../shared/WorkloadConfigViewShell.vue'
import { extractLambdaView, formatLambdaSummary } from '@/utils/awsLambdaConfig'

const props = defineProps({
  unit: { type: Object, required: true },
})

const emit = defineEmits(['edit'])

const view = computed(() => extractLambdaView(props.unit) || {})
const summaryText = computed(() => formatLambdaSummary(view.value))

const detailRows = computed(() => [
  { label: 'Handler', value: view.value.handler, mono: true },
  { label: 'Region', value: view.value.region, mono: true },
  { label: '云账号', value: view.value.accountRef, mono: true },
])
</script>
