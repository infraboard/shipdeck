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
            <a-tag v-if="form.platform" color="cyan" size="medium">
              {{ dtPlatformLabel(form.platform) }}
            </a-tag>
          </div>
          <p class="detail-hero-desc">
            按部署类型 × 形态配置骨架；匹配范围对齐服务语言 / 技术栈。可先选常见起步模版再微调。
          </p>
        </div>
        <div class="detail-hero-actions">
          <a-button @click="goBack">取消</a-button>
          <PermAction code="mdeploy.deploy:write">
            <template #default="{ disabled }">
              <a-button type="primary" :disabled="disabled" :loading="submitting" @click="handleSubmit">
                {{ editMode ? '保存更改' : '创建模版' }}
              </a-button>
            </template>
          </PermAction>
        </div>
      </section>

      <div class="detail-body">
        <div class="form-card page-panel">
          <a-form :model="form" layout="vertical">
            <div class="form-section-title">基本信息</div>
            <div class="form-grid">
              <a-form-item label="部署类型" required>
                <a-select
                  v-model="form.platform"
                  placeholder="选择部署类型"
                  :disabled="editMode"
                  @change="onPlatformChange"
                >
                  <a-option
                    v-for="p in DT_PLATFORM_OPTIONS"
                    :key="p.value"
                    :value="p.value"
                    :label="p.label"
                  />
                </a-select>
              </a-form-item>
              <a-form-item label="形态" required>
                <a-select
                  v-model="form.kind"
                  placeholder="选择形态"
                  :disabled="editMode || !form.platform"
                  @change="onKindChange"
                >
                  <a-option
                    v-for="k in kindOptions"
                    :key="k.value"
                    :value="k.value"
                    :label="k.label"
                  />
                </a-select>
              </a-form-item>
              <a-form-item label="名称" required>
                <a-input v-model="form.name" placeholder="如 k8s-deployment-default" allow-clear />
              </a-form-item>
              <a-form-item label="展示名">
                <a-input v-model="form.display_name" placeholder="可选" allow-clear />
              </a-form-item>
              <a-form-item label="匹配范围" class="is-full" required>
                <a-radio-group
                  v-model="matchScope"
                  type="button"
                  @change="onMatchScopeChange"
                >
                  <a-radio value="env">所有语言 · 所有技术栈</a-radio>
                  <a-radio value="language">指定语言 · 全部技术栈</a-radio>
                  <a-radio value="stack">指定语言 · 指定技术栈</a-radio>
                </a-radio-group>
                <template #extra>
                  部署时按服务的语言 / 技术栈匹配：精确技术栈 → 语言级 → 环境默认 → 内置起步。
                </template>
              </a-form-item>
              <a-form-item
                v-if="matchScope !== 'env'"
                label="语言"
                required
              >
                <a-select
                  v-model="form.language"
                  placeholder="选择语言"
                  allow-clear
                  allow-search
                  @change="onLanguageChange"
                >
                  <a-option
                    v-for="item in SERVICE_LANGUAGE_OPTIONS"
                    :key="item.value"
                    :value="item.value"
                    :label="item.label"
                  >
                    {{ item.label }}
                  </a-option>
                </a-select>
              </a-form-item>
              <a-form-item
                v-if="matchScope === 'stack'"
                label="技术栈"
                required
              >
                <a-select
                  v-model="form.tech_stack"
                  placeholder="先选语言"
                  allow-clear
                  allow-search
                  :disabled="!form.language"
                >
                  <a-option
                    v-for="item in stackOptions"
                    :key="item.value"
                    :value="item.value"
                    :label="item.label"
                  >
                    {{ item.label }}
                  </a-option>
                </a-select>
              </a-form-item>
              <a-form-item label="描述" class="is-full">
                <a-textarea
                  v-model="form.description"
                  :auto-size="{ minRows: 2, maxRows: 4 }"
                  allow-clear
                />
              </a-form-item>
              <a-form-item v-if="editMode" label="启用">
                <a-switch v-model="form.enabled" />
              </a-form-item>
            </div>

            <template v-if="!editMode && form.platform && form.kind">
              <div class="form-section-title">常见起步模版</div>
              <p class="section-hint">
                一个<strong>应用</strong>下可有多个<strong>服务</strong>；模版以<strong>服务</strong>为部署主体（资源名、selector、容器名），
                <strong>应用</strong>仅用于归属标注（如 <code>app.kubernetes.io/part-of</code>、<code>mdeploy.io/app</code>）。
              </p>
              <div class="starter-grid">
                <button
                  v-for="s in starters"
                  :key="s.id"
                  type="button"
                  class="starter-card"
                  :class="{ 'is-active': selectedStarterId === s.id }"
                  @click="applyStarter(s)"
                >
                  <div class="starter-card-title">
                    {{ s.title }}
                    <a-tag v-if="s.default" size="small" color="arcoblue">推荐</a-tag>
                  </div>
                  <p class="starter-card-desc">{{ s.description }}</p>
                </button>
                <button
                  type="button"
                  class="starter-card is-blank"
                  :class="{ 'is-active': selectedStarterId === '__blank__' }"
                  @click="applyBlank"
                >
                  <div class="starter-card-title">从空白创建</div>
                  <p class="starter-card-desc">不预填正文，自行编写 YAML</p>
                </button>
              </div>
            </template>

            <div class="form-section-title">模版正文</div>
            <p class="section-hint">
              变量中 <code>.Service.*</code> 对应当前部署的服务；<code>.App.*</code> 对应其所属应用。勿将 K8s 的 <code>app</code> label 与平台「应用」混用。
            </p>
            <div class="yaml-toolbar">
              <a-button size="small" :disabled="!form.content" @click="dryRender">预览渲染</a-button>
              <a-button size="small" type="outline" @click="varGuideVisible = true">
                <template #icon><icon-question-circle /></template>
                变量说明
              </a-button>
              <a-button size="small" type="outline" @click="secretRefVisible = true">
                <template #icon><icon-safe /></template>
                部署凭证
              </a-button>
              <span class="yaml-hint">支持 Go template；预览使用 demo-app + demo-service，Secret 展示脱敏</span>
            </div>
            <DeployTemplateVariableGuideModal v-model:visible="varGuideVisible" />
            <DeployTemplateSecretRefModal v-model:visible="secretRefVisible" @insert="onSecretRefInsert" />
            <YamlCodeEditor
              ref="yamlEditorRef"
              v-model="form.content"
              format="yaml_gotmpl"
              :min-height="360"
            />

            <a-modal
              v-model:visible="previewVisible"
              title="渲染预览（已脱敏）"
              :footer="false"
              width="720px"
            >
              <pre class="preview-pre">{{ previewContent }}</pre>
            </a-modal>
          </a-form>
        </div>
      </div>
    </a-spin>
  </div>
</template>

<script setup>
import { computed, defineAsyncComponent, onMounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import { Message } from '@arco-design/web-vue'
import { IconLeft, IconQuestionCircle, IconSafe } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import PermAction from '@/components/PermAction.vue'
import DeployTemplateSecretRefModal from '@/components/DeployTemplateSecretRefModal.vue'
import DeployTemplateVariableGuideModal from '@/components/DeployTemplateVariableGuideModal.vue'
import { useFootprintBack } from '@/composables/useFootprintBack'
import {
  DT_PLATFORM_OPTIONS,
  dtKindOptionsForPlatform,
  dtPlatformLabel,
  dtStartersFor,
  ensureDeployTemplateCatalog,
} from '@/utils/deployTemplate'
import { SERVICE_LANGUAGE_OPTIONS, techStackOptions } from '@/utils/serviceLanguage'

const YamlCodeEditor = defineAsyncComponent(() => import('@/components/YamlCodeEditor.vue'))

const route = useRoute()
const envId = computed(() => String(route.params.envId || ''))
const templateId = computed(() => route.params.templateId)
const editMode = computed(() => route.name === 'DeployTemplateEdit')

const { goBack } = useFootprintBack({
  name: 'EnvDetail',
  params: { id: route.params.envId },
  query: { tab: 'templates' },
})

const loading = ref(false)
const submitting = ref(false)
const selectedStarterId = ref('')
const matchScope = ref('env') // env | language | stack
const previewVisible = ref(false)
const previewContent = ref('')
const varGuideVisible = ref(false)
const secretRefVisible = ref(false)
const yamlEditorRef = ref(null)

const form = ref({
  name: '',
  display_name: '',
  description: '',
  platform: undefined,
  kind: undefined,
  language: '',
  tech_stack: '',
  enabled: true,
  content: '',
  content_format: 'yaml_gotmpl',
  from_starter_id: '',
})

const kindOptions = computed(() => dtKindOptionsForPlatform(form.value.platform))
const starters = computed(() => dtStartersFor(form.value.platform, form.value.kind))
const stackOptions = computed(() => techStackOptions(form.value.language))

const syncMatchFields = () => {
  if (matchScope.value === 'env') {
    form.value.language = ''
    form.value.tech_stack = ''
    return
  }
  if (matchScope.value === 'language') {
    form.value.tech_stack = ''
  }
}

const onMatchScopeChange = () => {
  syncMatchFields()
}

const onLanguageChange = () => {
  const options = techStackOptions(form.value.language)
  if (!options.some((item) => item.value === form.value.tech_stack)) {
    form.value.tech_stack = ''
  }
  if (matchScope.value === 'language') {
    form.value.tech_stack = ''
  }
}

const deriveMatchScope = (language, techStack) => {
  if (techStack) return 'stack'
  if (language) return 'language'
  return 'env'
}

const heroTitle = computed(() => {
  if (editMode.value) return form.value.display_name || form.value.name || '编辑部署模版'
  return '新建部署模版'
})

const onPlatformChange = () => {
  form.value.kind = undefined
  form.value.content = ''
  selectedStarterId.value = ''
}

const onKindChange = () => {
  form.value.content = ''
  selectedStarterId.value = ''
  const def = starters.value.find((s) => s.default) || starters.value[0]
  if (def && !editMode.value) applyStarter(def)
}

const applyStarter = async (s) => {
  selectedStarterId.value = s.id
  form.value.from_starter_id = s.id
  try {
    const detail = await API.mdeploy.GetDeployTemplateStarter(s.platform, s.kind, s.id)
    form.value.content = detail?.content || ''
    if (!form.value.name) {
      form.value.name = `${s.platform}-${s.kind}-${s.id}`
    }
    if (!form.value.display_name) {
      form.value.display_name = s.title
    }
  } catch (e) {
    Message.error(e?.message || '加载起步模版失败')
  }
}

const applyBlank = () => {
  selectedStarterId.value = '__blank__'
  form.value.from_starter_id = ''
  form.value.content = ''
}

const onSecretRefInsert = (text) => {
  const snippet = String(text || '')
  if (!snippet) return
  if (yamlEditorRef.value?.insertAtCursor?.(snippet)) return
  form.value.content = `${form.value.content || ''}${snippet}`
}

const dryRender = async () => {
  try {
    const resp = await API.mdeploy.RenderDeployTemplate({
      environment_id: envId.value,
      content: form.value.content,
      content_format: form.value.content_format,
      platform: form.value.platform,
      kind: form.value.kind,
      unit_name: 'demo-service',
      workload: { artifact_ref: 'demo/app', artifact_tag: 'v1', replicas: 1 },
      target: { k8s_namespace: 'default' },
      exposure: { target_port: 8080 },
      params: {},
      redact: true,
    })
    previewContent.value = resp?.content || ''
    previewVisible.value = true
  } catch (e) {
    Message.error(e?.message || '渲染失败')
  }
}

const handleSubmit = async () => {
  if (!form.value.platform || !form.value.kind) {
    Message.warning('请选择部署类型与形态')
    return
  }
  if (!String(form.value.name || '').trim()) {
    Message.warning('请填写名称')
    return
  }
  syncMatchFields()
  if (matchScope.value !== 'env' && !form.value.language) {
    Message.warning('请选择语言')
    return
  }
  if (matchScope.value === 'stack' && !form.value.tech_stack) {
    Message.warning('请选择技术栈')
    return
  }
  submitting.value = true
  try {
    if (editMode.value) {
      await API.mdeploy.UpdateDeployTemplate(templateId.value, {
        name: form.value.name.trim(),
        display_name: form.value.display_name.trim(),
        description: form.value.description,
        enabled: form.value.enabled,
        content: form.value.content,
        content_format: form.value.content_format,
        language: form.value.language || '',
        tech_stack: form.value.tech_stack || '',
      })
      Message.success('已保存')
    } else {
      await API.mdeploy.CreateDeployTemplate({
        environment_id: envId.value,
        name: form.value.name.trim(),
        display_name: form.value.display_name.trim(),
        description: form.value.description,
        platform: form.value.platform,
        kind: form.value.kind,
        language: form.value.language || '',
        tech_stack: form.value.tech_stack || '',
        content: form.value.content,
        content_format: form.value.content_format,
        enabled: true,
        from_starter_id: form.value.from_starter_id || undefined,
      })
      Message.success('创建成功')
    }
    goBack()
  } catch (e) {
    Message.error(e?.message || (editMode.value ? '保存失败' : '创建失败'))
  } finally {
    submitting.value = false
  }
}

const loadDetail = async () => {
  if (!editMode.value) return
  loading.value = true
  try {
    const data = await API.mdeploy.DeployTemplateDetail(templateId.value)
    form.value = {
      name: data.name || '',
      display_name: data.display_name || '',
      description: data.description || '',
      platform: data.platform,
      kind: data.kind,
      language: data.language || '',
      tech_stack: data.tech_stack || '',
      enabled: data.enabled !== false,
      content: data.content || '',
      content_format: data.content_format || 'yaml_gotmpl',
      from_starter_id: '',
    }
    matchScope.value = deriveMatchScope(form.value.language, form.value.tech_stack)
  } catch (e) {
    Message.error(e?.message || '加载失败')
  } finally {
    loading.value = false
  }
}

onMounted(async () => {
  await ensureDeployTemplateCatalog()
  if (editMode.value) {
    await loadDetail()
    return
  }
  form.value.platform = 'k8s'
  form.value.kind = 'deployment'
  const def = starters.value.find((s) => s.default) || starters.value[0]
  if (def) await applyStarter(def)
})
</script>

<style scoped>
.form-spin {
  display: block;
  width: 100%;
}
.form-section-title {
  margin: 20px 0 12px;
  color: var(--color-text-1);
  font-size: 15px;
  font-weight: 600;
}
.form-section-title:first-child {
  margin-top: 0;
}
.section-hint {
  margin: -4px 0 12px;
  color: var(--color-text-3);
  font-size: 13px;
}
.form-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 0 16px;
}
.form-grid :deep(.is-full) {
  grid-column: 1 / -1;
}
.starter-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(220px, 1fr));
  gap: 12px;
  margin-bottom: 8px;
}
.starter-card {
  text-align: left;
  padding: 14px 16px;
  border: 1px solid var(--color-border-2);
  background: #fff;
  cursor: pointer;
  border-radius: 0;
}
.starter-card:hover,
.starter-card.is-active {
  border-color: rgb(var(--primary-6));
  background: rgba(var(--primary-6), 0.04);
}
.starter-card-title {
  display: flex;
  align-items: center;
  gap: 8px;
  font-weight: 600;
  color: var(--color-text-1);
  margin-bottom: 6px;
}
.starter-card-desc {
  margin: 0;
  color: var(--color-text-3);
  font-size: 12px;
  line-height: 1.5;
}
.yaml-toolbar {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 8px;
}
.yaml-hint {
  color: var(--color-text-3);
  font-size: 12px;
}
.section-hint code {
  font-size: 12px;
}
.preview-pre {
  margin: 0;
  padding: 12px;
  background: var(--color-fill-1);
  border: 1px solid var(--color-border-2);
  font-size: 12px;
  line-height: 1.5;
  max-height: 480px;
  overflow: auto;
  white-space: pre-wrap;
  word-break: break-word;
}
@media (max-width: 900px) {
  .form-grid {
    grid-template-columns: 1fr;
  }
}
</style>
