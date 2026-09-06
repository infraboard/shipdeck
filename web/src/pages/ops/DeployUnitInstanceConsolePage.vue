<template>
  <div class="detail-hero-page page-container">
    <a-spin :loading="loading" class="detail-spin">
      <template v-if="instance">
        <section class="detail-hero">
          <a-button type="text" class="detail-hero-back" @click="goBack">
            <template #icon><icon-left /></template>
          </a-button>
          <div class="detail-hero-main">
            <div class="detail-hero-title-row">
              <h1 class="detail-hero-title">{{ pageTitle }}</h1>
              <a-tag size="medium" :color="instanceStatusColor(instance.status)">
                {{ instanceStatusLabel(instance.status) }}
              </a-tag>
              <a-tag size="small" :color="instance.ready ? 'green' : 'orangered'">
                {{ instance.ready ? 'Ready' : 'NotReady' }}
              </a-tag>
              <a-tag size="small" :color="connStatusColor">{{ connStatusLabel }}</a-tag>
            </div>
            <p class="detail-hero-desc">
              <span class="is-muted">实例</span>
              <code class="console-meta-code">{{ instance.instance_key }}</code>
              <span v-if="unit" class="console-meta-sep">·</span>
              <span v-if="unit" class="is-muted">{{ unit.name }}</span>
              <span v-if="instance.location?.node_name" class="console-meta-sep">·</span>
              <span v-if="instance.location?.node_name" class="is-muted">
                节点 {{ instance.location.node_name }}
              </span>
            </p>
          </div>
          <div class="detail-hero-actions">
            <a-button v-if="!isShellMode" @click="goShell">
              <template #icon><icon-code /></template>
              打开终端
            </a-button>
            <a-button v-else @click="goLogs">
              <template #icon><icon-file /></template>
              查看日志
            </a-button>
            <a-button
              :disabled="!canReconnect || isConnecting"
              :loading="isConnecting"
              @click="reconnect"
            >
              <template #icon><icon-refresh /></template>
              重新连接
            </a-button>
            <a-tooltip :content="disconnectReason" :disabled="canDisconnect">
              <a-button status="warning" :disabled="!canDisconnect" @click="disconnect">
                断开连接
              </a-button>
            </a-tooltip>
          </div>
        </section>

        <div class="detail-body">
          <section class="console-status-bar detail-block">
            <div class="console-status-main">
              <span class="console-status-label">连接状态</span>
              <a-badge :status="connBadgeStatus" :text="connStatusLabel" />
              <span v-if="connError" class="console-status-error">{{ connError }}</span>
              <span v-else-if="connectedAtText" class="console-status-meta is-muted">
                已连接于 {{ connectedAtText }}
              </span>
              <span v-else-if="isShellMode" class="console-status-meta is-muted">
                交互式 Shell；断开后可重新连接
              </span>
              <span v-else class="console-status-meta is-muted">
                实时日志流（tail 300 + follow）
              </span>
            </div>
            <a-space>
              <a-button
                size="small"
                :disabled="!canReconnect || isConnecting"
                :loading="isConnecting"
                @click="reconnect"
              >
                重新连接
              </a-button>
              <a-button size="small" :disabled="!canDisconnect" @click="disconnect">
                断开
              </a-button>
            </a-space>
          </section>

          <section class="console-terminal-card detail-block">
            <div ref="containerRef" class="console-terminal" />
          </section>
        </div>
      </template>
      <a-empty v-else-if="!loading" description="实例不存在或无权访问">
        <a-button type="primary" @click="goBack">返回部署单元</a-button>
      </a-empty>
    </a-spin>
  </div>
</template>

<script setup>
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { IconCode, IconFile, IconLeft, IconRefresh } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import { useFootprintBack } from '@/composables/useFootprintBack'
import { useInstanceOpsWebTerminal } from '@/composables/useInstanceOpsWebTerminal'
import {
  ensureInstanceOpsCatalog,
  instanceStatusColor,
  instanceStatusLabel,
} from '@/utils/instanceOps'

const props = defineProps({
  /** shell | logs */
  mode: { type: String, default: 'logs' },
})

const route = useRoute()
const router = useRouter()

const unitId = computed(() => String(route.params.id || ''))
const instanceId = computed(() => String(route.params.instanceId || ''))
const isShellMode = computed(() => props.mode === 'shell')

const { goBack } = useFootprintBack({
  name: 'DeployUnitDetail',
  params: { id: route.params.id },
  query: { tab: 'instances' },
})

const loading = ref(false)
const unit = ref(null)
const instance = ref(null)

const {
  containerRef,
  status: connStatus,
  statusLabel: connStatusLabel,
  statusColor: connStatusColor,
  errorMessage: connError,
  connectedAt,
  isConnecting,
  canDisconnect,
  canReconnect,
  connect,
  disconnect,
  reconnect,
} = useInstanceOpsWebTerminal({
  instanceId,
  mode: computed(() => props.mode),
})

const pageTitle = computed(() => (isShellMode.value ? '实例终端' : '实例日志'))

const connBadgeStatus = computed(() => {
  const map = {
    idle: 'normal',
    connecting: 'processing',
    connected: 'success',
    disconnected: 'normal',
    error: 'error',
  }
  return map[connStatus.value] || 'normal'
})

const connectedAtText = computed(() => {
  if (!connectedAt.value) return ''
  return connectedAt.value.toLocaleString()
})

const disconnectReason = computed(() => {
  if (canDisconnect.value) return ''
  if (isConnecting.value) return '正在连接，请稍候'
  return '当前未连接，无法断开'
})

const loadContext = async () => {
  if (!unitId.value || !instanceId.value) return
  loading.value = true
  try {
    await ensureInstanceOpsCatalog()
    const [unitResp, listResp] = await Promise.all([
      API.mdeploy.DeployUnitDetail(unitId.value),
      API.mdeploy.ServiceInstanceList({
        deploy_unit_id: unitId.value,
        page: 1,
        page_size: 500,
      }),
    ])
    unit.value = unitResp
    const items = listResp?.items || []
    instance.value = items.find((item) => String(item.id) === instanceId.value) || null
  } finally {
    loading.value = false
  }
}

const goShell = () => {
  router.push({
    name: 'DeployUnitInstanceShell',
    params: { id: unitId.value, instanceId: instanceId.value },
  })
}

const goLogs = () => {
  router.push({
    name: 'DeployUnitInstanceLogs',
    params: { id: unitId.value, instanceId: instanceId.value },
  })
}

onMounted(async () => {
  await loadContext()
  if (instance.value) {
    await connect()
  }
})

watch(
  () => props.mode,
  async (mode, prev) => {
    if (prev == null || mode === prev) return
    await reconnect()
  },
)
</script>

<style scoped>
.detail-spin {
  display: block;
  width: 100%;
}

.console-meta-code {
  margin: 0 4px;
  font-size: 13px;
}

.console-meta-sep {
  margin: 0 6px;
  color: var(--color-text-3);
}

.console-status-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  padding: 14px 20px;
}

.console-status-main {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 10px;
  min-width: 0;
}

.console-status-label {
  font-size: 13px;
  font-weight: 500;
  color: var(--color-text-2);
}

.console-status-error {
  color: rgb(var(--red-6));
  font-size: 13px;
}

.console-status-meta {
  font-size: 13px;
}

.console-terminal-card {
  padding: 0;
  overflow: hidden;
}

.console-terminal {
  width: 100%;
  height: min(72vh, 760px);
  min-height: 420px;
  padding: 12px 14px;
  box-sizing: border-box;
  background: #0f172a;
}

.console-terminal :deep(.xterm) {
  height: 100%;
}

.console-terminal :deep(.xterm-viewport) {
  overflow-y: auto !important;
}
</style>
