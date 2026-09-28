<template>
  <div class="detail-hero-page page-container">
    <a-spin :loading="loading" class="form-spin">
      <section class="detail-hero">
        <a-button type="text" class="detail-hero-back" @click="goBack">
          <template #icon><icon-left /></template>
        </a-button>
        <div class="detail-hero-main">
          <div class="detail-hero-title-row">
            <h1 class="detail-hero-title">{{ isEdit ? '编辑项目覆盖' : '覆盖项目规范' }}</h1>
            <a-tag v-if="nsTag" color="arcoblue" size="medium">{{ nsTag }}</a-tag>
          </div>
          <p class="detail-hero-desc">
            只改本空间。同类型 + 作业角色会覆盖角色基线；全员底线请追加，不要删掉安全条款。
          </p>
        </div>
        <div class="detail-hero-actions">
          <a-button @click="goBack">取消</a-button>
          <div class="hero-submit-wrap">
            <p v-if="submitBlockReason" class="submit-block-hint">{{ submitBlockReason }}</p>
            <a-tooltip v-if="submitBlockReason" :content="submitBlockReason">
              <span class="disabled-btn-wrap">
                <a-button type="primary" :disabled="true">保存</a-button>
              </span>
            </a-tooltip>
            <PermAction v-else code="ai.resource:manage">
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

      <div class="detail-body">
        <div class="form-card page-panel">
          <a-alert
            v-if="isSafetyFloor"
            type="warning"
            class="safety-alert"
            show-icon
          >
            这是全员底线。空间只能追加，不能删掉「不写 Key、不绕过门禁/审批」等安全条款，也不能停用本条。
          </a-alert>
          <a-form :model="form" layout="vertical">
            <div class="form-section-head">
              <h3 class="form-section-title">基本信息</h3>
            </div>
            <a-form-item label="标题" field="title" required>
              <a-input v-model="form.title" placeholder="如：本空间覆盖率 80%" allow-clear />
            </a-form-item>
            <a-form-item label="作业角色" field="audience" required>
              <a-select v-model="form.audience" :disabled="lockIdentity">
                <a-option
                  v-for="opt in audienceOptions"
                  :key="opt.value"
                  :value="opt.value"
                  :label="opt.label || opt.value"
                />
              </a-select>
            </a-form-item>
            <a-form-item label="类型" field="kind" required>
              <a-select v-model="form.kind" :disabled="lockIdentity" @change="onKindChange">
                <a-option
                  v-for="opt in kindOptions"
                  :key="opt.value"
                  :value="opt.value"
                  :label="opt.label || opt.value"
                />
              </a-select>
            </a-form-item>
            <a-form-item label="逻辑名" field="logical_name">
              <a-input v-model="form.logical_name" :disabled="lockIdentity" placeholder="default" />
            </a-form-item>
            <a-form-item label="升档提示" field="grant_hint">
              <a-select
                v-model="form.grant_hint"
                allow-clear
                placeholder="不提示"
              >
                <a-option
                  v-for="opt in grantHintOptions"
                  :key="opt.value"
                  :value="opt.value"
                  :label="opt.label || opt.value"
                />
              </a-select>
              <p class="is-muted">只出现在安装计划 warning，不会从检索里藏掉这条</p>
            </a-form-item>
            <a-form-item label="消费方式" field="consume" required>
              <a-select v-model="form.consume" @change="onConsumePicked">
                <a-option
                  v-for="opt in consumeOptions"
                  :key="opt.value"
                  :value="opt.value"
                  :label="opt.label || opt.value"
                />
              </a-select>
              <p class="is-muted">
                {{
                  consumeOptions.find((o) => o.value === form.consume)?.description ||
                  'live 只现取不钉盘；pin/both 才会进安装计划'
                }}
              </p>
              <p v-if="pinPathHint" class="is-muted pin-path-hint">
                Cursor 示例落点：<code>{{ pinPathHint }}</code>
              </p>
            </a-form-item>
            <a-form-item label="在本空间启用" field="enabled">
              <a-tooltip v-if="isSafetyFloor" content="全员底线不能停用">
                <span class="disabled-btn-wrap">
                  <a-switch :model-value="true" :disabled="true" />
                </span>
              </a-tooltip>
              <a-switch v-else v-model="form.enabled" />
              <p class="is-muted">关闭后本空间不再继承这条基线技能/规范；全员底线除外</p>
            </a-form-item>
            <div class="form-section-head">
              <h3 class="form-section-title">正文</h3>
            </div>
            <a-form-item :label="bodyLabel" field="body" required>
              <a-textarea
                v-model="form.body"
                :placeholder="bodyPlaceholder"
                :auto-size="{ minRows: 10, maxRows: 24 }"
              />
              <p class="is-muted">{{ bodyLen }} / 16000</p>
            </a-form-item>
          </a-form>
        </div>
      </div>
    </a-spin>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { Message } from '@arco-design/web-vue'
import { IconLeft } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import PermAction from '@/components/PermAction.vue'
import { useFootprintBack } from '@/composables/useFootprintBack'
import {
  ensureAiCatalog,
  AI_AUDIENCE_OPTIONS,
  AI_RESOURCE_KIND_OPTIONS,
  AI_GRANT_HINT_OPTIONS,
  AI_CONSUME_OPTIONS,
  defaultConsumeForKind,
  pinPathHintFor,
} from '@/utils/aiCatalog'

const route = useRoute()
const namespaceId = computed(() => route.params.id)
const rid = computed(() => route.params.rid)
const isEdit = computed(() => !!rid.value)
const lockIdentity = computed(() => isEdit.value || !!route.query.from)

const { goBack } = useFootprintBack({
  name: 'ProjectAiResourceList',
  params: { id: namespaceId.value },
})

const loading = ref(false)
const submitting = ref(false)
const namespaceSnapshot = ref(null)

const form = ref({
  id: '',
  title: '',
  audience: 'all',
  kind: 'standard',
  logical_name: 'default',
  grant_hint: '',
  consume: 'both',
  enabled: true,
  body: '',
})

const audienceOptions = computed(() => AI_AUDIENCE_OPTIONS)
const grantHintOptions = computed(() => AI_GRANT_HINT_OPTIONS)
const consumeOptions = computed(() => AI_CONSUME_OPTIONS)
const kindOptions = computed(() =>
  (AI_RESOURCE_KIND_OPTIONS || []).filter((o) => o?.value && o.value !== 'knowledge' && !o.disabled),
)
const consumeTouched = ref(false)
const onKindChange = () => {
  if (lockIdentity.value || consumeTouched.value) return
  form.value.consume = defaultConsumeForKind(form.value.kind)
}
const onConsumePicked = () => {
  consumeTouched.value = true
}
const isMcpSnippet = computed(() => form.value.kind === 'mcp_snippet')
const isSafetyFloor = computed(
  () => form.value.kind === 'standard' && form.value.audience === 'all' && (form.value.logical_name || 'default') === 'default',
)
const pinPathHint = computed(() => {
  const consume = form.value.consume
  if (consume !== 'pin' && consume !== 'both') return ''
  return pinPathHintFor('cursor', {
    kind: form.value.kind,
    audience: form.value.audience,
    logicalName: form.value.logical_name,
  })
})
const bodyLabel = computed(() => (isMcpSnippet.value ? 'JSON' : 'Markdown'))
const bodyPlaceholder = computed(() =>
  isMcpSnippet.value
    ? '{\n  "mcpServers": {}\n}'
    : '本项目专用约定',
)
const nsTag = computed(
  () => namespaceSnapshot.value?.code || namespaceSnapshot.value?.name?.trim() || '',
)
const bodyLen = computed(() => Array.from(String(form.value.body || '')).length)
const submitBlockReason = computed(() => {
  if (!namespaceSnapshot.value?.code) return '空间信息加载中'
  if (!String(form.value.title || '').trim()) return '请填写标题'
  if (!form.value.consume) return '请选择消费方式'
  if (isSafetyFloor.value && form.value.enabled === false) return '全员底线不能停用'
  if (isSafetyFloor.value) {
    const body = String(form.value.body || '')
    if (!body.includes('API Key')) return '全员底线须保留「API Key」等安全条款'
    if (!body.includes('门禁')) return '全员底线须保留「门禁」等安全条款'
    if (!body.includes('审批')) return '全员底线须保留「审批」等安全条款'
  }
  if (!String(form.value.body || '').trim()) return '请填写正文'
  if (bodyLen.value > 16000) return '正文超过 16000 字符上限'
  if (isMcpSnippet.value) {
    try {
      const parsed = JSON.parse(String(form.value.body || ''))
      if (!parsed || typeof parsed !== 'object' || Array.isArray(parsed)) {
        return 'MCP 模板须为 JSON 对象'
      }
    } catch {
      return 'MCP 模板须为合法 JSON'
    }
  }
  return ''
})

const load = async () => {
  loading.value = true
  try {
    const ns = await API.mcenter.NamespaceDetail(namespaceId.value)
    namespaceSnapshot.value = ns
    await ensureAiCatalog()
    const code = ns?.code
    if (isEdit.value) {
      const hit = await API.ai.GetAIResource(rid.value, code)
      form.value = {
        id: hit.overlay_id || hit.id,
        title: hit.title || '',
        audience: hit.audience || 'all',
        kind: hit.kind || 'standard',
        logical_name: hit.logical_name || 'default',
        grant_hint: hit.grant_hint || '',
        consume: hit.consume || defaultConsumeForKind(hit.kind || 'standard'),
        enabled: hit.enabled !== false,
        body: hit.body || '',
      }
      consumeTouched.value = true
      return
    }
    const from = route.query.from
    if (from) {
      const hit = await API.ai.GetAIResource(String(from), code)
      const kind = String(route.query.kind || hit.kind || 'standard')
      form.value = {
        id: '',
        title: String(route.query.title || hit.title || ''),
        audience: String(route.query.audience || hit.audience || 'all'),
        kind,
        logical_name: String(route.query.logical_name || hit.logical_name || 'default'),
        grant_hint: hit.grant_hint || '',
        consume: hit.consume || defaultConsumeForKind(kind),
        enabled: hit.enabled !== false,
        body: hit.body || '',
      }
      consumeTouched.value = true
      return
    }
    form.value.audience = String(route.query.audience || 'all')
    form.value.kind = String(route.query.kind || 'standard')
    form.value.logical_name = String(route.query.logical_name || 'default')
    form.value.title = String(route.query.title || '')
    form.value.consume = defaultConsumeForKind(form.value.kind)
    consumeTouched.value = false
  } catch (e) {
    Message.error(e?.message || '加载失败')
    goBack()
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
  try {
    submitting.value = true
    await API.ai.UpsertAIResource({
      id: form.value.id || undefined,
      namespace: code,
      title: String(form.value.title || '').trim(),
      audience: form.value.audience,
      kind: form.value.kind,
      logical_name: form.value.logical_name || 'default',
      grant_hint: form.value.grant_hint || '',
      consume: form.value.consume || defaultConsumeForKind(form.value.kind),
      enabled: isSafetyFloor.value ? true : form.value.enabled !== false,
      body: String(form.value.body || '').trim(),
    })
    Message.success('已保存')
    goBack()
  } catch (e) {
    Message.error(e?.message || '保存失败')
  } finally {
    submitting.value = false
  }
}

onMounted(load)
</script>

<style scoped>
.form-spin {
  display: block;
  width: 100%;
  min-height: 320px;
}
.form-section-head {
  margin: 0 0 12px;
}
.form-section-head + .arco-form-item,
.arco-form-item + .form-section-head {
  margin-top: 8px;
}
.form-section-title {
  margin: 0;
  font-size: 15px;
  font-weight: 600;
}
.is-muted {
  margin: 4px 0 0;
  font-size: 12px;
  color: var(--color-text-3);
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
.safety-alert {
  margin-bottom: 16px;
}
</style>

