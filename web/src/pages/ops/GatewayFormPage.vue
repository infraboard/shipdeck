<template>
  <div class="detail-hero-page page-container">
    <a-spin :loading="loading" class="form-spin">
      <section class="detail-hero">
        <a-button type="text" class="detail-hero-back" @click="goBack">
          <template #icon><icon-left /></template>
        </a-button>
        <div class="detail-hero-main">
          <div class="detail-hero-title-row">
            <h1 class="detail-hero-title">{{ heroTitle }}</h1>
            <a-tag :color="editMode ? 'orangered' : 'arcoblue'" size="medium">
              {{ editMode ? '编辑' : '新建' }}
            </a-tag>
            <a-tag color="cyan" size="medium">APISIX</a-tag>
          </div>
          <p class="detail-hero-desc">{{ heroDesc }}</p>
        </div>
        <div class="detail-hero-actions">
          <a-button @click="goBack">取消</a-button>
          <PermAction
            code="mdeploy.gateway:manage"
            :disabled="!!submitBlockReason"
            :block-reason="submitBlockReason"
          >
            <template #default="{ disabled }">
              <a-button type="primary" :disabled="disabled" :loading="submitting" @click="handleSubmit">
                {{ submitLabel }}
              </a-button>
            </template>
          </PermAction>
        </div>
      </section>

      <div class="detail-body">
        <div class="form-card page-panel">
          <p v-if="submitBlockReason" class="submit-block-hint">{{ submitBlockReason }}</p>
          <a-form :model="form" layout="vertical">
            <div class="form-section-title">归属</div>
            <div class="form-grid">
              <a-form-item label="环境" required class="is-full">
                <EnvSelectField
                  v-model="form.environment_id"
                  :disabled="editMode || envLocked"
                  placeholder="选择环境"
                />
              </a-form-item>
              <a-form-item label="名称" required>
                <a-input v-model="form.name" placeholder="如 prod-apisix" allow-clear />
              </a-form-item>
              <a-form-item label="引擎">
                <a-select v-model="form.engine" disabled>
                  <a-option
                    v-for="opt in GATEWAY_ENGINE_OPTIONS"
                    :key="opt.value"
                    :value="opt.value"
                  >
                    {{ opt.label }}
                  </a-option>
                </a-select>
              </a-form-item>
            </div>

            <div class="form-section-title">接入 Admin API</div>
            <p class="section-hint">
              关联 Token 类型 Secret（明文为 APISIX <code>X-API-KEY</code>），探测通过后再保存。
            </p>
            <div class="form-grid">
              <a-form-item label="Admin API Key Secret" class="is-full" required>
                <div class="secret-select-row">
                  <a-select
                    v-model="form.credential_secret_id"
                    placeholder="选择 Token Secret"
                    allow-clear
                    allow-search
                    :loading="secretLoading"
                    @change="onSecretChange"
                  >
                    <a-option
                      v-for="item in secretOptions"
                      :key="item.id"
                      :value="item.id"
                      :label="secretOptionLabel(item)"
                    >
                      {{ secretOptionLabel(item) }}
                      <span class="option-muted">{{ item.secret_desc || resolveSecretKind(item) }}</span>
                    </a-option>
                  </a-select>
                  <a-button :loading="secretLoading" @click="loadSecrets">刷新</a-button>
                  <a-tooltip :content="probeBlockReason || '探测 Admin API'">
                    <span class="disabled-btn-wrap">
                      <a-button
                        :loading="probing"
                        :disabled="!!probeBlockReason"
                        @click="probeAdmin"
                      >
                        检查连通性
                      </a-button>
                    </span>
                  </a-tooltip>
                </div>
                <a-alert
                  v-if="probeMessage"
                  class="probe-alert"
                  :type="probeConnected ? 'success' : 'error'"
                  :title="probeConnected ? 'Admin API 连通正常' : '探测失败'"
                  closable
                  @close="clearProbeFeedback"
                >
                  {{ probeMessage }}
                </a-alert>
                <template #extra>
                  可在
                  <router-link class="secret-link" :to="{ name: 'OpsSecretList' }" target="_blank">
                    密钥管理
                  </router-link>
                  中创建 Token。
                </template>
              </a-form-item>
              <a-form-item label="Admin 地址" required class="is-full">
                <a-input
                  v-model="form.address"
                  placeholder="http://apisix.prod.internal:9180"
                  allow-clear
                />
              </a-form-item>
              <a-form-item label="协议">
                <a-select v-model="form.protocol">
                  <a-option value="http">HTTP</a-option>
                  <a-option value="https">HTTPS</a-option>
                </a-select>
              </a-form-item>
              <a-form-item label="端口">
                <a-input-number v-model="form.port" :min="1" :max="65535" />
              </a-form-item>
              <a-form-item label="Dashboard" class="is-full">
                <a-input v-model="form.console_url" placeholder="可选控制台 URL" allow-clear />
              </a-form-item>
              <a-form-item label="健康检查 URL" class="is-full">
                <a-input
                  v-model="form.healthcheck_url"
                  placeholder="可选；缺省探测 Admin /apisix/admin/routes"
                  allow-clear
                />
                <template #extra>
                  可为绝对地址，或以 / 开头相对 Admin 主机；填写后连通性检查优先走此 URL。
                </template>
              </a-form-item>
              <a-form-item label="版本">
                <a-input
                  v-model="form.version"
                  placeholder="探测成功可自动回填"
                  allow-clear
                />
              </a-form-item>
            </div>

            <div class="form-section-title">数据面</div>
            <div class="form-grid">
              <a-form-item label="数据面 URL" class="is-full">
                <a-input
                  v-model="form.dataplane_url"
                  placeholder="https://api.example.com 或 http://host:9080"
                  allow-clear
                />
              </a-form-item>
              <a-form-item label="指标地址" class="is-full">
                <a-input
                  v-model="form.metrics_url"
                  placeholder="http://prom:9090 或 http://host:9091/apisix/prometheus/metrics"
                  allow-clear
                />
                <template #extra>
                  留空则尝试从数据面 URL 拼接 /apisix/prometheus/metrics；Prometheus（:9090 或 /api/v1）展示近 5 分钟 QPS。
                </template>
              </a-form-item>
            </div>

            <div class="form-section-title">共享范围</div>
            <div class="form-grid">
              <a-form-item label="共享模式" required>
                <a-select v-model="form.share_mode">
                  <a-option
                    v-for="opt in GATEWAY_SHARE_MODE_OPTIONS"
                    :key="opt.value"
                    :value="opt.value"
                  >
                    {{ opt.label }}
                  </a-option>
                </a-select>
                <template #extra>
                  {{ shareModeExtra }}
                </template>
              </a-form-item>
              <a-form-item
                v-if="form.share_mode === 'namespace'"
                label="绑定空间"
                class="is-full"
              >
                <a-input :model-value="boundNamespaceLabel" disabled />
                <template #extra>
                  空间独占绑定当前工作空间，登记后仅该空间可显式钉此网关；不会被环境默认 Pick。
                </template>
              </a-form-item>
              <a-form-item label="状态">
                <a-select v-model="form.status">
                  <a-option
                    v-for="opt in FACILITY_STATUS_OPTIONS"
                    :key="opt.value"
                    :value="opt.value"
                  >
                    {{ opt.label }}
                  </a-option>
                </a-select>
              </a-form-item>
              <a-form-item label="备注" class="is-full">
                <a-textarea v-model="form.note" :auto-size="{ minRows: 2, maxRows: 5 }" />
              </a-form-item>
            </div>
          </a-form>
        </div>
      </div>
    </a-spin>
  </div>
</template>

<script setup>
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Message } from '@arco-design/web-vue'
import { IconLeft } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import PermAction from '@/components/PermAction.vue'
import EnvSelectField from '@/components/EnvSelectField.vue'
import { useFootprintBack } from '@/composables/useFootprintBack'
import token from '@/stores/token'
import { FACILITY_STATUS_OPTIONS, ensureFacilityCatalog } from '@/utils/facility'
import {
  GATEWAY_ENGINE_OPTIONS,
  GATEWAY_SHARE_MODE_OPTIONS,
  emptyGatewayForm,
  ensureGatewayCatalog,
} from '@/utils/gateway'
import {
  ensureSecretInList,
  listGatewayCredentialSecrets,
  resolveSecretKind,
  secretOptionLabel,
} from '@/utils/secret'

const route = useRoute()
const router = useRouter()
const facilityId = computed(() => String(route.params.id || ''))
const editMode = computed(() => !!facilityId.value)
const envLocked = computed(() => !!String(route.query.environment_id || '').trim())

const { goBack } = useFootprintBack({ name: 'GatewayList' })

const loading = ref(false)
const submitting = ref(false)
const secretLoading = ref(false)
const probing = ref(false)
const probeConnected = ref(false)
const probeMessage = ref('')
const secretOptions = ref([])
const form = ref(emptyGatewayForm())

const currentNamespace = computed(() => token.value?.namespace_name || 'default')
const boundNamespaceLabel = computed(() => {
  if (editMode.value && form.value.namespace) return form.value.namespace
  return currentNamespace.value
})
const shareModeExtra = computed(() => {
  const hit = (GATEWAY_SHARE_MODE_OPTIONS || []).find((o) => o.value === form.value.share_mode)
  return hit?.desc || hit?.description || '默认公共：环境内唯一一套时可自动选用。'
})

const heroTitle = computed(() => {
  if (editMode.value) return form.value.name || '编辑网关'
  return '新建网关'
})
const heroDesc = computed(() =>
  editMode.value
    ? '更新 Admin 地址、凭证与共享范围；路由表只读，切流请去发布会话。'
    : '登记环境入口网关。默认公共共享；需要隔离时可改为当前空间独占。',
)
const submitLabel = computed(() => (editMode.value ? '保存更改' : '创建网关'))

const probeBlockReason = computed(() => {
  if (!form.value.credential_secret_id) return '请先选择 Admin API Key Secret'
  if (!String(form.value.address || '').trim()) return '请填写 Admin API 地址'
  return ''
})

const submitBlockReason = computed(() => {
  if (!form.value.environment_id) return '请选择环境'
  if (!String(form.value.name || '').trim()) return '请填写网关名称'
  if (!String(form.value.address || '').trim()) return '请填写 Admin API 地址'
  if (!form.value.credential_secret_id) return '请选择 Admin API Key Secret'
  if (!editMode.value && !probeConnected.value) return '请先完成 Admin API 连通性检查'
  return ''
})

const loadSecrets = async () => {
  secretLoading.value = true
  try {
    const items = await listGatewayCredentialSecrets()
    secretOptions.value = await ensureSecretInList(items, form.value.credential_secret_id)
  } catch {
    secretOptions.value = await ensureSecretInList([], form.value.credential_secret_id)
  } finally {
    secretLoading.value = false
  }
}

const probeAdmin = async () => {
  if (probeBlockReason.value) {
    Message.warning(probeBlockReason.value)
    return
  }
  probing.value = true
  probeConnected.value = false
  probeMessage.value = ''
  try {
    const result = await API.mdeploy.ProbeGateway({
      facility_id: facilityId.value || undefined,
      environment_id: form.value.environment_id,
      address: form.value.address,
      credential_secret_id: form.value.credential_secret_id,
      facility_name: form.value.name,
      healthcheck_url: form.value.healthcheck_url || undefined,
    })
    probeConnected.value = !!result?.connected
    probeMessage.value = result?.message || (result?.connected ? '连通正常' : '探测失败')
    if (result?.connected && result?.version) {
      form.value.version = result.version
    }
    if (result?.connected) {
      Message.success(probeMessage.value)
    } else {
      Message.error(probeMessage.value)
    }
  } catch (err) {
    probeConnected.value = false
    probeMessage.value = err?.message || '探测请求失败'
    Message.error(probeMessage.value)
  } finally {
    probing.value = false
  }
}

const clearProbeFeedback = () => {
  probeMessage.value = ''
}

const onSecretChange = () => {
  probeConnected.value = false
  probeMessage.value = ''
}

const fillForm = (data) => {
  const mode = data.share_mode === 'dedicated' ? 'namespace' : data.share_mode || 'shared'
  form.value = {
    ...emptyGatewayForm(),
    ...data,
    environment_id: data.environment_id,
    namespace: data.namespace || '',
    port: data.port || 9180,
    engine: data.engine || 'apisix',
    share_mode: mode,
  }
}

const loadDetail = async () => {
  if (!editMode.value) {
    const envId = String(route.query.environment_id || '').trim()
    form.value = emptyGatewayForm()
    if (envId) form.value.environment_id = envId
    return
  }
  loading.value = true
  try {
    const data = await API.mdeploy.GatewayDetail(facilityId.value)
    fillForm(data || {})
    probeConnected.value = !!data?.probe?.connected
    probeMessage.value = data?.probe?.message || ''
  } finally {
    loading.value = false
  }
}

const handleSubmit = async () => {
  if (submitBlockReason.value) return
  const payload = {
    environment_id: form.value.environment_id,
    name: String(form.value.name || '').trim(),
    engine: form.value.engine || 'apisix',
    share_mode: form.value.share_mode,
    protocol: form.value.protocol,
    port: Number(form.value.port) || 9180,
    address: String(form.value.address || '').trim(),
    console_url: String(form.value.console_url || '').trim(),
    dataplane_url: String(form.value.dataplane_url || '').trim(),
    metrics_url: String(form.value.metrics_url || '').trim(),
    healthcheck_url: String(form.value.healthcheck_url || '').trim(),
    version: String(form.value.version || '').trim(),
    auth_type: 'token',
    credential_secret_id: form.value.credential_secret_id,
    status: form.value.status,
    enabled: form.value.enabled !== false,
    note: String(form.value.note || '').trim(),
  }
  submitting.value = true
  try {
    if (editMode.value) {
      await API.mdeploy.UpdateGateway(facilityId.value, payload)
      Message.success('已保存')
      router.replace({ name: 'GatewayDetail', params: { id: facilityId.value } })
    } else {
      const created = await API.mdeploy.CreateGateway(payload)
      Message.success('已创建')
      const id = created?.facility_id || created?.id
      if (id) router.replace({ name: 'GatewayDetail', params: { id } })
      else goBack()
    }
  } catch (err) {
    Message.error(err?.message || '保存失败')
  } finally {
    submitting.value = false
  }
}

onMounted(async () => {
  await Promise.all([ensureGatewayCatalog(), ensureFacilityCatalog()])
  await loadDetail()
  await loadSecrets()
})
</script>

<style scoped>
.form-spin {
  display: block;
  width: 100%;
}
.form-section-title {
  margin: 8px 0 12px;
  font-size: 14px;
  font-weight: 600;
  color: var(--color-text-1);
}
.form-section-title:first-child {
  margin-top: 0;
}
.section-hint {
  margin: -4px 0 12px;
  font-size: 13px;
  color: var(--color-text-3);
  line-height: 1.6;
}
.form-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 0 16px;
}
.form-grid :deep(.is-full) {
  grid-column: 1 / -1;
}
.secret-select-row {
  display: flex;
  gap: 8px;
  align-items: flex-start;
}
.secret-select-row :deep(.arco-select) {
  flex: 1;
}
.probe-alert {
  margin-top: 12px;
}
.option-muted {
  margin-left: 8px;
  color: var(--color-text-3);
  font-size: 12px;
}
.secret-link {
  color: rgb(var(--primary-6));
  text-decoration: none;
}
.submit-block-hint {
  margin: 0 0 12px;
  font-size: 13px;
  color: rgb(var(--warning-6));
}
.disabled-btn-wrap {
  display: inline-flex;
}
</style>
