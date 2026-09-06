<template>
  <div class="list-hero-page page-container">
    <section class="detail-hero">
      <div class="detail-hero-main">
        <div class="detail-hero-title-row">
          <h1 class="detail-hero-title">访问令牌</h1>
          <a-tag color="arcoblue" size="medium">{{ credentials.length }}</a-tag>
        </div>
        <p class="detail-hero-desc">
          个人访问令牌（PAT）绑定当前登录用户，与工作空间无关。CI / 脚本自动化请到项目空间「服务账号」创建 Service Account。
        </p>
      </div>
      <div class="detail-hero-actions">
        <a-space>
          <a-button @click="goProjects">项目空间</a-button>
          <a-tooltip
            :content="createBlockReason || createDisabledTip"
            :disabled="!createBlockReason"
          >
            <span class="hero-action-wrap">
              <a-button
                type="primary"
                :disabled="!!createBlockReason"
                @click="openCreate"
              >
                <template #icon><icon-plus /></template>
                创建 PAT
              </a-button>
            </span>
          </a-tooltip>
        </a-space>
      </div>
    </section>

    <div class="list-body">
      <div class="list-panel page-panel">
        <a-alert
          v-if="denied"
          type="warning"
          class="cred-alert"
          show-icon
          title="当前账号暂无访问令牌能力"
        >
          需要全局能力「管理个人凭证」（mcenter.token_credential:manage）。内置「普通用户」角色已包含；可前往「我的申请」申请全局 user 角色。
          <template #action>
            <a-button type="text" size="small" @click="goApply">去申请</a-button>
          </template>
        </a-alert>
        <a-alert
          v-else-if="profileLoaded && !enabledApi"
          type="warning"
          class="cred-alert"
          show-icon
        >
          当前账号未开启「接口调用」（enabled_api），请联系管理员在用户管理中开启后再创建令牌。
        </a-alert>
        <a-alert v-if="!denied" type="info" class="cred-alert" show-icon>
          历史 API Token 仍可在此查看与撤销；新发 API Key 仅支持 Service Account。
        </a-alert>

        <div v-if="!denied" class="cred-summary">
          <div class="cred-metric">
            <div class="cred-metric-label">有效 PAT</div>
            <div class="cred-metric-value">{{ activePatCount }}</div>
          </div>
          <div class="cred-metric">
            <div class="cred-metric-label">历史 API Token</div>
            <div class="cred-metric-value">{{ legacyApiCount }}</div>
          </div>
          <div class="cred-metric">
            <div class="cred-metric-label">已撤销</div>
            <div class="cred-metric-value">{{ revokedCount }}</div>
          </div>
        </div>

        <a-spin :loading="loading">
          <a-table
            v-if="!denied"
            :data="credentials"
            :pagination="false"
            row-key="id"
            :bordered="false"
          >
            <template #columns>
              <a-table-column title="名称" :width="180">
                <template #cell="{ record }">
                  <div class="name-cell">
                    <span class="name-main">{{ record.name }}</span>
                  </div>
                </template>
              </a-table-column>
              <a-table-column title="类型" :width="140">
                <template #cell="{ record }">
                  <a-tag :color="record.kind === 'pat' ? 'orangered' : 'green'" size="small">
                    {{ kindLabel(record.kind) }}
                  </a-tag>
                </template>
              </a-table-column>
              <a-table-column title="令牌" data-index="access_token_masked" :width="180" />
              <a-table-column title="过期时间" :width="180">
                <template #cell="{ record }">
                  {{
                    record.kind === 'api_token'
                      ? '永不过期'
                      : formatTime(record.access_token_expired_at)
                  }}
                </template>
              </a-table-column>
              <a-table-column title="创建时间" :width="180">
                <template #cell="{ record }">
                  {{ formatTime(record.issue_at) }}
                </template>
              </a-table-column>
              <a-table-column title="状态" :width="100">
                <template #cell="{ record }">
                  <a-badge
                    :status="record.locked ? 'danger' : 'success'"
                    :text="record.locked ? '已撤销' : '有效'"
                  />
                </template>
              </a-table-column>
              <a-table-column title="操作" :width="100" align="center">
                <template #cell="{ record }">
                  <a-button
                    type="text"
                    status="danger"
                    :disabled="record.locked"
                    @click="handleRevoke(record)"
                  >
                    撤销
                  </a-button>
                </template>
              </a-table-column>
            </template>
            <template #empty>
              <a-empty description="暂无访问令牌">
                <a-tooltip :content="createBlockReason" :disabled="!createBlockReason">
                  <span class="hero-action-wrap">
                    <a-button type="primary" :disabled="!!createBlockReason" @click="openCreate">
                      <template #icon><icon-plus /></template>
                      创建第一个 PAT
                    </a-button>
                  </span>
                </a-tooltip>
              </a-empty>
            </template>
          </a-table>
          <a-empty v-else description="暂无法管理访问令牌" />
        </a-spin>
      </div>
    </div>

    <a-modal
      v-model:visible="createVisible"
      title="创建个人访问令牌 (PAT)"
      :footer="false"
      unmount-on-close
      :width="520"
      @cancel="createVisible = false"
    >
      <a-form :model="createForm" layout="vertical" class="create-form">
        <a-form-item label="名称" required>
          <a-input v-model="createForm.name" placeholder="如：本地脚本 / CI 同步" allow-clear />
        </a-form-item>
        <a-form-item label="有效期" required>
          <div class="expire-cards">
            <button
              v-for="opt in expireOptions"
              :key="opt.value"
              type="button"
              class="expire-card"
              :class="{ 'is-active': createForm.expire_days === opt.value }"
              @click="createForm.expire_days = opt.value"
            >
              <span class="expire-card-title">{{ opt.label }}</span>
              <span class="expire-card-desc">{{ opt.desc }}</span>
            </button>
          </div>
        </a-form-item>
      </a-form>
      <ModalSubmitFooter
        ok-text="创建令牌"
        :loading="createSubmitting"
        :block-reason="createModalBlockReason"
        @cancel="createVisible = false"
        @ok="handleCreate"
      />
    </a-modal>

    <a-modal
      v-model:visible="secretVisible"
      title="请立即复制令牌"
      :hide-cancel="true"
      ok-text="我已保存"
      @ok="secretVisible = false"
    >
      <a-alert type="warning" class="cred-alert" show-icon>
        令牌明文仅展示一次，关闭后无法再次查看完整内容。
      </a-alert>
      <div class="secret-box">
        <code>{{ createdSecret }}</code>
        <a-button type="primary" @click="copySecret">复制</a-button>
      </div>
    </a-modal>
  </div>
</template>

<script setup>
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { Message, Modal } from '@arco-design/web-vue'
import { IconPlus } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import ModalSubmitFooter from '@/components/ModalSubmitFooter.vue'
import { useAuthzStore } from '@/stores/authz'

const router = useRouter()
const authz = useAuthzStore()
const loading = ref(false)
const profileLoaded = ref(false)
const enabledApi = ref(false)
const denied = ref(false)
const credentials = ref([])
const createDisabledTip =
  '当前账号未开启「接口调用」，请联系管理员在「系统设置 → 用户管理」中开启后再创建令牌'
const noManageTip =
  '当前账号缺少「管理个人凭证」能力，请申请全局普通用户（user）角色'

const createVisible = ref(false)
const createSubmitting = ref(false)
const createForm = ref({
  name: '',
  expire_days: 30,
})
const secretVisible = ref(false)
const createdSecret = ref('')

const expireOptions = [
  { value: 7, label: '7 天', desc: '短期调试' },
  { value: 30, label: '30 天', desc: '常用推荐' },
  { value: 90, label: '90 天', desc: '季度脚本' },
  { value: 180, label: '180 天', desc: '半年任务' },
  { value: 365, label: '365 天', desc: '长期集成' },
]

const activePatCount = computed(
  () => credentials.value.filter((c) => c.kind === 'pat' && !c.locked).length,
)
const legacyApiCount = computed(
  () => credentials.value.filter((c) => c.kind === 'api_token' && !c.locked).length,
)
const revokedCount = computed(() => credentials.value.filter((c) => c.locked).length)

const canManage = computed(() => authz.hasPerm('mcenter.token_credential:manage'))

const createBlockReason = computed(() => {
  if (denied.value || (authz.loaded && !canManage.value)) return noManageTip
  if (profileLoaded.value && !enabledApi.value) return createDisabledTip
  return ''
})

const goApply = () => {
  router.push({ name: 'AccessRequestList', query: { mine: 'true', open: '1', role: 'user' } })
}

const createModalBlockReason = computed(() => {
  if (!createForm.value.name?.trim()) return '请填写令牌名称'
  if (!createForm.value.expire_days) return '请选择有效期'
  return ''
})

const kindLabel = (kind) => {
  if (kind === 'pat') return 'PAT'
  if (kind === 'api_token') return 'API Token（历史）'
  return kind || '-'
}

const formatTime = (time) => {
  if (!time) return '-'
  return new Date(time).toLocaleString('zh-CN')
}

const goProjects = () => {
  router.push({ name: 'ProjectList' })
}

const loadProfile = async () => {
  try {
    const profile = await API.mcenter.UserProfile()
    enabledApi.value = !!profile?.enabled_api
  } finally {
    profileLoaded.value = true
  }
}

const loadCredentials = async () => {
  if (authz.loaded && !canManage.value) {
    denied.value = true
    credentials.value = []
    return
  }
  try {
    loading.value = true
    denied.value = false
    const resp = await API.mcenter.CredentialList(
      { page_size: 100, page_number: 1 },
      { skipErrorMessage: true },
    )
    credentials.value = resp?.items || []
  } catch (e) {
    credentials.value = []
    if (e?.response?.status === 403) {
      denied.value = true
    } else {
      Message.error(e?.response?.data?.message || e?.message || '加载令牌失败')
    }
  } finally {
    loading.value = false
  }
}

const openCreate = () => {
  if (createBlockReason.value) {
    Message.warning(createBlockReason.value)
    return
  }
  createForm.value = {
    name: '',
    expire_days: 30,
  }
  createVisible.value = true
}

const handleCreate = async () => {
  if (createModalBlockReason.value) {
    Message.error(createModalBlockReason.value)
    return
  }
  try {
    createSubmitting.value = true
    const tk = await API.mcenter.CreateCredential({
      kind: 'pat',
      name: createForm.value.name.trim(),
      expire_ttl_second: Number(createForm.value.expire_days) * 24 * 3600,
    })
    createVisible.value = false
    createdSecret.value = tk?.access_token || ''
    secretVisible.value = true
    Message.success('创建成功')
    await loadCredentials()
  } finally {
    createSubmitting.value = false
  }
}

const copySecret = async () => {
  try {
    await navigator.clipboard.writeText(createdSecret.value)
    Message.success('已复制到剪贴板')
  } catch {
    Message.error('复制失败，请手动选中复制')
  }
}

const handleRevoke = (record) => {
  Modal.warning({
    title: '撤销令牌',
    content: `确认撤销「${record.name}」？撤销后立即失效。`,
    hideCancel: false,
    onOk: async () => {
      await API.mcenter.RevokeCredential(record.id)
      Message.success('已撤销')
      await loadCredentials()
    },
  })
}

onMounted(async () => {
  await Promise.all([loadProfile(), loadCredentials()])
})
</script>

<style scoped>
.hero-action-wrap {
  display: inline-block;
}

.cred-alert {
  margin-bottom: 12px;
}

.cred-summary {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 12px;
  margin-bottom: 16px;
}

.cred-metric {
  padding: 14px 16px;
  border: 1px solid var(--color-border-2);
  background: var(--color-bg-2);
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

.name-cell {
  min-width: 0;
}

.name-main {
  font-weight: 500;
  color: var(--color-text-1);
}

.create-form {
  margin-bottom: 8px;
}

.expire-cards {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 10px;
}

.expire-card {
  text-align: left;
  padding: 12px 14px;
  border: 1px solid var(--color-border-2);
  background: var(--color-bg-2);
  cursor: pointer;
}

.expire-card.is-active {
  border-color: rgb(var(--primary-6));
  background: var(--color-primary-light-1);
}

.expire-card-title {
  display: block;
  font-size: 13px;
  font-weight: 600;
  color: var(--color-text-1);
}

.expire-card-desc {
  display: block;
  margin-top: 4px;
  font-size: 12px;
  color: var(--color-text-3);
}

.secret-box {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-top: 12px;
  padding: 14px 16px;
  border: 1px solid var(--color-border-2);
  background: var(--color-fill-1);
  word-break: break-all;
}

.secret-box code {
  flex: 1;
  font-size: 13px;
}

@media (max-width: 768px) {
  .cred-summary,
  .expire-cards {
    grid-template-columns: 1fr;
  }
}
</style>
