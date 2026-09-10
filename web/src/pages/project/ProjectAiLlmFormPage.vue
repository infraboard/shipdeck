<template>
  <div class="detail-hero-page page-container">
    <a-spin :loading="loading" class="form-spin">
      <section class="detail-hero">
        <a-button type="text" class="detail-hero-back" aria-label="返回" @click="goBack">
          <template #icon><icon-left /></template>
        </a-button>
        <div class="detail-hero-main">
          <div class="detail-hero-title-row">
            <h1 class="detail-hero-title">大模型</h1>
            <a-tag v-if="nsTag" color="arcoblue" size="medium">{{ nsTag }}</a-tag>
            <a-tag v-if="form.mode === 'platform_default'" color="gray" size="medium">平台默认</a-tag>
            <a-tag v-else-if="form.mode === 'provider_ref'" color="arcoblue" size="medium">选用平台</a-tag>
            <a-tag v-else color="green" size="medium">自定义</a-tag>
          </div>
          <p class="detail-hero-desc">
            决定本空间页内助手用哪家大模型：跟平台默认、选已接入的模型，或自己填地址与密钥。
          </p>
        </div>
        <div class="detail-hero-actions">
          <a-button @click="goBack">取消</a-button>
          <a-button
            v-if="view?.mode && view.mode !== 'platform_default'"
            status="warning"
            :loading="clearing"
            @click="handleClear"
          >
            恢复平台默认
          </a-button>
          <PermAction code="ai.quota:manage" :block-reason="submitBlockReason">
            <template #default="{ disabled }">
              <a-button
                type="primary"
                :disabled="disabled"
                :loading="submitting"
                @click="handleSubmit"
              >
                保存更改
              </a-button>
            </template>
          </PermAction>
        </div>
      </section>

      <div class="detail-body policy-layout">
        <div class="form-card page-panel">
          <a-form :model="form" layout="vertical" class="policy-form">
            <div class="form-section-head">
              <h3 class="form-section-title">选用方式</h3>
              <p class="form-section-desc">多数情况选「平台默认」即可；有特殊模型需求再选用或自定义。</p>
            </div>
            <a-form-item
              label="模式"
              field="mode"
              :tooltip="'平台默认：跟全站默认接入。选用：从平台已接入的模型里挑一条。自定义：本空间自填连接参数。'"
            >
              <a-radio-group v-model="form.mode" direction="vertical">
                <a-radio
                  v-for="opt in modeOptions"
                  :key="opt.value"
                  :value="opt.value"
                >
                  <div class="mode-label">{{ opt.label }}</div>
                  <div v-if="opt.description" class="mode-desc">{{ opt.description }}</div>
                </a-radio>
              </a-radio-group>
            </a-form-item>

            <template v-if="form.mode === 'provider_ref'">
              <a-form-item
                label="平台模型"
                field="provider_id"
                :tooltip="TERM.provider_ref"
              >
                <a-select
                  v-model="form.provider_id"
                  placeholder="选择平台已接入的模型"
                  allow-clear
                  :options="providerSelectOptions"
                />
                <template v-if="!providers.length" #extra>
                  平台尚未接入大模型，请到系统设置 → 模型接入 创建。
                </template>
              </a-form-item>
            </template>

            <template v-if="form.mode === 'custom'">
              <div class="form-section-head form-section-head--tip">
                <h3 class="form-section-title">
                  自定义连接
                  <a-tooltip :content="TERM.openai_compatible">
                    <span class="term-tip" tabindex="0" aria-label="OpenAI 兼容说明">
                      <icon-question-circle />
                    </span>
                  </a-tooltip>
                </h3>
                <p class="form-section-desc">未填项继承当前平台默认生效值。</p>
              </div>
              <a-form-item label="启用大模型" field="enabled_mode" :tooltip="TERM.enabled">
                <a-radio-group v-model="form.enabled_mode" type="button">
                  <a-radio value="inherit">继承平台</a-radio>
                  <a-radio value="on">开启</a-radio>
                  <a-radio value="off">关闭</a-radio>
                </a-radio-group>
                <template #extra>平台：{{ platform.enabled ? '开启' : '关闭' }}</template>
              </a-form-item>
              <a-form-item label="服务地址（Base URL）" field="base_url" :tooltip="TERM.base_url">
                <a-input
                  v-model="form.base_url"
                  placeholder="留空继承平台"
                  allow-clear
                />
                <template #extra>平台：{{ platform.base_url || '（未配置）' }}</template>
              </a-form-item>
              <a-form-item label="模型名（Model）" field="model" :tooltip="TERM.model">
                <a-select
                  v-model="form.model"
                  :placeholder="modelSelectPlaceholder"
                  allow-clear
                  allow-search
                  allow-create
                >
                  <a-option
                    v-for="opt in modelOptions"
                    :key="opt.value"
                    :value="opt.value"
                    :label="opt.label || opt.value"
                  >
                    <div class="model-opt">
                      <span>{{ opt.label || opt.value }}</span>
                      <span v-if="opt.group === 'recommended'" class="option-muted">推荐</span>
                    </div>
                    <div v-if="opt.description" class="option-muted model-opt-desc">
                      {{ opt.description }}
                    </div>
                  </a-option>
                </a-select>
                <template #extra>
                  留空则继承平台。可下拉选择，也可自行输入。
                  <a
                    v-if="activePreset?.docs_url"
                    class="secret-link"
                    :href="activePreset.docs_url"
                    target="_blank"
                    rel="noopener noreferrer"
                  >{{ activePreset.docs_label || '官方模型说明' }}</a>
                </template>
              </a-form-item>
              <a-form-item
                label="密钥引用（Secret Id）"
                field="api_key_secret_id"
                :tooltip="TERM.secret_id"
              >
                <div class="secret-select-row">
                  <a-select
                    v-model="form.api_key_secret_id"
                    :placeholder="secretSelectPlaceholder"
                    allow-clear
                    allow-search
                    :loading="secretLoading"
                    @popup-visible-change="(open) => open && loadSecrets()"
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
                  <a-button :loading="secretLoading" @click="loadSecrets">刷新</a-button>
                  <a-button type="outline" @click="goCreateSecret">去创建</a-button>
                </div>
                <template #extra>
                  <template v-if="!secretLoading && !secretOptions.length">
                    暂无可用密钥。请
                    <router-link class="secret-link" :to="{ name: 'OpsSecretCreate' }" target="_blank">
                      新建运维密钥
                    </router-link>
                    ，完成后点「刷新」。留空则继承平台。
                  </template>
                  <template v-else>
                    留空继承平台密钥。详见
                    <router-link class="secret-link" :to="{ name: 'OpsSecretList' }" target="_blank">
                      密钥管理
                    </router-link>
                    。
                  </template>
                </template>
              </a-form-item>
              <a-form-item label="失败策略" field="fallback_mode" :tooltip="TERM.fallback">
                <a-radio-group v-model="form.fallback_mode" type="button">
                  <a-radio value="inherit">继承</a-radio>
                  <a-radio value="rules">回落规则</a-radio>
                  <a-radio value="error">直接报错</a-radio>
                </a-radio-group>
              </a-form-item>
            </template>
          </a-form>
        </div>

        <aside class="policy-aside page-panel">
          <div class="aside-block">
            <h4 class="aside-title">当前生效</h4>
            <dl class="aside-facts">
              <div><dt>启用</dt><dd>{{ previewEnabled ? '是' : '否' }}</dd></div>
              <div><dt>地址</dt><dd class="mono">{{ previewBase || '—' }}</dd></div>
              <div><dt>模型</dt><dd>{{ previewModel || '—' }}</dd></div>
            </dl>
          </div>
          <div class="aside-block">
            <h4 class="aside-title">平台默认</h4>
            <dl class="aside-facts">
              <div><dt>启用</dt><dd>{{ platform.enabled ? '是' : '否' }}</dd></div>
              <div><dt>模型</dt><dd>{{ platform.model || '—' }}</dd></div>
            </dl>
          </div>
        </aside>
      </div>
    </a-spin>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Message, Modal } from '@arco-design/web-vue'
import { IconLeft, IconQuestionCircle } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import PermAction from '@/components/PermAction.vue'
import { useFootprintBack } from '@/composables/useFootprintBack'
import { AI_PROVIDER_TERM_HINTS } from '@/utils/aiProviderHints'
import {
  ensureSecretInList,
  listGatewayCredentialSecrets,
  resolveSecretKind,
  secretOptionLabel,
} from '@/utils/secret'

const TERM = AI_PROVIDER_TERM_HINTS

const route = useRoute()
const router = useRouter()
const namespaceId = computed(() => route.params.id)
const { goBack } = useFootprintBack({
  name: 'ProjectDetail',
  params: { id: namespaceId.value },
  query: { tab: 'ai' },
})

const loading = ref(false)
const submitting = ref(false)
const clearing = ref(false)
const secretLoading = ref(false)
const secretOptions = ref([])
const vendorPresets = ref([])
const namespaceSnapshot = ref(null)
const view = ref(null)
const modeOptions = ref([
  {
    value: 'platform_default',
    label: '平台默认',
    description: '跟随平台「模型接入」中的默认项；无目录则用启动配置',
  },
  {
    value: 'provider_ref',
    label: '选用平台模型',
    description: '从平台已接入的模型中选一条（不必自己填地址/密钥）',
  },
  {
    value: 'custom',
    label: '自定义',
    description: '本空间自填服务地址、模型名与 Secret Id；留空字段仍继承平台',
  },
])

const form = ref({
  mode: 'platform_default',
  provider_id: '',
  enabled_mode: 'inherit',
  base_url: '',
  model: '',
  api_key_secret_id: '',
  fallback_mode: 'inherit',
})

const platform = computed(() => view.value?.platform || {})
const providers = computed(() => view.value?.providers || [])
const providerSelectOptions = computed(() =>
  providers.value
    .filter((p) => p && p.enabled !== false)
    .map((p) => ({
      value: p.id,
      label: `${p.name}${p.is_default ? '（默认）' : ''} · ${p.model || p.base_url || p.id}`,
    })),
)

const nsTag = computed(
  () => namespaceSnapshot.value?.code || namespaceSnapshot.value?.name?.trim() || '',
)

const selectedProvider = computed(() =>
  providers.value.find((p) => p.id === form.value.provider_id),
)

const previewEnabled = computed(() => {
  if (form.value.mode === 'provider_ref') return !!selectedProvider.value?.enabled
  if (form.value.mode === 'custom') {
    if (form.value.enabled_mode === 'on') return true
    if (form.value.enabled_mode === 'off') return false
  }
  return !!platform.value.enabled
})

const previewBase = computed(() => {
  if (form.value.mode === 'provider_ref') return selectedProvider.value?.base_url || ''
  if (form.value.mode === 'custom') {
    return String(form.value.base_url || '').trim() || platform.value.base_url || ''
  }
  return platform.value.base_url || ''
})

const previewModel = computed(() => {
  if (form.value.mode === 'provider_ref') return selectedProvider.value?.model || ''
  if (form.value.mode === 'custom') {
    return String(form.value.model || '').trim() || platform.value.model || ''
  }
  return platform.value.model || ''
})

const submitBlockReason = computed(() => {
  if (!namespaceSnapshot.value?.code) return '空间信息加载中'
  if (form.value.mode === 'provider_ref' && !form.value.provider_id) {
    return '请选择平台已接入的模型'
  }
  if (previewEnabled.value && !String(previewBase.value || '').trim()) {
    return '启用大模型时须有服务地址'
  }
  return ''
})

const hostOf = (raw) => {
  try {
    return new URL(String(raw || '').trim()).host.toLowerCase()
  } catch {
    return ''
  }
}

const activePreset = computed(() => {
  const list = vendorPresets.value
  if (!list.length) return null
  const host = hostOf(previewBase.value)
  if (!host) return null
  return list.find((p) => hostOf(p.base_url) === host) || null
})

const modelOptions = computed(() => {
  const list = [...(activePreset.value?.models || [])]
  const cur = String(form.value.model || '').trim()
  if (cur && !list.some((m) => m.value === cur)) {
    list.push({ value: cur, label: cur, description: '自定义' })
  }
  return list
})

const modelSelectPlaceholder = computed(() => {
  if (activePreset.value?.models?.length) return '选择或输入；留空继承平台'
  return '输入模型名；留空继承平台'
})

const secretSelectPlaceholder = computed(() => {
  if (secretLoading.value) return '加载密钥列表…'
  if (!secretOptions.value.length) return '暂无密钥，可去创建或留空继承'
  return '选择密钥；留空继承平台'
})

const loadSecrets = async () => {
  secretLoading.value = true
  try {
    const items = await listGatewayCredentialSecrets()
    secretOptions.value = await ensureSecretInList(items, form.value.api_key_secret_id)
  } catch {
    secretOptions.value = await ensureSecretInList([], form.value.api_key_secret_id)
  } finally {
    secretLoading.value = false
  }
}

const goCreateSecret = () => {
  const r = router.resolve({ name: 'OpsSecretCreate' })
  window.open(r.href, '_blank', 'noopener,noreferrer')
}

const fillForm = (data) => {
  const mode = data?.mode || 'platform_default'
  const ov = data?.override
  let enabled_mode = 'inherit'
  if (ov?.enabled === true) enabled_mode = 'on'
  else if (ov?.enabled === false) enabled_mode = 'off'
  let fallback_mode = 'inherit'
  if (ov?.fallback === 'rules' || ov?.fallback === 'error') fallback_mode = ov.fallback
  form.value = {
    mode,
    provider_id: data?.provider_id || ov?.provider_id || '',
    enabled_mode,
    base_url: ov?.base_url || '',
    model: ov?.model || '',
    api_key_secret_id: ov?.api_key_secret_id || '',
    fallback_mode,
  }
}

const loadDetail = async () => {
  loading.value = true
  try {
    const ns = await API.mcenter.NamespaceDetail(namespaceId.value)
    namespaceSnapshot.value = ns
    try {
      const cat = await API.ai.GetProviderCatalog()
      if (cat?.space_llm_modes?.length) {
        modeOptions.value = cat.space_llm_modes
      }
      vendorPresets.value = Array.isArray(cat?.vendor_presets) ? cat.vendor_presets : []
    } catch {
      /* 使用本地兜底文案，与后端常量一致 */
    }
    const data = await API.ai.GetSpaceLLM(ns.code)
    view.value = data
    fillForm(data)
  } catch {
    namespaceSnapshot.value = null
    view.value = null
    Message.error('加载大模型配置失败')
  } finally {
    loading.value = false
  }
}

const handleSubmit = async () => {
  if (submitBlockReason.value) {
    Message.warning(submitBlockReason.value)
    return
  }
  const code = namespaceSnapshot.value?.code
  if (!code) return
  const payload = {
    namespace: code,
    mode: form.value.mode,
  }
  if (form.value.mode === 'provider_ref') {
    payload.provider_id = form.value.provider_id
  }
  if (form.value.mode === 'custom') {
    payload.enabled =
      form.value.enabled_mode === 'inherit'
        ? null
        : form.value.enabled_mode === 'on'
    payload.fallback =
      form.value.fallback_mode === 'inherit' ? null : form.value.fallback_mode
    const trimOrNull = (v) => {
      const s = String(v || '').trim()
      return s ? s : null
    }
    payload.base_url = trimOrNull(form.value.base_url)
    payload.model = trimOrNull(form.value.model)
    payload.api_key_secret_id = trimOrNull(form.value.api_key_secret_id)
  }
  try {
    submitting.value = true
    await API.ai.PutSpaceLLM(payload)
    Message.success('已保存')
    goBack()
  } catch (e) {
    Message.error(e?.message || '保存失败')
  } finally {
    submitting.value = false
  }
}

const handleClear = () => {
  const code = namespaceSnapshot.value?.code
  if (!code) return
  Modal.confirm({
    title: '恢复平台默认？',
    content: '将清除本空间选用/自定义，跟随平台默认接入。',
    onOk: async () => {
      clearing.value = true
      try {
        await API.ai.DeleteSpaceLLM(code)
        Message.success('已恢复平台默认')
        goBack()
      } finally {
        clearing.value = false
      }
    },
  })
}

onMounted(async () => {
  await loadDetail()
  await loadSecrets()
})
</script>

<style scoped>
.form-spin {
  display: block;
  width: 100%;
  min-height: 320px;
}
.policy-layout {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 280px;
  gap: 16px;
  align-items: start;
}
.form-section-head {
  margin: 0 0 12px;
}
.form-section-title {
  margin: 0;
  font-size: 15px;
  font-weight: 600;
  display: inline-flex;
  align-items: center;
  gap: 6px;
}
.term-tip {
  display: inline-flex;
  align-items: center;
  color: var(--color-text-3);
  font-size: 14px;
  cursor: help;
  line-height: 1;
}
.term-tip:focus-visible {
  outline: 2px solid rgb(var(--primary-6));
  outline-offset: 1px;
  border-radius: 2px;
}
.policy-form :deep(.arco-form-item-extra) {
  color: var(--color-text-3);
  font-size: 12px;
  line-height: 1.45;
}
.form-section-desc,
.mode-desc {
  margin: 4px 0 0;
  color: var(--color-text-3);
  font-size: 12px;
}
.mode-label {
  font-weight: 500;
}
.secret-select-row {
  display: flex;
  gap: 8px;
  align-items: flex-start;
}
.secret-select-row :deep(.arco-select) {
  flex: 1;
  min-width: 0;
}
.option-muted {
  margin-left: 8px;
  color: var(--color-text-3);
  font-size: 12px;
}
.model-opt {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}
.model-opt-desc {
  margin-left: 0;
  margin-top: 2px;
  display: block;
}
.secret-link {
  color: rgb(var(--primary-6));
  text-decoration: none;
  margin-left: 6px;
}
.secret-link:hover {
  text-decoration: underline;
}
.policy-aside {
  padding: 16px;
}
.aside-block + .aside-block {
  margin-top: 20px;
}
.aside-title {
  margin: 0 0 8px;
  font-size: 13px;
  font-weight: 600;
}
.aside-facts {
  margin: 0;
  display: grid;
  gap: 8px;
}
.aside-facts div {
  display: flex;
  justify-content: space-between;
  gap: 8px;
  font-size: 12px;
}
.aside-facts dt {
  color: var(--color-text-3);
  flex-shrink: 0;
}
.aside-facts dd {
  margin: 0;
  text-align: right;
  word-break: break-all;
}
.aside-facts dd.mono {
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 11px;
}
@media (max-width: 900px) {
  .policy-layout {
    grid-template-columns: 1fr;
  }
}
</style>
