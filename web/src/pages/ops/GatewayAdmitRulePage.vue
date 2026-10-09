<template>
  <div class="detail-hero-page page-container">
    <a-spin :loading="loading" class="detail-spin">
      <template v-if="rule">
        <section class="detail-hero">
          <a-button type="text" class="detail-hero-back" aria-label="返回" @click="goBack">
            <template #icon><icon-left /></template>
          </a-button>
          <div class="detail-hero-main">
            <div class="detail-hero-title-row">
              <h1 class="detail-hero-title">{{ rule.key || '灰度白名单' }}</h1>
              <a-tag size="medium" :color="gatewayAdmitStatusColor(rule.status)">
                {{ gatewayAdmitStatusLabel(rule.status) }}
              </a-tag>
              <a-tag size="medium">{{ gatewayAdmitSourceLabel(rule.source) }}</a-tag>
            </div>
            <p class="detail-hero-desc">{{ heroDesc }}</p>
          </div>
          <div class="detail-hero-actions">
            <a-button :loading="loading" @click="load">刷新</a-button>
            <a-button type="outline" @click="goGateway">打开网关</a-button>
            <a-button type="outline" @click="goSource">
              {{ rule.source === 'program' ? '打开全链路' : '打开发布会话' }}
            </a-button>
            <PermAction
              code="mdeploy.gateway:manage"
              :disabled="!!syncBlockReason"
              :block-reason="syncBlockReason"
            >
              <template #default="{ disabled }">
                <a-button type="primary" :disabled="disabled" :loading="syncingAction" @click="syncRule">
                  同步这条规则
                </a-button>
              </template>
            </PermAction>
          </div>
        </section>

        <a-alert
          v-if="syncState.kind === 'failed'"
          type="error"
          show-icon
          class="page-panel rule-alert"
        >
          <template #title>{{ syncState.title }}</template>
          <p class="rule-alert-detail">{{ syncState.detail }}</p>
          <p v-if="syncState.next" class="rule-alert-next">{{ syncState.next }}</p>
          <router-link class="primary-link" :to="gatewayAdmitRoute">打开网关灰度白名单</router-link>
        </a-alert>
        <a-alert
          v-else-if="syncState.kind === 'syncing'"
          type="warning"
          show-icon
          class="page-panel rule-alert"
        >
          <template #title>{{ syncState.title }}</template>
          <p class="rule-alert-detail">{{ syncState.detail }}</p>
        </a-alert>

        <div class="detail-body">
          <div class="detail-blocks">
            <section class="detail-block">
              <h3 class="detail-block-title">这条规则</h3>
              <div class="detail-fields">
                <div class="detail-field">
                  <div class="detail-field-label">网关</div>
                  <div class="detail-field-value">
                    <router-link class="primary-link" :to="gatewayAdmitRoute">打开网关灰度白名单</router-link>
                  </div>
                </div>
                <div class="detail-field">
                  <div class="detail-field-label">路由</div>
                  <div class="detail-field-value">{{ rule.route_id || '-' }}</div>
                </div>
                <div class="detail-field">
                  <div class="detail-field-label">识别字段</div>
                  <div class="detail-field-value">{{ rule.key || '-' }}</div>
                </div>
                <div class="detail-field">
                  <div class="detail-field-label">优先级</div>
                  <div class="detail-field-value">{{ priorityText }}</div>
                </div>
                <div class="detail-field">
                  <div class="detail-field-label">识别方式</div>
                  <div class="detail-field-value">{{ gatewayAdmitModeLabel(rule.mode) }}</div>
                </div>
                <div class="detail-field is-full">
                  <div class="detail-field-label">灰度用户</div>
                  <div class="detail-field-value">{{ valueText }}</div>
                </div>
                <div class="detail-field is-full">
                  <div class="detail-field-label">命中后的灰度标记</div>
                  <div class="detail-field-value"><code>{{ rule.release_tag || '-' }}</code></div>
                </div>
              </div>
            </section>

            <section class="detail-block">
              <h3 class="detail-block-title">同步</h3>
              <div class="detail-fields">
                <div class="detail-field">
                  <div class="detail-field-label">期望</div>
                  <div class="detail-field-value">{{ gatewayAdmitDesiredLabel(rule.desired) }}</div>
                </div>
                <div class="detail-field">
                  <div class="detail-field-label">同步次数</div>
                  <div class="detail-field-value tabular-nums">{{ generation }}</div>
                </div>
                <div class="detail-field is-full">
                  <div class="detail-field-label">内容校验</div>
                  <div class="detail-field-value"><code>{{ rule.hash || '-' }}</code></div>
                </div>
                <div class="detail-field">
                  <div class="detail-field-label">确认删除时间</div>
                  <div class="detail-field-value">{{ deletedAtText }}</div>
                </div>
                <div v-if="syncState.kind === 'syncing'" class="detail-field is-full">
                  <div class="detail-field-label">同步</div>
                  <div class="detail-field-value">正在同步，确认前不会生效</div>
                </div>
                <div v-if="missing.length && syncState.kind !== 'failed'" class="detail-field is-full">
                  <div class="detail-field-label">还没确认的节点</div>
                  <div class="detail-field-value">{{ missing.join('、') }}</div>
                </div>
              </div>
              <p class="rule-note">
                改这次的值，回到发布会话或全链路。同步会再下发本网关当前名单；整网关由后台定时兜底。
              </p>
            </section>
          </div>
        </div>
      </template>
      <a-empty v-else-if="!loading" :description="errorText || '没有这条规则'" />
    </a-spin>
  </div>
</template>

<script setup>
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Message } from '@arco-design/web-vue'
import { IconLeft } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import PermAction from '@/components/PermAction.vue'
import { useFootprintBack } from '@/composables/useFootprintBack'
import {
  admitRuleSyncState,
  ensureGatewayCatalog,
  gatewayAdmitDesiredLabel,
  gatewayAdmitModeLabel,
  gatewayAdmitSourceLabel,
  gatewayAdmitStatusColor,
  gatewayAdmitStatusLabel,
  explainAdmitSyncError,
} from '@/utils/gateway'

const route = useRoute()
const router = useRouter()
const gatewayId = computed(() => String(route.params.id || ''))
const ruleId = computed(() => String(route.params.ruleId || ''))
const { goBack } = useFootprintBack({
  name: 'GatewayDetail',
  params: { id: route.params.id },
  query: { tab: 'admit' },
})

const loading = ref(false)
const syncingAction = ref(false)
const rule = ref(null)
const generation = ref(0)
const syncing = ref(false)
const lastError = ref('')
const missing = ref([])
const errorText = ref('')

const syncState = computed(() => admitRuleSyncState({
  status: rule.value?.status,
  syncing: syncing.value,
  lastError: lastError.value,
  missing: missing.value,
}))

const heroDesc = computed(() => {
  const routeId = rule.value?.route_id || '未记录路由'
  if (syncState.value.kind === 'failed') {
    return `${routeId}。名单还没生效，原因见下方，不用一直等。`
  }
  return `${routeId}。命中后带上这次的灰度标记。要改放哪些人，回到发布会话或全链路。`
})

const priorityText = computed(() => {
  if (rule.value?.source === 'program' || Number(rule.value?.priority) >= 2) return '全链路优先'
  return '单会话'
})

const valueText = computed(() => {
  const values = rule.value?.values || []
  return values.length ? values.join('、') : '-'
})

const deletedAtText = computed(() => {
  const raw = rule.value?.deleted_at
  if (!raw) return '-'
  const date = new Date(raw)
  if (Number.isNaN(date.getTime())) return String(raw)
  return date.toLocaleString()
})

const gatewayAdmitRoute = computed(() => ({
  name: 'GatewayDetail',
  params: { id: gatewayId.value },
  query: { tab: 'admit' },
}))

function goGateway() {
  if (!gatewayId.value) return
  router.push(gatewayAdmitRoute.value)
}

function goSource() {
  if (!rule.value?.source_id) return
  if (rule.value.source === 'program') {
    router.push({ name: 'ReleaseProgramDetail', params: { id: rule.value.source_id } })
    return
  }
  router.push({ name: 'ReleaseSessionDetail', params: { id: rule.value.source_id } })
}

const syncBlockReason = computed(() => {
  if (!rule.value) return '还没有这条规则'
  if (syncState.value.kind === 'syncing') return '同步进行中'
  if (rule.value.status === 'deleted') return '已经删除，不用再同步'
  if (rule.value.status === 'effective') return '已经生效，不用再同步'
  return ''
})

const syncRule = async () => {
  if (syncBlockReason.value) return
  syncingAction.value = true
  try {
    const result = await API.mdeploy.SyncGatewayAdmitRule(gatewayId.value, ruleId.value)
    if (result?.last_error) {
      Message.error(explainAdmitSyncError(result.last_error))
    } else if (result?.message === '同步进行中') {
      Message.info('正在同步，这一轮还没结束')
    } else {
      Message.success('已开始同步这条规则。网关确认前不会生效。')
    }
    await load()
  } catch (err) {
    Message.error(err?.message || '同步失败')
  } finally {
    syncingAction.value = false
  }
}

const load = async () => {
  loading.value = true
  errorText.value = ''
  try {
    const view = await API.mdeploy.GatewayAdmitRule(gatewayId.value, ruleId.value)
    rule.value = view?.rule || null
    generation.value = view?.generation || 0
    syncing.value = !!view?.syncing
    lastError.value = view?.last_error || ''
    missing.value = view?.missing || []
    if (!rule.value) errorText.value = '没有这条规则'
  } catch (err) {
    rule.value = null
    errorText.value = err?.message || '加载规则失败'
    Message.error(errorText.value)
  } finally {
    loading.value = false
  }
}

onMounted(async () => {
  await ensureGatewayCatalog()
  await load()
})

watch([gatewayId, ruleId], () => {
  load()
})
</script>

<style scoped>
.detail-spin {
  display: block;
  width: 100%;
}

.tabular-nums {
  font-variant-numeric: tabular-nums;
}

.rule-alert {
  margin: 0 0 12px;
}

.rule-alert-detail,
.rule-alert-next {
  margin: 0;
  line-height: 1.5;
}

.rule-alert-next {
  margin-top: 6px;
}

.rule-alert .primary-link {
  display: inline-block;
  margin-top: 8px;
}

.rule-note {
  margin: 12px 0 0;
  color: var(--color-text-3);
  font-size: 13px;
  line-height: 1.5;
}
</style>
