<template>
  <DetailTabOverviewShell
    title="应用配置"
    :subtitle="subtitle"
  >
    <template #actions>
      <a-space wrap>
        <a-button :loading="loading" @click="emit('refresh')">
          <template #icon><icon-refresh /></template>
          刷新
        </a-button>
        <a-button v-if="drift" type="outline" @click="emit('release')">去发版</a-button>
        <a-button v-if="allowQuickDeploy" @click="emit('deploy')">快速部署</a-button>
        <a-button type="primary" @click="emit('manage')">
          <template #icon><icon-settings /></template>
          配置管理
        </a-button>
      </a-space>
    </template>

    <template #metrics>
      <DetailTabMetricChip
        label="期望 Release"
        :value="`#${currentReleaseNo}`"
        mono
        highlight
      >
        <template #icon><icon-file /></template>
      </DetailTabMetricChip>
      <DetailTabMetricChip label="线上 Release" :value="`#${liveReleaseNo}`" mono>
        <template #icon><icon-cloud /></template>
      </DetailTabMetricChip>
      <DetailTabMetricChip label="同步状态" :value="syncStatusText">
        <template #icon><icon-check-circle /></template>
      </DetailTabMetricChip>
      <DetailTabStatusPanel label="发布状态">
        <a-tag size="small" :color="statusColor">{{ statusLabel }}</a-tag>
        <a-tag v-if="drift" size="small" color="orangered">已改配置未部署</a-tag>
      </DetailTabStatusPanel>
    </template>
  </DetailTabOverviewShell>
</template>

<script setup>
import { computed } from 'vue'
import {
  IconCheckCircle,
  IconCloud,
  IconFile,
  IconRefresh,
  IconSettings,
} from '@arco-design/web-vue/es/icon'
import DetailTabMetricChip from '@/components/shared/DetailTabMetricChip.vue'
import DetailTabOverviewShell from '@/components/shared/DetailTabOverviewShell.vue'
import DetailTabStatusPanel from '@/components/shared/DetailTabStatusPanel.vue'
import {
  configReleaseStatusColor,
  configReleaseStatusLabel,
} from '@/utils/deployConfig'

const props = defineProps({
  configMeta: { type: Object, default: null },
  drift: { type: Boolean, default: false },
  loading: { type: Boolean, default: false },
  allowQuickDeploy: { type: Boolean, default: true },
})

const emit = defineEmits(['refresh', 'deploy', 'manage', 'release'])

const subtitle = computed(() =>
  props.allowQuickDeploy
    ? '环境变量与配置文件。改完后需发版才会注入运行实例；测试环境也可用快速部署。'
    : '环境变量与配置文件。改完后需发版才会注入运行实例。',
)

const currentReleaseNo = computed(() => Number(props.configMeta?.current_release_no || 0))
const liveReleaseNo = computed(() => Number(props.configMeta?.live_release_no || 0))
const releaseStatus = computed(() => props.configMeta?.release_status || 'draft')
const statusLabel = computed(() => configReleaseStatusLabel(releaseStatus.value))
const statusColor = computed(() => configReleaseStatusColor(releaseStatus.value))
const syncStatusText = computed(() => {
  if (props.drift) return '待部署'
  if (currentReleaseNo.value > 0 && currentReleaseNo.value === liveReleaseNo.value) return '已对齐'
  if (currentReleaseNo.value > 0) return '部分同步'
  return '未发布'
})
</script>
