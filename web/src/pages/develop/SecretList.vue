<template>
  <div class="list-hero-page page-container">
    <section class="detail-hero">
      <div class="detail-hero-main">
        <div class="detail-hero-title-row">
          <h1 class="detail-hero-title">{{ pageTitle }}</h1>
          <a-tag color="arcoblue" size="medium">{{ pagination.total }}</a-tag>
        </div>
        <p class="detail-hero-desc">
          {{ pageDesc }}
        </p>
      </div>
      <div class="detail-hero-actions">
        <a-button @click="goInbox">通知</a-button>
        <PermAction v-if="!isOps" code="flow.secret:provision_platform_ci">
          <template #default="{ disabled }">
            <a-tooltip v-if="provisionCiBlockReason || disabled" :content="provisionCiTooltip(disabled)">
              <span class="disabled-btn-wrap">
                <a-button
                  :disabled="disabled || !!provisionCiBlockReason || provisioningCiRefs"
                  :loading="provisioningCiRefs"
                  @click="confirmProvisionPlatformCi"
                >
                  开通平台 CI
                </a-button>
              </span>
            </a-tooltip>
            <a-button
              v-else
              :loading="provisioningCiRefs"
              @click="confirmProvisionPlatformCi"
            >
              开通平台 CI
            </a-button>
          </template>
        </PermAction>
        <PermAction v-if="isOps || isSystemNs" code="flow.secret:manage">
          <template #default="{ disabled }">
            <a-dropdown trigger="click" position="br" :disabled="disabled">
              <a-button :disabled="disabled">
                CI 凭据
                <icon-down style="margin-left: 4px" />
              </a-button>
              <template #content>
                <a-doption
                  v-for="preset in ciSecretPresets"
                  :key="preset.id"
                  @click="goCreateCiPreset(preset)"
                >
                  <div class="ci-secret-option">
                    <div class="ci-secret-option-title">{{ preset.title }}</div>
                    <div class="ci-secret-option-hint">{{ preset.hint }}</div>
                  </div>
                </a-doption>
              </template>
            </a-dropdown>
          </template>
        </PermAction>
        <PermAction code="flow.secret:manage">
          <template #default="{ disabled }">
            <a-button type="primary" :disabled="disabled" @click="goCreate">
              <template #icon><icon-plus /></template>
              {{ createLabel }}
            </a-button>
          </template>
        </PermAction>
      </div>
    </section>

    <div class="list-body">
      <!-- 页级说明：放在工作卡外，避免 Tip + 指标 + 工具栏挤在同一白底里 -->
      <div class="list-lead">
        <a-alert type="info" show-icon class="cred-hub-banner">
          <div class="cred-hub-banner-row">
            <p class="cred-hub-banner-text">
              本列表属于项目「凭证中心」的数据密钥域（{{ isOps ? '运维 ops' : '交付 delivery' }}）。引用请使用标准语法
              <code>${secret:name}</code>
              ；与 Service Account API Key（身份凭证）分存，不可互换。
            </p>
            <a-link v-if="hubProjectId" class="cred-hub-banner-link" @click="goCredentialsHub">
              打开项目凭证中心
            </a-link>
          </div>
        </a-alert>
        <a-alert
          v-if="vaultHealthHint"
          :type="vaultHealthHintType"
          show-icon
          class="cred-hub-banner"
        >
          <div class="cred-hub-banner-row">
            <p class="cred-hub-banner-text">{{ vaultHealthHint }}</p>
            <a-link
              class="cred-hub-banner-link"
              :loading="vaultStatusRefreshing"
              @click="refreshVaultStatus"
            >
              重新探测
            </a-link>
          </div>
        </a-alert>
      </div>

      <div class="list-panel page-panel">
        <div v-if="lifecycleStats" class="lifecycle-stats">
          <button
            type="button"
            class="lifecycle-stat"
            :class="{ active: filterExpiry === 'remind' }"
            @click="quickFilterExpiry('remind')"
          >
            <span class="lifecycle-stat-num">{{ lifecycleStats.expiry_remind || 0 }}</span>
            <span class="lifecycle-stat-label">临期</span>
          </button>
          <button
            type="button"
            class="lifecycle-stat is-danger"
            :class="{ active: filterExpiry === 'overdue' }"
            @click="quickFilterExpiry('overdue')"
          >
            <span class="lifecycle-stat-num">{{ lifecycleStats.expiry_overdue || 0 }}</span>
            <span class="lifecycle-stat-label">已过期</span>
          </button>
          <div class="lifecycle-stat is-muted">
            <span class="lifecycle-stat-num">{{ lifecycleStats.pending_stale || 0 }}</span>
            <span class="lifecycle-stat-label">待补值滞留</span>
          </div>
          <div class="lifecycle-stat is-muted">
            <span class="lifecycle-stat-num">{{ lifecycleStats.rotation_abnormal || 0 }}</span>
            <span class="lifecycle-stat-label">轮转异常</span>
          </div>
          <div class="lifecycle-stat is-muted">
            <span class="lifecycle-stat-num">{{ notifyOkRateLabel }}</span>
            <span class="lifecycle-stat-label">近7日投递成功率</span>
          </div>
        </div>
        <div class="list-toolbar">
          <a-input-search
            v-model="searchKey"
            placeholder="搜索密钥名称或描述"
            allow-clear
            class="search-input"
            @search="handleSearch"
            @press-enter="handleSearch"
            @clear="handleSearch"
          />
          <a-space :size="12">
            <a-select
              v-model="filterKind"
              placeholder="用途类型"
              allow-clear
              style="width: 160px"
              @change="handleSearch"
            >
              <a-option
                v-for="opt in SECRET_KIND_OPTIONS"
                :key="opt.value"
                :value="opt.value"
              >
                {{ opt.label }}
              </a-option>
            </a-select>
            <a-select
              v-model="filterLevel"
              placeholder="安全等级"
              allow-clear
              style="width: 140px"
              @change="handleSearch"
            >
              <a-option
                v-for="opt in SECRET_SECURITY_LEVEL_OPTIONS"
                :key="opt.value"
                :value="opt.value"
              >
                {{ opt.label }}
              </a-option>
            </a-select>
            <a-select
              v-model="filterExpiry"
              placeholder="到期状态"
              allow-clear
              style="width: 140px"
              @change="handleSearch"
            >
              <a-option
                v-for="opt in SECRET_LIFECYCLE_EXPIRY_STATE_OPTIONS"
                :key="opt.value"
                :value="opt.value"
              >
                {{ opt.label }}
              </a-option>
            </a-select>
            <a-select
              v-model="filterRotationStatus"
              placeholder="轮转结果"
              allow-clear
              style="width: 140px"
              @change="handleSearch"
            >
              <a-option value="failed">轮转失败</a-option>
              <a-option value="incomplete">轮转空转</a-option>
              <a-option value="succeeded">轮转成功</a-option>
            </a-select>
            <a-select
              v-model="filterEngine"
              placeholder="存储引擎"
              allow-clear
              style="width: 150px"
              @change="handleSearch"
            >
              <a-option
                v-for="opt in SECRET_ENCRYPT_TYPE_OPTIONS.filter((o) => !o.disabled)"
                :key="opt.value"
                :value="opt.value"
              >
                {{ opt.label }}
              </a-option>
            </a-select>
            <a-button @click="resetFilters">
              <template #icon><icon-refresh /></template>
              重置
            </a-button>
          </a-space>
        </div>

        <a-spin :loading="loading" class="table-spin">
          <div class="list-table-wrap">
            <a-table
              :columns="columns"
              :data="secretList"
              :pagination="false"
              row-key="id"
              class="secret-table"
            >
              <template #secret_name="{ record }">
                <div class="name-cell">
                  <a class="primary-link" href="javascript:;" @click.prevent="goDetail(record)">
                    {{ record.secret_name }}
                  </a>
                </div>
              </template>

              <template #secret_kind="{ record }">
                <a-space :size="4">
                  <a-tag size="small" color="cyan">
                    {{ secretKindLabel(resolveSecretKind(record)) }}
                  </a-tag>
                  <a-tag v-if="isManagedPlatformCiRef(record)" size="small" color="purple">
                    平台托管
                  </a-tag>
                </a-space>
              </template>

              <template #security_level="{ record }">
                <a-tag size="small" :color="secretSecurityLevelColor(record.security_level)">
                  {{ secretSecurityLevelLabel(record.security_level) }}
                </a-tag>
              </template>

              <template #version="{ record }">
                <span class="version-text">v{{ record.current_version || 1 }}</span>
              </template>

              <template #storage="{ record }">
                <a-tag
                  size="small"
                  :color="
                    String(record.storage_policy?.engine || '').toLowerCase() === 'vault'
                      ? 'purple'
                      : 'gray'
                  "
                >
                  {{ storageEngineLabel(record.storage_policy?.engine) }}
                </a-tag>
              </template>

              <template #access="{ record }">
                <a-tag size="small" :color="record.access_policy?.mode === 'open' ? 'orangered' : 'arcoblue'">
                  {{ accessModeLabel(record.access_policy?.mode) }}
                </a-tag>
              </template>

              <template #rotation="{ record }">
                <a-space :size="4">
                  <a-tag
                    size="small"
                    :color="record.rotation_policy?.mode === 'automatic' ? 'green' : 'gray'"
                  >
                    {{ rotationModeLabel(record.rotation_policy?.mode) }}
                  </a-tag>
                  <a-tag
                    v-if="record.lifecycle_summary?.expiry_state === 'remind' || record.lifecycle_summary?.expiry_state === 'overdue'"
                    size="small"
                    :color="secretExpiryStateColor(record.lifecycle_summary.expiry_state)"
                  >
                    {{ secretExpiryStateLabel(record.lifecycle_summary.expiry_state) }}
                  </a-tag>
                  <a-tag
                    v-if="['failed', 'incomplete'].includes(String(record.rotation_policy?.last_rotation_status || ''))"
                    size="small"
                    color="red"
                  >
                    {{
                      record.rotation_policy?.last_rotation_status === 'incomplete'
                        ? '轮转空转'
                        : '轮转失败'
                    }}
                  </a-tag>
                </a-space>
              </template>

              <template #status="{ record }">
                <a-badge
                  :status="secretStatusBadge(record.secret_status?.status)"
                  :text="secretStatusLabel(record.secret_status?.status)"
                />
              </template>

              <template #create_at="{ record }">
                {{ formatTime(record.update_at || record.create_at) }}
              </template>

              <template #actions="{ record }">
                <div class="actions-cell">
                  <a-space :size="4">
                    <PermAction code="flow.secret:manage">
                      <template #default="{ disabled }">
                        <a-button type="text" size="small" :disabled="disabled" @click="goEdit(record)">
                          <template #icon><icon-edit /></template>
                          编辑
                        </a-button>
                      </template>
                    </PermAction>
                    <a-dropdown trigger="click" position="br">
                      <a-button type="text" size="small" class="actions-more-trigger" title="更多">
                        <template #icon><icon-more-vertical /></template>
                      </a-button>
                      <template #content>
                        <PermAction code="flow.secret:manage">
                          <template #default="{ disabled }">
                            <a-doption :disabled="disabled" @click="confirmDelete(record)">
                              <span class="actions-more-item actions-more-danger">
                                <icon-delete />
                                删除
                              </span>
                            </a-doption>
                          </template>
                        </PermAction>
                      </template>
                    </a-dropdown>
                  </a-space>
                </div>
              </template>

              <template #empty>
                <a-empty :description="emptyDesc">
                  <a-button type="primary" @click="goCreate">
                    <template #icon><icon-plus /></template>
                    {{ emptyCreateLabel }}
                  </a-button>
                </a-empty>
              </template>
            </a-table>
          </div>
        </a-spin>

        <div v-if="pagination.total > pagination.pageSize" class="list-pagination">
          <a-pagination
            v-model:current="pagination.current"
            :total="pagination.total"
            :page-size="pagination.pageSize"
            show-total
            show-jumper
            @change="handlePageChange"
          />
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Message, Modal } from '@arco-design/web-vue'
import { IconPlus, IconRefresh, IconEdit, IconMoreVertical, IconDelete, IconDown } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import { useSecretDomain } from '@/composables/useSecretDomain'
import {
  SECRET_KIND_OPTIONS,
  SECRET_SECURITY_LEVEL_OPTIONS,
  SECRET_ENCRYPT_TYPE_OPTIONS,
  SECRET_LIFECYCLE_EXPIRY_STATE_OPTIONS,
  SECRET_VAULT_CONFIGURED,
  SECRET_VAULT_HEALTHY,
  SECRET_VAULT_ADDRESS,
  CI_SECRET_PRESETS,
  PLATFORM_CI_SECRET_NAMES,
  accessModeLabel,
  ensureSecretCatalog,
  isManagedPlatformCiRef,
  provisionPlatformCiCredentialRefs,
  resolveSecretKind,
  rotationModeLabel,
  secretKindLabel,
  secretSecurityLevelColor,
  secretSecurityLevelLabel,
  secretStatusBadge,
  secretStatusLabel,
  secretExpiryStateColor,
  secretExpiryStateLabel,
  storageEngineLabel,
} from '@/utils/secret'
import { SYSTEM_NS_CODE } from '@/utils/namespace'
import PermAction from '@/components/PermAction.vue'
import token from '@/stores/token'

const route = useRoute()
const router = useRouter()
const { domain, routes, isOps } = useSecretDomain()

const hubProjectId = ref('')
const vaultStatusRefreshing = ref(false)
const vaultLive = reactive({
  configured: false,
  healthy: false,
  address: '',
  message: '',
})

const syncVaultLiveFromCatalog = () => {
  vaultLive.configured = !!SECRET_VAULT_CONFIGURED.value
  vaultLive.healthy = !!SECRET_VAULT_HEALTHY.value
  vaultLive.address = String(SECRET_VAULT_ADDRESS.value || '')
  vaultLive.message = ''
}

const vaultHealthHint = computed(() => {
  if (!vaultLive.configured) return ''
  // 健康时不打断列表；仅在不可达时提示
  if (vaultLive.healthy) return ''
  const addr = vaultLive.address ? `（${vaultLive.address}）` : ''
  const detail = vaultLive.message ? `：${vaultLive.message}` : ''
  return `Vault 已配置但当前不可达${addr}${detail}。该引擎密钥读写可能失败，请检查网络与认证。`
})
const vaultHealthHintType = computed(() => 'warning')

const lifecycleStats = ref(null)
const notifyOkRateLabel = computed(() => {
  const rate = lifecycleStats.value?.notify_delivery_ok_rate_7d
  if (rate == null || Number.isNaN(Number(rate))) return '—'
  return `${Math.round(Number(rate) * 100)}%`
})

const loadLifecycleStats = async () => {
  try {
    const ns = String(route.query.namespace || '').trim()
    lifecycleStats.value = await API.flow.SecretLifecycleStats({
      domain: domain.value,
      namespace: ns || undefined,
    })
  } catch {
    lifecycleStats.value = null
  }
}

const quickFilterExpiry = (state) => {
  filterExpiry.value = filterExpiry.value === state ? undefined : state
  handleSearch()
}

const refreshVaultStatus = async () => {
  vaultStatusRefreshing.value = true
  try {
    const st = await API.flow.SecretStorageStatus({ refresh: true })
    vaultLive.configured = !!st?.vault_configured
    vaultLive.healthy = !!st?.vault_healthy
    vaultLive.address = String(st?.vault_address || '')
    vaultLive.message = String(st?.vault_message || '')
    SECRET_VAULT_CONFIGURED.value = vaultLive.configured
    SECRET_VAULT_HEALTHY.value = vaultLive.healthy
    SECRET_VAULT_ADDRESS.value = vaultLive.address
    Message.success(vaultLive.healthy ? 'Vault 探测成功' : 'Vault 仍不可达')
  } catch (e) {
    Message.error(e?.message || 'Vault 状态探测失败')
  } finally {
    vaultStatusRefreshing.value = false
  }
}

const resolveHubProject = async () => {
  const code = String(route.query.namespace || token.value?.namespace_name || '').trim()
  if (!code) {
    hubProjectId.value = ''
    return
  }
  try {
    const list = await API.mcenter.MyNamespaceList()
    const items = list?.items || list || []
    const hit = (Array.isArray(items) ? items : []).find((n) => n.code === code || n.name === code)
    hubProjectId.value = hit?.id ? String(hit.id) : ''
  } catch {
    hubProjectId.value = ''
  }
}

const goCredentialsHub = () => {
  if (!hubProjectId.value) return
  router.push({
    name: 'ProjectDetail',
    params: { id: hubProjectId.value },
    query: { tab: 'credentials' },
  })
}

const pageTitle = computed(() => (isOps.value ? '密钥管理' : '凭证管理'))
const pageDesc = computed(() =>
  isOps.value
    ? '统一管理应用配置、公共设施与环境所用密钥；按用途类型与安全等级分类管控，密钥值加密存储且不回显'
    : '管理 Job / 流水线凭证；业务空间用「开通平台 CI」生成托管引用（不可改绑），系统空间维护密文与 Share',
)

const currentNamespace = computed(() =>
  String(route.query.namespace || token.value?.namespace_name || '').trim(),
)
const isSystemNs = computed(() => currentNamespace.value === SYSTEM_NS_CODE)
const provisionCiBlockReason = computed(() => {
  if (isSystemNs.value) {
    return '系统空间请直接维护平台 CI 凭据并配置跨空间共享，无需创建引用'
  }
  return ''
})
const provisioningCiRefs = ref(false)

const provisionCiTooltip = (permDisabled) => {
  if (provisionCiBlockReason.value) return provisionCiBlockReason.value
  if (permDisabled) return '无开通平台 CI 权限（flow.secret:provision_platform_ci）'
  return ''
}
const createLabel = computed(() => (isOps.value ? '新建密钥' : '新建 Secret'))
const emptyDesc = computed(() => (isOps.value ? '暂无密钥' : '暂无 Secret'))
const emptyCreateLabel = computed(() => (isOps.value ? '创建第一个密钥' : '创建第一个 Secret'))
const entityLabel = computed(() => (isOps.value ? '密钥' : 'Secret'))

const loading = ref(false)
const secretList = ref([])
const allSecrets = ref([])
const searchKey = ref(String(route.query.keywords || '') || '')
const filterKind = ref(String(route.query.kind || '') || undefined)
const filterLevel = ref(undefined)
const filterEngine = ref(undefined)
const filterExpiry = ref(undefined)
const filterRotationStatus = ref(undefined)

const pagination = reactive({
  current: 1,
  pageSize: 10,
  total: 0,
})

const columns = [
  { title: '名称', slotName: 'secret_name', width: 160 },
  { title: '用途', slotName: 'secret_kind', width: 110 },
  { title: '等级', slotName: 'security_level', width: 100 },
  { title: '版本', slotName: 'version', width: 72, align: 'center' },
  { title: '存储', slotName: 'storage', width: 120 },
  { title: '访问', slotName: 'access', width: 88 },
  { title: '轮转/到期', slotName: 'rotation', width: 140 },
  { title: '描述', dataIndex: 'secret_desc', ellipsis: true, tooltip: true },
  { title: '状态', slotName: 'status', width: 90, align: 'center' },
  { title: '更新时间', slotName: 'create_at', width: 160 },
  { title: '操作', slotName: 'actions', width: 112, align: 'center' },
]

const formatTime = (time) => {
  if (!time) return '-'
  return new Date(time).toLocaleString('zh-CN')
}

const applyFilters = () => {
  let filtered = [...allSecrets.value]

  if (searchKey.value) {
    const key = searchKey.value.toLowerCase()
    filtered = filtered.filter(
      (item) =>
        item.secret_name?.toLowerCase().includes(key) ||
        item.secret_desc?.toLowerCase().includes(key),
    )
  }
  if (filterKind.value) {
    filtered = filtered.filter((item) => resolveSecretKind(item) === filterKind.value)
  }
  if (filterLevel.value) {
    filtered = filtered.filter((item) => (item.security_level || 'l1') === filterLevel.value)
  }
  if (filterEngine.value) {
    const eng = String(filterEngine.value).toLowerCase()
    filtered = filtered.filter(
      (item) => String(item.storage_policy?.engine || 'application').toLowerCase() === eng,
    )
  }
  if (filterExpiry.value) {
    filtered = filtered.filter(
      (item) => String(item.lifecycle_summary?.expiry_state || 'none') === filterExpiry.value,
    )
  }
  if (filterRotationStatus.value) {
    filtered = filtered.filter(
      (item) =>
        String(item.rotation_policy?.last_rotation_status || '') === filterRotationStatus.value,
    )
  }

  pagination.total = filtered.length
  const start = (pagination.current - 1) * pagination.pageSize
  secretList.value = filtered.slice(start, start + pagination.pageSize)
}

const loadSecrets = async () => {
  try {
    loading.value = true
    const ns = String(route.query.namespace || '').trim()
    const resp = await API.flow.SecretList({
      page_size: 1000,
      page_number: 1,
      domain: domain.value,
      namespace: ns || undefined,
      keywords: searchKey.value || undefined,
      label_kind: filterKind.value || undefined,
      security_level: filterLevel.value || undefined,
      expiry_state: filterExpiry.value || undefined,
      last_rotation_status: filterRotationStatus.value || undefined,
    })
    allSecrets.value = resp?.items || []
    applyFilters()
    loadLifecycleStats()
  } finally {
    loading.value = false
  }
}

const handleSearch = () => {
  pagination.current = 1
  loadSecrets()
}

const resetFilters = () => {
  searchKey.value = ''
  filterKind.value = undefined
  filterLevel.value = undefined
  filterEngine.value = undefined
  filterExpiry.value = undefined
  filterRotationStatus.value = undefined
  handleSearch()
}

const handlePageChange = (page) => {
  pagination.current = page
  applyFilters()
}

const goCreate = () => {
  router.push({
    name: routes.value.create,
    query: filterKind.value ? { kind: filterKind.value } : undefined,
  })
}

const ciSecretPresets = CI_SECRET_PRESETS

const goCreateCiPreset = (preset) => {
  router.push({
    name: routes.value.create,
    query: { ...(preset?.query || {}) },
  })
}

const confirmProvisionPlatformCi = () => {
  if (provisionCiBlockReason.value || provisioningCiRefs.value) return
  const names = PLATFORM_CI_SECRET_NAMES.join('、')
  Modal.confirm({
    title: '开通平台 CI',
    content: `将为本空间幂等开通托管引用（${names}）：本地无密文、禁止改绑；若已有同名非托管凭证则跳过。请确认系统空间已创建并 Share 这些凭据。`,
    okText: '开始开通',
    cancelText: '取消',
    onOk: () => runProvisionPlatformCi(),
  })
}

const runProvisionPlatformCi = async () => {
  if (provisionCiBlockReason.value || provisioningCiRefs.value) return
  provisioningCiRefs.value = true
  try {
    const result = await provisionPlatformCiCredentialRefs({
      domain: domain.value,
    })
    const parts = []
    if (result.created.length) parts.push(`已创建 ${result.created.join('、')}`)
    if (result.upgraded?.length) parts.push(`已托管化 ${result.upgraded.join('、')}`)
    if (result.skipped.length) parts.push(`跳过 ${result.skipped.join('；')}`)
    if (result.missing.length) {
      parts.push(
        `未找到可引用目标：${result.missing.join('、')}（请先在系统空间创建并授权共享）`,
      )
    }
    if (result.failed.length) {
      parts.push(
        `失败：${result.failed.map((f) => `${f.name}（${f.message}）`).join('；')}`,
      )
    }
    if (!parts.length) {
      Message.info('没有需要处理的平台 CI 凭据')
    } else if (result.failed.length || result.missing.length) {
      Message.warning({ content: parts.join('。'), duration: 8000 })
    } else {
      Message.success({ content: parts.join('。'), duration: 6000 })
    }
    if (result.created.length || result.upgraded?.length) await loadSecrets()
  } catch (e) {
    Message.error(e?.message || '开通平台 CI 失败')
  } finally {
    provisioningCiRefs.value = false
  }
}

const goInbox = () => {
  router.push({ name: routes.value.inbox })
}

const goDetail = (record) => {
  router.push({ name: routes.value.detail, params: { id: record.id } })
}

const goEdit = (record) => {
  router.push({ name: routes.value.edit, params: { id: record.id } })
}

const confirmDelete = (record) => {
  Modal.warning({
    title: '确认删除',
    content: `确定要删除${entityLabel.value}「${record.secret_name}」吗？此操作不可恢复。`,
    hideCancel: false,
    onOk: () => handleDelete(record.id),
  })
}

const handleDelete = async (id) => {
  await API.flow.DeleteSecret(id)
  Message.success(`${entityLabel.value}已删除`)
  await loadSecrets()
}

onMounted(async () => {
  await ensureSecretCatalog()
  syncVaultLiveFromCatalog()
  await Promise.all([loadSecrets(), resolveHubProject()])
})

// 研发交付 / 运维部署复用同一组件，切换路由时必须按 domain 重拉，避免沿用上一入口缓存列表
watch(domain, async () => {
  searchKey.value = String(route.query.keywords || '') || ''
  filterKind.value = String(route.query.kind || '') || undefined
  filterLevel.value = undefined
  filterEngine.value = undefined
  filterExpiry.value = undefined
  filterRotationStatus.value = undefined
  pagination.current = 1
  allSecrets.value = []
  secretList.value = []
  await loadSecrets()
})
</script>

<style scoped>
.table-spin {
  display: block;
  width: 100%;
  min-height: 280px;
}

.disabled-btn-wrap {
  display: inline-flex;
}

.ci-secret-option {
  max-width: 320px;
  padding: 2px 0;
}

.ci-secret-option-title {
  font-size: 13px;
  line-height: 20px;
  color: var(--color-text-1);
}

.ci-secret-option-hint {
  margin-top: 2px;
  font-size: 12px;
  line-height: 18px;
  color: var(--color-text-3);
  white-space: normal;
}

/* Tip 区：画布上独立，与工作卡（list-panel）拉开 */
.list-lead {
  display: flex;
  flex-direction: column;
  gap: 8px;
  margin-bottom: 20px;
}

.cred-hub-banner {
  margin: 0;
}

.cred-hub-banner-row {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 16px;
  min-width: 0;
}

.cred-hub-banner-text {
  margin: 0;
  min-width: 0;
  flex: 1;
  line-height: 1.55;
  text-wrap: pretty;
}

.cred-hub-banner-link {
  flex-shrink: 0;
  white-space: nowrap;
  line-height: 1.55;
}

/* 指标格：等分铺满，白底细边（对齐 DetailTabMetricChip 表面，去掉灰底嵌套） */
.lifecycle-stats {
  display: grid;
  grid-template-columns: repeat(5, minmax(0, 1fr));
  gap: 12px;
  margin: 0 0 16px;
}

.lifecycle-stat {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  min-width: 0;
  padding: 12px 14px;
  border: 1px solid var(--color-border-2);
  background: var(--color-bg-1, #fff);
  cursor: default;
  text-align: left;
}

button.lifecycle-stat {
  cursor: pointer;
}

button.lifecycle-stat:hover,
button.lifecycle-stat.active {
  border-color: rgb(var(--primary-6));
  background: var(--color-primary-light-1);
}

.lifecycle-stat.is-danger .lifecycle-stat-num {
  color: rgb(var(--danger-6));
}

.lifecycle-stat-num {
  font-size: 18px;
  font-weight: 600;
  line-height: 1.3;
  color: var(--color-text-1);
  font-variant-numeric: tabular-nums;
}

.lifecycle-stat-label {
  margin-top: 2px;
  font-size: 12px;
  color: var(--color-text-3);
}

.secret-table :deep(.arco-table-th:last-child),
.secret-table :deep(.arco-table-td:last-child) {
  text-align: center;
}

.actions-cell {
  display: flex;
  justify-content: center;
  align-items: center;
}

.name-cell {
  display: flex;
  align-items: center;
  gap: 8px;
}

.version-text {
  font-variant-numeric: tabular-nums;
  color: var(--color-text-2);
}

@media (max-width: 1100px) {
  .lifecycle-stats {
    grid-template-columns: repeat(3, minmax(0, 1fr));
  }
}

@media (max-width: 768px) {
  .cred-hub-banner-row {
    flex-direction: column;
    gap: 8px;
  }

  .lifecycle-stats {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }

  .list-toolbar {
    flex-direction: column;
    align-items: stretch;
  }

  .list-toolbar .search-input {
    max-width: none;
  }
}
</style>
