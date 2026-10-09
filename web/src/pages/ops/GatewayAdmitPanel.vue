<template>
  <div class="detail-tab-panel">
    <DetailTabOverviewShell
      title="灰度白名单"
      subtitle="决定哪些请求能进这次灰度。上面选择怎么识别用户，下面是已经写上的名单。具体放哪些人，在发布会话或全链路里填写。"
    >
      <template #actions>
        <a-button :loading="loading" @click="load">
          <template #icon><icon-refresh /></template>
          刷新
        </a-button>
        <PermAction
          code="mdeploy.gateway:manage"
          :disabled="!!syncBlockReason"
          :block-reason="syncBlockReason"
        >
          <template #default="{ disabled }">
            <a-button :disabled="disabled" :loading="syncing" @click="syncNow">立即同步</a-button>
          </template>
        </PermAction>
        <PermAction
          code="mdeploy.gateway:manage"
          :disabled="!!submitBlockReason"
          :block-reason="submitBlockReason"
        >
          <template #default="{ disabled }">
            <a-button type="primary" :disabled="disabled" :loading="submitting" @click="saveMode">
              保存
            </a-button>
          </template>
        </PermAction>
      </template>
      <template #metrics>
        <DetailTabMetricChip label="名单" :value="rules.length" highlight>
          <template #icon><icon-list /></template>
        </DetailTabMetricChip>
        <DetailTabMetricChip label="已生效" :value="effective" />
        <DetailTabMetricChip label="未生效" :value="unsynced" />
        <DetailTabStatusPanel label="识别方式">
          <a-tag v-if="savedMode" size="small">{{ gatewayAdmitModeLabel(savedMode) }}</a-tag>
          <span v-else class="is-muted">未启用</span>
          <span class="status-meta">默认 {{ defaultKeyName }}</span>
        </DetailTabStatusPanel>
      </template>
    </DetailTabOverviewShell>

    <div class="admit-sections">
      <section class="detail-block">
        <h3 class="detail-block-title">同步结果</h3>
        <p class="sync-headline" :class="{ 'is-failed': syncFailed }">{{ syncReadout.headline }}</p>
        <ol class="sync-steps">
          <li
            v-for="step in syncReadout.steps"
            :key="step.name"
            class="sync-step"
            :class="`is-${step.state}`"
          >
            <span class="sync-step-name">{{ step.name }}</span>
            <span class="sync-step-text">{{ step.text }}</span>
          </li>
        </ol>
        <ul v-if="syncNodes.length" class="sync-nodes">
          <li v-for="node in syncNodes" :key="node.id">
            <span>{{ node.id }}</span>
            <span>{{ nodeState(node) }}</span>
            <span class="tabular-nums">{{ clockText(node.seen_at) }}</span>
          </li>
        </ul>
        <p v-if="syncNodeExtra" class="sync-note">另外还有 {{ syncNodeExtra }} 个更早的离线节点。</p>
        <p class="sync-meta">{{ syncMeta }}</p>
        <p class="sync-note">整网关重试只在这一页。某条规则请到规则详情点「同步这条规则」。失败的下发后台每两分钟再试一次。</p>
        <p v-if="syncNeedsAck" class="sync-note">
          点刷新只看最新结果，不会重新同步。节点超过 2 分钟不回报，就不再算在线。
        </p>
      </section>

      <section class="detail-block">
        <h3 class="detail-block-title">识别方式</h3>
        <a-form layout="vertical" class="deploy-unit-form">
          <a-form-item label="识别方式" required>
            <a-select v-model="mode" placeholder="选择怎么识别进灰度的用户">
              <a-option
                v-for="opt in GATEWAY_ADMIT_MODE_OPTIONS"
                :key="opt.value"
                :value="opt.value"
                :label="admitModeCopy(opt.value)?.label || opt.label"
              />
            </a-select>
            <template #extra>{{ modeDescription }}</template>
          </a-form-item>
          <a-form-item v-if="mode === 'user_center'" label="成员列表地址" required>
            <a-input v-model="directoryUri" placeholder="https://user-center.example/members" />
            <template #extra>按这个地址读取成员，用来和请求里的用户标识对照。</template>
          </a-form-item>
          <a-form-item v-if="mode === 'user_center'" label="拉取凭证">
            <a-input-password
              v-model="directoryToken"
              :placeholder="directoryTokenSet ? '已配置，留空则不改' : '可选。填写后用来读取成员列表'"
            />
          </a-form-item>
          <a-form-item v-if="mode === 'jwt'" label="JWKS 地址" required>
            <a-input v-model="jwksUri" placeholder="https://issuer.example/.well-known/jwks.json" />
            <template #extra>用这个地址上的公钥核对登录令牌，再取出里面的用户标识。</template>
          </a-form-item>
          <div class="key-label">识别字段</div>
          <div v-for="(row, index) in keys" :key="index" class="key-row">
            <a-input v-model="row.name" :placeholder="keyPlaceholder" />
            <a-input v-model="row.description" placeholder="说明这个字段。X-Gray-Uid 要写明是业务用户 id" />
            <a-radio :model-value="row.default" @change="setDefault(index)">默认</a-radio>
            <a-button size="small" @click="removeKey(index)">移除</a-button>
          </div>
          <a-button class="key-add" size="small" @click="addKey">添加字段</a-button>
        </a-form>
      </section>

      <section class="detail-block admit-rules">
        <h3 class="detail-block-title">已写入的名单</h3>
        <p class="is-muted">
          已经写到这个网关上的灰度白名单。要改某一次放哪些人，回到对应的发布会话或全链路。
        </p>
        <div class="admit-toolbar">
          <a-input
            v-model="keyword"
            allow-clear
            placeholder="路由、字段、用户、标记"
            class="admit-keyword"
          />
          <a-select v-model="sourceFilter" allow-clear placeholder="来源" class="admit-filter">
            <a-option
              v-for="opt in GATEWAY_ADMIT_SOURCE_OPTIONS"
              :key="opt.value"
              :value="opt.value"
              :label="opt.label"
            />
          </a-select>
          <a-select v-model="statusFilter" allow-clear placeholder="状态" class="admit-filter">
            <a-option
              v-for="opt in GATEWAY_ADMIT_STATUS_OPTIONS"
              :key="opt.value"
              :value="opt.value"
              :label="opt.label"
            />
          </a-select>
          <a-tooltip content="当前没有筛选条件" :disabled="hasFilter">
            <span class="admit-reset">
              <a-button :disabled="!hasFilter" @click="resetFilters">重置</a-button>
            </span>
          </a-tooltip>
        </div>
        <a-table
          :data="filteredRules"
          :loading="loading"
          :pagination="tablePagination"
          row-key="id"
          size="medium"
          @page-change="onPageChange"
          @page-size-change="onPageSizeChange"
        >
          <template #columns>
            <a-table-column title="来源" :width="120">
              <template #cell="{ record }">
                <router-link class="primary-link" :to="sourceRoute(record)">
                  {{ gatewayAdmitSourceLabel(record.source) }}
                </router-link>
              </template>
            </a-table-column>
            <a-table-column title="路由" data-index="route_id" ellipsis />
            <a-table-column title="识别字段" :width="160" ellipsis>
              <template #cell="{ record }">
                <router-link class="primary-link" :to="ruleRoute(record)">{{ record.key || '-' }}</router-link>
              </template>
            </a-table-column>
            <a-table-column title="优先级" :width="110">
              <template #cell="{ record }">{{ priorityText(record) }}</template>
            </a-table-column>
            <a-table-column title="灰度用户" ellipsis>
              <template #cell="{ record }">{{ valueText(record) }}</template>
            </a-table-column>
            <a-table-column title="灰度标记" data-index="release_tag" :width="180" ellipsis />
            <a-table-column title="状态" :width="120">
              <template #cell="{ record }">
                <a-tag size="small" :color="gatewayAdmitStatusColor(record.status)">
                  {{ gatewayAdmitStatusLabel(record.status) }}
                </a-tag>
              </template>
            </a-table-column>
            <a-table-column title="" :width="72">
              <template #cell="{ record }">
                <router-link class="primary-link" :to="ruleRoute(record)">详情</router-link>
              </template>
            </a-table-column>
          </template>
          <template #empty>
            <a-empty :description="emptyText" />
          </template>
        </a-table>
      </section>
    </div>
  </div>
</template>

<script setup>
import { computed, onMounted, ref, watch } from 'vue'
import { Message } from '@arco-design/web-vue'
import { IconList, IconRefresh } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import PermAction from '@/components/PermAction.vue'
import DetailTabMetricChip from '@/components/shared/DetailTabMetricChip.vue'
import DetailTabOverviewShell from '@/components/shared/DetailTabOverviewShell.vue'
import DetailTabStatusPanel from '@/components/shared/DetailTabStatusPanel.vue'
import {
  GATEWAY_ADMIT_MODE_OPTIONS,
  GATEWAY_ADMIT_SOURCE_OPTIONS,
  GATEWAY_ADMIT_STATUS_OPTIONS,
  ensureGatewayCatalog,
  gatewayAdmitModeLabel,
  gatewayAdmitSourceLabel,
  gatewayAdmitStatusColor,
  gatewayAdmitStatusLabel,
  admitModeCopy,
  buildAdmitSyncReadout,
  explainAdmitSyncError,
} from '@/utils/gateway'

const props = defineProps({
  gatewayId: { type: String, required: true },
})

const loading = ref(false)
const submitting = ref(false)
const syncing = ref(false)
const mode = ref('')
const savedMode = ref('')
const effective = ref(0)
const unsynced = ref(0)
const generation = ref(0)
const defaultKeyName = ref('未指定')
const syncReadout = ref(buildAdmitSyncReadout(null))
const syncNodes = ref([])
const syncNodeExtra = ref(0)
const syncStartedAt = ref('')
const lastSyncAt = ref('')
const keys = ref([])
const rules = ref([])
const keyword = ref('')
const sourceFilter = ref('')
const statusFilter = ref('')
const page = ref(1)
const pageSize = ref(10)
const jwksUri = ref('')
const directoryUri = ref('')
const directoryToken = ref('')
const directoryTokenSet = ref(false)

const keyPlaceholder = computed(() => {
  if (mode.value === 'jwt') return '令牌里的字段，例如 sub'
  if (mode.value === 'user_center') return '成员字段，例如 user_id'
  return '请求头名称，例如 X-Gray-Uid'
})

const modeDescription = computed(() => {
  return admitModeCopy(mode.value)?.desc || '同一次只选一种。还有名单没删完时不能更换。'
})

const submitBlockReason = computed(() => {
  if (loading.value) return ''
  if (!mode.value) return '请选择识别方式'
  if (!keys.value.length) return '请至少登记一个识别字段'
  const names = keys.value.map((row) => String(row.name || '').trim()).filter(Boolean)
  if (names.length !== keys.value.length) return '请填写每个识别字段的名称'
  if (new Set(names).size !== names.length) return '识别字段不能重复'
  if (keys.value.some((row) => !String(row.description || '').trim())) return '请为每个识别字段写一句说明'
  const gray = keys.value.find((row) => String(row.name || '').trim().toLowerCase() === 'x-gray-uid')
  if (gray && !String(gray.description).includes('业务')) return 'X-Gray-Uid 的说明必须写明它是业务用户 id'
  if (keys.value.filter((row) => row.default).length !== 1) return '请指定唯一的默认识别字段'
  if (mode.value === 'jwt' && !/^https?:\/\/\S+$/.test(String(jwksUri.value || '').trim())) {
    return '登录令牌需要填写 http 或 https 的公钥地址'
  }
  if (mode.value === 'user_center' && !/^https?:\/\/\S+$/.test(String(directoryUri.value || '').trim())) {
    return '用户中心需要填写 http 或 https 的成员列表地址'
  }
  if (savedMode.value && savedMode.value !== mode.value && unsynced.value > 0) {
    return '还有名单没删完，不能更换识别方式'
  }
  return ''
})

const syncBlockReason = computed(() => {
  if (loading.value) return ''
  if (!savedMode.value) return '请先保存识别方式'
  if (syncing.value) return '同步进行中'
  return ''
})

const syncFailed = computed(() => syncReadout.value.phase === 'mount_failed' || syncReadout.value.phase === 'ack_failed')
const syncNeedsAck = computed(() => ['syncing', 'waiting', 'ack_failed'].includes(syncReadout.value.phase))

function nodeState(node) {
  if (!node?.live) return '已离线'
  if (node.current) return '已确认这次'
  return '还没确认这次'
}

function clockText(value) {
  if (!value) return ''
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return ''
  const pad = (n) => String(n).padStart(2, '0')
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())} ${pad(date.getHours())}:${pad(date.getMinutes())}:${pad(date.getSeconds())}`
}

const syncMeta = computed(() => {
  const parts = [generation.value ? `第 ${generation.value} 次同步` : '还没有同步过']
  const started = clockText(syncStartedAt.value)
  const confirmed = clockText(lastSyncAt.value)
  if (started) parts.push(`开始于 ${started}`)
  parts.push(confirmed ? `确认于 ${confirmed}` : '还没有确认')
  return parts.join(' · ')
})

function priorityText(record) {
  if (record?.source === 'program' || Number(record?.priority) >= 2) return '全链路优先'
  return '单会话'
}

function valueText(record) {
  const values = record?.values || []
  if (!values.length) return '-'
  return values.join('、')
}

function ruleRoute(record) {
  return {
    name: 'GatewayAdmitRule',
    params: { id: props.gatewayId, ruleId: record?.id },
  }
}

const hasFilter = computed(() => Boolean(keyword.value || sourceFilter.value || statusFilter.value))

const filteredRules = computed(() => {
  const q = String(keyword.value || '').trim().toLowerCase()
  return rules.value.filter((rule) => {
    if (sourceFilter.value && rule.source !== sourceFilter.value) return false
    if (statusFilter.value && rule.status !== statusFilter.value) return false
    if (!q) return true
    const blob = [rule.route_id, rule.key, rule.release_tag, rule.source_id, ...(rule.values || [])]
      .join(' ')
      .toLowerCase()
    return blob.includes(q)
  })
})

const tablePagination = computed(() => {
  if (!filteredRules.value.length) return false
  return {
    current: page.value,
    pageSize: pageSize.value,
    total: filteredRules.value.length,
    showTotal: true,
    showJumper: true,
    showPageSize: true,
    pageSizeOptions: [10, 20, 50],
  }
})

const emptyText = computed(() => (
  hasFilter.value ? '没有符合筛选的名单' : '还没有名单。到发布会话或全链路里填写。'
))

function resetFilters() {
  keyword.value = ''
  sourceFilter.value = ''
  statusFilter.value = ''
}

function onPageChange(next) {
  page.value = next
}

function onPageSizeChange(size) {
  pageSize.value = size
}

watch([keyword, sourceFilter, statusFilter, pageSize], () => {
  page.value = 1
})

function sourceRoute(record) {
  if (record?.source === 'program') {
    return { name: 'ReleaseProgramDetail', params: { id: record.source_id } }
  }
  return { name: 'ReleaseSessionDetail', params: { id: record.source_id } }
}

function addKey() {
  keys.value.push({ name: '', description: '', default: keys.value.length === 0 })
}

function removeKey(index) {
  const wasDefault = keys.value[index]?.default
  keys.value.splice(index, 1)
  if (wasDefault && keys.value[0]) keys.value[0].default = true
}

function setDefault(index) {
  keys.value = keys.value.map((row, i) => ({ ...row, default: i === index }))
}

const load = async () => {
  loading.value = true
  try {
    const admit = await API.mdeploy.GatewayAdmit(props.gatewayId)
    mode.value = admit?.config?.mode || ''
    savedMode.value = mode.value
    effective.value = admit?.effective || 0
    unsynced.value = admit?.unsynced || 0
    generation.value = admit?.config?.generation || 0
    const savedDefault = (admit?.config?.keys || []).find((item) => item.default && String(item.name || '').trim())
    defaultKeyName.value = savedDefault ? String(savedDefault.name).trim() : '未指定'
    syncReadout.value = buildAdmitSyncReadout(admit)
    const nodes = admit?.nodes || []
    syncNodes.value = nodes.slice(0, 3)
    syncNodeExtra.value = Math.max(nodes.length - 3, 0)
    syncStartedAt.value = admit?.config?.sync_started_at || ''
    lastSyncAt.value = admit?.config?.last_sync_at || ''
    keys.value = (admit?.config?.keys || []).map((row) => ({ ...row }))
    jwksUri.value = admit?.config?.jwks_uri || ''
    directoryUri.value = admit?.config?.directory_uri || ''
    directoryToken.value = ''
    directoryTokenSet.value = !!admit?.config?.directory_token_set
    rules.value = admit?.rules || []
    if (!keys.value.length) addKey()
  } catch (err) {
    Message.error(err?.message || '加载灰度白名单失败')
  } finally {
    loading.value = false
  }
}

const syncNow = async () => {
  if (syncBlockReason.value) return
  syncing.value = true
  try {
    const result = await API.mdeploy.SyncGatewayAdmit(props.gatewayId)
    if (result?.message === '同步进行中') {
      const reason = explainAdmitSyncError(result.last_error)
      Message.info(reason ? `正在同步。${reason}` : '正在同步，这一轮还没结束')
    } else if (result?.last_error) {
      Message.warning(explainAdmitSyncError(result.last_error))
    } else {
      Message.success('已开始同步。网关确认前，名单不会生效。')
    }
    await load()
  } catch (err) {
    Message.error(err?.message || '同步失败')
  } finally {
    syncing.value = false
  }
}

const saveMode = async () => {
  if (submitBlockReason.value) return
  submitting.value = true
  try {
    await API.mdeploy.SaveGatewayAdmit(props.gatewayId, {
      mode: mode.value,
      jwks_uri: mode.value === 'jwt' ? String(jwksUri.value || '').trim() : '',
      directory_uri: mode.value === 'user_center' ? String(directoryUri.value || '').trim() : '',
      directory_token: mode.value === 'user_center' ? String(directoryToken.value || '').trim() : '',
      keys: keys.value.map((row) => ({
        name: String(row.name || '').trim(),
        description: String(row.description || '').trim(),
        default: !!row.default,
      })),
    })
    Message.success('识别方式已保存')
    await load()
  } catch (err) {
    Message.error(err?.message || '保存失败')
  } finally {
    submitting.value = false
  }
}

onMounted(async () => {
  await ensureGatewayCatalog()
  await load()
})
</script>

<style scoped>
.admit-sections {
  display: flex;
  flex-direction: column;
  gap: 28px;
  margin-top: 8px;
}

.admit-toolbar {
  display: flex;
  flex-wrap: nowrap;
  align-items: center;
  gap: 8px;
  margin-bottom: 12px;
}

.admit-toolbar :deep(.admit-keyword) {
  flex: 0 0 240px;
  width: 240px;
}

.admit-toolbar :deep(.admit-filter) {
  flex: 0 0 160px;
  width: 160px;
}

.admit-reset {
  display: inline-flex;
  flex: 0 0 auto;
}

.key-label {
  margin: 4px 0 8px;
  color: var(--color-text-2);
  font-size: 14px;
  line-height: 1.5;
}

.key-row {
  display: grid;
  grid-template-columns: minmax(140px, 0.8fr) minmax(0, 1.6fr) auto auto;
  gap: 8px;
  align-items: center;
  margin-bottom: 8px;
}

.key-add {
  align-self: flex-start;
  margin-top: 4px;
}

.form-block-reason {
  margin: 0;
  color: rgb(var(--orange-6));
  font-size: 13px;
  line-height: 1.5;
}

.sync-headline {
  margin: 0 0 12px;
  color: var(--color-text-1);
  font-size: 14px;
  line-height: 1.5;
}

.sync-headline.is-failed {
  color: rgb(var(--orange-6));
}

.sync-steps {
  margin: 0;
  padding: 0;
  list-style: none;
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.sync-step {
  display: grid;
  grid-template-columns: 88px minmax(0, 1fr);
  gap: 12px;
  align-items: start;
  font-size: 13px;
  line-height: 1.5;
}

.sync-step-name {
  color: var(--color-text-2);
}

.sync-step.is-failed .sync-step-text,
.sync-step.is-current .sync-step-text {
  color: rgb(var(--orange-6));
}

.sync-step.is-pending .sync-step-text {
  color: var(--color-text-3);
}

.sync-nodes {
  margin: 12px 0 0;
  padding: 0;
  list-style: none;
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.sync-nodes li {
  display: grid;
  grid-template-columns: 120px 96px auto;
  gap: 12px;
  color: var(--color-text-2);
  font-size: 13px;
  line-height: 1.5;
}

.sync-nodes li span:last-child {
  white-space: nowrap;
}

.sync-meta,
.sync-note {
  margin: 12px 0 0;
  color: var(--color-text-3);
  font-size: 13px;
  line-height: 1.5;
}

.is-muted {
  color: var(--color-text-3);
  margin: 0 0 12px;
}

.status-meta {
  display: block;
  margin: 6px 0 0;
  color: var(--color-text-3);
  font-size: 12px;
}

@media (max-width: 900px) {
  .key-row {
    grid-template-columns: 1fr;
  }

  .admit-toolbar {
    flex-wrap: wrap;
  }
}
</style>
