<template>
  <div class="detail-hero-page page-container">
    <a-spin :loading="loading" class="form-spin">
      <section class="detail-hero">
        <a-button type="text" class="detail-hero-back" @click="goBack">
          <template #icon><icon-left /></template>
        </a-button>
        <div class="detail-hero-main">
          <div class="detail-hero-title-row">
            <h1 class="detail-hero-title">LLM 出口</h1>
            <a-tag v-if="nsTag" color="arcoblue" size="medium">{{ nsTag }}</a-tag>
            <a-tag v-if="view?.source === 'override'" color="green" size="medium">已覆盖</a-tag>
            <a-tag v-else color="gray" size="medium">平台默认</a-tag>
          </div>
          <p class="detail-hero-desc">
            覆盖本空间页内助手的模型出口（enabled / base_url / model / Secret）。密钥走 Secret Id，不进浏览器。
          </p>
        </div>
        <div class="detail-hero-actions">
          <a-button @click="goBack">取消</a-button>
          <a-button
            v-if="view?.source === 'override'"
            status="warning"
            :loading="clearing"
            @click="handleClear"
          >
            清除覆盖
          </a-button>
          <div class="hero-submit-wrap">
            <p v-if="submitBlockReason" class="submit-block-hint">{{ submitBlockReason }}</p>
            <a-tooltip v-if="submitBlockReason" :content="submitBlockReason">
              <span class="disabled-btn-wrap">
                <a-button type="primary" :disabled="true">保存</a-button>
              </span>
            </a-tooltip>
            <PermAction v-else code="ai.quota:manage">
              <template #default="{ disabled, reason }">
                <a-tooltip v-if="disabled" :content="reason || '无权限'">
                  <span class="disabled-btn-wrap">
                    <a-button type="primary" :disabled="true">保存</a-button>
                  </span>
                </a-tooltip>
                <a-button type="primary" :loading="submitting" @click="handleSubmit">保存</a-button>
              </template>
            </PermAction>
          </div>
        </div>
      </section>

      <div class="detail-body policy-layout">
        <div class="form-card page-panel">
          <a-form :model="form" layout="vertical" class="policy-form">
            <div class="form-section-head">
              <h3 class="form-section-title">空间覆盖</h3>
              <p class="form-section-desc">选「继承」或不填文本字段 = 使用平台默认。</p>
            </div>
            <a-form-item label="启用 LLM" field="enabled_mode">
              <a-radio-group v-model="form.enabled_mode" type="button">
                <a-radio value="inherit">继承平台</a-radio>
                <a-radio value="on">开启</a-radio>
                <a-radio value="off">关闭</a-radio>
              </a-radio-group>
              <div class="form-hint">平台默认：{{ platform.enabled ? '开启' : '关闭' }}</div>
            </a-form-item>
            <a-form-item label="Base URL" field="base_url">
              <a-input
                v-model="form.base_url"
                placeholder="留空继承；如 https://litellm.internal/v1"
                allow-clear
              />
              <div class="form-hint">平台：{{ platform.base_url || '（未配置）' }}</div>
            </a-form-item>
            <a-form-item label="Model" field="model">
              <a-input v-model="form.model" placeholder="留空继承" allow-clear />
              <div class="form-hint">平台：{{ platform.model || '（未配置）' }}</div>
            </a-form-item>
            <a-form-item label="API Key Secret Id" field="api_key_secret_id">
              <a-input
                v-model="form.api_key_secret_id"
                placeholder="留空继承平台 Secret"
                allow-clear
              />
              <div class="form-hint">
                平台：{{ platform.api_key_secret_id || '（未配置 / 可用本地 env）' }}
              </div>
            </a-form-item>
            <a-form-item label="失败策略" field="fallback_mode">
              <a-radio-group v-model="form.fallback_mode" type="button">
                <a-radio value="inherit">继承</a-radio>
                <a-radio value="rules">rules</a-radio>
                <a-radio value="error">error</a-radio>
              </a-radio-group>
              <div class="form-hint">平台：{{ platform.fallback || 'rules' }}</div>
            </a-form-item>
          </a-form>
        </div>

        <aside class="policy-aside page-panel">
          <div class="aside-block">
            <h4 class="aside-title">生效出口</h4>
            <dl class="aside-facts">
              <div><dt>启用</dt><dd>{{ effective.enabled ? '是' : '否' }}</dd></div>
              <div><dt>base_url</dt><dd class="mono">{{ effective.base_url || '—' }}</dd></div>
              <div><dt>model</dt><dd>{{ effective.model || '—' }}</dd></div>
              <div><dt>fallback</dt><dd>{{ effective.fallback || 'rules' }}</dd></div>
            </dl>
          </div>
          <div class="aside-block">
            <h4 class="aside-title">边界</h4>
            <p class="aside-text">
              开启时须有生效 base_url（空间或平台）。不对 API Key 开放写接口；IDE/MCP 自备模型。
            </p>
          </div>
        </aside>
      </div>
    </a-spin>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { Message, Modal } from '@arco-design/web-vue'
import { IconLeft } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import PermAction from '@/components/PermAction.vue'
import { useFootprintBack } from '@/composables/useFootprintBack'

const route = useRoute()
const namespaceId = computed(() => route.params.id)
const { goBack } = useFootprintBack({
  name: 'ProjectDetail',
  params: { id: namespaceId.value },
  query: { tab: 'ai' },
})

const loading = ref(false)
const submitting = ref(false)
const clearing = ref(false)
const namespaceSnapshot = ref(null)
const view = ref(null)

const form = ref({
  enabled_mode: 'inherit',
  base_url: '',
  model: '',
  api_key_secret_id: '',
  fallback_mode: 'inherit',
})

const platform = computed(() => view.value?.platform || {})
const effective = computed(() => view.value?.effective || {})

const nsTag = computed(
  () => namespaceSnapshot.value?.code || namespaceSnapshot.value?.name?.trim() || '',
)

const submitBlockReason = computed(() => {
  if (!namespaceSnapshot.value?.code) return '空间信息加载中'
  const willEnable =
    form.value.enabled_mode === 'on' ||
    (form.value.enabled_mode === 'inherit' && !!platform.value.enabled)
  const base =
    String(form.value.base_url || '').trim() || String(platform.value.base_url || '').trim()
  if (willEnable && !base) return '启用 LLM 时须有 base_url（空间或平台）'
  return ''
})

const fillForm = (ov) => {
  let enabled_mode = 'inherit'
  if (ov?.enabled === true) enabled_mode = 'on'
  else if (ov?.enabled === false) enabled_mode = 'off'
  let fallback_mode = 'inherit'
  if (ov?.fallback === 'rules' || ov?.fallback === 'error') fallback_mode = ov.fallback
  form.value = {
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
    const data = await API.ai.GetSpaceLLM(ns.code)
    view.value = data
    fillForm(data?.override)
  } catch {
    namespaceSnapshot.value = null
    view.value = null
    Message.error('加载 LLM 出口失败')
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
  const enabled =
    form.value.enabled_mode === 'inherit'
      ? null
      : form.value.enabled_mode === 'on'
  const fallback =
    form.value.fallback_mode === 'inherit' ? null : form.value.fallback_mode
  const trimOrNull = (v) => {
    const s = String(v || '').trim()
    return s ? s : null
  }
  try {
    submitting.value = true
    await API.ai.PutSpaceLLM({
      namespace: code,
      enabled,
      base_url: trimOrNull(form.value.base_url),
      model: trimOrNull(form.value.model),
      api_key_secret_id: trimOrNull(form.value.api_key_secret_id),
      fallback,
    })
    Message.success('LLM 出口已保存')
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
    title: '清除 LLM 出口覆盖？',
    content: '将恢复平台默认模型出口。',
    onOk: async () => {
      clearing.value = true
      try {
        await API.ai.DeleteSpaceLLM(code)
        Message.success('已清除覆盖')
        goBack()
      } finally {
        clearing.value = false
      }
    },
  })
}

onMounted(loadDetail)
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
}
.form-section-desc,
.form-hint {
  margin: 4px 0 0;
  color: var(--color-text-3);
  font-size: 12px;
}
.hero-submit-wrap {
  display: inline-flex;
  flex-direction: column;
  align-items: flex-end;
  gap: 4px;
}
.submit-block-hint {
  margin: 0;
  font-size: 12px;
  color: var(--color-text-3);
}
.disabled-btn-wrap {
  display: inline-block;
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
.aside-text {
  margin: 0;
  font-size: 12px;
  color: var(--color-text-3);
  line-height: 1.5;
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
