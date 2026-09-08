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
            <a-tag v-if="form.kind" color="cyan" size="medium">
              {{ facilityKindLabel(form.kind) }}
            </a-tag>
          </div>
          <p class="detail-hero-desc">{{ heroDesc }}</p>
        </div>
        <div class="detail-hero-actions">
          <a-button @click="goBack">取消</a-button>
          <PermAction code="cmdb.facility:manage" :block-reason="submitBlockReason">
            <template #default="{ disabled }">
              <a-button type="primary" :disabled="disabled" :loading="submitting" @click="handleSubmit">
                {{ editMode ? '保存更改' : '创建公共设施' }}
              </a-button>
            </template>
          </PermAction>
        </div>
      </section>

      <div class="detail-body">
        <div class="form-card page-panel">
          <a-form :model="form" layout="vertical">
            <template v-if="isK8s">
              <div class="form-section-title">集群凭证</div>
              <p class="k8s-section-hint">
                先关联 kubeconfig 类型的 Secret；平台将解析 kubeconfig 并调用
                <code>/version</code> 检查连通性，通过后自动填充接入信息。
              </p>
              <div class="form-grid">
                <a-form-item label="kubeconfig Secret" class="is-full" required>
                  <div class="secret-select-row">
                    <a-select
                      v-model="form.credential_secret_id"
                      placeholder="选择 kubeconfig 类型 Secret"
                      allow-clear
                      allow-search
                      :loading="secretLoading"
                      @change="onK8sSecretChange"
                    >
                      <a-option
                        v-for="item in secretOptions"
                        :key="item.id"
                        :value="item.id"
                        :label="secretOptionLabel(item)"
                      >
                        {{ secretOptionLabel(item) }}
                        <span class="option-muted">
                          {{ item.secret_desc || resolveSecretKind(item) }}
                        </span>
                      </a-option>
                    </a-select>
                    <a-button :loading="secretLoading" @click="loadSystemSecrets">
                      刷新
                    </a-button>
                    <a-button
                      :loading="k8sProbing"
                      :disabled="!form.credential_secret_id"
                      @click="probeKubernetes"
                    >
                      检查连通性
                    </a-button>
                  </div>
                  <template #extra>
                    展示
                    <code>kubeconfig</code>
                    /
                    <code>token</code>
                    等集群凭证类型；可在
                    <router-link class="secret-link" :to="{ name: 'OpsSecretList' }" target="_blank">
                      密钥管理
                    </router-link>
                    中创建。
                  </template>
                </a-form-item>
                <a-alert
                  v-if="k8sProbeMessage"
                  class="is-full k8s-probe-alert"
                  :type="k8sProbeConnected ? 'success' : 'error'"
                  :title="k8sProbeConnected ? '集群连通正常' : '集群连通失败'"
                >
                  {{ k8sProbeMessage }}
                </a-alert>
              </div>
            </template>

            <div class="form-section-title">基本信息</div>
            <div class="form-grid">
              <a-form-item label="类型" required>
                <div class="kind-locked">
                  <a-tag color="cyan" size="medium">{{ facilityKindLabel(form.kind) }}</a-tag>
                  <span class="kind-locked-hint">{{ kindLockedHint }}</span>
                </div>
              </a-form-item>
              <a-form-item label="名称" required>
                <a-input v-model="form.name" placeholder="如 生产跳板" allow-clear />
              </a-form-item>
              <a-form-item label="产品 / 供应商">
                <a-select
                  v-if="form.kind === 'service_registry'"
                  v-model="form.provider"
                  placeholder="选择注册中心类型"
                  allow-clear
                >
                  <a-option value="nacos" label="Nacos" />
                  <a-option value="consul" label="Consul" />
                  <a-option value="eureka" label="Eureka" />
                </a-select>
                <a-select
                  v-else-if="isObjectStorage"
                  v-model="form.provider"
                  placeholder="选择对象存储产品"
                  allow-clear
                >
                  <a-option value="minio" label="MinIO" />
                  <a-option value="s3" label="Amazon S3" />
                  <a-option value="oss" label="阿里云 OSS" />
                  <a-option value="cos" label="腾讯云 COS" />
                  <a-option value="other" label="其他 S3 兼容" />
                </a-select>
                <a-input v-else v-model="form.provider" placeholder="如 grafana / harbor" allow-clear />
                <template v-if="form.kind === 'service_registry'" #extra>
                  应用自选注册中心实现；labels 可填 nacos_namespace、consul_datacenter 等。
                </template>
                <template v-else-if="isObjectStorage" #extra>
                  MinIO / S3 兼容用于 CI 报告等 blob；镜像请用「镜像仓库」。不要登记为「制品库」。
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
              <a-form-item label="关键程度">
                <a-select v-model="form.criticality">
                  <a-option
                    v-for="opt in FACILITY_CRITICALITY_OPTIONS"
                    :key="opt.value"
                    :value="opt.value"
                  >
                    {{ opt.label }}
                  </a-option>
                </a-select>
              </a-form-item>
              <a-form-item label="启用">
                <a-switch v-model="form.enabled" />
              </a-form-item>
            </div>

            <div class="form-section-title">接入与控制台</div>
            <div class="form-grid">
              <a-form-item label="协议">
                <a-select v-model="form.protocol">
                  <a-option
                    v-for="opt in FACILITY_PROTOCOL_OPTIONS"
                    :key="opt.value"
                    :value="opt.value"
                  >
                    {{ opt.label }}
                  </a-option>
                </a-select>
              </a-form-item>
              <a-form-item label="主机">
                <a-input v-model="form.host" placeholder="hostname 或 IP" allow-clear />
              </a-form-item>
              <a-form-item label="端口">
                <a-input-number
                  v-model="form.port"
                  :min="0"
                  :max="65535"
                  placeholder="可选"
                  style="width: 100%"
                />
              </a-form-item>
              <a-form-item label="接入地址" class="is-full">
                <a-input
                  v-model="form.address"
                  :placeholder="addressPlaceholder"
                  :readonly="k8sAddressReadonly"
                  allow-clear
                />
                <template v-if="isK8s" #extra>
                  由 kubeconfig 解析并在连通性检查通过后自动填充
                </template>
                <template v-else-if="isObjectStorage" #extra>
                  Agent 预签名 PUT 使用的 S3 API（内网）；如
                  http://127.0.0.1:9000 或 http://minio.env.svc:9000
                </template>
              </a-form-item>
              <template v-if="isObjectStorage">
                <a-form-item label="报告桶">
                  <a-input
                    v-model="osLabels.bucket_reports"
                    placeholder="shipdeck-reports"
                    allow-clear
                  />
                </a-form-item>
                <a-form-item label="Path Style">
                  <a-switch v-model="osForcePathStyle" />
                  <template #extra>MinIO 通常开启；AWS 虚拟主机风格可关</template>
                </a-form-item>
                <a-form-item label="Region">
                  <a-input v-model="osLabels.s3_region" placeholder="us-east-1" allow-clear />
                </a-form-item>
                <a-form-item label="浏览器/CP 入口" class="is-full">
                  <a-input
                    v-model="osLabels.presign_endpoint"
                    placeholder="可选；空则回退接入地址"
                    allow-clear
                  />
                  <template #extra>
                    控制面反代与浏览器预签名 GET 的 Host；与内网 address 可分离（见对象存储设计 T1）
                  </template>
                </a-form-item>
                <a-form-item label="上传上限 (bytes)">
                  <a-input
                    v-model="osLabels.max_upload_bytes"
                    placeholder="104857600"
                    allow-clear
                  />
                </a-form-item>
              </template>
              <a-form-item v-if="isK8s" label="同构调度池" class="is-full">
                <a-input
                  v-model="form.pool"
                  placeholder="默认 default；同环境同 pool 可互换调度"
                  allow-clear
                />
                <template #extra>
                  默认 default；生产建议挂 ≥2 套同构 Kubernetes 并填相同 pool（非强制，可先接入一套）。
                </template>
              </a-form-item>
              <a-form-item label="控制台 URL" class="is-full">
                <a-input v-model="form.console_url" placeholder="https://..." allow-clear />
              </a-form-item>
              <a-form-item label="文档 URL" class="is-full">
                <a-input v-model="form.docs_url" placeholder="Wiki / Runbook" allow-clear />
              </a-form-item>
              <a-form-item label="使用说明 (Markdown)" class="is-full">
                <a-textarea
                  v-model="form.usage_guide"
                  placeholder="怎么用、准入、注意事项等"
                  :auto-size="{ minRows: 4, maxRows: 10 }"
                  allow-clear
                />
                <template #extra>支持 Markdown，详情页会渲染展示</template>
              </a-form-item>
              <a-form-item label="备注" class="is-full">
                <a-input v-model="form.note" allow-clear />
              </a-form-item>
            </div>

            <div class="form-section-title">网络与访问</div>
            <div class="form-grid">
              <a-form-item label="地域">
                <a-input v-model="form.region" allow-clear />
              </a-form-item>
              <a-form-item label="可用区">
                <a-input v-model="form.zone" allow-clear />
              </a-form-item>
              <a-form-item label="网络分区">
                <a-select v-model="form.network_zone" allow-clear placeholder="可选">
                  <a-option
                    v-for="opt in FACILITY_NETWORK_ZONE_OPTIONS"
                    :key="opt.value"
                    :value="opt.value"
                  >
                    {{ opt.label }}
                  </a-option>
                </a-select>
              </a-form-item>
              <a-form-item label="VPC">
                <a-input v-model="form.vpc_id" allow-clear />
              </a-form-item>
              <a-form-item label="认证方式">
                <a-select v-model="form.auth_type">
                  <a-option
                    v-for="opt in FACILITY_AUTH_TYPE_OPTIONS"
                    :key="opt.value"
                    :value="opt.value"
                  >
                    {{ opt.label }}
                  </a-option>
                </a-select>
              </a-form-item>
              <a-form-item
                v-if="needsCredential && !isK8s"
                label="凭证 Secret"
                class="is-full"
                :required="credentialRequired"
              >
                <a-select
                  v-model="form.credential_secret_id"
                  placeholder="选择 Secret（敏感信息不落库，统一走 Secret 管理）"
                  allow-clear
                  allow-search
                  :loading="secretLoading"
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
                <template #extra>
                  引用
                  <router-link class="secret-link" :to="{ name: 'OpsSecretList' }" target="_blank">
                    密钥管理
                  </router-link>
                  中的条目；平台不存明文。需认证的设施请先创建 token / kubeconfig / 密码等密钥。
                </template>
              </a-form-item>
              <a-form-item label="访问级别">
                <a-select v-model="form.access_level">
                  <a-option
                    v-for="opt in FACILITY_ACCESS_LEVEL_OPTIONS"
                    :key="opt.value"
                    :value="opt.value"
                  >
                    {{ opt.label }}
                  </a-option>
                </a-select>
              </a-form-item>
              <a-form-item label="负责团队">
                <a-input v-model="form.owner_team" allow-clear />
              </a-form-item>
              <a-form-item label="支持渠道">
                <a-input
                  v-model="form.support_channel"
                  placeholder="飞书群 / 值班号"
                  allow-clear
                />
              </a-form-item>
            </div>

            <div class="form-section-title">运维信息</div>
            <div class="form-grid">
              <a-form-item label="健康检查 URL" class="is-full">
                <a-input v-model="form.healthcheck_url" allow-clear />
              </a-form-item>
              <a-form-item label="维护窗口">
                <a-input
                  v-model="form.maintenance_window"
                  placeholder="如 周日 02:00-04:00"
                  allow-clear
                />
              </a-form-item>
              <a-form-item label="版本">
                <a-input
                  v-model="form.version"
                  :placeholder="isK8s ? '连通性检查通过后自动填充' : ''"
                  :readonly="isK8s && k8sProbeConnected"
                  allow-clear
                />
              </a-form-item>
              <a-form-item label="排序">
                <a-input-number v-model="form.sort_order" :min="0" style="width: 100%" />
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
import { useFootprintBack } from '@/composables/useFootprintBack'
import { SYSTEM_NS_CODE } from '@/utils/namespace'
import {
  ensureSecretInList,
  listK8sCredentialSecrets,
  resolveSecretKind,
  secretOptionLabel,
} from '@/utils/secret'
import {
  FACILITY_ACCESS_LEVEL_OPTIONS,
  FACILITY_AUTH_TYPE_OPTIONS,
  FACILITY_CRITICALITY_OPTIONS,
  FACILITY_NETWORK_ZONE_OPTIONS,
  FACILITY_PROTOCOL_OPTIONS,
  FACILITY_STATUS_OPTIONS,
  emptyFacilityForm,
  ensureFacilityCatalog,
  facilityKindLabel,
  isFacilityKind,
} from '@/utils/facility'

const route = useRoute()
const router = useRouter()

const envId = computed(() => String(route.params.envId || ''))
const facilityId = computed(() => String(route.params.facilityId || ''))
const editMode = computed(() => !!facilityId.value)
const createKind = computed(() => String(route.params.kind || '').trim())

const { goBack } = useFootprintBack({
  name: 'EnvDetail',
  params: { id: envId.value },
  query: { tab: 'facilities' },
})

const loading = ref(false)
const submitting = ref(false)
const secretLoading = ref(false)
const secretOptions = ref([])
const k8sProbing = ref(false)
const k8sProbeConnected = ref(false)
const k8sProbeMessage = ref('')
const form = ref(emptyFacilityForm())
const isK8s = computed(() => form.value.kind === 'kubernetes')
const isObjectStorage = computed(() => form.value.kind === 'object_storage')
const osLabels = computed({
  get() {
    if (!form.value.labels || typeof form.value.labels !== 'object') {
      form.value.labels = {}
    }
    return form.value.labels
  },
  set(v) {
    form.value.labels = v || {}
  },
})
const osForcePathStyle = computed({
  get() {
    const v = String(osLabels.value.s3_force_path_style ?? 'true').toLowerCase()
    return v === '' || v === 'true' || v === '1' || v === 'yes'
  },
  set(on) {
    osLabels.value.s3_force_path_style = on ? 'true' : 'false'
  },
})
const needsCredential = computed(
  () =>
    isK8s.value ||
    isObjectStorage.value ||
    (form.value.auth_type && form.value.auth_type !== 'none'),
)
const credentialRequired = computed(() => isK8s.value || isObjectStorage.value)
const k8sAddressReadonly = computed(() => isK8s.value && k8sProbeConnected.value)

const addressPlaceholder = computed(() => {
  if (isK8s.value) return 'kube-apiserver 地址，如 https://apiserver:6443'
  if (isObjectStorage.value) return 'S3 API，如 http://127.0.0.1:9000'
  return '完整接入串；可留空由协议+主机+端口拼装'
})

const heroTitle = computed(() => {
  if (editMode.value) return form.value.name || '编辑公共设施'
  const label = facilityKindLabel(form.value.kind)
  return label && label !== '-' ? `新建 ${label}` : '新建公共设施'
})

const kindLockedHint = computed(() => {
  if (editMode.value) return '类型创建后不可更改'
  return '类型已在上一步选定'
})

const heroDesc = computed(() => {
  if (editMode.value) {
    if (isK8s.value) return '更新 apiserver、凭证与同构调度池'
    if (isObjectStorage.value) return '更新 S3 接入、报告桶与预签名入口'
    return '更新接入地址、控制台与使用说明'
  }
  if (isK8s.value) {
    return '关联 kubeconfig Secret，通过 /version 验证连通性后自动填充集群信息'
  }
  if (isObjectStorage.value) {
    return '登记 MinIO/S3：Agent 直传报告，人经控制面查看；凭证 Secret 存 access_key/secret_key JSON'
  }
  return '登记环境级公共设施（仅公示目录；业务自建勿登记；部署时由服务自行选用）'
})

const loadSystemSecrets = async () => {
  secretLoading.value = true
  try {
    let items = []
    if (isK8s.value) {
      items = await listK8sCredentialSecrets()
    } else {
      const resp = await API.flow.SecretList({
        page_size: 200,
        page_number: 1,
        namespace: SYSTEM_NS_CODE,
        domain: 'ops',
      })
      items = resp?.items || []
    }
    secretOptions.value = await ensureSecretInList(items, form.value.credential_secret_id)
  } catch {
    secretOptions.value = await ensureSecretInList([], form.value.credential_secret_id)
  } finally {
    secretLoading.value = false
  }
}

const resetK8sProbe = () => {
  k8sProbeConnected.value = false
  k8sProbeMessage.value = ''
}

const applyK8sProbeResult = (result) => {
  if (!result) return
  k8sProbeConnected.value = !!result.connected
  k8sProbeMessage.value = result.message || (result.connected ? '集群连通正常' : '集群连通失败')
  if (!result.connected) return

  if (result.address) form.value.address = result.address
  if (result.host) form.value.host = result.host
  if (result.port) form.value.port = result.port
  if (result.protocol) form.value.protocol = result.protocol
  if (result.version) form.value.version = result.version
  if (!String(form.value.name || '').trim() && result.suggested_name) {
    form.value.name = result.suggested_name
  }
}

const probeKubernetes = async () => {
  const secretId = form.value.credential_secret_id
  if (!secretId) {
    Message.warning('请先选择 kubeconfig Secret')
    return
  }
  k8sProbing.value = true
  resetK8sProbe()
  try {
    const result = await API.cmdb.ProbeKubernetesFacility({
      environment_id: envId.value,
      credential_secret_id: secretId,
      facility_id: facilityId.value || undefined,
      facility_name: String(form.value.name || '').trim() || undefined,
    })
    applyK8sProbeResult(result)
    if (!result?.connected) {
      Message.error(result?.message || '集群连通失败')
    }
  } catch (err) {
    k8sProbeMessage.value = err?.message || '探测请求失败'
    Message.error(k8sProbeMessage.value)
  } finally {
    k8sProbing.value = false
  }
}

const onK8sSecretChange = () => {
  resetK8sProbe()
  if (form.value.credential_secret_id) {
    probeKubernetes()
  }
}

const fillForm = (data) => {
  form.value = {
    ...emptyFacilityForm(),
    ...data,
    port: data.port || undefined,
    network_zone: data.network_zone || undefined,
    credential_secret_id: data.credential_secret_id || undefined,
    pool: data.pool || 'default',
    owners: [...(data.owners || [])],
    labels: { ...(data.labels || {}) },
  }
}

const applyCreateDefaults = () => {
  const kind = createKind.value
  if (!isFacilityKind(kind)) {
    Message.error('请先选择公共设施类型')
    goBack()
    return false
  }
  form.value = emptyFacilityForm()
  form.value.kind = kind
  if (kind === 'kubernetes') {
    form.value.auth_type = 'token'
    form.value.criticality = 'critical'
    form.value.pool = 'default'
  }
  if (kind === 'service_registry') {
    form.value.provider = 'nacos'
    form.value.auth_type = 'token'
  }
  if (kind === 'object_storage') {
    form.value.provider = 'minio'
    form.value.protocol = 'http'
    form.value.auth_type = 'password'
    form.value.labels = {
      s3_force_path_style: 'true',
      s3_region: 'us-east-1',
      bucket_reports: 'shipdeck-reports',
      max_upload_bytes: '104857600',
    }
  }
  return true
}

const buildPayload = () => {
  const f = form.value
  const labels = { ...(f.labels || {}) }
  if (f.kind === 'object_storage') {
    // 清掉空 label，避免污染
    for (const k of Object.keys(labels)) {
      if (String(labels[k] ?? '').trim() === '') delete labels[k]
    }
  }
  return {
    environment_id: envId.value,
    name: String(f.name || '').trim(),
    kind: f.kind,
    provider: String(f.provider || '').trim(),
    status: f.status,
    criticality: f.criticality,
    sort_order: Number(f.sort_order) || 0,
    enabled: !!f.enabled,
    protocol: f.protocol,
    host: String(f.host || '').trim(),
    port: Number(f.port) || 0,
    address: String(f.address || '').trim(),
    console_url: String(f.console_url || '').trim(),
    docs_url: String(f.docs_url || '').trim(),
    usage_guide: String(f.usage_guide || '').trim(),
    note: String(f.note || '').trim(),
    region: String(f.region || '').trim(),
    zone: String(f.zone || '').trim(),
    network_zone: f.network_zone || '',
    vpc_id: String(f.vpc_id || '').trim(),
    auth_type: f.auth_type,
    credential_secret_id: f.credential_secret_id || '',
    pool: String(f.pool || '').trim(),
    access_level: f.access_level,
    owners: [...(f.owners || [])],
    owner_team: String(f.owner_team || '').trim(),
    support_channel: String(f.support_channel || '').trim(),
    inject_on_deploy: false,
    inject_as_env_key: '',
    inject_value_from: 'address',
    inject_custom_value: '',
    healthcheck_url: String(f.healthcheck_url || '').trim(),
    maintenance_window: String(f.maintenance_window || '').trim(),
    version: String(f.version || '').trim(),
    labels,
  }
}

const loadDetail = async () => {
  if (!editMode.value) {
    applyCreateDefaults()
    return
  }
  try {
    loading.value = true
    const data = await API.cmdb.FacilityDetail(facilityId.value)
    fillForm(data || {})
  } finally {
    loading.value = false
  }
}

const submitBlockReason = computed(() => {
  if (!String(form.value.name || '').trim()) return '请填写设施名称'
  if (!envId.value) return '缺少环境 Id，请从环境详情进入'
  if (!form.value.kind) return '请选择公共设施类型'
  if (isK8s.value) {
    if (!form.value.credential_secret_id) return '请选择 kubeconfig Secret'
    const hasAddress = !!String(form.value.address || '').trim()
    if (!editMode.value) {
      if (!k8sProbeConnected.value) return '请先完成集群连通性检查'
      if (!hasAddress) return '缺少 kube-apiserver 接入地址，请重新检查连通性'
    } else if (!hasAddress) {
      return '缺少 kube-apiserver 接入地址，请检查连通性或补全'
    }
  }
  if (isObjectStorage.value) {
    if (!String(form.value.address || '').trim()) return '请填写 S3 API 接入地址'
    if (!form.value.credential_secret_id) return '请选择含 access_key/secret_key 的 Secret'
  }
  return ''
})

const handleSubmit = async () => {
  if (submitBlockReason.value) {
    Message.error(submitBlockReason.value)
    return
  }
  const payload = buildPayload()
  try {
    submitting.value = true
    if (editMode.value) {
      await API.cmdb.UpdateFacility(facilityId.value, payload)
      Message.success('已保存')
    } else {
      await API.cmdb.CreateFacility(payload)
      Message.success('已创建')
    }
    router.replace({
      name: 'EnvDetail',
      params: { id: envId.value },
      query: { tab: 'facilities' },
    })
  } finally {
    submitting.value = false
  }
}

onMounted(async () => {
  await ensureFacilityCatalog()
  if (!editMode.value && createKind.value === 'gateway') {
    router.replace({
      name: 'GatewayCreate',
      query: { environment_id: envId.value },
    })
    return
  }
  await loadDetail()
  if (editMode.value && form.value.kind === 'gateway') {
    router.replace({ name: 'GatewayEdit', params: { id: facilityId.value } })
    return
  }
  await loadSystemSecrets()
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

.form-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 0 16px;
}

.form-grid :deep(.is-full) {
  grid-column: 1 / -1;
}

.kind-locked {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
  min-height: 32px;
}

.kind-locked-hint {
  font-size: 12px;
  color: var(--color-text-3);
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
.secret-link:hover {
  text-decoration: underline;
}

.k8s-section-hint {
  margin: -4px 0 12px;
  font-size: 13px;
  color: var(--color-text-3);
  line-height: 1.6;
}

.k8s-section-hint code {
  font-size: 12px;
}

.secret-select-row {
  display: flex;
  gap: 8px;
  align-items: flex-start;
}

.secret-select-row :deep(.arco-select) {
  flex: 1;
}

.k8s-probe-alert {
  margin-bottom: 4px;
}

@media (max-width: 768px) {
  .form-grid {
    grid-template-columns: 1fr;
  }
}
</style>
