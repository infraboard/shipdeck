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
            <a-tag color="cyan" size="medium">{{ secretKindLabel(form.secret_kind) }}</a-tag>
            <a-tag :color="secretSecurityLevelColor(form.security_level)" size="medium">
              {{ secretSecurityLevelLabel(form.security_level) }}
            </a-tag>
          </div>
          <p class="detail-hero-desc">{{ heroDesc }}</p>
        </div>
        <div class="detail-hero-actions">
          <a-button @click="goBack">取消</a-button>
          <PermAction code="flow.secret:manage">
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
          <a-form :model="form" layout="vertical" class="secret-form">
            <a-form-item
              v-if="!editMode"
              label="创建方式"
              field="create_mode"
              tooltip="本地存储密文，或创建指向其它空间已授权 Secret 的一级引用指针"
            >
              <a-radio-group v-model="createMode" type="button" @change="onCreateModeChange">
                <a-radio value="value">本地密钥</a-radio>
                <a-radio value="reference">跨空间引用</a-radio>
              </a-radio-group>
              <template #extra>
                引用不存密文；目标须先对本空间做共享授权。仅支持一级指针，不可链式引用。
              </template>
            </a-form-item>

            <a-form-item
              label="名称"
              field="secret_name"
              tooltip="空间内唯一标识，小写字母、数字、下划线，创建后不可修改"
              :rules="[{ required: true, message: '请输入名称' }]"
            >
              <a-input
                v-model="form.secret_name"
                placeholder="小写字母、数字、下划线，例如：db_password"
                allow-clear
                :disabled="editMode"
              />
            </a-form-item>

            <a-form-item
              v-if="isReferenceMode"
              label="引用目标"
              field="ref_secret_id"
              tooltip="仅列出已对本空间授权共享的目标 Secret"
              :required="!editMode"
            >
              <a-select
                v-model="form.ref_secret_id"
                :disabled="editMode"
                :loading="shareableLoading"
                allow-search
                allow-clear
                placeholder="选择已授权的目标 Secret"
                @popup-visible-change="(v) => v && loadShareable()"
              >
                <a-option
                  v-for="item in shareableOptions"
                  :key="item.id"
                  :value="item.id"
                  :label="`${item.namespace}/${item.secret_name}`"
                >
                  <div class="ref-opt">
                    <span>{{ item.namespace }}/{{ item.secret_name }}</span>
                    <span class="option-muted">{{ secretKindLabel(item.secret_kind) }}</span>
                  </div>
                </a-option>
              </a-select>
              <template v-if="editMode && form.ref_target" #extra>
                目标：{{ form.ref_target.namespace }}/{{ form.ref_target.secret_name }}
              </template>
            </a-form-item>

            <a-form-item v-if="!isReferenceMode" field="secret_kind">
              <template #label>
                <span class="form-label-with-tip">
                  用途类型
                  <a-tooltip position="top" :content-style="{ maxWidth: '360px' }">
                    <template #content>
                      <div class="kind-tooltip">
                        <p class="kind-tooltip-lead">
                          标识 Secret 用途，写入 secret_kind 并同步到标签 kind，便于筛选与关联。
                          选定后下方「密钥值」会切换为单行密文框或多行文本框。
                        </p>
                        <ul class="kind-tooltip-list">
                          <li v-for="opt in valueKindOptions" :key="opt.value">
                            <strong>{{ opt.label }}</strong>：{{ opt.desc }}
                          </li>
                        </ul>
                      </div>
                    </template>
                    <icon-question-circle class="form-tip-icon" />
                  </a-tooltip>
                </span>
              </template>
              <a-select v-model="form.secret_kind" :disabled="editMode && isReferenceMode">
                <a-option
                  v-for="opt in valueKindOptions"
                  :key="opt.value"
                  :value="opt.value"
                >
                  {{ opt.label }}
                  <span class="option-muted">{{ opt.desc }}</span>
                </a-option>
              </a-select>
              <template #extra>{{ currentKindDesc }}</template>
            </a-form-item>

            <a-form-item
              v-if="!isReferenceMode"
              label="密钥值"
              field="secret_value"
              :tooltip="
                editMode
                  ? '敏感内容，加密存储且接口不会明文回显；留空表示不修改原密钥值'
                  : '敏感内容，加密存储且接口不会明文回显'
              "
              :required="!editMode"
              :rules="editMode ? [] : [{ required: true, message: '请输入密钥值' }]"
            >
              <a-textarea
                v-if="secretValueUsesTextarea"
                v-model="form.secret_value"
                class="secret-value-textarea"
                :placeholder="secretValuePlaceholder"
                :auto-size="{ minRows: 8, maxRows: 20 }"
                allow-clear
              />
              <a-input-password
                v-else
                v-model="form.secret_value"
                :placeholder="secretValuePlaceholder"
                allow-clear
              />
              <template v-if="kindRecommendation?.secretValueHint" #extra>
                {{ kindRecommendation.secretValueHint }}
              </template>
            </a-form-item>
            <a-alert
              v-if="!isReferenceMode"
              type="info"
              show-icon
              class="mle-request-hint"
            >
              机器客户端可用请求加密密封上传：先
              <code>GET /secret/platform_encryption</code>
              ，再以
              <code>secret_value_sealed</code>
              调用创建/更新 OpenAPI（与上方明文表单二选一）。控制台会话仍走明文 + at-rest 加密。
            </a-alert>

            <a-alert
              v-if="isReferenceMode"
              type="info"
              show-icon
              style="margin-bottom: 16px"
            >
              用途类型固定为「跨空间引用」。本空间仍用本地名称取密；运行时解引用一次目标密文。
            </a-alert>

            <a-form-item field="security_level">
              <template #label>
                <span class="form-label-with-tip">
                  安全等级
                  <a-tooltip position="top" :content-style="{ maxWidth: '360px' }">
                    <template #content>
                      <div class="kind-tooltip">
                        <p class="kind-tooltip-lead">
                          等级挂钩访问策略：L1 可开放；L2+ 必须白名单；L4 需具体对象；建议配置自动轮转（不强制）。
                        </p>
                        <ul class="kind-tooltip-list">
                          <li v-for="opt in SECRET_SECURITY_LEVEL_OPTIONS" :key="opt.value">
                            <strong>{{ opt.label }}</strong>：{{ opt.desc }}
                          </li>
                        </ul>
                      </div>
                    </template>
                    <icon-question-circle class="form-tip-icon" />
                  </a-tooltip>
                </span>
              </template>
              <a-select v-model="form.security_level" @change="onSecurityLevelChange">
                <a-option
                  v-for="opt in SECRET_SECURITY_LEVEL_OPTIONS"
                  :key="opt.value"
                  :value="opt.value"
                >
                  {{ opt.label }}
                  <span class="option-muted">{{ opt.hint }}</span>
                </a-option>
              </a-select>
              <template #extra>{{ currentLevelDesc }}</template>
            </a-form-item>

            <a-form-item
              label="描述"
              field="secret_desc"
              tooltip="说明该密钥用途，方便团队识别"
            >
              <a-textarea
                v-model="form.secret_desc"
                placeholder="简要描述该密钥用途"
                :auto-size="{ minRows: 3, maxRows: 5 }"
                allow-clear
              />
            </a-form-item>

            <a-form-item
              label="归属 Service Account"
              field="owner_service_account_id"
              tooltip="可选：该 SA 以 service_account 身份取密时始终允许，无需再写白名单"
            >
              <a-select
                v-model="form.owner_service_account_id"
                allow-clear
                allow-search
                :loading="saLoading"
                placeholder="不指定 Owner"
                @popup-visible-change="(v) => v && loadServiceAccounts()"
              >
                <a-option
                  v-for="sa in saOptions"
                  :key="sa.id"
                  :value="sa.id"
                  :label="sa.label"
                >
                  {{ sa.label }}
                </a-option>
              </a-select>
              <template #extra>
                凭证中心推荐绑定项目 SA；流水线可用 Runtime Token 调开放 API，数据密钥仍走 Secret 注入。
              </template>
            </a-form-item>

            <a-alert
              v-if="!editMode"
              type="info"
              style="margin-bottom: 16px"
              :show-icon="true"
            >
              访问规则已独立配置：L1 默认开放；L2/L3/L4 创建后默认为空白名单（全部拒绝），请到详情「访问策略」添加规则后才能被取用。
              L4 须先以 L2/L3 创建，再配置具体资源后升级。
            </a-alert>
            <a-alert
              v-else
              type="info"
              style="margin-bottom: 16px"
              :show-icon="true"
            >
              访问规则在详情「访问策略」页配置。升至 L2+ 时若尚未配置，将自动变为空白名单（默认拒绝），保存后请去添加规则。
            </a-alert>

            <h3 class="form-section-title">存储策略</h3>
            <a-alert
              v-if="!editMode && vaultDefaultHint"
              type="info"
              style="margin-bottom: 16px"
              :show-icon="true"
            >
              {{ vaultDefaultHint }}
            </a-alert>
            <a-form-item
              label="存储引擎"
              :tooltip="
                editMode
                  ? '创建后不可直接改引擎；请到详情页使用「迁仓」'
                  : '默认跟随平台配置；Vault 未启用时该选项不可选'
              "
            >
              <a-select v-model="form.storage_policy.engine" :disabled="editMode">
                <a-option
                  v-for="opt in storageEngineOptions"
                  :key="opt.value"
                  :value="opt.value"
                  :disabled="opt.disabled"
                >
                  {{ opt.label }}
                </a-option>
              </a-select>
              <template #extra>
                {{
                  storageEngineOptions.find((o) => o.value === form.storage_policy.engine)?.desc
                }}
              </template>
            </a-form-item>
            <a-alert
              v-if="needsRotationReminder"
              type="warning"
              style="margin-bottom: 16px"
              :show-icon="true"
            >
              <template v-if="editMode">
                L4 绝密建议配置自动轮转，便于密钥生命周期管理；不强制。
                <a-button type="text" size="mini" class="alert-link-btn" @click="goRotationEdit">
                  去配置轮转
                </a-button>
              </template>
              <template v-else>
                L4 绝密建议配置自动轮转；创建后可在详情「轮转」页配置，不强制。
              </template>
            </a-alert>
            <a-form-item label="最大版本数" tooltip="超出后裁剪最旧历史版本；L3/L4 建议 ≥3">
              <a-input-number
                v-model="form.storage_policy.max_versions"
                :min="1"
                :max="50"
                style="width: 100%"
              />
            </a-form-item>

            <h3 class="form-section-title">标签与元数据</h3>
            <div v-if="kindRecommendation" class="kind-recommend">
              <div class="kind-recommend-title">
                「{{ secretKindLabel(form.secret_kind) }}」推荐字段
              </div>
              <p class="kind-recommend-hint">
                {{ kindRecommendation.secretValueHint }}
                ；标签用于筛选，元数据为可回显明文，密钥本体只放「密钥值」。点击下方可快速添加空键。
              </p>
              <div v-if="kindRecommendation.labels?.length" class="kind-recommend-block">
                <span class="kind-recommend-label">推荐标签</span>
                <div class="kind-recommend-chips">
                  <a-tooltip
                    v-for="item in kindRecommendation.labels"
                    :key="'l-' + item.key"
                    :content="`${item.tip}（例：${item.example}）`"
                  >
                    <a-tag
                      class="kind-recommend-chip"
                      :color="hasLabelKey(item.key) ? 'green' : 'arcoblue'"
                      @click="applyRecommendedLabel(item.key)"
                    >
                      {{ item.key }}
                      <span v-if="hasLabelKey(item.key)" class="chip-added">已加</span>
                    </a-tag>
                  </a-tooltip>
                </div>
              </div>
              <div v-if="kindRecommendation.metadata?.length" class="kind-recommend-block">
                <span class="kind-recommend-label">推荐元数据</span>
                <div class="kind-recommend-chips">
                  <a-tooltip
                    v-for="item in kindRecommendation.metadata"
                    :key="'m-' + item.key"
                    :content="`${item.tip}（例：${item.example}）`"
                  >
                    <a-tag
                      class="kind-recommend-chip"
                      :color="hasMetaKey(item.key) ? 'green' : 'orangered'"
                      @click="applyRecommendedMeta(item.key)"
                    >
                      {{ item.key }}
                      <span v-if="hasMetaKey(item.key)" class="chip-added">已加</span>
                    </a-tag>
                  </a-tooltip>
                </div>
              </div>
            </div>

            <a-form-item
              label="标签"
              field="secret_label"
              tooltip="额外键值标签；用途类型会自动写入 kind，勿手动覆盖"
            >
              <LabelsEditor
                ref="labelEditorRef"
                v-model="form.secret_label"
                key-label="标签"
                key-placeholder="Key，可点上方推荐"
                value-placeholder="Value"
                empty-text="暂无额外标签"
                add-button-text="添加标签"
              />
            </a-form-item>

            <a-form-item
              label="元数据 MetaData"
              field="metadata"
              tooltip="明文键值对；可在详情中查看，不加密。真正密钥请放「密钥值」"
            >
              <LabelsEditor
                ref="metaEditorRef"
                v-model="form.metadata"
                key-label="元数据"
                :key-placeholder="metaKeyPlaceholder"
                value-placeholder="Value，明文内容"
                empty-text="暂无元数据，可点上方推荐或下方添加"
                add-button-text="添加元数据"
              />
            </a-form-item>
          </a-form>
        </div>
      </div>
    </a-spin>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Message } from '@arco-design/web-vue'
import { IconLeft, IconQuestionCircle } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import PermAction from '@/components/PermAction.vue'
import { useFootprintBack } from '@/composables/useFootprintBack'
import { useSecretDomain } from '@/composables/useSecretDomain'
import LabelsEditor from '@/pages/project/components/LabelsEditor.vue'
import token from '@/stores/token'
import {
  SECRET_KIND_OPTIONS,
  SECRET_SECURITY_LEVEL_OPTIONS,
  SECRET_ENCRYPT_TYPE_OPTIONS,
  SECRET_DEFAULT_ENGINE,
  SECRET_VAULT_CONFIGURED,
  defaultStoragePolicy,
  ensureSecretCatalog,
  isSecretReference,
  isStorageEngineEnabled,
  normalizeStoragePolicy,
  PLATFORM_CI_SECRET_NAMES,
  resolveSecretKind,
  secretKindLabel,
  secretKindRecommendation,
  secretKindValueUsesTextarea,
  secretNeedsRotationReminder,
  secretSecurityLevelColor,
  secretSecurityLevelLabel,
} from '@/utils/secret'

const route = useRoute()
const router = useRouter()
const { domain, routes, isOps } = useSecretDomain()
const { goBack } = useFootprintBack({ name: routes.value.list })

const loading = ref(false)
const submitting = ref(false)
const shareableLoading = ref(false)
const shareableOptions = ref([])
const createMode = ref('value')
const metaEditorRef = ref(null)
const labelEditorRef = ref(null)
const secretId = computed(() => route.params.id)
const editMode = computed(() => !!secretId.value)
const vaultDefaultHint = computed(() => {
  if (!SECRET_VAULT_CONFIGURED.value) return ''
  if (!isStorageEngineEnabled('vault')) return ''
  if (String(SECRET_DEFAULT_ENGINE.value || '') === 'vault') {
    return '平台已启用 Vault：新建默认写入 Vault KV；仍可选「应用内加密」作逃生仓。'
  }
  return '平台已启用 Vault，可按需选择 HashiCorp Vault 存储敏感值。'
})
/** 表单可选引擎：隐藏本期未对接的 kms */
const storageEngineOptions = computed(() =>
  SECRET_ENCRYPT_TYPE_OPTIONS.filter((o) => String(o.value || '').toLowerCase() !== 'kms'),
)
/** 编辑态加载的轮转策略，仅用于 L4 提醒，不随本页提交 */
const rotationPolicy = ref(null)

const form = ref({
  secret_name: '',
  secret_value: '',
  secret_desc: '',
  secret_kind: 'general',
  ref_secret_id: '',
  ref_target: null,
  security_level: 'l1',
  owner_service_account_id: undefined,
  storage_policy: defaultStoragePolicy(),
  secret_label: {},
  metadata: {},
})

const saLoading = ref(false)
const saOptions = ref([])
const nsIdCache = ref('')

const resolveNamespaceId = async () => {
  if (nsIdCache.value) return nsIdCache.value
  const code = token.value?.namespace_name || ''
  if (!code) return ''
  try {
    const list = await API.mcenter.MyNamespaceList()
    const items = list?.items || list || []
    const hit = (Array.isArray(items) ? items : []).find((n) => n.code === code || n.name === code)
    nsIdCache.value = hit?.id ? String(hit.id) : ''
  } catch {
    nsIdCache.value = ''
  }
  return nsIdCache.value
}

const loadServiceAccounts = async () => {
  if (saOptions.value.length) return
  saLoading.value = true
  try {
    const nsId = await resolveNamespaceId()
    if (!nsId) {
      saOptions.value = []
      return
    }
    const resp = await API.mcenter.ServiceAccountList(nsId, { page_size: 200, page_number: 1 })
    saOptions.value = (resp?.items || []).map((sa) => ({
      id: Number(sa.id),
      label: sa.display_name || sa.user_name || String(sa.id),
    }))
  } catch {
    saOptions.value = []
  } finally {
    saLoading.value = false
  }
}

const isReferenceMode = computed(
  () => createMode.value === 'reference' || isSecretReference(form.value.secret_kind),
)

const valueKindOptions = computed(() =>
  (SECRET_KIND_OPTIONS || []).filter((o) => o.value !== 'reference'),
)

const onCreateModeChange = () => {
  if (createMode.value === 'reference') {
    form.value.secret_kind = 'reference'
    form.value.secret_value = ''
    loadShareable()
  } else if (form.value.secret_kind === 'reference') {
    form.value.secret_kind = 'general'
    form.value.ref_secret_id = ''
  }
}

const loadShareable = async () => {
  shareableLoading.value = true
  try {
    const res = await API.flow.ShareableSecretList({
      page_size: 200,
      page_number: 1,
      domain: domain.value,
    })
    shareableOptions.value = res?.items || []
  } catch (e) {
    shareableOptions.value = []
    Message.error(e?.message || '加载可引用 Secret 失败')
  } finally {
    shareableLoading.value = false
  }
}

const goRotationEdit = () => {
  if (!secretId.value) return
  router.push({ name: routes.value.rotation, params: { id: String(secretId.value) } })
}

const heroTitle = computed(() => {
  if (editMode.value) {
    return form.value.secret_name.trim() || (isOps.value ? '编辑密钥' : '编辑 Secret')
  }
  return isOps.value ? '新建密钥' : '新建 Secret'
})

const submitLabel = computed(() => {
  if (editMode.value) return '保存更改'
  return isOps.value ? '创建密钥' : '创建 Secret'
})

const heroDesc = computed(() => {
  if (editMode.value) {
    return (
      form.value.secret_desc.trim() ||
      (isOps.value
        ? '更新密钥、存储策略与元数据；访问/轮转请在详情独立页配置'
        : '更新密钥、存储策略与元数据；访问/轮转请在详情独立页配置')
    )
  }
  if (isOps.value) {
    return '登记应用配置、公共设施与环境所用密钥；密钥值加密存储，管理端不回显明文'
  }
  if (form.value.secret_kind === 'cloud_account') {
    return '创建云商账号凭证：建议 L3；访问规则创建后在「访问策略」配置'
  }
  return '创建流水线敏感信息；访问与轮转请创建后在详情页独立配置'
})

const currentKindDesc = computed(() => {
  const opt = SECRET_KIND_OPTIONS.find((o) => o.value === form.value.secret_kind)
  return opt?.desc || ''
})

const currentLevelDesc = computed(() => {
  const opt = SECRET_SECURITY_LEVEL_OPTIONS.find((o) => o.value === form.value.security_level)
  return opt?.desc || ''
})

const kindRecommendation = computed(() => secretKindRecommendation(form.value.secret_kind))
const secretValueUsesTextarea = computed(() =>
  secretKindValueUsesTextarea(form.value.secret_kind),
)
const secretValuePlaceholder = computed(() => {
  if (editMode.value) return '留空则不修改密钥值'
  if (secretValueUsesTextarea.value) {
    if (form.value.secret_kind === 'kubeconfig') {
      return '粘贴完整 kubeconfig YAML…'
    }
    if (form.value.secret_kind === 'certificate') {
      return '粘贴 PEM 证书 / 私钥内容…'
    }
    return '粘贴多行密钥内容…'
  }
  return '请输入密钥明文'
})

const metaKeyPlaceholder = computed(() => {
  const keys = (kindRecommendation.value?.metadata || []).map((i) => i.key).slice(0, 3)
  return keys.length ? `Key，如 ${keys.join(' / ')}` : 'Key'
})

const hasLabelKey = (key) => Object.prototype.hasOwnProperty.call(form.value.secret_label || {}, key)

const hasMetaKey = (key) => Object.prototype.hasOwnProperty.call(form.value.metadata || {}, key)

const applyRecommendedLabel = (key) => {
  if (key === 'kind') {
    Message.warning('kind 由用途类型自动维护，无需手动添加')
    return
  }
  if (hasLabelKey(key)) return
  form.value.secret_label = { ...form.value.secret_label, [key]: '' }
}

const applyRecommendedMeta = (key) => {
  if (hasMetaKey(key)) return
  form.value.metadata = { ...form.value.metadata, [key]: '' }
}

const onSecurityLevelChange = (level) => {
  if ((level === 'l3' || level === 'l4') && form.value.storage_policy.max_versions < 3) {
    form.value.storage_policy.max_versions = 3
  }
}

const fillForm = (data) => {
  const labels = { ...(data.secret_label || {}) }
  delete labels.kind
  const level = data.security_level || 'l1'
  form.value = {
    secret_name: data.secret_name || '',
    secret_value: '',
    secret_desc: data.secret_desc || '',
    secret_kind: resolveSecretKind(data),
    ref_secret_id: data.ref_secret_id || '',
    ref_target: data.ref_target || null,
    security_level: level,
    owner_service_account_id: data.owner_service_account_id || undefined,
    storage_policy: normalizeStoragePolicy(data.storage_policy),
    secret_label: labels,
    metadata: { ...(data.metadata || {}) },
  }
  createMode.value = isSecretReference(data) ? 'reference' : 'value'
  rotationPolicy.value = data.rotation_policy || null
  if (data.owner_service_account_id) loadServiceAccounts()
}

const loadDetail = async () => {
  if (!editMode.value) {
    const kind = String(route.query.kind || '').trim()
    if (kind && SECRET_KIND_OPTIONS.some((o) => o.value === kind)) {
      form.value.secret_kind = kind
      if (kind === 'cloud_account') {
        form.value.security_level = 'l3'
        onSecurityLevelChange('l3')
      }
    }
    const name = String(route.query.name || route.query.secret_name || '').trim()
    if (name) form.value.secret_name = name
    const desc = String(route.query.desc || route.query.secret_desc || '').trim()
    if (desc) form.value.secret_desc = desc

    // 快捷创建：预填 metadata（空字符串也写入键，方便表单展示）
    const metaSeed = {}
    for (const key of ['server_url', 'username', 'endpoint', 'host']) {
      if (Object.prototype.hasOwnProperty.call(route.query, key)) {
        metaSeed[key] = String(route.query[key] ?? '')
      }
    }
    if (Object.keys(metaSeed).length) {
      form.value.metadata = { ...form.value.metadata, ...metaSeed }
    }

    const labelSeed = {}
    if (Object.prototype.hasOwnProperty.call(route.query, 'issuer')) {
      labelSeed.issuer = String(route.query.issuer ?? '')
    }
    if (Object.prototype.hasOwnProperty.call(route.query, 'scope')) {
      labelSeed.scope = String(route.query.scope ?? '')
    }
    if (Object.prototype.hasOwnProperty.call(route.query, 'system')) {
      labelSeed.system = String(route.query.system ?? '')
    }
    if (Object.keys(labelSeed).length) {
      form.value.secret_label = { ...form.value.secret_label, ...labelSeed }
    }
    return
  }
  try {
    loading.value = true
    const data = await API.flow.SecretDetail(secretId.value)
    fillForm(data)
  } finally {
    loading.value = false
  }
}

const needsRotationReminder = computed(() =>
  secretNeedsRotationReminder(form.value.security_level, rotationPolicy.value),
)

const validatePolicies = () => {
  const level = form.value.security_level
  if (!editMode.value && level === 'l4') {
    return '新建不可直接选 L4：请先以 L2/L3 创建，配置访问策略后再升级'
  }
  return ''
}

const handleSubmit = async () => {
  const name = form.value.secret_name.trim()
  const value = form.value.secret_value
  const refMode = isReferenceMode.value

  if (!name) {
    Message.error('请输入名称')
    return
  }
  if (!editMode.value && !/^[a-z0-9_]+$/.test(name)) {
    Message.error('名称只能包含小写字母、数字、下划线')
    return
  }
  if (!editMode.value && PLATFORM_CI_SECRET_NAMES.includes(name)) {
    Message.error('该名称为平台 CI 保留名，请在凭证列表使用「开通平台 CI」')
    return
  }
  if (!editMode.value && refMode && !form.value.ref_secret_id) {
    Message.error('请选择引用目标')
    return
  }
  if (!editMode.value && !refMode && !value) {
    Message.error('请输入密钥值')
    return
  }

  const metaErr = metaEditorRef.value?.validate?.()
  if (metaErr) {
    Message.error(metaErr)
    return
  }
  const labelErr = labelEditorRef.value?.validate?.()
  if (labelErr) {
    Message.error(labelErr)
    return
  }
  const policyErr = validatePolicies()
  if (policyErr) {
    Message.error(policyErr)
    return
  }

  const kind = refMode ? 'reference' : form.value.secret_kind
  const extraLabels = labelEditorRef.value?.rowsToMap?.() || form.value.secret_label || {}
  const secretLabel = { ...extraLabels, kind }
  const storage = { ...form.value.storage_policy }

  const payload = {
    secret_name: name,
    secret_value: refMode ? '' : value,
    secret_desc: form.value.secret_desc.trim(),
    encrypt_type: 'application',
    secret_kind: kind,
    ref_secret_id: refMode ? form.value.ref_secret_id : '',
    security_level: form.value.security_level,
    owner_service_account_id: form.value.owner_service_account_id
      ? Number(form.value.owner_service_account_id)
      : 0,
    secret_label: secretLabel,
    storage_policy: storage,
    secret_extension: {},
    metadata: metaEditorRef.value?.rowsToMap?.() || form.value.metadata || {},
  }

  try {
    submitting.value = true
    const level = String(form.value.security_level || '').toLowerCase()
    if (editMode.value) {
      await API.flow.UpdateSecret({
        secret_id: secretId.value,
        ...payload,
      })
      Message.success(isOps.value ? '密钥更新成功' : 'Secret 更新成功')
      if (level && level !== 'l1') {
        Message.warning({
          content: 'L2+ 默认拒绝未授权访问；请到详情「访问策略」添加规则后才能被取用',
          duration: 6000,
        })
      }
    } else {
      await API.flow.CreateSecret({
        ...payload,
        domain: domain.value,
      })
      Message.success(isOps.value ? '密钥创建成功' : 'Secret 创建成功')
      if (level && level !== 'l1') {
        Message.warning({
          content: '已按空白名单创建（默认拒绝）；请到详情「访问策略」添加规则',
          duration: 6000,
        })
      }
    }
    goBack()
  } catch (e) {
    Message.error(e?.message || '保存失败')
  } finally {
    submitting.value = false
  }
}

onMounted(async () => {
  await ensureSecretCatalog()
  if (!editMode.value) {
    form.value.storage_policy = defaultStoragePolicy()
  }
  await loadDetail()
})
</script>

<style scoped>
.form-spin {
  display: block;
  width: 100%;
  min-height: 320px;
}

.secret-value-textarea {
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 12px;
  line-height: 1.5;
}

.mle-request-hint {
  margin: 0 0 16px;
}

.mle-request-hint code {
  font-size: 12px;
}

.alert-link-btn {
  margin-left: 4px;
  padding: 0 4px;
  vertical-align: baseline;
}

.form-section-title {
  margin: 8px 0 16px;
  font-size: 15px;
  font-weight: 600;
  color: var(--color-text-1);
}

.form-section-title:not(:first-child) {
  margin-top: 28px;
  padding-top: 20px;
  border-top: 1px solid var(--color-border-2);
}

.option-muted {
  margin-left: 8px;
  color: var(--color-text-3);
  font-size: 12px;
}

.ref-opt {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  align-items: baseline;
}

.form-label-with-tip {
  display: inline-flex;
  align-items: center;
  gap: 4px;
}

.form-tip-icon {
  color: var(--color-text-3);
  cursor: help;
  font-size: 14px;
}

.kind-tooltip-lead {
  margin: 0 0 8px;
  line-height: 1.5;
}

.kind-tooltip-list {
  margin: 0;
  padding-left: 1.1em;
  line-height: 1.55;
}

.kind-tooltip-list li + li {
  margin-top: 6px;
}

.policy-rule {
  margin-bottom: 12px;
  padding: 12px;
  border: 1px solid var(--color-border-2);
  background: var(--color-fill-1);
}

.policy-rule-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 8px;
  font-size: 13px;
  color: var(--color-text-2);
}

.kind-recommend {
  margin-bottom: 16px;
  padding: 12px 14px;
  border: 1px solid var(--color-border-2);
  background: var(--color-fill-1);
}

.kind-recommend-title {
  margin-bottom: 6px;
  font-size: 13px;
  font-weight: 600;
  color: var(--color-text-1);
}

.kind-recommend-hint {
  margin: 0 0 10px;
  font-size: 12px;
  line-height: 1.55;
  color: var(--color-text-3);
}

.kind-recommend-block + .kind-recommend-block {
  margin-top: 10px;
}

.kind-recommend-label {
  display: block;
  margin-bottom: 6px;
  font-size: 12px;
  color: var(--color-text-2);
}

.kind-recommend-chips {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.kind-recommend-chip {
  cursor: pointer;
  user-select: none;
}

.chip-added {
  margin-left: 4px;
  font-size: 11px;
  opacity: 0.85;
}
</style>
