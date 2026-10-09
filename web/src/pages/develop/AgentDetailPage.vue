<template>
  <div class="detail-hero-page page-container">
    <a-spin :loading="loading" class="detail-spin">
      <template v-if="detail">
        <section class="detail-hero">
          <a-button type="text" class="detail-hero-back" @click="goBack">
            <template #icon><icon-left /></template>
          </a-button>
          <div class="detail-hero-main">
            <div class="detail-hero-title-row">
              <h1 class="detail-hero-title">{{ detail.name }}</h1>
              <HelpTip :text="AGENT_TIPS.agent" aria-label="什么是 Agent" />
              <a-tag :color="statusTagColor(detail.status)" size="medium">
                {{ statusBadge(detail.status).text }}
              </a-tag>
              <a-tag v-if="runtime?.session?.draining" color="orangered" size="medium">
                排空中
              </a-tag>
              <HelpTip
                v-if="runtime?.session?.draining"
                :text="AGENT_TIPS.draining"
                aria-label="什么是排空中"
              />
              <a-tag :color="detail.enabled ? 'green' : 'gray'" size="medium">
                {{ detail.enabled ? '已启用' : '已禁用' }}
              </a-tag>
              <a-tag v-if="detail.label?.env" color="arcoblue" size="medium">
                {{ detail.label.env }}
              </a-tag>
            </div>
            <p class="detail-hero-desc">
              {{ detail.description || '流水线与任务的执行器。是否在线、手头任务看「运行快照」；机器忙不忙看「运行指标」。' }}
            </p>
          </div>
          <div class="detail-hero-actions">
            <!-- 手动刷新：轮询是 5s 一跳，用户想立刻看结果（刚踢除/排空/重连后）时要有这个入口。
                 用独立的 refreshing 而不是页面级 loading —— 后者会把整页切成骨架屏。 -->
            <a-button :loading="refreshing" @click="handleRefresh">
              <template #icon><icon-refresh /></template>
              刷新
            </a-button>
            <span class="hero-action-with-tip">
              <PermAction code="flow.agent:manage">
                <template #default="{ disabled }">
                  <a-tooltip v-if="kickBlockReason || disabled" :content="kickBlockReason || '无权限'">
                    <span>
                      <a-button :disabled="disabled || Boolean(kickBlockReason)" :loading="kicking" @click="handleKick">
                        踢除连接
                      </a-button>
                    </span>
                  </a-tooltip>
                  <a-button v-else :loading="kicking" @click="handleKick">踢除连接</a-button>
                </template>
              </PermAction>
              <HelpTip :text="AGENT_TIPS.kick" aria-label="踢除连接说明" />
            </span>
            <span class="hero-action-with-tip">
              <PermAction code="flow.agent:manage">
                <template #default="{ disabled }">
                  <a-tooltip v-if="drainBlockReason || disabled" :content="drainBlockReason || '无权限'">
                    <span>
                      <a-button :disabled="disabled || Boolean(drainBlockReason)" :loading="draining" @click="handleDrain">
                        排空接单
                      </a-button>
                    </span>
                  </a-tooltip>
                  <a-button v-else :loading="draining" @click="handleDrain">排空接单</a-button>
                </template>
              </PermAction>
              <HelpTip :text="AGENT_TIPS.drain" aria-label="排空接单说明" />
            </span>
            <PermAction code="flow.agent:manage">
              <template #default="{ disabled }">
                <a-button type="primary" :disabled="disabled" @click="goEdit">
                  <template #icon><icon-edit /></template>
                  编辑
                </a-button>
              </template>
            </PermAction>
            <PermAction code="flow.agent:manage">
              <template #default="{ disabled }">
                <a-tooltip v-if="deleteBlockReason || disabled" :content="deleteBlockReason || '无权限'">
                  <span>
                    <a-button
                      status="danger"
                      :disabled="disabled || Boolean(deleteBlockReason)"
                      :loading="removing"
                      @click="handleDelete"
                    >
                      删除
                    </a-button>
                  </span>
                </a-tooltip>
                <a-button v-else status="danger" :loading="removing" @click="handleDelete">删除</a-button>
              </template>
            </PermAction>
          </div>
        </section>

        <div class="detail-body">
          <div class="detail-tabs-card page-panel">
            <a-tabs v-model:active-key="activeTab" type="line">
              <a-tab-pane key="basic" title="基础信息">
                <div class="detail-tab-panel">
                  <div class="detail-blocks">
                    <section class="detail-block">
                      <h3 class="detail-block-title">基本信息</h3>
                      <div class="detail-fields">
                        <div class="detail-field is-full">
                          <div class="detail-field-label">ID</div>
                          <div class="detail-field-value">{{ detail.id }}</div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">名称</div>
                          <div class="detail-field-value">{{ detail.name }}</div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">所属空间</div>
                          <div class="detail-field-value">
                            <code>{{ detail.namespace || 'default' }}</code>
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">
                            环境标签
                            <HelpTip :text="AGENT_TIPS.envLabel" />
                          </div>
                          <div class="detail-field-value" :class="{ 'is-muted': !detail.label?.env }">
                            {{ detail.label?.env || '-' }}
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">创建时间</div>
                          <div class="detail-field-value">{{ formatTime(detail.create_time) }}</div>
                        </div>
                        <div class="detail-field is-full">
                          <div class="detail-field-label">描述</div>
                          <div class="detail-field-value" :class="{ 'is-muted': !detail.description }">
                            {{ detail.description || '-' }}
                          </div>
                        </div>
                      </div>
                    </section>

                    <section class="detail-block">
                      <h3 class="detail-block-title">运行信息</h3>
                      <div class="detail-fields">
                        <div class="detail-field">
                          <div class="detail-field-label">状态</div>
                          <div class="detail-field-value">
                            <a-badge
                              :status="statusBadge(detail.status).status"
                              :text="statusBadge(detail.status).text"
                            />
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">启用状态</div>
                          <div class="detail-field-value">
                            <a-badge
                              :status="detail.enabled ? 'success' : 'default'"
                              :text="detail.enabled ? '已启用' : '已禁用'"
                            />
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">地址</div>
                          <div class="detail-field-value" :class="{ 'is-muted': !detail.address }">
                            {{ detail.address || '-' }}
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">主机名</div>
                          <div class="detail-field-value" :class="{ 'is-muted': !detail.host_name }">
                            {{ detail.host_name || '-' }}
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">
                            节点
                            <HelpTip :text="AGENT_TIPS.nodeName" />
                          </div>
                          <div class="detail-field-value" :class="{ 'is-muted': !detail.node_name }">
                            {{ detail.node_name || '-' }}
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">
                            最近心跳
                            <HelpTip :text="AGENT_TIPS.heartbeat" />
                          </div>
                          <div class="detail-field-value">
                            {{ formatTime(detail.latest_heartbeat_at) }}
                          </div>
                        </div>
                      </div>
                    </section>

                    <section class="detail-block">
                      <h3 class="detail-block-title">配置</h3>
                      <div class="detail-fields">
                        <div class="detail-field">
                          <div class="detail-field-label">
                            最大并发任务
                            <HelpTip :text="AGENT_TIPS.maxRunning" />
                          </div>
                          <div class="detail-field-value">
                            {{ detail.max_running_tasks ?? '-' }}
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">
                            特性
                            <HelpTip :text="AGENT_TIPS.feature" />
                          </div>
                          <div class="detail-field-value">
                            <a-space v-if="(detail.feature || []).length" wrap>
                              <a-tag v-for="item in detail.feature" :key="item" size="small">
                                {{ item }}
                              </a-tag>
                            </a-space>
                            <span v-else class="is-muted">-</span>
                          </div>
                        </div>
                        <div class="detail-field is-full">
                          <div class="detail-field-label">
                            应用层加密
                            <HelpTip :text="AGENT_TIPS.encryption" />
                          </div>
                          <div class="detail-field-value">
                            <template v-if="detail.metadata?.enc_api_key_id">
                              已绑定 API Key
                              <code>{{ detail.metadata.enc_api_key_id }}</code>
                              <a-tag
                                v-if="detail.metadata.enc_ready === 'true'"
                                size="small"
                                color="green"
                                style="margin-left: 8px"
                              >
                                加密就绪
                              </a-tag>
                              <a-tag
                                v-else
                                size="small"
                                color="orangered"
                                style="margin-left: 8px"
                              >
                                未上报就绪
                              </a-tag>
                              <a-tag
                                v-if="detail.metadata.enc_kid || detail.metadata.enc_reported_kid"
                                size="small"
                                style="margin-left: 8px"
                              >
                                kid {{ detail.metadata.enc_kid || detail.metadata.enc_reported_kid }}
                              </a-tag>
                              <p class="is-muted" style="margin: 6px 0 0; font-size: 12px">
                                需在 Agent 侧配好解密密钥并重新连上，显示「加密就绪」后，才能安全下发敏感参数。
                              </p>
                            </template>
                            <span v-else class="is-muted">未绑定（明文下发，兼容旧行为）</span>
                          </div>
                        </div>
                      </div>
                    </section>
                  </div>
                </div>
              </a-tab-pane>
              <a-tab-pane key="runtime" title="运行快照">
                <div class="detail-tab-panel">
                  <div class="detail-blocks">
                    <section class="detail-block">
                      <h3 class="detail-block-title">
                        连接与接入
                        <HelpTip :text="AGENT_TIPS.presence" />
                      </h3>
                      <div class="detail-fields">
                        <div class="detail-field">
                          <div class="detail-field-label">在线</div>
                          <div class="detail-field-value">{{ runtime?.online ? '是' : '否' }}</div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">
                            本机接入
                            <HelpTip :text="AGENT_TIPS.localHold" />
                          </div>
                          <div class="detail-field-value">{{ runtime?.local_hold ? '是' : '否' }}</div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">
                            接入服务
                            <HelpTip :text="AGENT_TIPS.gatewayNode" />
                          </div>
                          <div class="detail-field-value">
                            <div v-if="runtime?.session?.node_id" class="name-cell">
                              <router-link class="primary-link" :to="{ name: 'AgentGatewayBoard' }">
                                {{ runtime.session.node_id }}
                              </router-link>
                            </div>
                            <span v-else class="is-muted">-</span>
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">
                            连接版本
                            <HelpTip :text="AGENT_TIPS.epoch" />
                          </div>
                          <div class="detail-field-value">{{ runtime?.session?.epoch ?? '-' }}</div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">
                            最大并发
                            <HelpTip :text="AGENT_TIPS.maxRunning" />
                          </div>
                          <div class="detail-field-value">{{ runtime?.session?.max_running ?? '-' }}</div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">
                            当前占用
                            <HelpTip :text="AGENT_TIPS.redisOccupancy" />
                          </div>
                          <div class="detail-field-value">{{ runtime?.running ?? '-' }}</div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">
                            执行中任务
                            <HelpTip :text="AGENT_TIPS.occupyingTasks" />
                          </div>
                          <div class="detail-field-value">{{ runtime?.occupying ?? 0 }}</div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">
                            排空接单
                            <HelpTip :text="AGENT_TIPS.drain" />
                          </div>
                          <div class="detail-field-value">{{ runtime?.session?.draining ? '是' : '否' }}</div>
                        </div>
                      </div>
                    </section>
                    <section class="detail-block">
                      <h3 class="detail-block-title">
                        执行中的任务
                        <HelpTip :text="AGENT_TIPS.occupyingTasks" />
                      </h3>
                      <div v-if="(runtime?.occupying_tasks || []).length" class="param-stack">
                        <div
                          v-for="item in runtime.occupying_tasks"
                          :key="item.id"
                          class="param-item"
                        >
                          <a
                            class="primary-link param-name"
                            href="javascript:;"
                            :title="`查看任务 ${item.id}`"
                            @click.prevent="goTask(item.id)"
                          >{{ item.id }}</a>
                          <div class="param-value">{{ item.status }} {{ item.name || '' }}</div>
                        </div>
                      </div>
                      <div v-else class="is-muted">当前没有执行中的任务</div>
                      <div class="form-actions" style="margin-top: 12px">
                        <span class="hero-action-with-tip">
                          <PermAction code="flow.agent:manage">
                            <template #default="{ disabled }">
                              <a-button :disabled="disabled" :loading="repairing" @click="handleRepair">
                                重新核对占用
                              </a-button>
                            </template>
                          </PermAction>
                          <HelpTip :text="AGENT_TIPS.repairSlot" aria-label="重新核对占用说明" />
                        </span>
                      </div>
                    </section>
                  </div>
                </div>
              </a-tab-pane>
              <a-tab-pane key="metrics" title="运行指标">
                <div class="detail-tab-panel">
                  <AgentMetricsPanel
                    :latest="latestMetric"
                    :history="metricHistory"
                    :occupying-running="runtime?.running"
                    :loading="metricsLoading"
                    :range-hours="metricRangeHours"
                    @refresh="reloadMetrics"
                    @range-change="onMetricRangeChange"
                  />
                </div>
              </a-tab-pane>
              <a-tab-pane key="events" title="事件记录">
                <div class="detail-tab-panel">
                  <a-alert type="info" show-icon style="margin-bottom: 12px">
                    {{ AGENT_TIPS.events }}
                  </a-alert>
                  <OperationLogPanel
                    ref="eventsPanelRef"
                    :agent-id="String(route.params.id || '')"
                    resource-kind="agent"
                    show-overview-header
                    overview-title="上线 / 离线事件"
                    overview-subtitle="只看这台 Agent；展开一行可看连在哪台接入服务、连接版本"
                  />
                </div>
              </a-tab-pane>
            </a-tabs>
          </div>
        </div>
      </template>

      <a-empty v-else-if="!loading" description="Agent 不存在或已删除" />
    </a-spin>
  </div>
</template>

<script setup>
import { computed, ref, onMounted, onUnmounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Message, Modal } from '@arco-design/web-vue'
import { IconLeft, IconEdit, IconRefresh } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import PermAction from '@/components/PermAction.vue'
import HelpTip from '@/components/HelpTip.vue'
import OperationLogPanel from '@/components/OperationLogPanel.vue'
import AgentMetricsPanel from '@/components/AgentMetricsPanel.vue'
import { useFootprintBack } from '@/composables/useFootprintBack'
import { useTabAnchor } from '@/composables/useTabAnchor'
import {
  agentStatusBadgeStatus,
  agentStatusLabel,
  agentStatusTagColor,
  ensureAgentCatalog,
} from '@/utils/agent'
import { AGENT_TIPS } from '@/utils/agentTips'

const route = useRoute()
const router = useRouter()
const { goBack } = useFootprintBack({ name: 'AgentList' })
const loading = ref(false)
const detail = ref(null)
const runtime = ref(null)
const kicking = ref(false)
const draining = ref(false)
const repairing = ref(false)
const removing = ref(false)
const refreshing = ref(false)
const eventsPanelRef = ref(null)
const metricsLoading = ref(false)
const metricHistory = ref([])
/** 趋势窗口小时；库默认保留约 24h */
const metricRangeHours = ref(6)
const { activeTab } = useTabAnchor(['basic', 'runtime', 'metrics', 'events'])

const POLL_MS = 5000
let pollTimer = null

const latestMetric = computed(() => runtime.value?.metric || metricHistory.value[0] || null)

const statusBadge = (status) => {
  const key = typeof status === 'string' ? status : 'OFFLINE'
  return {
    status: agentStatusBadgeStatus(key),
    text: agentStatusLabel(key),
    color: agentStatusTagColor(key),
  }
}

const statusTagColor = (status) => statusBadge(status).color

const isOnline = computed(() => String(detail.value?.status || '').toUpperCase() === 'ONLINE')

const kickBlockReason = computed(() => {
  if (!detail.value) return 'Agent 未加载'
  if (!isOnline.value) return 'Agent 已离线'
  if (kicking.value) return '正在踢除连接…'
  return ''
})

const drainBlockReason = computed(() => {
  if (!detail.value) return 'Agent 未加载'
  if (!isOnline.value) return 'Agent 已离线'
  if (draining.value) return '正在排空接单…'
  return ''
})

const deleteBlockReason = computed(() => {
  if (!detail.value) return 'Agent 未加载'
  if (removing.value) return '正在删除…'
  return ''
})

const formatTime = (time) => {
  if (!time) return '-'
  return new Date(time).toLocaleString('zh-CN')
}

const goEdit = () => {
  router.push({ name: 'AgentEdit', params: { id: route.params.id } })
}

const goTask = (id) => {
  if (!id) return
  router.push({ name: 'TaskDetail', params: { id } })
}

const loadRuntime = async () => {
  try {
    runtime.value = await API.flow.AgentRuntime(route.params.id)
  } catch {
    runtime.value = null
  }
}

const loadMetrics = async () => {
  try {
    metricsLoading.value = true
    const hours = metricRangeHours.value || 6
    const resp = await API.flow.AgentMetrics(route.params.id, {
      page_number: 1,
      page_size: Math.min(hours * 60 + 60, 2000),
      hours,
    })
    metricHistory.value = resp?.items || []
  } catch {
    metricHistory.value = []
  } finally {
    metricsLoading.value = false
  }
}

const onMetricRangeChange = async (hours) => {
  metricRangeHours.value = hours
  await loadMetrics()
}

const reloadMetrics = async () => {
  await loadRuntime()
  await loadMetrics()
}

const loadDetail = async ({ quiet = false, keepOnError = false } = {}) => {
  try {
    if (!quiet) loading.value = true
    detail.value = await API.flow.AgentDetail(route.params.id)
    await loadRuntime()
    if (!quiet || activeTab.value === 'metrics') {
      await loadMetrics()
    }
  } catch (err) {
    if (!quiet) {
      // 已经有数据时（手动刷新 / 一次抖动）**不能**把页面清空成"Agent 不存在或已删除" ✗
      // —— 那会把"刷新失败"误报成"被删了"，比不刷新更糟。只有一开始就取不到才按不存在处理。
      if (keepOnError && detail.value) {
        Message.error(err?.message || '刷新失败')
      } else {
        detail.value = null
        runtime.value = null
        metricHistory.value = []
      }
    }
  } finally {
    if (!quiet) loading.value = false
  }
}

/** 手动刷新：详情 + 运行快照；在「事件记录」Tab 时把事件列表一起刷。
 * 指标不必在这里再拉一次 —— `loadDetail()`（非 quiet）本来就会刷指标，重复调用只是白跑一趟。 */
const handleRefresh = async () => {
  if (refreshing.value) return
  refreshing.value = true
  try {
    await loadDetail({ keepOnError: true })
    if (activeTab.value === 'events') {
      eventsPanelRef.value?.reload?.()
    }
  } finally {
    refreshing.value = false
  }
}

const tickObserve = async () => {
  if (!detail.value) return
  await loadDetail({ quiet: true })
  if (activeTab.value === 'events') {
    eventsPanelRef.value?.reload?.()
  }
  if (activeTab.value === 'metrics') {
    await loadMetrics()
  }
}

const handleKick = () => {
  if (kickBlockReason.value) return
  Modal.confirm({
    title: '踢除连接',
    content: '将立刻断开这台 Agent 的当前连接。它还可以再连回来，连上后可能挂到另一台接入服务。',
    okText: '确认踢除',
    cancelText: '返回',
    okButtonProps: { status: 'danger' },
    onOk: async () => {
      kicking.value = true
      try {
        await API.flow.AgentKick(route.params.id)
        Message.success('已踢除连接')
        await loadDetail()
        eventsPanelRef.value?.reload?.()
      } catch (err) {
        Message.error(err?.message || '踢除连接失败')
        throw err
      } finally {
        kicking.value = false
      }
    },
  })
}

const handleDrain = () => {
  if (drainBlockReason.value) return
  Modal.confirm({
    title: '排空接单',
    content: '之后不再给这台 Agent 派新任务；等手头任务做完再断开。适合升级或暂时摘机。',
    okText: '确认排空',
    cancelText: '返回',
    onOk: async () => {
      draining.value = true
      try {
        await API.flow.AgentDrain(route.params.id, { on: true })
        Message.success('已开始排空接单')
        await loadDetail()
      } catch (err) {
        Message.error(err?.message || '排空接单失败')
        throw err
      } finally {
        draining.value = false
      }
    },
  })
}

const handleRepair = async () => {
  repairing.value = true
  try {
    const out = await API.flow.AgentRepairOccupancy(route.params.id)
    Message.success(`占用已核对 ${out?.before ?? '-'} → ${out?.after ?? '-'}`)
    await loadRuntime()
  } catch (err) {
    Message.error(err?.message || '核对失败')
  } finally {
    repairing.value = false
  }
}

const handleDelete = () => {
  if (deleteBlockReason.value) return
  Modal.warning({
    title: '确认删除',
    content: `将断开「${detail.value?.name}」的连接，并清掉它名下正在占用的任务名额；档案删除后不可恢复。`,
    hideCancel: false,
    okText: '确认删除',
    cancelText: '返回',
    okButtonProps: { status: 'danger' },
    onOk: async () => {
      removing.value = true
      try {
        await API.flow.DeleteAgent(route.params.id)
        Message.success('Agent 已删除')
        goBack()
      } catch (err) {
        Message.error(err?.message || '删除失败')
        throw err
      } finally {
        removing.value = false
      }
    },
  })
}

watch(
  () => route.params.id,
  () => {
    loadDetail()
  },
)

watch(activeTab, (tab) => {
  if (tab === 'metrics') loadMetrics()
})

onMounted(async () => {
  await ensureAgentCatalog()
  await loadDetail()
  pollTimer = window.setInterval(tickObserve, POLL_MS)
})

onUnmounted(() => {
  if (pollTimer) {
    window.clearInterval(pollTimer)
    pollTimer = null
  }
})
</script>

<style scoped>
.detail-spin {
  display: block;
  width: 100%;
  min-height: 320px;
}

.param-stack {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.param-item {
  padding: 12px 14px;
  background: var(--color-fill-1);
}

.param-name {
  font-size: 13px;
  font-weight: 600;
  background: transparent;
  padding: 0;
}

.param-value {
  margin-top: 6px;
  color: var(--color-text-2);
}

.primary-link {
  color: rgb(var(--primary-6));
  word-break: break-all;
}

.primary-link:hover {
  color: rgb(var(--primary-5));
}

a.param-name {
  display: inline-block;
  cursor: pointer;
  text-decoration: none;
}

a.param-name:hover {
  text-decoration: underline;
}

.mono {
  font-variant-numeric: tabular-nums;
  font-family: var(--font-mono, ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace);
}

.hero-action-with-tip {
  display: inline-flex;
  align-items: center;
  gap: 2px;
}

.detail-field-label,
.detail-block-title {
  display: inline-flex;
  align-items: center;
  flex-wrap: wrap;
}

@media (max-width: 768px) {
  :deep(.detail-fields) {
    grid-template-columns: 1fr;
  }
}
</style>
