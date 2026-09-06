<template>
  <div class="detail-hero-page page-container">
    <a-spin :loading="loading" class="form-spin">
      <section class="detail-hero">
        <a-button type="text" class="detail-hero-back" @click="goBack">
          <template #icon><icon-left /></template>
        </a-button>
        <div class="detail-hero-main">
          <div class="detail-hero-title-row">
            <h1 class="detail-hero-title">构建策略</h1>
            <a-tag v-if="nsTag" color="arcoblue" size="medium">{{ nsTag }}</a-tag>
          </div>
          <p class="detail-hero-desc">
            配置空间级 CI 默认（模板、Agent、制品约定）。流水线可参考，不覆盖应用服务上的 language /
            Dockerfile。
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
            <PermAction v-else code="mcenter.namespace:manage">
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
              <h3 class="form-section-title">构建默认</h3>
              <p class="form-section-desc">
                默认模板与 Agent 标签供新建流水线预填；超时 0 表示不设空间级默认。
              </p>
            </div>
            <a-form-item label="默认构建 Pipeline 模板" field="default_build_template_id">
              <a-select
                v-model="form.default_build_template_id"
                placeholder="可选：空间默认构建模板"
                allow-clear
                allow-search
                :loading="templatesLoading"
              >
                <a-option
                  v-for="tpl in templateOptions"
                  :key="tpl.id"
                  :value="tpl.id"
                  :label="tpl.name || tpl.id"
                />
              </a-select>
            </a-form-item>
            <a-form-item
              label="默认 Agent 标签"
              field="default_agent_labels"
              tooltip="每行一个标签；新建流水线时可参考。"
            >
              <a-textarea
                v-model="form.default_agent_labels"
                placeholder="例如：&#10;os=linux&#10;arch=amd64"
                :auto-size="{ minRows: 2, maxRows: 6 }"
                allow-clear
              />
            </a-form-item>
            <a-form-item label="默认构建超时（秒）" field="default_build_timeout_sec">
              <a-input-number
                v-model="form.default_build_timeout_sec"
                :min="0"
                :max="86400"
                placeholder="0=不设"
                style="width: 200px"
              />
              <div class="form-hint">0 表示不设置空间级默认。</div>
            </a-form-item>

            <div class="form-section-head">
              <h3 class="form-section-title">运行与制品约定</h3>
              <p class="form-section-desc">给人看的提示文案，不替代实际 registry / runner 绑定。</p>
            </div>
            <a-form-item label="Runner 提示" field="default_runner_hint">
              <a-input
                v-model="form.default_runner_hint"
                placeholder="可选：给人看的 runner / 池说明"
                allow-clear
              />
            </a-form-item>
            <a-form-item label="制品仓库约定" field="default_artifact_registry_hint">
              <a-input
                v-model="form.default_artifact_registry_hint"
                placeholder="可选：registry 或命名约定说明"
                allow-clear
              />
            </a-form-item>
          </a-form>
        </div>

        <aside class="policy-aside page-panel">
          <div class="aside-block">
            <h4 class="aside-title">配置清单</h4>
            <div class="aside-checks">
              <div
                v-for="item in asideChecks"
                :key="item.key"
                class="aside-check"
                :class="{ ok: item.ok }"
              >
                {{ item.label }}
              </div>
            </div>
          </div>
          <div class="aside-block">
            <h4 class="aside-title">边界</h4>
            <p class="aside-text">
              服务 language / Dockerfile / build_command 仍在「应用服务」页维护；此处只提供空间默认参考。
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
import { Message } from '@arco-design/web-vue'
import { IconLeft } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import PermAction from '@/components/PermAction.vue'
import { useFootprintBack } from '@/composables/useFootprintBack'

const route = useRoute()
const namespaceId = computed(() => route.params.id)
const { goBack } = useFootprintBack({
  name: 'ProjectDetail',
  params: { id: namespaceId.value },
  query: { tab: 'delivery' },
})

const loading = ref(false)
const submitting = ref(false)
const templatesLoading = ref(false)
const templateOptions = ref([])
const namespaceSnapshot = ref(null)

const form = ref({
  default_build_template_id: undefined,
  default_agent_labels: '',
  default_runner_hint: '',
  default_artifact_registry_hint: '',
  default_build_timeout_sec: 0,
})

const nsTag = computed(
  () =>
    namespaceSnapshot.value?.code ||
    namespaceSnapshot.value?.name?.trim() ||
    '',
)

const submitBlockReason = computed(() => {
  if (!namespaceSnapshot.value) return '空间信息加载中'
  return ''
})

const asideChecks = computed(() => [
  { key: 'tpl', label: '默认构建模板', ok: !!form.value.default_build_template_id },
  {
    key: 'agent',
    label: 'Agent 标签',
    ok: String(form.value.default_agent_labels || '').trim().length > 0,
  },
  { key: 'timeout', label: '构建超时', ok: Number(form.value.default_build_timeout_sec || 0) > 0 },
  {
    key: 'runner',
    label: 'Runner 提示',
    ok: !!String(form.value.default_runner_hint || '').trim(),
  },
  {
    key: 'registry',
    label: '制品约定',
    ok: !!String(form.value.default_artifact_registry_hint || '').trim(),
  },
])

const labelsToText = (list) => (Array.isArray(list) ? list.filter(Boolean).join('\n') : '')
const textToLabels = (raw) =>
  String(raw || '')
    .split('\n')
    .map((l) => l.trim())
    .filter(Boolean)

const fillForm = (policy) => {
  form.value = {
    default_build_template_id:
      String(policy?.default_build_template_id || '').trim() || undefined,
    default_agent_labels: labelsToText(policy?.default_agent_labels),
    default_runner_hint: String(policy?.default_runner_hint || ''),
    default_artifact_registry_hint: String(policy?.default_artifact_registry_hint || ''),
    default_build_timeout_sec: Number(policy?.default_build_timeout_sec || 0),
  }
}

const loadTemplates = async () => {
  templatesLoading.value = true
  try {
    const resp = await API.flow.PipelineTemplateList({ page_number: 1, page_size: 200 })
    templateOptions.value = resp?.items || []
  } catch {
    templateOptions.value = []
  } finally {
    templatesLoading.value = false
  }
}

const loadDetail = async () => {
  loading.value = true
  try {
    const ns = await API.mcenter.NamespaceDetail(namespaceId.value)
    namespaceSnapshot.value = ns
    const policy = await API.flow.SpaceBuildPolicyDescribe({ namespace: ns.code })
    fillForm(policy || {})
  } catch {
    namespaceSnapshot.value = null
    Message.error('加载构建策略失败')
  } finally {
    loading.value = false
  }
}

const handleSubmit = async () => {
  if (submitBlockReason.value) {
    Message.warning(submitBlockReason.value)
    return
  }
  const ns = namespaceSnapshot.value
  if (!ns?.code) return
  try {
    submitting.value = true
    await API.flow.SpaceBuildPolicyUpsert({
      namespace: ns.code,
      default_build_template_id: String(form.value.default_build_template_id || '').trim(),
      default_agent_labels: textToLabels(form.value.default_agent_labels),
      default_runner_hint: String(form.value.default_runner_hint || '').trim(),
      default_artifact_registry_hint: String(form.value.default_artifact_registry_hint || '').trim(),
      default_build_timeout_sec: Number(form.value.default_build_timeout_sec || 0),
    })
    Message.success('构建策略已保存')
    goBack()
  } finally {
    submitting.value = false
  }
}

onMounted(async () => {
  await Promise.all([loadDetail(), loadTemplates()])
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
  margin: 24px 0 12px;
}

.form-section-head:first-child {
  margin-top: 0;
}

.form-section-title {
  margin: 0;
  font-size: 15px;
  font-weight: 600;
  color: var(--color-text-1);
}

.form-section-desc {
  margin: 6px 0 0;
  font-size: 12px;
  color: var(--color-text-3);
  line-height: 1.5;
}

.form-hint {
  margin-top: 6px;
  font-size: 12px;
  color: var(--color-text-3);
}

.hero-submit-wrap {
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  gap: 4px;
}

.submit-block-hint {
  margin: 0;
  font-size: 12px;
  color: rgb(var(--warning-6));
  line-height: 1.4;
  max-width: 240px;
  text-align: right;
}

.policy-aside {
  position: sticky;
  top: 16px;
  padding: 16px;
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.aside-block + .aside-block {
  padding-top: 14px;
  border-top: 1px solid var(--color-border-2);
}

.aside-title {
  margin: 0 0 8px;
  font-size: 13px;
  font-weight: 600;
  color: var(--color-text-1);
}

.aside-text {
  margin: 0;
  font-size: 12px;
  line-height: 1.55;
  color: var(--color-text-3);
}

.aside-checks {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.aside-check {
  padding: 6px 8px;
  font-size: 12px;
  color: var(--color-text-3);
  border: 1px solid var(--color-border-2);
  background: var(--color-bg-2);
}

.aside-check.ok {
  color: rgb(var(--success-6));
  border-color: rgba(var(--success-6), 0.35);
  background: rgba(var(--success-6), 0.06);
}

.disabled-btn-wrap {
  display: inline-block;
}

@media (max-width: 960px) {
  .policy-layout {
    grid-template-columns: 1fr;
  }

  .policy-aside {
    position: static;
  }
}
</style>
