<template>
  <div class="detail-hero-page page-container">
    <a-spin :loading="loading" class="form-spin">
      <section class="detail-hero">
        <a-button type="text" class="detail-hero-back" aria-label="返回" @click="goBack">
          <template #icon><icon-left /></template>
        </a-button>
        <div class="detail-hero-main">
          <div class="detail-hero-title-row">
            <h1 class="detail-hero-title">{{ heroTitle }}</h1>
            <a-tag :color="isEdit ? 'orangered' : 'arcoblue'" size="medium">
              {{ isEdit ? '编辑' : '新建' }}
            </a-tag>
            <a-tag v-if="form.is_default" color="arcoblue" size="medium">默认</a-tag>
            <a-tag :color="form.enabled ? 'green' : 'gray'" size="medium">
              {{ form.enabled ? '启用' : '停用' }}
            </a-tag>
          </div>
          <p class="detail-hero-desc">
            接入 DeepSeek、通义等大模型，供页内助手调用。填厂商地址与模型名，密钥用平台 Secret，不要把 API Key 贴进表单。
          </p>
        </div>
        <div class="detail-hero-actions">
          <a-button @click="goBack">取消</a-button>
          <PermAction code="ai.quota:manage" :block-reason="submitBlockReason">
            <template #default="{ disabled }">
              <a-button
                type="primary"
                :disabled="disabled"
                :loading="submitting"
                @click="handleSubmit"
              >
                {{ isEdit ? '保存更改' : '创建接入' }}
              </a-button>
            </template>
          </PermAction>
        </div>
      </section>

      <div class="detail-body policy-layout">
        <div class="form-stack">
          <div v-if="!isEdit" class="form-card page-panel preset-card">
            <div class="form-section-title">常用场景</div>
            <p class="preset-lead">
              点一下自动填好地址与推荐模型；密钥仍从下方选择。新模型由平台目录适配，也可自行输入。
            </p>
            <div class="preset-grid">
              <button
                v-for="item in vendorPresets"
                :key="item.id"
                type="button"
                class="preset-item"
                :class="{ 'is-active': selectedPreset === item.id }"
                @click="applyPreset(item)"
              >
                <div class="preset-item-head">
                  <span class="preset-name">{{ item.label }}</span>
                  <a-tag v-if="item.badge" size="small" :color="item.color || 'arcoblue'">
                    {{ item.badge }}
                  </a-tag>
                </div>
                <p class="preset-desc">{{ item.description }}</p>
              </button>
            </div>
          </div>

          <div class="form-card page-panel">
            <a-form :model="form" layout="vertical" class="policy-form">
              <div class="form-section-title">基本信息</div>
              <div class="form-grid">
                <a-form-item
                  label="名称"
                  field="name"
                  class="is-full"
                  required
                  :tooltip="TERM.provider"
                >
                  <a-input
                    v-model="form.name"
                    placeholder="如 DeepSeek / 通义 / 内网 LiteLLM"
                    allow-clear
                    :max-length="64"
                    show-word-limit
                  />
                  <template #extra>给人看的名字，会出现在项目「选用平台模型」下拉里。</template>
                </a-form-item>
                <a-form-item label="说明" field="description" class="is-full">
                  <a-textarea
                    v-model="form.description"
                    placeholder="可选：用途、责任人或适用环境"
                    :auto-size="{ minRows: 2, maxRows: 4 }"
                    :max-length="200"
                    show-word-limit
                    allow-clear
                  />
                </a-form-item>
                <a-form-item label="启用" field="enabled" :tooltip="TERM.enabled">
                  <div class="switch-row">
                    <a-switch v-model="form.enabled" />
                    <span class="switch-hint">{{ form.enabled ? '项目可选此接入' : '目录可见但不可选用' }}</span>
                  </div>
                </a-form-item>
                <a-form-item
                  v-if="!isEdit"
                  label="设为全站默认"
                  field="is_default"
                  :tooltip="TERM.is_default"
                >
                  <div class="switch-row">
                    <a-switch v-model="form.is_default" />
                    <span class="switch-hint">首条接入会自动成为默认</span>
                  </div>
                </a-form-item>
              </div>

              <div class="form-section-title form-section-title--tip">
                <span>连接配置</span>
                <a-tooltip :content="TERM.openai_compatible">
                  <span class="term-tip" tabindex="0" aria-label="OpenAI 兼容说明">
                    <icon-question-circle />
                  </span>
                </a-tooltip>
              </div>
              <div class="form-grid">
                <a-form-item
                  label="服务地址（Base URL）"
                  field="base_url"
                  class="is-full"
                  :tooltip="TERM.base_url"
                >
                  <a-input
                    v-model="form.base_url"
                    placeholder="https://api.deepseek.com"
                    allow-clear
                  />
                  <template #extra>
                    厂商 API 根地址；可无 /v1。不要填管理控制台网页 URL。
                  </template>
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
                    与厂商文档完全一致，区分大小写。可下拉选择，也可直接输入。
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
                  class="is-full"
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
                      （类型 token，值为上游 API Key），完成后点「刷新」。
                    </template>
                    <template v-else>
                      从运维密钥管理选择；值为上游 API Key，不在此页明文填写。详见
                      <router-link class="secret-link" :to="{ name: 'OpsSecretList' }" target="_blank">
                        密钥管理
                      </router-link>
                      。
                    </template>
                  </template>
                </a-form-item>
              </div>

              <div class="form-section-title">失败策略</div>
              <div class="form-grid">
                <a-form-item
                  label="上游不可用时"
                  field="fallback"
                  class="is-full"
                  :tooltip="TERM.fallback"
                >
                  <a-radio-group v-model="form.fallback" type="button">
                    <a-radio value="rules">回落规则回答（推荐）</a-radio>
                    <a-radio value="error">直接报错</a-radio>
                  </a-radio-group>
                  <template #extra>
                    对应配置值 rules / error。推荐回落规则，保证页内助手始终有回复。
                  </template>
                </a-form-item>
              </div>
            </a-form>
          </div>
        </div>

        <aside class="policy-aside page-panel">
          <div class="aside-block">
            <h4 class="aside-title">预览</h4>
            <dl class="aside-facts">
              <div>
                <dt>名称</dt>
                <dd>{{ form.name?.trim() || '—' }}</dd>
              </div>
              <div>
                <dt>启用</dt>
                <dd>{{ form.enabled ? '是' : '否' }}</dd>
              </div>
              <div>
                <dt>默认</dt>
                <dd>{{ form.is_default ? '是' : '否' }}</dd>
              </div>
              <div>
                <dt>模型</dt>
                <dd>{{ form.model?.trim() || '—' }}</dd>
              </div>
              <div>
                <dt>地址</dt>
                <dd class="mono">{{ form.base_url?.trim() || '—' }}</dd>
              </div>
              <div>
                <dt>失败策略</dt>
                <dd>{{ form.fallback === 'error' ? '直接报错' : '回落规则' }}</dd>
              </div>
            </dl>
          </div>
          <div class="aside-block">
            <h4 class="aside-title">怎么配</h4>
            <ol class="howto">
              <li>选场景或手填名称、地址、模型</li>
              <li>在密钥管理创建 Secret（值为上游 Key）</li>
              <li>把 Secret Id 填回本页并保存</li>
              <li>需要时「设为默认」，或到项目里选用</li>
            </ol>
          </div>
        </aside>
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
const { goBack } = useFootprintBack({ name: 'PlatformAiProvider' })

const isEdit = computed(() => !!route.params.id && route.name === 'PlatformAiProviderEdit')
const loading = ref(false)
const submitting = ref(false)
const secretLoading = ref(false)
const secretOptions = ref([])
const selectedPreset = ref('')
const vendorPresets = ref([])
const form = ref({
  name: '',
  description: '',
  enabled: true,
  is_default: false,
  base_url: '',
  model: '',
  api_key_secret_id: '',
  fallback: 'rules',
})

const heroTitle = computed(() => {
  if (isEdit.value) {
    const n = String(form.value.name || '').trim()
    return n || '编辑接入'
  }
  return '新建接入'
})

const submitBlockReason = computed(() => {
  if (!String(form.value.name || '').trim()) return '请填写名称'
  if (form.value.enabled && !String(form.value.base_url || '').trim()) {
    return '启用时须填写 base_url'
  }
  return ''
})

const secretSelectPlaceholder = computed(() => {
  if (secretLoading.value) return '加载密钥列表…'
  if (!secretOptions.value.length) return '暂无密钥，请先创建'
  return '选择 API Key 类 Secret'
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
  if (selectedPreset.value) {
    const hit = list.find((p) => p.id === selectedPreset.value)
    if (hit) return hit
  }
  const host = hostOf(form.value.base_url)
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
  if (activePreset.value?.models?.length) return '选择或输入模型名'
  return '输入网关 / 厂商模型名'
})

const applyPreset = (item) => {
  selectedPreset.value = item.id
  form.value = {
    ...form.value,
    name: item.label,
    base_url: item.base_url,
    model: item.default_model || form.value.model,
    fallback: 'rules',
    enabled: true,
  }
}

const loadCatalog = async () => {
  try {
    const cat = await API.ai.GetProviderCatalog()
    vendorPresets.value = Array.isArray(cat?.vendor_presets) ? cat.vendor_presets : []
  } catch {
    vendorPresets.value = []
  }
}

const load = async () => {
  if (!isEdit.value) return
  loading.value = true
  try {
    const p = await API.ai.GetPlatformProvider(route.params.id)
    form.value = {
      name: p.name || '',
      description: p.description || '',
      enabled: p.enabled !== false,
      is_default: !!p.is_default,
      base_url: p.base_url || '',
      model: p.model || '',
      api_key_secret_id: p.api_key_secret_id || '',
      fallback: p.fallback === 'error' ? 'error' : 'rules',
    }
    const host = hostOf(form.value.base_url)
    const hit = vendorPresets.value.find((x) => hostOf(x.base_url) === host)
    selectedPreset.value = hit?.id || ''
  } catch (e) {
    Message.error(e?.message || '加载失败')
    router.replace({ name: 'PlatformAiProvider' })
  } finally {
    loading.value = false
  }
}

const handleSubmit = async () => {
  if (submitBlockReason.value) {
    Message.warning(submitBlockReason.value)
    return
  }
  const payload = {
    name: String(form.value.name).trim(),
    description: String(form.value.description || '').trim(),
    enabled: !!form.value.enabled,
    base_url: String(form.value.base_url || '').trim(),
    model: String(form.value.model || '').trim(),
    api_key_secret_id: String(form.value.api_key_secret_id || '').trim(),
    fallback: form.value.fallback === 'error' ? 'error' : 'rules',
  }
  try {
    submitting.value = true
    if (isEdit.value) {
      await API.ai.UpdatePlatformProvider(route.params.id, payload)
      Message.success('已保存')
    } else {
      await API.ai.CreatePlatformProvider({
        ...payload,
        is_default: !!form.value.is_default,
      })
      Message.success('已创建')
    }
    goBack()
  } catch (e) {
    Message.error(e?.message || '保存失败')
  } finally {
    submitting.value = false
  }
}

onMounted(async () => {
  await loadCatalog()
  await Promise.all([load(), loadSecrets()])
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
.form-stack {
  display: flex;
  flex-direction: column;
  gap: 16px;
  min-width: 0;
}
.form-card {
  padding: 20px 24px 8px;
}
.form-section-title {
  margin: 0 0 12px;
  font-size: 14px;
  font-weight: 600;
  color: var(--color-text-1);
}
.form-section-title:not(:first-child) {
  margin-top: 24px;
  padding-top: 20px;
  border-top: 1px solid var(--color-border-2);
}
.form-section-title--tip {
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
.form-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 0 16px;
}
.form-grid :deep(.is-full) {
  grid-column: 1 / -1;
}
.policy-form :deep(.arco-form-item-extra) {
  color: var(--color-text-3);
  font-size: 12px;
  line-height: 1.45;
}
.switch-hint {
  margin: 0;
  color: var(--color-text-3);
  font-size: 12px;
  line-height: 1.45;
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
.switch-row {
  display: flex;
  align-items: center;
  gap: 10px;
  min-height: 32px;
}
.preset-lead {
  margin: 0 0 12px;
  color: var(--color-text-3);
  font-size: 12px;
  line-height: 1.45;
}
.preset-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 12px;
  margin-bottom: 8px;
}
.preset-item {
  margin: 0;
  padding: 12px 14px;
  text-align: left;
  border: 1px solid var(--color-border-2);
  background: var(--color-bg-2);
  cursor: pointer;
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
.preset-item:focus-visible {
  outline: 2px solid rgb(var(--primary-6));
  outline-offset: 1px;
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
  margin: 0;
  color: var(--color-text-3);
  font-size: 12px;
  line-height: 1.45;
}
.policy-aside {
  padding: 16px;
  position: sticky;
  top: 16px;
}
.aside-block + .aside-block {
  margin-top: 20px;
  padding-top: 16px;
  border-top: 1px solid var(--color-border-2);
}
.aside-title {
  margin: 0 0 10px;
  font-size: 13px;
  font-weight: 600;
}
.aside-text {
  margin: 0;
  font-size: 12px;
  color: var(--color-text-3);
  line-height: 1.55;
}
.aside-facts {
  margin: 0;
  display: grid;
  gap: 10px;
}
.aside-facts div {
  display: flex;
  justify-content: space-between;
  gap: 12px;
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
  color: var(--color-text-1);
}
.aside-facts dd.mono {
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 11px;
}
.howto {
  margin: 0;
  padding-left: 18px;
  font-size: 12px;
  color: var(--color-text-3);
  line-height: 1.65;
}
@media (max-width: 1100px) {
  .preset-grid {
    grid-template-columns: 1fr;
  }
}
@media (max-width: 900px) {
  .policy-layout {
    grid-template-columns: 1fr;
  }
  .policy-aside {
    position: static;
  }
  .form-grid {
    grid-template-columns: 1fr;
  }
}
</style>
