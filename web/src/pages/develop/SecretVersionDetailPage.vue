<template>
  <div class="detail-hero-page page-container">
    <a-spin :loading="loading" class="detail-spin">
      <template v-if="version && secret">
        <section class="detail-hero">
          <a-button type="text" class="detail-hero-back" @click="goBack">
            <template #icon><icon-left /></template>
          </a-button>
          <div class="detail-hero-main">
            <div class="detail-hero-title-row">
              <h1 class="detail-hero-title">v{{ version.version }}</h1>
              <a-tag size="medium" :color="secretVersionStatusColor(version.status)">
                {{ secretVersionStatusLabel(version.status) }}
              </a-tag>
              <a-tag v-if="isCurrent" size="medium" color="green">使用中</a-tag>
            </div>
            <p class="detail-hero-desc">
              凭证「{{ secret.secret_name }}」的版本元数据；密钥值加密存储，管理端不回显明文。
            </p>
          </div>
          <div class="detail-hero-actions">
            <a-button
              v-if="!isCurrent"
              type="primary"
              :loading="rollbacking"
              @click="handleRollback"
            >
              回滚到此版本
            </a-button>
            <a-button @click="goSecretVersions">返回版本列表</a-button>
          </div>
        </section>

        <div class="detail-body">
          <div class="page-panel">
            <div class="detail-blocks">
              <section class="detail-block">
                <h3 class="detail-block-title">版本信息</h3>
                <div class="detail-fields">
                  <div class="detail-field">
                    <div class="detail-field-label">版本号</div>
                    <div class="detail-field-value">v{{ version.version }}</div>
                  </div>
                  <div class="detail-field">
                    <div class="detail-field-label">状态</div>
                    <div class="detail-field-value">
                      <a-tag size="small" :color="secretVersionStatusColor(version.status)">
                        {{ secretVersionStatusLabel(version.status) }}
                      </a-tag>
                    </div>
                  </div>
                  <div class="detail-field">
                    <div class="detail-field-label">操作人</div>
                    <div class="detail-field-value">{{ version.create_by || '-' }}</div>
                  </div>
                  <div class="detail-field">
                    <div class="detail-field-label">生成时间</div>
                    <div class="detail-field-value">{{ formatTime(version.create_at) }}</div>
                  </div>
                  <div v-if="version.backend_version" class="detail-field">
                    <div class="detail-field-label">Vault 版本</div>
                    <div class="detail-field-value">#{{ version.backend_version }}</div>
                  </div>
                  <div class="detail-field is-full">
                    <div class="detail-field-label">变更说明</div>
                    <div class="detail-field-value">
                      {{ secretVersionNoteLabel(version.note) || '-' }}
                    </div>
                  </div>
                  <div class="detail-field is-full">
                    <div class="detail-field-label">版本 ID</div>
                    <div class="detail-field-value">
                      <code>{{ version.id || '-' }}</code>
                    </div>
                  </div>
                </div>
              </section>

              <section class="detail-block">
                <h3 class="detail-block-title">关联凭证</h3>
                <div class="detail-fields">
                  <div class="detail-field">
                    <div class="detail-field-label">名称</div>
                    <div class="detail-field-value">
                      <a class="primary-link" href="javascript:;" @click.prevent="goSecretDetail">
                        {{ secret.secret_name }}
                      </a>
                    </div>
                  </div>
                  <div class="detail-field">
                    <div class="detail-field-label">当前生效版本</div>
                    <div class="detail-field-value">v{{ secret.current_version || '-' }}</div>
                  </div>
                  <div class="detail-field is-full">
                    <div class="detail-field-label">密钥值</div>
                    <div class="detail-field-value is-muted">******</div>
                  </div>
                </div>
              </section>

              <section class="detail-block">
                <h3 class="detail-block-title">回滚说明</h3>
                <p class="hint-text">
                  回滚不会删除历史版本，而是以该版本密文生成<strong>新的当前版本</strong>（版本号递增）。
                  仅「历史 / 已归档」版本可回滚；当前使用中版本无需回滚。
                </p>
              </section>
            </div>
          </div>
        </div>
      </template>
      <a-empty v-else-if="!loading" description="版本不存在或已删除" />
    </a-spin>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Message, Modal } from '@arco-design/web-vue'
import { IconLeft } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import { useFootprintBack } from '@/composables/useFootprintBack'
import { useSecretDomain } from '@/composables/useSecretDomain'
import {
  secretVersionNoteLabel,
  secretVersionStatusColor,
  secretVersionStatusLabel,
} from '@/utils/secret'

const route = useRoute()
const router = useRouter()
const secretId = computed(() => String(route.params.id || ''))
const versionNo = computed(() => Number(route.params.version || 0))
const { routes } = useSecretDomain()

const { goBack } = useFootprintBack({
  name: routes.value.detail,
  params: { id: String(route.params.id || '') },
  query: { tab: 'versions' },
})

const loading = ref(false)
const rollbacking = ref(false)
const secret = ref(null)
const version = ref(null)

const isCurrent = computed(() => String(version.value?.status || '').toLowerCase() === 'current')

const formatTime = (t) => {
  if (!t) return '-'
  const d = new Date(t)
  if (Number.isNaN(d.getTime())) return String(t)
  const pad = (n) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}`
}

const load = async () => {
  if (!secretId.value || !versionNo.value) return
  try {
    loading.value = true
    const [sec, ver] = await Promise.all([
      API.flow.SecretDetail(secretId.value),
      API.flow.SecretVersionDetail(secretId.value, versionNo.value),
    ])
    secret.value = sec
    version.value = ver
  } catch {
    secret.value = null
    version.value = null
  } finally {
    loading.value = false
  }
}

const goSecretDetail = () => {
  router.push({ name: routes.value.detail, params: { id: secretId.value } })
}

const goSecretVersions = () => {
  router.push({
    name: routes.value.detail,
    params: { id: secretId.value },
    query: { tab: 'versions' },
  })
}

const handleRollback = () => {
  if (!version.value || isCurrent.value) return
  Modal.confirm({
    title: `回滚到 v${version.value.version}？`,
    content: '将以该历史密文生成新的当前版本，不会删除历史记录。',
    okText: '确认回滚',
    onOk: async () => {
      try {
        rollbacking.value = true
        await API.flow.RollbackSecretVersion(secretId.value, {
          secret_id: secretId.value,
          version: version.value.version,
          note: `rollback from v${version.value.version}`,
        })
        Message.success('回滚成功')
        goSecretVersions()
      } finally {
        rollbacking.value = false
      }
    },
  })
}

onMounted(load)
</script>

<style scoped>
.detail-spin {
  display: block;
  width: 100%;
}

.hint-text {
  margin: 0;
  font-size: 13px;
  line-height: 1.65;
  color: var(--color-text-2);
}

.primary-link {
  color: rgb(var(--primary-6));
  text-decoration: none;
  font-weight: 500;
}

.primary-link:hover {
  color: rgb(var(--primary-5));
}
</style>
