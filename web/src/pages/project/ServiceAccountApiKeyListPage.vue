<template>
  <div class="list-hero-page page-container">
    <a-spin :loading="bootLoading" class="page-spin">
      <section class="detail-hero">
        <a-button type="text" class="detail-hero-back" @click="goBack">
          <template #icon><icon-left /></template>
        </a-button>
        <div class="detail-hero-main">
          <div class="detail-hero-title-row">
            <h1 class="detail-hero-title">
              {{ isAgentSa ? '智能体工作台' : 'API Key' }}
            </h1>
            <a-tag color="arcoblue" size="medium">{{ apiKeys.length }}</a-tag>
            <a-tag v-if="saName" color="purple" size="medium">{{ saName }}</a-tag>
            <a-tag v-if="isAgentSa" color="arcoblue" size="medium">项目智能体</a-tag>
            <a-tag v-if="isAgentSa && agentClientLabel(sa?.agent_client)" color="purple" size="medium">
              {{ agentClientLabel(sa?.agent_client) }}
            </a-tag>
            <a-tag v-if="sa && sa.enabled === false" color="red" size="medium">账号已禁用</a-tag>
          </div>
          <p class="detail-hero-desc">
            <template v-if="isAgentSa">
              签发 Key → 本机 MCP 接入 → Agent 对话用自然语言问空间数据。明文只展示一次；高危 API 走执行审批。
            </template>
            <template v-else>
              服务账号机器凭证：创建时勾选 scopes（⊆ 账号角色能力），仅可调用 open_to_api_key
              开放接口；明文只展示一次。建议设置过期并定期轮换。创建时可分别同步为交付 / 运维密钥。
            </template>
          </p>
        </div>
        <div class="detail-hero-actions">
          <a-button
            type="outline"
            :loading="refreshing"
            aria-label="刷新"
            @click="refreshPage"
          >
            <template #icon><icon-refresh /></template>
            刷新
          </a-button>
          <a-tooltip :content="createBlockReason" :disabled="!createBlockReason">
            <span class="hero-action-wrap">
              <a-button type="primary" :disabled="!!createBlockReason" @click="goCreate">
                <template #icon><icon-plus /></template>
                {{ isAgentSa ? '签发 Key' : '创建 Key' }}
              </a-button>
            </span>
          </a-tooltip>
          <a-tooltip v-if="!isAgentSa" :content="createBlockReason || '签发短时 Token（默认 30 分钟）'">
            <span class="hero-action-wrap">
              <a-button :disabled="!!createBlockReason" @click="issueRuntimeToken">
                Runtime Token
              </a-button>
            </span>
          </a-tooltip>
          <a-button type="outline" @click="goWorkloadIdentities">OIDC 绑定</a-button>
          <a-button v-if="isAgentSa" type="outline" @click="goAiTab">返回 AI</a-button>
        </div>
      </section>

      <div class="list-body">
        <div class="list-panel page-panel">
          <div v-if="isAgentSa" class="agent-path">
            <div
              class="agent-path-step"
              :class="{ 'is-done': true }"
            >
              <span class="agent-path-no">1</span>
              <span>账号已就绪</span>
            </div>
            <span class="agent-path-sep" />
            <div
              class="agent-path-step"
              :class="{ 'is-done': activeCount > 0, 'is-current': activeCount === 0 }"
            >
              <span class="agent-path-no">2</span>
              <span>{{ activeCount > 0 ? `已有 ${activeCount} 把有效 Key` : '签发 API Key' }}</span>
            </div>
            <span class="agent-path-sep" />
            <div
              class="agent-path-step"
              :class="{ 'is-current': activeCount > 0 }"
            >
              <span class="agent-path-no">3</span>
              <span>本机 {{ agentClientLabel(sa?.agent_client) || '客户端' }} 接入</span>
            </div>
          </div>
          <a-alert v-else type="info" show-icon class="cred-alert">
            推荐最小权限起步（研发/部署只读）。吊销立即生效；禁用服务账号会吊销其全部 Key。流水线临时调开放
            API 请用「Runtime Token」；长期脚本注入请在创建 Key 时勾选「同步为交付密钥」并授权 Job；部署配置侧请勾选「同步为运维密钥」并授权对应资源。勿把长期 Key
            直接塞进 Agent。本页属于项目
            <a-link @click="goCredentialsHub">凭证中心</a-link>
            的身份凭证段。
          </a-alert>

          <div class="cred-summary" :class="{ 'is-agent': isAgentSa }">
            <div class="cred-metric">
              <div class="cred-metric-label">有效</div>
              <div class="cred-metric-value">{{ activeCount }}</div>
            </div>
            <div class="cred-metric">
              <div class="cred-metric-label">从未使用</div>
              <div class="cred-metric-value">{{ neverUsedCount }}</div>
            </div>
            <div v-if="isAgentSa" class="cred-metric cred-metric-audit">
              <div class="cred-metric-label">读也记审计</div>
              <div class="cred-metric-value cred-metric-switch">
                <a-switch
                  :model-value="!!sa?.audit_reads"
                  :loading="auditReadsSaving"
                  size="small"
                  @change="onAuditReadsChange"
                />
              </div>
              <div class="cred-metric-hint">排障时开；默认关</div>
            </div>
            <template v-if="!isAgentSa">
              <div class="cred-metric">
                <div class="cred-metric-label">闲置 ≥90 天</div>
                <div class="cred-metric-value">{{ staleCount }}</div>
              </div>
              <div class="cred-metric">
                <div class="cred-metric-label">应用层加密</div>
                <div class="cred-metric-value">{{ encryptedCount }}</div>
              </div>
            </template>
            <div class="cred-metric">
              <div class="cred-metric-label">已过期</div>
              <div class="cred-metric-value">{{ expiredCount }}</div>
            </div>
            <div class="cred-metric">
              <div class="cred-metric-label">已吊销</div>
              <div class="cred-metric-value">{{ revokedCount }}</div>
            </div>
          </div>

          <div v-if="!isAgentSa" class="list-toolbar">
            <a-radio-group v-model="encFilter" type="button" size="small">
              <a-radio value="all">全部</a-radio>
              <a-radio value="enabled">已启用加密</a-radio>
              <a-radio value="forced">强制密封</a-radio>
              <a-radio value="none">未配置加密</a-radio>
            </a-radio-group>
          </div>

          <a-spin :loading="loading">
            <div class="list-table-wrap">
              <a-table
                :data="filteredApiKeys"
                :pagination="false"
                :table-layout-fixed="true"
                row-key="id"
                :bordered="false"
              >
                <template #columns>
                  <a-table-column title="名称" :width="120" :ellipsis="true">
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
                    :width="100"
                    :ellipsis="true"
                  />
                  <a-table-column :title="isAgentSa ? '可用能力' : 'Scopes'">
                    <template #cell="{ record }">
                      <ApiKeyCapabilitySummary
                        compact
                        :agent-mode="isAgentSa"
                        :scopes="record.scopes || []"
                        :meta-by-code="scopeMetaByCode"
                        :preview-limit="isAgentSa ? 2 : 3"
                      />
                    </template>
                  </a-table-column>
                  <a-table-column v-if="!isAgentSa" title="开放 API" :width="80">
                    <template #cell="{ record }">
                      <a-tooltip :content="openApiCoverageTip(record)">
                        <span class="openapi-cov">{{ openApiCoverageLabel(record) }}</span>
                      </a-tooltip>
                    </template>
                  </a-table-column>
                  <a-table-column title="最近使用" :width="100">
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
                  <a-table-column title="过期" :width="108" :ellipsis="true">
                    <template #cell="{ record }">
                      <a-tooltip
                        v-if="record?.expired_at"
                        :content="formatTime(record.expired_at)"
                      >
                        <span>{{ formatExpire(record) }}</span>
                      </a-tooltip>
                      <span v-else>{{ formatExpire(record) }}</span>
                    </template>
                  </a-table-column>
                  <a-table-column title="状态" :width="64">
                    <template #cell="{ record }">
                      <a-badge
                        :status="statusOf(record).status"
                        :text="statusOf(record).text"
                      />
                    </template>
                  </a-table-column>
                  <a-table-column v-if="!isAgentSa" title="加密" :width="88">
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
                  <a-table-column v-if="!isAgentSa" title="联动 Secret" :width="120" :ellipsis="true">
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
                  <a-table-column title="操作" :width="208" align="center">
                    <template #cell="{ record }">
                      <div class="actions-cell">
                        <a-tooltip
                          :content="
                            record.locked || record.expired
                              ? '已失效，无法调整'
                              : '调整 scopes（明文不变）'
                          "
                        >
                          <span>
                            <a-button
                              type="text"
                              size="small"
                              :disabled="record.locked || record.expired"
                              @click="goEdit(record)"
                            >
                              <template #icon><icon-edit /></template>
                              调整能力
                            </a-button>
                          </span>
                        </a-tooltip>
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
                  <a-empty :description="isAgentSa ? '还没有 Key，先签发一把再接入客户端' : '暂无 API Key'">
                    <a-tooltip :content="createBlockReason" :disabled="!createBlockReason">
                      <span class="hero-action-wrap">
                        <a-button type="primary" :disabled="!!createBlockReason" @click="goCreate">
                          <template #icon><icon-plus /></template>
                          {{ isAgentSa ? '签发第一把 Key' : '创建第一个 Key' }}
                        </a-button>
                      </span>
                    </a-tooltip>
                  </a-empty>
                </template>
              </a-table>
            </div>
          </a-spin>

          <section v-if="isAgentSa" class="agent-setup-section" aria-labelledby="agent-setup-title">
            <header class="agent-setup-head">
              <h2 id="agent-setup-title" class="agent-setup-title">{{ mcpSetupTitle }}</h2>
              <p class="agent-setup-desc">
                用户故事：签发 Key → 下载 MCP → 写配置 → 测通并启用（Local=Connected）→ Agent 对话里用自然语言问空间数据（模板 / 事件 / 失败任务等）。
              </p>
            </header>
            <AgentClientSetupPanel
              :namespace="nsCode"
              :default-client="sa?.agent_client || 'cursor'"
              :show-intro="false"
            />
          </section>
        </div>
      </div>
    </a-spin>
  </div>
</template>

<script setup>
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Message, Modal } from '@arco-design/web-vue'
import { IconLeft, IconPlus, IconDelete, IconRefresh, IconMoreVertical, IconEdit } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import AgentClientSetupPanel from '@/components/AgentClientSetupPanel.vue'
import ApiKeyCapabilitySummary from '@/components/ApiKeyCapabilitySummary.vue'
import { useFootprintBack } from '@/composables/useFootprintBack'
import { ensurePermissionCatalog } from '@/utils/perm'
import { isAiAgentAccount } from '@/utils/agentClientGuides'
import { agentClientLabel, ensureAiCatalog } from '@/utils/aiCatalog'

const route = useRoute()
const router = useRouter()
const nsId = computed(() => route.params.id)
const saId = computed(() => route.params.saId)

const { goBack } = useFootprintBack({
  name: 'ProjectDetail',
  params: { id: route.params.id },
  query: {
    tab: ['ai_reader', 'ai_agent'].includes(String(route.query.purpose || ''))
      ? 'ai'
      : 'credentials',
  },
})

const bootLoading = ref(false)
const loading = ref(false)
const sa = ref(null)
const apiKeys = ref([])
/** @type {import('vue').Ref<Record<string, {has_open_api?:boolean, open_endpoint_count?:number, display_name?:string}>>} */
const scopeMetaByCode = ref({})
const encFilter = ref('all')
const nsCode = ref('')
const auditReadsSaving = ref(false)

const isAgentSa = computed(() => {
  if (['ai_reader', 'ai_agent'].includes(String(route.query.purpose || ''))) return true
  return isAiAgentAccount(sa.value)
})

const mcpSetupTitle = computed(() => {
  const label = agentClientLabel(sa.value?.agent_client) || '客户端'
  return `本机 ${label} 接入`
})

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
  const d = new Date(record.expired_at)
  if (Number.isNaN(d.getTime())) return '—'
  // 列表只显示日期，完整时间放 Tooltip，避免撑出横向滚动
  return d.toLocaleDateString('zh-CN')
}

const goDetail = (record) => {
  if (!record?.id) return
  router.push({
    name: 'ServiceAccountApiKeyDetail',
    params: { id: nsId.value, saId: saId.value, keyId: record.id },
  })
}

const goEdit = (record) => {
  if (!record?.id || record.locked || record.expired) return
  router.push({
    name: 'ServiceAccountApiKeyEdit',
    params: { id: nsId.value, saId: saId.value, keyId: record.id },
  })
}

const statusOf = (record) => {
  if (record.locked) return { status: 'danger', text: '已吊销' }
  if (record.expired) return { status: 'warning', text: '已过期' }
  return { status: 'success', text: '有效' }
}

const goCreate = () => {
  if (createBlockReason.value) {
    Message.warning(createBlockReason.value)
    return
  }
  router.push({
    name: 'ServiceAccountApiKeyCreate',
    params: { id: nsId.value, saId: saId.value },
    query: isAgentSa.value ? { purpose: 'ai_agent' } : {},
  })
}

const goCredentialsHub = () => {
  router.push({
    name: 'ProjectDetail',
    params: { id: nsId.value },
    query: { tab: 'credentials' },
  })
}

function goWorkloadIdentities() {
  router.push({
    name: 'ServiceAccountWorkloadIdentities',
    params: { id: route.params.id, saId: route.params.saId },
  })
}

const goAiTab = () => {
  router.push({
    name: 'ProjectDetail',
    params: { id: nsId.value },
    query: { tab: 'ai' },
    hash: '#ai-ide',
  })
}

const onAuditReadsChange = async (checked) => {
  if (!sa.value?.id) return
  auditReadsSaving.value = true
  try {
    const updated = await API.mcenter.UpdateServiceAccount(nsId.value, saId.value, {
      display_name: sa.value.display_name || '',
      description: sa.value.description || '',
      audit_reads: !!checked,
    })
    if (updated && typeof updated === 'object') {
      sa.value = { ...sa.value, ...updated, audit_reads: !!updated.audit_reads }
    } else {
      sa.value = { ...sa.value, audit_reads: !!checked }
    }
    Message.success(
      checked
        ? '已开启读也记审计：该智能体 Key 的 OpenAPI 读请求将写入操作记录'
        : '已关闭读也记审计',
    )
  } catch {
    /* axios 已 Toast */
  } finally {
    auditReadsSaving.value = false
  }
}

const loadMeta = async () => {
  try {
    bootLoading.value = true
    const [saView, ns] = await Promise.all([
      API.mcenter.ServiceAccountDetail(nsId.value, saId.value),
      API.mcenter.NamespaceDetail(nsId.value).catch(() => null),
      ensureAiCatalog().catch(() => null),
    ])
    sa.value = saView
    nsCode.value = saView?.primary_namespace || ns?.code || ''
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

const refreshing = computed(() => bootLoading.value || loading.value)

const refreshPage = async () => {
  await Promise.all([loadMeta(), loadKeys()])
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

.agent-path {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px 0;
  margin-bottom: 16px;
  padding: 12px 14px;
  border: 1px solid var(--color-border-2);
  background: var(--color-fill-1);
}

.agent-path-step {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  font-size: 12px;
  color: var(--color-text-3);
}

.agent-path-step.is-done,
.agent-path-step.is-current {
  color: var(--color-text-1);
}

.agent-path-step.is-current {
  font-weight: 600;
}

.agent-path-no {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 20px;
  height: 20px;
  font-size: 12px;
  font-weight: 600;
  color: var(--color-text-3);
  background: var(--color-fill-2);
  border: 1px solid var(--color-border-2);
}

.agent-path-step.is-done .agent-path-no,
.agent-path-step.is-current .agent-path-no {
  color: var(--color-primary-6);
  border-color: rgb(var(--primary-6));
  background: var(--color-primary-light-1);
}

.agent-path-sep {
  width: 24px;
  height: 1px;
  margin: 0 8px;
  background: var(--color-border-2);
}

.agent-setup-section {
  margin-top: 20px;
  padding: 20px;
  border: 1px solid var(--color-border-2);
  background: var(--color-bg-2);
}

.agent-setup-head {
  margin-bottom: 16px;
  padding-bottom: 14px;
  border-bottom: 1px solid var(--color-border-2);
}

.agent-setup-title {
  margin: 0;
  font-size: 15px;
  font-weight: 600;
  line-height: 1.4;
  text-wrap: balance;
  color: var(--color-text-1);
}

.agent-setup-desc {
  margin: 6px 0 0;
  font-size: 12px;
  line-height: 1.55;
  text-wrap: pretty;
  color: var(--color-text-3);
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

.cred-summary.is-agent {
  grid-template-columns: repeat(5, minmax(0, 1fr));
}

.cred-metric {
  padding: 14px 16px;
  border: 1px solid var(--color-border-2);
  background: var(--color-bg-2);
  min-width: 0;
}

.cred-metric-switch {
  margin-top: 8px;
  font-size: inherit;
  font-weight: inherit;
}

.cred-metric-hint {
  margin-top: 6px;
  font-size: 11px;
  line-height: 1.4;
  color: var(--color-text-3);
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

.list-table-wrap :deep(.arco-table-td) {
  vertical-align: top;
}

.list-table-wrap :deep(.arco-table-td .ak-cap) {
  min-width: 0;
  max-width: 100%;
}

.list-table-wrap :deep(.arco-table-content-scroll-x) {
  overflow-x: hidden !important;
}

.list-table-wrap :deep(.arco-scrollbar-track-direction-horizontal) {
  display: none !important;
}

.actions-cell {
  display: inline-flex;
  flex-wrap: nowrap;
  align-items: center;
  justify-content: center;
  gap: 0;
  white-space: nowrap;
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
