<template>
  <DetailTabOverviewShell
    title="部署记录"
    :subtitle="subtitle"
  >
    <template #actions>
      <a-space wrap>
        <a-tooltip
          v-if="showRemediationCta"
          :disabled="!remediationBlockReason"
          :content="remediationBlockReason"
        >
          <span class="disabled-btn-wrap">
            <a-button
              type="outline"
              status="warning"
              :disabled="!canGoRemediation"
              @click="emit('go-remediation')"
            >
              {{ remediationCtaLabel }}
            </a-button>
          </span>
        </a-tooltip>
        <a-button :loading="loading" @click="emit('refresh')">
          <template #icon><icon-refresh /></template>
          刷新
        </a-button>
        <a-button :loading="syncing" @click="emit('sync-all')">同步部署状态</a-button>
      </a-space>
    </template>

    <template #metrics>
      <DetailTabMetricChip label="总记录" :value="totalCount" highlight>
        <template #icon><icon-history /></template>
      </DetailTabMetricChip>
      <DetailTabMetricChip label="进行中" :value="runningCount">
        <template #icon><icon-loading /></template>
      </DetailTabMetricChip>
      <DetailTabMetricChip label="最近状态" :value="latestStatusLabel">
        <template #icon><icon-send /></template>
      </DetailTabMetricChip>
      <DetailTabStatusPanel label="最近制品">
        <a-tag v-if="latestDeploy" size="small" :color="deployStatusColor(latestDeploy.status)">
          {{ latestStatusLabel }}
        </a-tag>
        <span v-if="latestArtifact" class="dt-artifact is-mono" :title="latestArtifact">
          {{ latestArtifactShort }}
        </span>
        <span v-else class="is-muted">暂无记录</span>
      </DetailTabStatusPanel>
    </template>
  </DetailTabOverviewShell>
</template>

<script setup>
import { computed } from 'vue'
import {
  IconHistory,
  IconLoading,
  IconRefresh,
  IconSend,
} from '@arco-design/web-vue/es/icon'
import DetailTabMetricChip from '@/components/shared/DetailTabMetricChip.vue'
import DetailTabOverviewShell from '@/components/shared/DetailTabOverviewShell.vue'
import DetailTabStatusPanel from '@/components/shared/DetailTabStatusPanel.vue'
import {
  deployStatusColor,
  deployStatusLabel,
  deployArtifactText,
  isTerminalDeployStatus,
} from '@/utils/serviceDeploy'

const props = defineProps({
  deploys: { type: Array, default: () => [] },
  loading: { type: Boolean, default: false },
  syncing: { type: Boolean, default: false },
  subtitle: {
    type: String,
    default: '本单元的制品发布与推进历史；进行中部署可在此同步状态或推进',
  },
  showRemediationCta: { type: Boolean, default: false },
  canGoRemediation: { type: Boolean, default: false },
  remediationBlockReason: { type: String, default: '' },
  remediationCtaLabel: { type: String, default: '回上一版' },
})

const emit = defineEmits(['refresh', 'sync-all', 'go-remediation'])

const totalCount = computed(() => props.deploys.length)

const runningCount = computed(
  () => props.deploys.filter((item) => item?.status && !isTerminalDeployStatus(item.status)).length,
)

const latestDeploy = computed(() => {
  const list = props.deploys || []
  if (!list.length) return null
  return [...list].sort((a, b) => {
    const ta = new Date(a.create_at || 0).getTime()
    const tb = new Date(b.create_at || 0).getTime()
    return tb - ta
  })[0]
})

const latestStatusLabel = computed(() => {
  if (!latestDeploy.value) return '—'
  return deployStatusLabel(latestDeploy.value.status)
})

const latestArtifact = computed(() => deployArtifactText(latestDeploy.value) === '-' ? '' : deployArtifactText(latestDeploy.value))

const latestArtifactShort = computed(() => {
  const text = latestArtifact.value
  if (!text) return '—'
  return text.length > 28 ? `${text.slice(0, 28)}…` : text
})
</script>

<style scoped>
.dt-artifact {
  font-size: 12px;
  color: var(--color-text-2);
  word-break: break-all;
}

.dt-artifact.is-mono {
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
}

.disabled-btn-wrap {
  display: inline-flex;
}
</style>
