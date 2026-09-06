<template>
  <WorkloadConfigViewShell
    :updated-at="unit.update_at"
    :detail-rows="detailRows"
    @edit="emit('edit')"
  >
    <template #metrics>
      <WorkloadConfigMetric :label="'栈名称'" :value="view.stackName" mono highlight>
        <template #icon><icon-layers /></template>
      </WorkloadConfigMetric>
      <WorkloadConfigMetric :label="'栈参数'" :value="view.parametersSummary">
        <template #icon><icon-list /></template>
      </WorkloadConfigMetric>
      <WorkloadConfigMetric :label="'Region'" :value="view.region" mono>
        <template #icon><icon-location /></template>
      </WorkloadConfigMetric>
      <WorkloadConfigMetric
        :label="'模板'"
        :value="templateShort"
        :mono="view.templateUrl !== '-'"
      >
        <template #icon><icon-file /></template>
      </WorkloadConfigMetric>
    </template>
  </WorkloadConfigViewShell>
</template>

<script setup>
import { computed } from 'vue'
import { IconFile, IconLayers, IconList, IconLocation } from '@arco-design/web-vue/es/icon'
import WorkloadConfigMetric from '../shared/WorkloadConfigMetric.vue'
import WorkloadConfigViewShell from '../shared/WorkloadConfigViewShell.vue'
import { extractCfnStackView } from '@/utils/awsCfnStackConfig'

const props = defineProps({
  unit: { type: Object, required: true },
})

const emit = defineEmits(['edit'])

const view = computed(() => extractCfnStackView(props.unit) || {})

const templateShort = computed(() => {
  const url = view.value.templateUrl
  if (!url || url === '-') return '未设置'
  return url.length > 36 ? `${url.slice(0, 36)}…` : url
})

const detailRows = computed(() => [
  { label: '模板 URL', value: view.value.templateUrl, mono: true },
  { label: '云账号', value: view.value.accountRef, mono: true },
])
</script>
