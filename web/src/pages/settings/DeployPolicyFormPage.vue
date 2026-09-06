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
          </div>
          <p class="detail-hero-desc">
            配置全局发布门禁策略：作用域、直发规则、策略白名单、配置发布要求与紧急破窗。
          </p>
        </div>
        <div class="detail-hero-actions">
          <a-button @click="goBack">取消</a-button>
          <PermAction code="mdeploy.deploy:write">
            <template #default="{ disabled }">
              <a-button type="primary" :disabled="disabled" :loading="submitting" @click="handleSubmit">
                {{ editMode ? '保存更改' : '创建策略' }}
              </a-button>
            </template>
          </PermAction>
        </div>
      </section>

      <div class="detail-body">
        <div v-if="!editMode" class="form-card page-panel preset-card">
          <div class="form-section-title">常用场景（点击填充，可再改）</div>
          <p class="preset-lead">
            不确定怎么配时，先选一个场景；下方表单会自动填好，保存前仍可微调。
          </p>
          <div class="preset-grid">
            <button
              v-for="item in POLICY_PRESETS"
              :key="item.id"
              type="button"
              class="preset-item"
              :class="{ 'is-active': selectedPreset === item.id }"
              @click="applyPreset(item)"
            >
              <div class="preset-item-head">
                <span class="preset-name">{{ item.title }}</span>
                <a-tag v-if="item.badge" size="small" :color="item.badgeColor || 'arcoblue'">
                  {{ item.badge }}
                </a-tag>
              </div>
              <p class="preset-desc">{{ item.description }}</p>
              <ul class="preset-points">
                <li v-for="(p, idx) in item.points" :key="idx">{{ p }}</li>
              </ul>
            </button>
          </div>
        </div>

        <div class="form-card page-panel">
          <a-form ref="formRef" :model="form" layout="vertical" class="policy-form">
            <div class="form-section-title">作用域</div>
            <div class="form-grid">
              <a-form-item
                label="作用域类型"
                field="scope_type"
                tooltip="匹配优先级：环境 > 环境类型 > 空间 > 全局。未命中持久化策略时，生产环境会派生默认（禁止直发）。"
                :rules="[{ required: true, message: '请选择作用域类型' }]"
              >
                <a-select v-model="form.scope_type" :disabled="editMode" placeholder="选择作用域">
                  <a-option value="environment">环境（单个 Environment）</a-option>
                  <a-option value="env_type">环境类型（如全部 prod）</a-option>
                  <a-option value="namespace">业务空间</a-option>
                  <a-option value="global">全局默认</a-option>
                </a-select>
              </a-form-item>
              <a-form-item
                v-if="form.scope_type !== 'global'"
                label="作用域取值"
                field="scope_ref"
                :tooltip="scopeRefTooltip"
                :rules="[{ required: true, message: '请选择作用域取值' }]"
              >
                <a-select
                  v-model="form.scope_ref"
                  :placeholder="scopeRefPlaceholder"
                  :disabled="editMode"
                  :loading="scopeOptionsLoading"
                  allow-search
                  allow-clear
                >
                  <a-option
                    v-for="opt in scopeRefOptions"
                    :key="opt.value"
                    :value="opt.value"
                    :label="opt.label"
                  >
                    <div class="scope-opt">
                      <span>{{ opt.label }}</span>
                      <span v-if="opt.hint" class="option-muted">{{ opt.hint }}</span>
                    </div>
                  </a-option>
                </a-select>
              </a-form-item>
              <a-form-item
                label="启用"
                field="enabled"
                tooltip="关闭后本条不参与求值，将回退到更上层作用域或派生默认"
              >
                <a-switch v-model="form.enabled" />
              </a-form-item>
              <a-form-item
                label="时区"
                field="timezone"
                tooltip="关联变更窗口求值时使用的时区"
              >
                <a-input v-model="form.timezone" placeholder="Asia/Shanghai" allow-clear />
              </a-form-item>
            </div>

            <div class="form-section-title">直发与策略</div>
            <div class="form-grid">
              <a-form-item
                label="单元页直发"
                field="direct_deploy"
                class="is-full"
                tooltip="deny：禁止从部署单元页直接 CreateServiceDeploy，须 Blueprint 编排或合法破窗；allow：允许直发（开发/测试常见）"
                :rules="[{ required: true, message: '请选择直发策略' }]"
              >
                <a-radio-group v-model="form.direct_deploy" direction="vertical">
                  <a-radio value="deny">
                    <span class="radio-title">禁止直发</span>
                    <span class="radio-desc">生产推荐：须走发布蓝图；紧急场景可开破窗</span>
                  </a-radio>
                  <a-radio value="allow">
                    <span class="radio-title">允许直发</span>
                    <span class="radio-desc">开发/测试：可在部署单元详情页直接发起部署</span>
                  </a-radio>
                </a-radio-group>
              </a-form-item>
              <a-form-item
                label="允许的部署策略"
                field="allowed_strategies"
                class="is-full"
                tooltip="空表示不限制。填写后 CreateServiceDeploy.strategy 必须落在白名单内"
              >
                <a-select
                  v-model="form.allowed_strategies"
                  multiple
                  allow-clear
                  placeholder="不限制（推荐生产按需收紧）"
                >
                  <a-option value="rolling">rolling · 滚动</a-option>
                  <a-option value="sequential">sequential · 顺序</a-option>
                  <a-option value="blue_green">blue_green · 蓝绿</a-option>
                  <a-option value="canary">canary · 金丝雀</a-option>
                  <a-option value="recreate">recreate · 重建</a-option>
                  <a-option value="custom">custom · 自定义</a-option>
                </a-select>
              </a-form-item>
            </div>

            <div class="form-section-title">配置与破窗</div>
            <div class="form-grid">
              <a-form-item
                label="要求配置已发布"
                field="require_published_config"
                tooltip="开启后 DeployConfig 必须为 published，禁止携带 draft 配置发生产"
              >
                <a-switch v-model="form.require_published_config" />
              </a-form-item>
              <a-form-item
                label="允许紧急破窗"
                field="breakglass_enabled"
                tooltip="在禁止直发时，允许以 source=breakglass 强制部署并写强审计（默认仍不豁免封网）"
              >
                <a-switch v-model="form.breakglass_enabled" />
              </a-form-item>
              <a-form-item
                v-if="form.breakglass_enabled"
                label="破窗必须填写原因"
                field="breakglass_reason_required"
                tooltip="合规留痕：无原因的破窗请求将被拒绝"
              >
                <a-switch v-model="form.breakglass_reason_required" />
              </a-form-item>
              <a-form-item
                label="备注"
                field="remark"
                class="is-full"
                tooltip="给平台管理员看的说明，可写策略意图、责任人、生效说明等"
              >
                <a-textarea
                  v-model="form.remark"
                  placeholder="可选：说明本策略的用途与责任边界"
                  :auto-size="{ minRows: 3, maxRows: 6 }"
                  allow-clear
                />
              </a-form-item>
            </div>
          </a-form>
        </div>
      </div>
    </a-spin>
  </div>
</template>

<script setup>
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { Message } from '@arco-design/web-vue'
import { IconLeft } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import PermAction from '@/components/PermAction.vue'
import { useFootprintBack } from '@/composables/useFootprintBack'
import {
  ENV_TYPE_OPTIONS,
  ensureEnvironmentCatalog,
  envDisplayTitle,
  envTypeLabel,
} from '@/utils/environment'

const route = useRoute()
const { goBack } = useFootprintBack({ name: 'DeployControl', query: { tab: 'policies' } })

const formRef = ref(null)
const loading = ref(false)
const submitting = ref(false)
const scopeOptionsLoading = ref(false)
const environments = ref([])
const namespaces = ref([])
const selectedPreset = ref('prod_standard')
const applyingPreset = ref(false)

const editMode = computed(() => !!route.params.id)
const heroTitle = computed(() => (editMode.value ? '编辑管控策略' : '新建管控策略'))

/** 常见场景预设：填充表单，降低空白配置成本 */
const POLICY_PRESETS = [
  {
    id: 'prod_standard',
    title: '生产标准管控',
    badge: '推荐',
    badgeColor: 'green',
    description: '全部生产环境禁止单元页直发，须走发布蓝图；保留紧急破窗。',
    points: ['作用域：环境类型 = prod', '禁止直发 + 配置须已发布', '允许破窗（须填原因）', '策略：滚动 / 金丝雀 / 蓝绿'],
    values: {
      scope_type: 'env_type',
      scope_ref: 'prod',
      enabled: true,
      timezone: 'Asia/Shanghai',
      direct_deploy: 'deny',
      allowed_strategies: ['rolling', 'canary', 'blue_green'],
      require_published_config: true,
      breakglass_enabled: true,
      breakglass_reason_required: true,
      remark: '预设：生产标准管控 — 禁止直发，蓝图编排，紧急可破窗',
    },
  },
  {
    id: 'prod_strict',
    title: '生产严格管控',
    badge: '加严',
    badgeColor: 'orangered',
    description: '核心交易类生产：仅允许滚动/金丝雀，禁止 recreate 等激进策略。',
    points: ['作用域：环境类型 = prod', '禁止直发 + 配置须已发布', '破窗开启且必填原因', '策略仅 rolling / canary'],
    values: {
      scope_type: 'env_type',
      scope_ref: 'prod',
      enabled: true,
      timezone: 'Asia/Shanghai',
      direct_deploy: 'deny',
      allowed_strategies: ['rolling', 'canary'],
      require_published_config: true,
      breakglass_enabled: true,
      breakglass_reason_required: true,
      remark: '预设：生产严格管控 — 仅滚动/金丝雀，禁止 recreate/custom',
    },
  },
  {
    id: 'dr_mirror',
    title: '灾备同生产',
    badge: 'DR',
    badgeColor: 'purple',
    description: '灾备环境与生产同级门禁，避免绕过蓝图直接推 DR。',
    points: ['作用域：环境类型 = dr', '规则对齐生产标准', '禁止直发 + 可破窗'],
    values: {
      scope_type: 'env_type',
      scope_ref: 'dr',
      enabled: true,
      timezone: 'Asia/Shanghai',
      direct_deploy: 'deny',
      allowed_strategies: ['rolling', 'canary', 'blue_green'],
      require_published_config: true,
      breakglass_enabled: true,
      breakglass_reason_required: true,
      remark: '预设：灾备同生产 — 与 prod 同等管控力度',
    },
  },
  {
    id: 'pre_gate',
    title: '预发验证门禁',
    badge: '预发',
    description: '预发接近生产：仍要求蓝图与已发布配置，便于演练真实发布路径。',
    points: ['作用域：环境类型 = pre', '禁止直发，演练蓝图路径', '配置须已发布', '策略不限'],
    values: {
      scope_type: 'env_type',
      scope_ref: 'pre',
      enabled: true,
      timezone: 'Asia/Shanghai',
      direct_deploy: 'deny',
      allowed_strategies: [],
      require_published_config: true,
      breakglass_enabled: true,
      breakglass_reason_required: true,
      remark: '预设：预发验证门禁 — 对齐生产流程，策略放宽便于演练',
    },
  },
  {
    id: 'dev_free',
    title: '开发联调放开',
    badge: '开发',
    badgeColor: 'gray',
    description: '开发环境允许单元页直发，方便日常调试，不做严格配置门禁。',
    points: ['作用域：环境类型 = dev', '允许直发', '不强制配置已发布', '策略不限'],
    values: {
      scope_type: 'env_type',
      scope_ref: 'dev',
      enabled: true,
      timezone: 'Asia/Shanghai',
      direct_deploy: 'allow',
      allowed_strategies: [],
      require_published_config: false,
      breakglass_enabled: false,
      breakglass_reason_required: false,
      remark: '预设：开发联调放开 — 允许直发，降低日常成本',
    },
  },
  {
    id: 'test_free',
    title: '测试环境放开',
    badge: '测试',
    badgeColor: 'gray',
    description: '测试环境与开发类似，允许直发以便自动化与手工验证。',
    points: ['作用域：环境类型 = test', '允许直发', '不强制配置已发布', '策略不限'],
    values: {
      scope_type: 'env_type',
      scope_ref: 'test',
      enabled: true,
      timezone: 'Asia/Shanghai',
      direct_deploy: 'allow',
      allowed_strategies: [],
      require_published_config: false,
      breakglass_enabled: false,
      breakglass_reason_required: false,
      remark: '预设：测试环境放开 — 允许直发',
    },
  },
]

const form = reactive({
  scope_type: 'env_type',
  scope_ref: 'prod',
  enabled: true,
  timezone: 'Asia/Shanghai',
  direct_deploy: 'deny',
  allowed_strategies: [],
  require_published_config: true,
  breakglass_enabled: true,
  breakglass_reason_required: true,
  remark: '',
})

const applyPreset = (item, { silent = false } = {}) => {
  if (!item?.values || editMode.value) return
  applyingPreset.value = true
  selectedPreset.value = item.id
  Object.assign(form, {
    ...item.values,
    allowed_strategies: [...(item.values.allowed_strategies || [])],
  })
  // 若 catalog 尚无该 env_type，清空取值让用户改选
  if (
    form.scope_type === 'env_type' &&
    form.scope_ref &&
    ENV_TYPE_OPTIONS.length > 0 &&
    !ENV_TYPE_OPTIONS.some((o) => o.value === form.scope_ref)
  ) {
    form.scope_ref = ''
  }
  applyingPreset.value = false
  if (!silent) {
    Message.success(`已应用「${item.title}」，可按需微调后创建`)
  }
}

const scopeRefPlaceholder = computed(() => {
  if (form.scope_type === 'env_type') return '选择环境类型'
  if (form.scope_type === 'environment') return '选择环境'
  if (form.scope_type === 'namespace') return '选择业务空间'
  return ''
})

const scopeRefTooltip = computed(() => {
  if (form.scope_type === 'env_type') return '对应 CMDB Environment.Type，如 prod、pre'
  if (form.scope_type === 'environment') {
    return '对应 Environment.Id，用于单环境加严；列表为当前可见环境（含公共与本空间）'
  }
  if (form.scope_type === 'namespace') return '业务空间编码，约束该空间下的部署'
  return ''
})

const scopeRefOptions = computed(() => {
  let options = []
  if (form.scope_type === 'env_type') {
    options = (ENV_TYPE_OPTIONS || []).map((opt) => ({
      value: opt.value,
      label: opt.label || opt.value,
      hint: opt.value,
    }))
  } else if (form.scope_type === 'environment') {
    options = environments.value.map((env) => ({
      value: env.id,
      label: envDisplayTitle(env),
      hint: `${env.name || '-'} · ${envTypeLabel(env.type)} · ${env.namespace || '-'}`,
    }))
  } else if (form.scope_type === 'namespace') {
    options = namespaces.value.map((ns) => {
      const code = ns.code || ns.name || ''
      return {
        value: code,
        label: ns.name || code,
        hint: code,
      }
    })
  }
  // 编辑态：当前值不在选项中时补一条，避免只显示裸 Id
  const current = String(form.scope_ref || '').trim()
  if (current && !options.some((o) => o.value === current)) {
    options = [{ value: current, label: current, hint: '当前已保存取值' }, ...options]
  }
  return options
})

const loadScopeOptions = async () => {
  scopeOptionsLoading.value = true
  try {
    await ensureEnvironmentCatalog()
    const [envResp, nsResp] = await Promise.all([
      API.cmdb.EnvironmentList({ page_size: 200, page_number: 1 }),
      API.mcenter.NamespaceList({ page_size: 200, page_number: 1, enabled: true }),
    ])
    environments.value = envResp?.items || []
    namespaces.value = nsResp?.items || []
  } catch (e) {
    Message.error(e?.message || '加载作用域选项失败')
  } finally {
    scopeOptionsLoading.value = false
  }
}

watch(
  () => form.scope_type,
  (type, prev) => {
    if (editMode.value || applyingPreset.value || type === prev) return
    selectedPreset.value = ''
    if (type === 'global') {
      form.scope_ref = ''
      return
    }
    if (type === 'env_type') {
      form.scope_ref = ENV_TYPE_OPTIONS.some((o) => o.value === 'prod') ? 'prod' : ''
      return
    }
    form.scope_ref = ''
  },
)

watch(
  () => [
    form.direct_deploy,
    form.require_published_config,
    form.breakglass_enabled,
    form.allowed_strategies?.join(','),
  ],
  () => {
    if (editMode.value || applyingPreset.value) return
    // 用户手改关键字段后取消预设高亮，避免误以为仍是模板态
    if (selectedPreset.value) selectedPreset.value = ''
  },
)

const loadDetail = async () => {
  if (!editMode.value) return
  loading.value = true
  try {
    const ins = await API.mdeploy.DeployPolicyDetail(route.params.id)
    Object.assign(form, {
      scope_type: ins.scope_type || 'env_type',
      scope_ref: ins.scope_ref || '',
      enabled: !!ins.enabled,
      timezone: ins.timezone || 'Asia/Shanghai',
      direct_deploy: ins.direct_deploy || 'deny',
      allowed_strategies: [...(ins.allowed_strategies || [])],
      require_published_config: !!ins.require_published_config,
      breakglass_enabled: !!ins.breakglass_enabled,
      breakglass_reason_required: ins.breakglass_reason_required !== false,
      remark: ins.remark || '',
    })
  } catch (e) {
    Message.error(e?.message || '加载策略失败')
    goBack()
  } finally {
    loading.value = false
  }
}

const buildPayload = () => ({
  scope_type: form.scope_type,
  scope_ref: form.scope_type === 'global' ? '' : String(form.scope_ref || '').trim(),
  enabled: form.enabled,
  timezone: form.timezone || 'Asia/Shanghai',
  direct_deploy: form.direct_deploy,
  allowed_strategies: form.allowed_strategies || [],
  require_published_config: form.require_published_config,
  breakglass_enabled: form.breakglass_enabled,
  breakglass_reason_required: form.breakglass_reason_required,
  remark: form.remark || '',
})

const handleSubmit = async () => {
  if (form.scope_type !== 'global' && !String(form.scope_ref || '').trim()) {
    Message.warning('请选择作用域取值')
    return
  }
  const errors = await formRef.value?.validate?.()
  if (errors) return

  submitting.value = true
  try {
    const payload = buildPayload()
    if (editMode.value) {
      await API.mdeploy.UpdateDeployPolicy(route.params.id, payload)
      Message.success('策略已保存')
    } else {
      await API.mdeploy.EnsureDeployPolicy(payload)
      Message.success('策略已创建')
    }
    goBack()
  } catch (e) {
    Message.error(e?.message || '保存失败')
  } finally {
    submitting.value = false
  }
}

onMounted(async () => {
  await loadScopeOptions()
  await loadDetail()
  if (!editMode.value) {
    const def = POLICY_PRESETS.find((p) => p.id === 'prod_standard')
    if (def) applyPreset(def, { silent: true })
  }
})
</script>

<style scoped>
.form-spin {
  display: block;
  width: 100%;
}

.preset-card {
  margin-bottom: 16px;
}

.preset-lead {
  margin: -4px 0 14px;
  color: var(--color-text-3);
  font-size: 13px;
  line-height: 1.5;
}

.preset-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 12px;
}

.preset-item {
  display: block;
  width: 100%;
  margin: 0;
  padding: 14px 14px 12px;
  text-align: left;
  cursor: pointer;
  background: var(--color-fill-1);
  border: 1px solid var(--color-border-2);
  border-radius: 0;
  transition: border-color 0.15s ease, background 0.15s ease;
}

.preset-item:hover {
  border-color: rgb(var(--primary-6));
  background: var(--color-fill-2);
}

.preset-item.is-active {
  border-color: rgb(var(--primary-6));
  background: rgba(var(--primary-6), 0.06);
}

.preset-item-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  margin-bottom: 6px;
}

.preset-name {
  font-size: 14px;
  font-weight: 600;
  color: var(--color-text-1);
}

.preset-desc {
  margin: 0 0 8px;
  color: var(--color-text-2);
  font-size: 12px;
  line-height: 1.45;
}

.preset-points {
  margin: 0;
  padding-left: 16px;
  color: var(--color-text-3);
  font-size: 12px;
  line-height: 1.5;
}

@media (max-width: 1100px) {
  .preset-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

@media (max-width: 720px) {
  .preset-grid {
    grid-template-columns: 1fr;
  }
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

.form-section-title:not(:first-child) {
  margin-top: 28px;
  padding-top: 20px;
  border-top: 1px solid var(--color-border-2);
}

.form-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 0 16px;
}

.form-grid :deep(.is-full) {
  grid-column: 1 / -1;
}

.radio-title {
  font-weight: 500;
}

.radio-desc {
  display: block;
  margin-top: 2px;
  color: var(--color-text-3);
  font-size: 12px;
  line-height: 1.4;
}

.policy-form :deep(.arco-radio) {
  align-items: flex-start;
  margin-bottom: 10px;
}

.scope-opt {
  display: flex;
  flex-wrap: wrap;
  align-items: baseline;
  gap: 8px;
}

.option-muted {
  color: var(--color-text-3);
  font-size: 12px;
}

@media (max-width: 768px) {
  .form-grid {
    grid-template-columns: 1fr;
  }
}
</style>
