<template>
  <div class="list-hero-page page-container">
    <a-spin :loading="bootLoading" class="page-spin">
      <section class="detail-hero">
        <a-button type="text" class="detail-hero-back" @click="goBack">
          <template #icon><icon-left /></template>
        </a-button>
        <div class="detail-hero-main">
          <div class="detail-hero-title-row">
            <h1 class="detail-hero-title">API Key</h1>
            <a-tag color="arcoblue" size="medium">{{ apiKeys.length }}</a-tag>
            <a-tag v-if="saName" color="purple" size="medium">{{ saName }}</a-tag>
            <a-tag v-if="sa && sa.enabled === false" color="red" size="medium">账号已禁用</a-tag>
          </div>
          <p class="detail-hero-desc">
            服务账号机器凭证：创建时勾选 scopes（⊆ 账号角色能力），仅可调用 open_to_api_key
            开放接口；明文只展示一次。建议设置过期并定期轮换。创建时可分别同步为交付 / 运维密钥。
          </p>
        </div>
        <div class="detail-hero-actions">
          <a-tooltip :content="createBlockReason" :disabled="!createBlockReason">
            <span class="hero-action-wrap">
              <a-button type="primary" :disabled="!!createBlockReason" @click="goCreate">
                <template #icon><icon-plus /></template>
                创建 Key
              </a-button>
            </span>
          </a-tooltip>
          <a-tooltip :content="createBlockReason || '签发短时 Token（默认 30 分钟）'">
            <span class="hero-action-wrap">
              <a-button :disabled="!!createBlockReason" @click="issueRuntimeToken">
                Runtime Token
              </a-button>
            </span>
          </a-tooltip>
        </div>
      </section>

      <div class="list-body">
        <div class="list-panel page-panel">
          <a-alert type="info" show-icon class="cred-alert">
            推荐最小权限起步（研发/部署只读）。吊销立即生效；禁用服务账号会吊销其全部 Key。流水线临时调开放
            API 请用「Runtime Token」；长期脚本注入请在创建 Key 时勾选「同步为交付密钥」并授权 Job；部署配置侧请勾选「同步为运维密钥」并授权对应资源。勿把长期 Key
            直接塞进 Agent。本页属于项目
            <a-link @click="goCredentialsHub">凭证中心</a-link>
            的身份凭证段。
          </a-alert>

          <div class="cred-summary">
            <div class="cred-metric">
              <div class="cred-metric-label">有效</div>
              <div class="cred-metric-value">{{ activeCount }}</div>
            </div>
            <div class="cred-metric">
              <div class="cred-metric-label">从未使用</div>
              <div class="cred-metric-value">{{ neverUsedCount }}</div>
            </div>
            <div class="cred-metric">
              <div class="cred-metric-label">闲置 ≥90 天</div>
              <div class="cred-metric-value">{{ staleCount }}</div>
            </div>
            <div class="cred-metric">
              <div class="cred-metric-label">应用层加密</div>
              <div class="cred-metric-value">{{ encryptedCount }}</div>
            </div>
            <div class="cred-metric">
              <div class="cred-metric-label">已过期</div>
              <div class="cred-metric-value">{{ expiredCount }}</div>
            </div>
            <div class="cred-metric">
              <div class="cred-metric-label">已吊销</div>
              <div class="cred-metric-value">{{ revokedCount }}</div>
            </div>
          </div>

          <div class="list-toolbar">
            <a-radio-group v-model="encFilter" type="button" size="small">
              <a-radio value="all">全部</a-radio>
              <a-radio value="enabled">已启用加密</a-radio>
              <a-radio value="forced">强制密封</a-radio>
              <a-radio value="none">未配置加密</a-radio>
            </a-radio-group>
          </div>

          <a-spin :loading="loading">
            <div class="list-table-wrap">
              <a-table :data="filteredApiKeys" :pagination="false" row-key="id" :bordered="false">
                <template #columns>
                  <a-table-column title="名称" :width="150" :ellipsis="true">
                    <template #cell="{ record }">
                      <div class="name-cell">
                        <a
                          class="primary-link"
                          href="javascript:;"
                          @click.prevent="goDetail(record)"
                        >
                          {{ record.name }}
                        </a>
                      </div>
                    </template>
                  </a-table-column>
                  <a-table-column
                    title="令牌"
                    data-index="access_token_masked"
                    :width="120"
                    :ellipsis="true"
                  />
                  <a-table-column title="Scopes" :ellipsis="true">
                    <template #cell="{ record }">
                      <div v-if="record.scopes?.length" class="scope-tags">
                        <a-tooltip
                          v-for="s in visibleScopes(record.scopes)"
                          :key="s"
                          :content="s"
                        >
                          <a-tag size="small">{{ permLabel(s) }}</a-tag>
                        </a-tooltip>
                        <a-tooltip
                          v-if="record.scopes.length > 3"
                          :content="record.scopes.slice(3).join('\n')"
                        >
                          <a-tag size="small">+{{ record.scopes.length - 3 }}</a-tag>
                        </a-tooltip>
                      </div>
                      <span v-else class="is-muted">-</span>
                    </template>
                  </a-table-column>
                  <a-table-column title="开放 API" :width="88">
                    <template #cell="{ record }">
                      <a-tooltip :content="openApiCoverageTip(record)">
                        <span class="openapi-cov">{{ openApiCoverageLabel(record) }}</span>
                      </a-tooltip>
                    </template>
                  </a-table-column>
                  <a-table-column title="最近使用" :width="128">
                    <template #cell="{ record }">
                      <div class="usage-cell">
                        <a-tooltip
                          v-if="record.last_used_at"
                          :content="formatTime(record.last_used_at)"
                        >
                          <span>{{ formatRelative(record.last_used_at) }}</span>
                        </a-tooltip>
                        <span v-else class="is-muted">—</span>
                        <a-tag
                          v-if="usageHygiene(record).tag"
                          size="small"
                          :color="usageHygiene(record).color"
                        >
                          {{ usageHygiene(record).tag }}
                        </a-tag>
                      </div>
                    </template>
                  </a-table-column>
                  <a-table-column title="过期" :width="100">
                    <template #cell="{ record }">
                      {{ formatExpire(record) }}
                    </template>
                  </a-table-column>
                  <a-table-column title="状态" :width="72">
                    <template #cell="{ record }">
                      <a-badge
                        :status="statusOf(record).status"
                        :text="statusOf(record).text"
                      />
                    </template>
                  </a-table-column>
                  <a-table-column title="加密" :width="100">
                    <template #cell="{ record }">
                      <a-tooltip :content="encTip(record)">
                        <a-tag
                          size="small"
                          :color="encBadge(record).color"
                        >
                          {{ encBadge(record).text }}
                        </a-tag>
                      </a-tooltip>
                    </template>
                  </a-table-column>
                  <a-table-column title="联动 Secret" :width="140" :ellipsis="true">
                    <template #cell="{ record }">
                      <div class="linked-secrets">
                        <a-link
                          v-if="record.linked_secret_id"
                          @click="goLinkedSecret(record)"
                        >
                          交付 · {{ record.linked_secret_name || record.linked_secret_id }}
                        </a-link>
                        <a-link
                          v-if="record.linked_ops_secret_id"
                          @click="goLinkedOpsSecret(record)"
                        >
                          运维 · {{ record.linked_ops_secret_name || record.linked_ops_secret_id }}
                        </a-link>
                        <span
                          v-if="!record.linked_secret_id && !record.linked_ops_secret_id"
                          class="is-muted"
                        >—</span>
                      </div>
                    </template>
                  </a-table-column>
                  <a-table-column title="操作" :width="112" align="center">
                    <template #cell="{ record }">
                      <div class="actions-cell">
                        <a-tooltip :content="rotateTip(record)">
                          <span>
                            <a-button
                              type="text"
                              size="small"
                              :disabled="record.locked || record.expired"
                              @click="rotateAPIKey(record)"
                            >
                              <template #icon><icon-refresh /></template>
                              轮换
                            </a-button>
                          </span>
                        </a-tooltip>
                        <a-dropdown trigger="click" position="br">
                          <a-button
                            type="text"
                            size="small"
                            class="actions-more-trigger"
                            title="更多"
                          >
                            <template #icon><icon-more-vertical /></template>
                          </a-button>
                          <template #content>
                            <a-doption :disabled="record.locked" @click="revokeAPIKey(record)">
                              <span class="actions-more-item actions-more-danger">
                                <icon-delete />
                                吊销
                              </span>
                            </a-doption>
                          </template>
                        </a-dropdown>
                      </div>
                    </template>
                  </a-table-column>
                </template>
                <template #empty>
                  <a-empty description="暂无 API Key">
                    <a-tooltip :content="createBlockReason" :disabled="!createBlockReason">
                      <span class="hero-action-wrap">
                        <a-button type="primary" :disabled="!!createBlockReason" @click="goCreate">
                          <template #icon><icon-plus /></template>
                          创建第一个 Key
                        </a-button>
                      </span>
                    </a-tooltip>
                  </a-empty>
                </template>
              </a-table>
            </div>
          </a-spin>
        </div>
      </div>
    </a-spin>
  </div>
</template>

<script setup>
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Message, Modal } from '@arco-design/web-vue'
import { IconLeft, IconPlus, IconDelete, IconRefresh, IconMoreVertical } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import { useFootprintBack } from '@/composables/useFootprintBack'
import { ensurePermissionCatalog, permLabel } from '@/utils/perm'

const route = useRoute()
const router = useRouter()
const nsId = computed(() => route.params.id)
const saId = computed(() => route.params.saId)

const { goBack } = useFootprintBack({
  name: 'ProjectDetail',
  params: { id: route.params.id },
  query: { tab: 'credentials' },
})

const bootLoading = ref(false)
const loading = ref(false)
const sa = ref(null)
const apiKeys = ref([])
/** @type {import('vue').Ref<Record<string, {has_open_api?:boolean, open_endpoint_count?:number, display_name?:string}>>} */
const scopeMetaByCode = ref({})
const encFilter = ref('all')

const filteredApiKeys = computed(() => {
  const list = apiKeys.value || []
  switch (encFilter.value) {
    case 'enabled':
      return list.filter((k) => k.encryption?.enabled)
    case 'forced':
      return list.filter((k) => k.encryption?.enabled && k.encryption?.forced_seal)
    case 'none':
      return list.filter((k) => !k.encryption?.enabled)
    default:
      return list
  }
})

const saName = computed(() => sa.value?.display_name || sa.value?.user_name || '')
const activeCount = computed(
  () => apiKeys.value.filter((k) => !k.locked && !k.expired).length,
)
const expiredCount = computed(
  () => apiKeys.value.filter((k) => !k.locked && k.expired).length,
)
const revokedCount = computed(() => apiKeys.value.filter((k) => k.locked).length)
const neverUsedCount = computed(
  () =>
    apiKeys.value.filter(
      (k) => !k.locked && (k.usage_status === 'never_used' || (!k.last_used_at && !k.locked)),
    ).length,
)
const staleCount = computed(
  () => apiKeys.value.filter((k) => !k.locked && k.usage_status === 'stale').length,
)
const encryptedCount = computed(
  () => apiKeys.value.filter((k) => k.encryption?.enabled).length,
)

const encBadge = (record) => {
  const enc = record?.encryption
  if (enc?.enabled && enc?.forced_seal) {
    return { text: '强制密封', color: 'purple' }
  }
  if (enc?.enabled) {
    return { text: '已启用', color: 'green' }
  }
  return { text: '未配置', color: 'gray' }
}

const encTip = (record) => {
  const enc = record?.encryption
  if (!enc?.enabled) {
    return '未配置应用层加密；可在详情页启用（服务端只存公钥）'
  }
  const parts = [`kid ${enc.kid || '—'}`]
  if (enc.fingerprint) parts.push(`指纹 ${enc.fingerprint.slice(0, 12)}…`)
  if (enc.forced_seal) parts.push('敏感读强制 Accept-Sealed: jwe')
  return parts.join(' · ')
}

const usageHygiene = (record) => {
  if (record?.locked) return { tag: '', color: '' }
  const status = record?.usage_status
  if (status === 'never_used' || (!record?.last_used_at && status !== 'active')) {
    return { tag: '从未使用', color: 'orangered' }
  }
  if (status === 'stale') {
    return { tag: '闲置', color: 'gold' }
  }
  return { tag: '', color: '' }
}

const createBlockReason = computed(() => {
  if (sa.value && sa.value.enabled === false) {
    return '服务账号已禁用，请先启用后再创建 API Key'
  }
  return ''
})

const openApiCoverage = (record) => {
  const scopes = record?.scopes || []
  let openScopes = 0
  let endpoints = 0
  for (const code of scopes) {
    const meta = scopeMetaByCode.value[code]
    if (!meta?.has_open_api) continue
    openScopes += 1
    endpoints += Number(meta.open_endpoint_count || 0)
  }
  return { openScopes, endpoints, total: scopes.length }
}

const openApiCoverageLabel = (record) => {
  const { openScopes, endpoints, total } = openApiCoverage(record)
  if (!total) return '—'
  if (!openScopes) return '0 开放'
  return endpoints > 0 ? `${endpoints} 接口` : `${openScopes} 能力`
}

const openApiCoverageTip = (record) => {
  const { openScopes, endpoints, total } = openApiCoverage(record)
  if (!total) return '未配置 scopes'
  if (!openScopes) return '所选 scopes 均无 OpenAPI 开放接口'
  return `覆盖 ${openScopes}/${total} 个开放能力，合计约 ${endpoints} 个开放 HTTP 接口`
}

const formatTime = (time) => {
  if (!time) return '-'
  return new Date(time).toLocaleString('zh-CN')
}

const formatRelative = (time) => {
  if (!time) return '—'
  const t = new Date(time).getTime()
  if (Number.isNaN(t)) return '—'
  const diff = Date.now() - t
  if (diff < 60_000) return '刚刚'
  if (diff < 3600_000) return `${Math.floor(diff / 60_000)} 分钟前`
  if (diff < 86400_000) return `${Math.floor(diff / 3600_000)} 小时前`
  if (diff < 86400_000 * 7) return `${Math.floor(diff / 86400_000)} 天前`
  return formatTime(time)
}

const formatExpire = (record) => {
  if (!record?.expired_at) return '永不过期'
  return formatTime(record.expired_at)
}

const goDetail = (record) => {
  if (!record?.id) return
  router.push({
    name: 'ServiceAccountApiKeyDetail',
    params: { id: nsId.value, saId: saId.value, keyId: record.id },
  })
}

const statusOf = (record) => {
  if (record.locked) return { status: 'danger', text: '已吊销' }
  if (record.expired) return { status: 'warning', text: '已过期' }
  return { status: 'success', text: '有效' }
}

const visibleScopes = (scopes = []) => scopes.slice(0, 3)

const goCreate = () => {
  if (createBlockReason.value) {
    Message.warning(createBlockReason.value)
    return
  }
  router.push({
    name: 'ServiceAccountApiKeyCreate',
    params: { id: nsId.value, saId: saId.value },
  })
}

const goCredentialsHub = () => {
  router.push({
    name: 'ProjectDetail',
    params: { id: nsId.value },
    query: { tab: 'credentials' },
  })
}

const loadMeta = async () => {
  try {
    bootLoading.value = true
    sa.value = await API.mcenter.ServiceAccountDetail(nsId.value, saId.value)
  } catch {
    sa.value = null
  } finally {
    bootLoading.value = false
  }
}

const loadKeys = async () => {
  try {
    loading.value = true
    await ensurePermissionCatalog()
    const [resp, opts] = await Promise.all([
      API.mcenter.ServiceAccountAPIKeyList(nsId.value, saId.value),
      API.mcenter.ServiceAccountAPIKeyScopeOptions(nsId.value, saId.value).catch(() => null),
    ])
    apiKeys.value = resp?.items || []
    const map = {}
    for (const it of opts?.items || []) {
      if (it?.code) map[it.code] = it
    }
    scopeMetaByCode.value = map
  } catch {
    apiKeys.value = []
  } finally {
    loading.value = false
  }
}

const linkedHint = (record) => {
  const parts = []
  if (record?.linked_secret_id) {
    parts.push(`交付密钥「${record.linked_secret_name || record.linked_secret_id}」`)
  }
  if (record?.linked_ops_secret_id) {
    parts.push(`运维密钥「${record.linked_ops_secret_name || record.linked_ops_secret_id}」`)
  }
  return parts
}

const rotateTip = (record) => {
  if (record?.locked || record?.expired) return '已失效，无法轮换'
  const names = linkedHint(record)
  if (names.length) {
    return `生成新明文；旧 Key 宽限 24 小时；将同时更新 ${names.join('、')}`
  }
  return '生成新明文；旧 Key 宽限 24 小时'
}

const revokeAPIKey = (record) => {
  const names = linkedHint(record)
  const linkedMsg = names.length
    ? `${names.join('、')} 将停用（不删行）。`
    : ''
  Modal.warning({
    title: '吊销 API Key',
    content: `确认吊销「${record.name}」？吊销后立即失效，不可恢复。${linkedMsg}`,
    hideCancel: false,
    onOk: async () => {
      await API.mcenter.RevokeServiceAccountAPIKey(nsId.value, saId.value, record.id)
      Message.success('已吊销')
      await loadKeys()
    },
  })
}

const rotateAPIKey = (record) => {
  const names = linkedHint(record)
  const linkedMsg = names.length
    ? `将同时更新 ${names.join('、')} 的当前版本。`
    : ''
  Modal.warning({
    title: '轮换 API Key',
    content: `确认轮换「${record.name}」？将生成新明文（仅显示一次），旧 Key 仍可在 24 小时内使用。${linkedMsg}`,
    hideCancel: false,
    onOk: async () => {
      const created = await API.mcenter.RotateServiceAccountAPIKey(
        nsId.value,
        saId.value,
        record.id,
      )
      const token = created?.access_token || ''
      const warn = created?.linked_secret_warning || ''
      if (warn) Message.warning(warn)
      const updated = []
      if (created?.linked_secret_name) updated.push(`交付：${created.linked_secret_name}`)
      if (created?.linked_ops_secret_name) updated.push(`运维：${created.linked_ops_secret_name}`)
      Modal.info({
        title: '新 API Key（仅此一次）',
        content: token
          ? `请立即复制保存：\n${token}${updated.length ? `\n\n已更新关联密钥：${updated.join('；')}` : ''}`
          : '轮换成功，但未返回明文，请检查服务端。',
        hideCancel: true,
        okText: '我已保存',
      })
      await loadKeys()
    },
  })
}

const goLinkedSecret = (record) => {
  if (!record?.linked_secret_id) return
  router.push({
    name: 'SecretDetail',
    params: { id: record.linked_secret_id },
  })
}

const goLinkedOpsSecret = (record) => {
  if (!record?.linked_ops_secret_id) return
  router.push({
    name: 'OpsSecretDetail',
    params: { id: record.linked_ops_secret_id },
  })
}

const issueRuntimeToken = async () => {
  if (createBlockReason.value) {
    Message.warning(createBlockReason.value)
    return
  }
  // 复用创建页的最小只读起步：用户可到创建页勾选完整 scopes；此处引导去创建页选 scopes
  router.push({
    name: 'ServiceAccountApiKeyCreate',
    params: { id: nsId.value, saId: saId.value },
    query: { runtime: '1' },
  })
}

onMounted(async () => {
  await loadMeta()
  await loadKeys()
})
</script>

<style scoped>
.page-spin {
  display: block;
  width: 100%;
  min-height: 320px;
}

.hero-action-wrap {
  display: inline-block;
}

.cred-alert {
  margin-bottom: 12px;
}

.list-toolbar {
  margin: 0 0 12px;
}

.cred-summary {
  display: grid;
  grid-template-columns: repeat(5, minmax(0, 1fr));
  gap: 12px;
  margin-bottom: 16px;
}

.cred-metric {
  padding: 14px 16px;
  border: 1px solid var(--color-border-2);
  background: var(--color-bg-2);
  min-width: 0;
}

.cred-metric-label {
  font-size: 12px;
  color: var(--color-text-3);
}

.cred-metric-value {
  margin-top: 6px;
  font-size: 22px;
  font-weight: 600;
  color: var(--color-text-1);
  line-height: 1.2;
}

.cred-metric-value.is-text {
  font-size: 16px;
  word-break: break-all;
}

.scope-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
  max-width: 100%;
  overflow: hidden;
}

.actions-cell {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 0;
}

.is-muted {
  color: var(--color-text-3);
}

.openapi-cov {
  color: var(--color-text-2);
  font-size: 13px;
  cursor: help;
}
.usage-cell {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 4px;
  max-width: 100%;
  overflow: hidden;
}
.linked-secrets {
  display: flex;
  flex-direction: column;
  gap: 2px;
  align-items: flex-start;
  max-width: 100%;
  overflow: hidden;
}
.linked-secrets :deep(.arco-link) {
  max-width: 100%;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

@media (max-width: 1100px) {
  .cred-summary {
    grid-template-columns: repeat(3, minmax(0, 1fr));
  }
}

@media (max-width: 720px) {
  .cred-summary {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}
</style>
