<template>
  <WorkloadConfigViewShell
    :updated-at="unit.update_at"
    :detail-rows="detailRows"
    @edit="emit('edit')"
  >
    <template #metrics>
      <WorkloadConfigMetric :label="'同时运行'" :value="`${view.replicas} 台`" highlight>
        <template #icon><icon-desktop /></template>
      </WorkloadConfigMetric>
      <WorkloadConfigMetric
        :label="'运行包（镜像）'"
        :value="view.image === '-' ? '未设置' : view.image"
        :mono="view.image !== '-'"
      >
        <template #icon><icon-cloud /></template>
      </WorkloadConfigMetric>
      <WorkloadConfigMetric :label="'每台资源'" :value="resourceText">
        <template #icon><icon-thunderbolt /></template>
      </WorkloadConfigMetric>
      <WorkloadConfigMetric :label="'对外访问'" :value="exposureShort">
        <template #icon><icon-link /></template>
      </WorkloadConfigMetric>
    </template>
  </WorkloadConfigViewShell>
</template>

<script setup>
import { computed } from 'vue'
import { IconCloud, IconDesktop, IconLink, IconThunderbolt } from '@arco-design/web-vue/es/icon'
import WorkloadConfigMetric from '../shared/WorkloadConfigMetric.vue'
import WorkloadConfigViewShell from '../shared/WorkloadConfigViewShell.vue'
import { extractK8sDeploymentView, formatResourceSummary } from '@/utils/deployWorkloadConfig'

const props = defineProps({
  unit: { type: Object, required: true },
})

const emit = defineEmits(['edit'])

const view = computed(() => extractK8sDeploymentView(props.unit) || {})
const resourceText = computed(() => formatResourceSummary(view.value.resources))

const exposureShort = computed(() => {
  const s = view.value.exposure?.summary || ''
  if (s.includes('未开启')) return '未开启'
  return s.length > 28 ? `${s.slice(0, 28)}…` : s
})

const detailRows = computed(() => {
  const t = props.unit?.target || {}
  const fac = t.facility_ref || t.cluster_ref || t.facility_pool || ''
  const rows = [
    { label: '运行命名空间', value: view.value.namespace, mono: true },
  ]
  if (fac) {
    rows.push({ label: '集群 / 设施', value: fac, mono: true })
  }
  return rows
})
</script>
