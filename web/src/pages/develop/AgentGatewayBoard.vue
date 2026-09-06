<template>
  <div class="list-hero-page page-container">
    <section class="detail-hero">
      <div class="detail-hero-main">
        <div class="detail-hero-title-row">
          <h1 class="detail-hero-title">Agent 接入看板</h1>
          <HelpTip :text="AGENT_TIPS.gateway" aria-label="什么是接入服务" />
          <a-tag color="arcoblue" size="medium">{{ board?.agent_count ?? 0 }} 个 Agent</a-tag>
          <a-tag size="medium">{{ board?.gateway_count ?? 0 }} 台接入服务</a-tag>
          <a-tag v-if="board?.self_node_id" size="medium">
            本机 {{ board.self_node_id }}
          </a-tag>
          <HelpTip
            v-if="board?.self_node_id"
            :text="AGENT_TIPS.selfProcess"
            aria-label="什么是本机"
          />
          <a-tag v-if="board?.draining_count" color="orangered" size="medium">
            排空 {{ board.draining_count }}
          </a-tag>
          <HelpTip
            v-if="board?.draining_count"
            :text="AGENT_TIPS.draining"
            aria-label="什么是排空"
          />
        </div>
        <p class="detail-hero-desc">
          按接入服务查看当前连上了哪些 Agent，方便发现某台挂得太满。这和资产中心里的业务网关不是一回事。
          <HelpTip :text="AGENT_TIPS.presence" aria-label="看板说明" />
        </p>
      </div>
      <div class="detail-hero-actions">
        <span class="hero-action-with-tip">
          <PermAction code="flow.agent:manage">
            <template #default="{ disabled }">
              <a-tooltip v-if="rebalanceBlockReason || disabled" :content="rebalanceBlockReason || '无权限'">
                <span>
                  <a-button
                    :disabled="disabled || Boolean(rebalanceBlockReason)"
                    :loading="rebalancing"
                    @click="handleRebalance"
                  >
                    再均衡
                  </a-button>
                </span>
              </a-tooltip>
              <a-button v-else :loading="rebalancing" @click="handleRebalance">再均衡</a-button>
            </template>
          </PermAction>
          <HelpTip :text="AGENT_TIPS.rebalance" aria-label="再均衡说明" />
        </span>
        <a-button type="primary" :loading="loading" @click="loadBoard">
          <template #icon><icon-refresh /></template>
          刷新
        </a-button>
      </div>
    </section>

    <div class="list-body">
      <div class="list-panel page-panel">
        <div class="list-toolbar">
          <a-input-search
            v-model="searchKey"
            placeholder="搜索 Agent 名称、ID 或环境"
            allow-clear
            aria-label="搜索 Agent 名称、ID 或环境"
            class="search-input"
          />
          <a-space :size="12">
            <a-button @click="searchKey = ''">
              <template #icon><icon-refresh /></template>
              重置
            </a-button>
          </a-space>
        </div>
        <p class="board-legend is-muted">
          占用 = 正在跑 / 最多能跑
          <HelpTip :text="AGENT_TIPS.agentOccupancy" />
          · 环境色标
          <HelpTip :text="AGENT_TIPS.envLabel" />
          · 本机接入
          <HelpTip :text="AGENT_TIPS.localHold" />
          · 排空中
          <HelpTip :text="AGENT_TIPS.drain" />
        </p>

        <a-spin :loading="loading" class="table-spin">
          <div v-if="visibleGateways.length" class="gw-board">
            <article
              v-for="gw in visibleGateways"
              :key="gw.node_id"
              class="gw-card"
              :class="{ 'is-self': gw.is_self, 'is-draining': gw.process_draining }"
              :aria-label="`Gateway ${gw.node_id}`"
            >
              <header class="gw-card-head">
                <div class="gw-card-identity">
                  <span class="gw-card-icon" aria-hidden="true">
                    <icon-desktop />
                  </span>
                  <div class="gw-card-titles">
                    <h2 class="gw-card-title">{{ gw.node_id }}</h2>
                    <p class="gw-card-sub">
                      <span class="gw-card-stat">{{ gw.agents?.length ?? 0 }} 个 Agent</span>
                      <span class="gw-card-stat">
                        占用 {{ gw.running ?? 0 }}
                        <HelpTip :text="AGENT_TIPS.boardOccupancy" />
                      </span>
                    </p>
                  </div>
                </div>
                <div class="gw-card-tags">
                  <a-tag v-if="gw.is_self" size="small" color="arcoblue">本机</a-tag>
                  <HelpTip v-if="gw.is_self" :text="AGENT_TIPS.selfProcess" />
                  <a-tag v-if="gw.process_draining" size="small" color="orangered">排空中</a-tag>
                  <HelpTip v-if="gw.process_draining" :text="AGENT_TIPS.draining" />
                </div>
              </header>

              <div class="gw-card-body">
                <div v-if="gw.agents?.length" class="gw-agents">
                  <router-link
                    v-for="agent in gw.agents"
                    :key="agent.agent_id"
                    class="gw-agent"
                    :to="{ name: 'AgentDetail', params: { id: agent.agent_id } }"
                  >
                    <div class="name-cell">
                      <span class="primary-link">{{ agent.name || agent.agent_id }}</span>
                      <a-tag v-if="showEnvTag(agent)" size="small" color="arcoblue">
                        {{ agent.env }}
                      </a-tag>
                    </div>
                    <div v-if="agent.name && agent.agent_id !== agent.name" class="muted-text">
                      {{ agent.agent_id }}
                    </div>
                    <div class="gw-agent-meta">
                      <span class="gw-occupancy" :title="AGENT_TIPS.agentOccupancy">
                        {{ occupancyText(agent) }}
                      </span>
                      <a-tag
                        v-if="agent.local_hold"
                        size="small"
                        color="green"
                        :title="AGENT_TIPS.localHold"
                      >
                        本机接入
                      </a-tag>
                      <a-tag
                        v-if="agent.draining"
                        size="small"
                        color="orangered"
                        :title="AGENT_TIPS.drain"
                      >
                        排空中
                      </a-tag>
                      <a-tag v-if="agent.enabled === false" size="small" color="gray">已停用</a-tag>
                      <span class="muted">{{ formatTime(agent.connected_at) }}</span>
                    </div>
                  </router-link>
                </div>
                <div v-else class="gw-card-empty">
                  <a-empty description="暂无在线 Agent" />
                </div>
              </div>
            </article>
          </div>

          <div v-else class="list-table-wrap">
            <a-table :columns="emptyColumns" :data="[]" :pagination="false">
              <template #empty>
                <a-empty description="暂无在线 Agent" />
              </template>
            </a-table>
          </div>
        </a-spin>
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed, onMounted, ref } from 'vue'
import { Message, Modal } from '@arco-design/web-vue'
import { IconDesktop, IconRefresh } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import PermAction from '@/components/PermAction.vue'
import HelpTip from '@/components/HelpTip.vue'
import { AGENT_TIPS } from '@/utils/agentTips'

const loading = ref(false)
const rebalancing = ref(false)
const searchKey = ref('')
const board = ref(null)

const emptyColumns = [
  { title: '名称', dataIndex: 'name' },
  { title: '占用', dataIndex: 'occupancy' },
  { title: '状态', dataIndex: 'flags' },
  { title: '接入时间', dataIndex: 'connected' },
]

const visibleGateways = computed(() => {
  const list = board.value?.gateways || []
  const key = searchKey.value.trim().toLowerCase()
  if (!key) return list
  return list
    .map((gw) => ({
      ...gw,
      agents: (gw.agents || []).filter((ag) => {
        const name = String(ag.name || '').toLowerCase()
        const id = String(ag.agent_id || '').toLowerCase()
        const env = String(ag.env || '').toLowerCase()
        return name.includes(key) || id.includes(key) || env.includes(key)
      }),
    }))
    .filter((gw) => gw.is_self || (gw.agents || []).length)
})

const rebalanceBlockReason = computed(() => {
  const list = (board.value?.gateways || []).filter((gw) => !gw.process_draining && (gw.agents || []).length)
  if (!list.length) return '当前没有可摊匀的接入服务'
  const fattest = [...list].sort((a, b) => (b.agents?.length || 0) - (a.agents?.length || 0))[0]
  const idle = (fattest?.agents || []).filter((ag) => !ag.draining && !(ag.running > 0))
  if (!idle.length) return '连得最多的那台上没有空闲 Agent'
  return ''
})

const showEnvTag = (agent) => {
  const env = String(agent?.env || '').trim()
  if (!env) return false
  return env !== String(agent?.name || '').trim()
}

const occupancyText = (record) => {
  const running = record?.running ?? 0
  const max = record?.max_running
  if (max === undefined || max === null || max === '') return `${running}`
  return `${running} / ${max}`
}

const formatTime = (time) => {
  if (!time) return '-'
  return new Date(time).toLocaleString('zh-CN')
}

const loadBoard = async () => {
  try {
    loading.value = true
    board.value = await API.flow.AgentGatewayBoard()
  } catch (err) {
    board.value = null
    Message.error(err?.message || '加载看板失败')
  } finally {
    loading.value = false
  }
}

const handleRebalance = async () => {
  if (rebalanceBlockReason.value) return
  rebalancing.value = true
  try {
    const preview = await API.flow.AgentGatewayRebalance({ dry_run: true })
    const selected = preview?.selected || []
    if (!selected.length) {
      const skipped = preview?.skipped || []
      const reasons = [...new Set(skipped.map((s) => s.reason).filter(Boolean))]
      const reasonText = reasons.length
        ? `（${reasons.join(' / ')}）`
        : ''
      Message.info(`没有可断开的空闲连接${reasonText}`)
      return
    }
    const names = selected.map((s) => s.name || s.agent_id).join('、')
    Modal.confirm({
      title: '再均衡连接',
      content: `将从 ${preview.source_node || '最满的那台'} 断开 ${selected.length} 个空闲 Agent（${names}）。它们会重新连上，系统不指定落到哪一台。`,
      okText: '确认断开',
      cancelText: '返回',
      onOk: async () => {
        const out = await API.flow.AgentGatewayRebalance({ dry_run: false })
        const n = out?.kicked?.length || 0
        if (n) {
          Message.success(`已断开 ${n} 个空闲连接`)
        } else {
          Message.warning('没有实际断开成功')
        }
        await loadBoard()
      },
    })
  } catch (err) {
    Message.error(err?.message || '再均衡失败')
  } finally {
    rebalancing.value = false
  }
}

onMounted(() => {
  loadBoard()
})
</script>

<style scoped>
.table-spin {
  display: block;
  width: 100%;
  min-height: 280px;
}

.hero-action-with-tip {
  display: inline-flex;
  align-items: center;
  gap: 2px;
}

.board-legend {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 2px 4px;
  margin: 0 0 12px;
  padding: 0 2px;
  font-size: 12px;
  line-height: 1.5;
}

.gw-board {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(360px, 1fr));
  gap: 16px;
}

.gw-card {
  min-width: 0;
  display: flex;
  flex-direction: column;
  background: #fff;
  border: 1px solid var(--color-border-2);
}

.gw-card-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  padding: 14px 16px;
  background: var(--color-fill-1);
  border-bottom: 1px solid var(--color-border-2);
}

.gw-card-identity {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  min-width: 0;
}

.gw-card-icon {
  display: flex;
  flex-shrink: 0;
  align-items: center;
  justify-content: center;
  width: 28px;
  height: 28px;
  margin-top: 1px;
  color: rgb(var(--primary-6));
  background: var(--color-fill-2);
  font-size: 16px;
}

.gw-card-titles {
  min-width: 0;
}

.gw-card-title {
  margin: 0;
  font-size: 15px;
  font-weight: 600;
  line-height: 1.35;
  color: var(--color-text-1);
  word-break: break-all;
  text-wrap: balance;
}

.gw-card-sub {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
  margin: 4px 0 0;
  font-size: 12px;
  color: var(--color-text-3);
}

.gw-card-stat {
  font-variant-numeric: tabular-nums;
}

.gw-card-tags {
  display: flex;
  flex-shrink: 0;
  flex-wrap: wrap;
  justify-content: flex-end;
  gap: 6px;
}

.gw-card-body {
  flex: 1;
  min-width: 0;
  padding: 12px;
  background: var(--brand-page-bg, #f7f8fa);
}

.gw-agents {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.gw-agent {
  display: block;
  min-width: 0;
  padding: 12px 14px;
  border: 1px solid var(--color-border-2);
  background: #fff;
  color: inherit;
  text-decoration: none;
}

.gw-agent:hover {
  border-color: rgb(var(--primary-6));
}

.gw-agent:focus-visible {
  outline: 2px solid rgb(var(--primary-6));
  outline-offset: 1px;
}

.gw-card-empty {
  display: flex;
  align-items: center;
  justify-content: center;
  min-height: 120px;
  background: #fff;
  border: 1px solid var(--color-border-2);
}

.name-cell {
  min-width: 0;
}

.muted-text {
  margin-top: 2px;
  font-size: 12px;
  color: var(--color-text-3);
  word-break: break-all;
}

.gw-agent-meta {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
  margin-top: 8px;
}

.gw-occupancy {
  font-variant-numeric: tabular-nums;
  font-size: 13px;
  font-weight: 600;
  color: var(--color-text-1);
}

.muted {
  color: var(--color-text-3);
  font-size: 12px;
}

@media (max-width: 768px) {
  .list-toolbar {
    flex-direction: column;
    align-items: stretch;
  }

  .gw-board {
    grid-template-columns: 1fr;
  }
}
</style>
