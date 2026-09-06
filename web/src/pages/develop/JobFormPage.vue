<template>
  <div class="detail-hero-page page-container">
    <a-spin :loading="loading" class="form-spin">
      <section class="detail-hero">
        <a-button type="text" class="detail-hero-back" @click="goBack">
          <template #icon><icon-left /></template>
        </a-button>
        <div class="detail-hero-main">
          <div class="detail-hero-title-row">
            <h1 class="detail-hero-title">{{ pageTitle }}</h1>
            <a-tag :color="pageTagColor" size="medium">{{ pageTagText }}</a-tag>
          </div>
          <p class="detail-hero-desc">{{ pageDesc }}</p>
        </div>
        <div class="detail-hero-actions">
          <a-button @click="goBack">取消</a-button>
          <PermAction code="flow.job:manage">
            <template #default="{ disabled }">
              <a-button type="primary" :disabled="disabled" :loading="submitting" @click="handleSubmit">
                {{ isEditMode ? '保存修改' : '上架插件' }}
              </a-button>
            </template>
          </PermAction>
        </div>
      </section>

      <div class="detail-body">
        <div class="form-card page-panel">
          <a-form :model="form" layout="vertical" class="job-form">
            <a-row :gutter="16">
              <a-col :span="12">
                <a-form-item
                  label="名称"
                  field="name"
                  :rules="[{ required: true, message: '请输入名称' }]"
                >
                  <a-input
                    v-model="form.name"
                    placeholder="例如：debug_task，创建后建议保持稳定"
                    :disabled="isEditMode"
                    allow-clear
                  />
                </a-form-item>
              </a-col>
              <a-col :span="12">
                <a-form-item label="展示名称" field="display_name">
                  <a-input v-model="form.display_name" placeholder="可选，列表优先展示" allow-clear />
                </a-form-item>
              </a-col>
            </a-row>

            <a-row :gutter="16">
              <a-col :span="12">
                <a-form-item
                  label="能力分类"
                  field="category"
                  :rules="[{ required: true, message: '请选择能力分类' }]"
                  tooltip="插件市场货架一级分类：这个插件做什么"
                >
                  <a-select
                    v-model="form.category"
                    placeholder="请选择分类"
                    @change="onCategoryChange"
                  >
                    <a-option
                      v-for="opt in JOB_CATEGORY_OPTIONS"
                      :key="opt.value"
                      :value="opt.value"
                    >
                      {{ opt.label }}
                    </a-option>
                  </a-select>
                  <template #extra>
                    {{ JOB_CATEGORY_OPTIONS.find((o) => o.value === form.category)?.hint }}
                  </template>
                </a-form-item>
              </a-col>
              <a-col :span="12">
                <a-form-item
                  label="细分"
                  field="subcategory"
                  tooltip="可选；可从预置选择，也可输入自定义值"
                >
                  <a-select
                    v-model="form.subcategory"
                    placeholder="可选，选择或输入自定义细分"
                    allow-clear
                    allow-create
                    allow-search
                  >
                    <a-option
                      v-for="opt in subcategorySelectOptions"
                      :key="opt.value"
                      :value="opt.value"
                    >
                      {{ opt.label }}
                    </a-option>
                  </a-select>
                </a-form-item>
              </a-col>
            </a-row>

            <a-form-item
              label="适用场景"
              field="purpose"
              tooltip="标明插件主要挂载场景（流水线 / 定时等），与能力分类正交"
            >
              <a-select v-model="form.purpose" placeholder="请选择适用场景">
                <a-option
                  v-for="opt in JOB_PURPOSE_OPTIONS"
                  :key="opt.value"
                  :value="opt.value"
                >
                  {{ opt.label }}
                </a-option>
              </a-select>
              <template #extra>
                {{ JOB_PURPOSE_OPTIONS.find((o) => o.value === form.purpose)?.hint }}
              </template>
            </a-form-item>

            <a-row :gutter="16">
              <a-col :span="12">
                <a-form-item
                  label="失败自动重试"
                  field="max_retry"
                  tooltip="流水线步骤失败时的自动重试次数；0 表示不重试，与手动「重跑步骤」独立"
                >
                  <a-input-number
                    v-model="form.max_retry"
                    :min="0"
                    :max="10"
                    :precision="0"
                    placeholder="0"
                    style="width: 100%"
                  />
                  <template #extra>
                    步骤失败且未超过次数时将自动重新调度；立即重试，无退避延迟
                  </template>
                </a-form-item>
              </a-col>
              <a-col :span="12">
                <a-form-item
                  label="失败策略"
                  field="on_failure_policy"
                  tooltip="步骤失败后：阻断主路径 / 继续下游 / 暂停等人审"
                >
                  <a-select v-model="form.on_failure_policy" placeholder="失败策略">
                    <a-option
                      v-for="opt in JOB_ON_FAILURE_POLICY_OPTIONS"
                      :key="opt.value"
                      :value="opt.value"
                    >
                      {{ opt.label }}
                    </a-option>
                  </a-select>
                  <template #extra>
                    {{
                      JOB_ON_FAILURE_POLICY_OPTIONS.find(
                        (o) => o.value === form.on_failure_policy,
                      )?.hint
                    }}
                  </template>
                </a-form-item>
              </a-col>
            </a-row>

            <a-form-item
              label="有状态轮询间隔（秒）"
              field="default_poll_interval_sec"
              tooltip="exit 42 临时退出后，平台默认多久再调度；0 用平台默认（300s）"
            >
              <a-input-number
                v-model="form.default_poll_interval_sec"
                :min="0"
                :max="86400"
                :precision="0"
                placeholder="0"
                style="width: 240px"
              />
            </a-form-item>

            <a-form-item
              label="人工审核超时（秒）"
              field="audit_timeout_sec"
              tooltip="失败策略为「暂停审核」时，待审核最长停留；0 表示不超时"
            >
              <a-input-number
                v-model="form.audit_timeout_sec"
                :min="0"
                :max="604800"
                :precision="0"
                placeholder="0"
                style="width: 240px"
              />
            </a-form-item>

            <div class="exit-code-cheatsheet">
              <div class="exit-code-cheatsheet__title">
                插件退出码速查（有状态步骤）
                <a class="exit-code-cheatsheet__link" href="javascript:;" @click.prevent="goHandbook">
                  完整手册
                </a>
              </div>
              <ul class="exit-code-cheatsheet__list">
                <li><code>0</code> 成功 · <code>1</code> 失败（受失败策略 / max_retry）</li>
                <li><code>2</code> 立即同 phase 再跑（保留 state）</li>
                <li><code>42</code> 等待中 · 到期或手动唤醒后再调度</li>
                <li><code>43</code> 跳过 · <code>44</code> 待审核（人工门禁）</li>
              </ul>
              <p class="exit-code-cheatsheet__hint">
                退出码是插件 API；「等待中 / 待审核」由平台承接。轮询请用 42 + 上方间隔，勿在容器内长驻 poll。
              </p>
            </div>

            <a-form-item
              v-if="form.purpose === 'secret_rotation'"
              label="支持删除旧凭证"
              tooltip="声明本 Job 在轮转成功后可按 delete_old_credential 删除外部旧凭证"
            >
              <a-switch v-model="supportsDeleteOldCredential" />
              <template #extra>
                开启后写入 extension.rotation_supports_delete_old_credential=true，并确保有同名入参（可由平台注入）
              </template>
            </a-form-item>

            <a-form-item
              label="公开状态"
              field="is_public"
              tooltip="不公开：仅本空间可见；公开：所有空间可见。与生命周期「发布」无关；仅归属空间可编辑或变更状态"
            >
              <a-radio-group v-model="form.is_public">
                <a-radio :value="false">仅本空间</a-radio>
                <a-radio :value="true">公开（所有空间可见）</a-radio>
              </a-radio-group>
            </a-form-item>

            <a-form-item
              label="执行器类型"
              field="runner_type"
              :rules="[{ required: true, message: '请选择执行器类型' }]"
            >
              <a-radio-group
                v-model="form.runner_type"
                type="button"
                @change="loadRunnerCatalog"
              >
                <a-radio value="docker_runner">Docker</a-radio>
                <a-radio value="k8s_runner">Kubernetes</a-radio>
              </a-radio-group>
            </a-form-item>

            <a-form-item label="执行器参数 (Runner Spec)">
              <div class="param-list">
                <div class="param-hint">
                  {{ catalogHint }}
                  <a-button
                    v-if="hiddenRunnerParams.length"
                    type="text"
                    size="mini"
                    class="advanced-toggle"
                    @click="showAdvanced = !showAdvanced"
                  >
                    {{ showAdvanced ? '收起高级参数' : '显示高级参数' }}
                  </a-button>
                </div>
                <a-spin :loading="catalogLoading" class="catalog-spin">
                  <div
                    v-for="param in visibleRunnerParams"
                    :key="param.name"
                    class="runner-param-row"
                  >
                    <div class="runner-param-meta">
                      <span class="runner-param-name">
                        {{ param.name }}
                        <span v-if="param.required" class="required-mark">*</span>
                      </span>
                      <span class="runner-param-desc">
                        {{ param.name_desc || param.value_desc || '' }}
                      </span>
                    </div>
                    <a-input
                      v-if="param.value_type !== 'boolean'"
                      v-model="param.value"
                      :placeholder="param.example || `请输入 ${param.name}`"
                      allow-clear
                    />
                    <a-radio-group v-else v-model="param.value" type="button" size="small">
                      <a-radio value="true">true</a-radio>
                      <a-radio value="false">false</a-radio>
                    </a-radio-group>
                  </div>
                  <a-empty
                    v-if="!catalogLoading && !form.runner_spec.length"
                    description="暂无执行器参数目录"
                  />
                </a-spin>
              </div>
            </a-form-item>

            <a-form-item label="描述" field="description">
              <a-textarea
                v-model="form.description"
                placeholder="简要描述该插件的能力"
                :auto-size="{ minRows: 2, maxRows: 4 }"
                allow-clear
              />
            </a-form-item>

            <a-form-item
              label="标签"
              field="labels"
              tooltip="键值标签，用于筛选、分组与自动化关联；Key 建议字母开头，可含数字、下划线、点号与短横线"
            >
              <LabelsEditor
                ref="labelEditorRef"
                v-model="formLabels"
                key-placeholder="Key，如 team / env / owner"
                value-placeholder="Value，如 platform"
                empty-text="暂无标签，点击下方添加"
                add-button-text="添加标签"
              />
              <template #extra>
                标签以 Key=Value 形式保存；空 Key 不会提交。常见用法如
                <code>team=platform</code>、<code>env=prod</code>。
              </template>
            </a-form-item>

            <a-row :gutter="16">
              <a-col :span="12">
                <a-form-item label="图标" field="icon">
                  <a-input v-model="form.icon" placeholder="可选" allow-clear />
                </a-form-item>
              </a-col>
              <a-col :span="12">
                <a-form-item label="文档地址" field="document_url">
                  <a-input v-model="form.document_url" placeholder="https://..." allow-clear />
                </a-form-item>
              </a-col>
            </a-row>

            <a-form-item label="说明文档 (Markdown)" field="readme">
              <a-textarea
                v-model="form.readme"
                placeholder="支持 Markdown"
                :auto-size="{ minRows: 3, maxRows: 8 }"
                allow-clear
              />
            </a-form-item>

            <a-form-item label="入参定义">
              <div class="param-list">
                <div class="param-hint">
                  拖拽左侧手柄可调整顺序；勾选「隐藏」后，该参数默认不展示，可作为高级配置
                </div>
                <div
                  v-for="(param, index) in form.input_params"
                  :key="param._key"
                  class="param-card"
                  :class="{ 'is-dragging': dragIndex === index, 'is-over': overIndex === index }"
                  draggable="false"
                  @dragover.prevent="onDragOver(index)"
                  @drop.prevent="onDrop(index)"
                >
                  <div class="param-row">
                    <button
                      type="button"
                      class="drag-handle"
                      title="拖拽排序"
                      draggable="true"
                      @dragstart="onDragStart(index, $event)"
                      @dragend="onDragEnd"
                    >
                      <icon-drag-dot-vertical />
                    </button>
                    <span class="param-number">{{ index + 1 }}</span>
                    <a-input v-model="param.name" placeholder="参数名" class="param-name" />
                    <a-select v-model="param.value_type" placeholder="类型" style="width: 120px">
                      <a-option value="text">文本</a-option>
                      <a-option value="boolean">布尔</a-option>
                      <a-option value="enum">枚举</a-option>
                      <a-option value="json">JSON</a-option>
                      <a-option value="secret">密钥</a-option>
                    </a-select>
                    <a-input v-model="param.value" placeholder="默认值" />
                    <a-checkbox v-model="param.required">必填</a-checkbox>
                    <a-checkbox v-model="param.is_hidden">隐藏</a-checkbox>
                    <a-button type="text" status="danger" @click="removeParam(index)">
                      <template #icon><icon-delete /></template>
                    </a-button>
                  </div>
                  <div class="param-row param-meta-row">
                    <a-input v-model="param.name_desc" placeholder="参数说明 (name_desc)" />
                    <a-input v-model="param.example" placeholder="值样例 (example)" />
                    <a-input v-model="param.value_desc" placeholder="值说明 (value_desc)" />
                  </div>
                </div>
                <a-button type="dashed" long @click="addParam">
                  <template #icon><icon-plus /></template>
                  添加入参
                </a-button>
              </div>
            </a-form-item>

            <a-form-item label="输出描述">
              <div class="param-list">
                <div class="param-hint">
                  定义 Job 的产出字段说明；拖拽左侧手柄可调整顺序
                </div>
                <div
                  v-for="(item, index) in form.output_result"
                  :key="item._key"
                  class="param-row output-row"
                  :class="{
                    'is-dragging': outputDragIndex === index,
                    'is-over': outputOverIndex === index,
                  }"
                  @dragover.prevent="onOutputDragOver(index)"
                  @drop.prevent="onOutputDrop(index)"
                >
                  <button
                    type="button"
                    class="drag-handle"
                    title="拖拽排序"
                    draggable="true"
                    @dragstart="onOutputDragStart(index, $event)"
                    @dragend="onOutputDragEnd"
                  >
                    <icon-drag-dot-vertical />
                  </button>
                  <span class="param-number">{{ index + 1 }}</span>
                  <a-input v-model="item.name" placeholder="输出名" />
                  <a-select v-model="item.value_type" placeholder="类型" style="width: 120px">
                    <a-option value="text">文本</a-option>
                    <a-option value="boolean">布尔</a-option>
                    <a-option value="enum">枚举</a-option>
                    <a-option value="json">JSON</a-option>
                    <a-option value="secret">密钥</a-option>
                  </a-select>
                  <a-input v-model="item.value_example" placeholder="值样例" />
                  <a-input v-model="item.name_desc" placeholder="描述" />
                  <a-button type="text" status="danger" @click="removeOutput(index)">
                    <template #icon><icon-delete /></template>
                  </a-button>
                </div>
                <a-button type="dashed" long @click="addOutput">
                  <template #icon><icon-plus /></template>
                  添加输出
                </a-button>
              </div>
            </a-form-item>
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
import {
  IconLeft,
  IconPlus,
  IconDelete,
  IconDragDotVertical,
} from '@arco-design/web-vue/es/icon'
import API from '@/api'
import PermAction from '@/components/PermAction.vue'
import LabelsEditor from '@/pages/project/components/LabelsEditor.vue'
import { useFootprintBack } from '@/composables/useFootprintBack'
import { takeJobImportDraft } from '@/utils/jobImportExport'
import {
  JOB_CATEGORY_OPTIONS,
  JOB_CATEGORY_UTILITY,
  JOB_PURPOSE_OPTIONS,
  JOB_ON_FAILURE_POLICY_OPTIONS,
  canEditJobDefinition,
  ensureJobEnumCatalog,
  isJobPublic,
  mergeSubcategoryOptions,
  normalizeJobCategory,
  normalizeJobPurpose,
  normalizeJobSubcategory,
} from '@/utils/job'

const route = useRoute()
const router = useRouter()
const { goBack } = useFootprintBack({ name: 'JobList' })
const goHandbook = () =>
  router.push({ name: 'JobPluginHandbook', query: { tab: 'exit-codes' } })
const loading = ref(false)
const submitting = ref(false)
const catalogLoading = ref(false)
const showAdvanced = ref(false)
const catalogHint = ref('根据执行器类型从目录加载参数，填写具体值即可')
const isImportMode = ref(false)
const isEditMode = computed(() => route.name === 'JobEdit')
const editJobId = computed(() => (isEditMode.value ? String(route.params.id || '') : ''))
const formLabels = ref({})
const formExtension = ref({})
const labelEditorRef = ref(null)

const supportsDeleteOldCredential = computed({
  get: () =>
    String(formExtension.value?.rotation_supports_delete_old_credential || '').toLowerCase() ===
    'true',
  set: (v) => {
    const next = { ...(formExtension.value || {}) }
    if (v) {
      next.rotation_supports_delete_old_credential = 'true'
    } else {
      delete next.rotation_supports_delete_old_credential
    }
    formExtension.value = next
  },
})

const pageTitle = computed(() => {
  if (isEditMode.value) return '编辑插件'
  if (isImportMode.value) return '导入插件'
  return '上架插件'
})
const pageTagText = computed(() => {
  if (isEditMode.value) return '编辑'
  if (isImportMode.value) return '待确认'
  return '草案'
})
const pageTagColor = computed(() => {
  if (isEditMode.value) return 'green'
  if (isImportMode.value) return 'orangered'
  return 'arcoblue'
})
const pageDesc = computed(() => {
  if (isEditMode.value) return '修改插件定义，保存后立即生效'
  if (isImportMode.value) return '已从 JSON 预填表单，请确认后提交上架'
  return '上架可复用插件，创建后默认为草案状态'
})
const dragIndex = ref(-1)
const overIndex = ref(-1)
const outputDragIndex = ref(-1)
const outputOverIndex = ref(-1)
let paramKeySeq = 0
let outputKeySeq = 0

const form = ref({
  name: '',
  display_name: '',
  purpose: 'general',
  category: JOB_CATEGORY_UTILITY,
  subcategory: '',
  max_retry: 0,
  on_failure_policy: 'block',
  default_poll_interval_sec: 0,
  audit_timeout_sec: 0,
  is_public: false,
  runner_type: 'docker_runner',
  description: '',
  icon: '',
  document_url: '',
  readme: '',
  input_params: [],
  output_result: [],
  runner_spec: [],
})

const dynamicSubcategories = ref([])

const subcategorySelectOptions = computed(() =>
  mergeSubcategoryOptions(form.value.category, dynamicSubcategories.value),
)

const loadFormSubcategories = async () => {
  const cat = normalizeJobCategory(form.value.category)
  if (!cat) {
    dynamicSubcategories.value = []
    return
  }
  try {
    const resp = await API.flow.JobSubcategories({ category: cat })
    dynamicSubcategories.value = resp?.items || []
  } catch {
    dynamicSubcategories.value = []
  }
}

const onCategoryChange = async () => {
  form.value.subcategory = ''
  await loadFormSubcategories()
}

const hiddenRunnerParams = computed(() =>
  (form.value.runner_spec || []).filter((item) => item.is_hidden),
)

const visibleRunnerParams = computed(() => {
  const list = form.value.runner_spec || []
  if (showAdvanced.value) return list
  return list.filter((item) => !item.is_hidden)
})

const loadRunnerCatalog = async () => {
  const runnerType = form.value.runner_type
  if (!runnerType) {
    form.value.runner_spec = []
    return
  }
  try {
    catalogLoading.value = true
    const set = await API.flow.JobRunnerCatalog({ runner_type: runnerType })
    const catalog = (set?.items || [])[0]
    catalogHint.value = catalog?.description
      || '根据执行器类型从目录加载参数，填写具体值即可'
    form.value.runner_spec = (catalog?.params || []).map((item) => ({
      number: item.number,
      name: item.name,
      name_desc: item.name_desc || '',
      value_type: item.value_type || 'text',
      required: !!item.required,
      is_hidden: !!item.is_hidden,
      example: item.example || '',
      value: item.value || '',
      value_desc: item.value_desc || '',
      enum_options: item.enum_options || [],
      label: item.label || {},
      extensions: item.extensions || {},
    }))
    showAdvanced.value = false
  } catch {
    form.value.runner_spec = []
    Message.error('加载执行器参数目录失败')
  } finally {
    catalogLoading.value = false
  }
}

const mergeRunnerSpecValues = (importedSpecs = []) => {
  const valueMap = {}
  importedSpecs.forEach((item) => {
    if (item?.name) valueMap[item.name] = item
  })
  let hasAdvancedValue = false
  form.value.runner_spec = (form.value.runner_spec || []).map((item) => {
    const imported = valueMap[item.name]
    if (!imported) return item
    const next = {
      ...item,
      value: imported.value != null ? String(imported.value) : item.value,
    }
    if (
      item.is_hidden
      && String(next.value || '').trim()
      && String(next.value) !== String(item.value || '')
    ) {
      hasAdvancedValue = true
    }
    return next
  })
  // 导入里有 catalog 未覆盖的自定义 runner 参数时追加
  importedSpecs.forEach((item) => {
    if (!item?.name) return
    if ((form.value.runner_spec || []).some((p) => p.name === item.name)) return
    form.value.runner_spec.push({
      number: form.value.runner_spec.length + 1,
      name: item.name,
      name_desc: item.name_desc || '',
      value_type: item.value_type || 'text',
      required: !!item.required,
      is_hidden: !!item.is_hidden,
      example: item.example || '',
      value: item.value != null ? String(item.value) : '',
      value_desc: item.value_desc || '',
      enum_options: item.enum_options || [],
      label: item.label || {},
      extensions: item.extensions || {},
    })
    if (item.is_hidden) hasAdvancedValue = true
  })
  if (hasAdvancedValue) showAdvanced.value = true
}

const applyImportDraft = (draft) => {
  if (!draft) return
  if (!isEditMode.value) {
    isImportMode.value = true
  }
  form.value.name = draft.name || ''
  form.value.display_name = draft.display_name || ''
  form.value.purpose = normalizeJobPurpose(draft.purpose)
  form.value.category = normalizeJobCategory(draft.category)
  form.value.subcategory = normalizeJobSubcategory(draft.subcategory)
  form.value.max_retry = Number(draft.max_retry) >= 0 ? Number(draft.max_retry) : 0
  form.value.on_failure_policy = draft.on_failure_policy || 'block'
  form.value.default_poll_interval_sec =
    Number(draft.default_poll_interval_sec) >= 0
      ? Number(draft.default_poll_interval_sec)
      : 0
  form.value.audit_timeout_sec =
    Number(draft.audit_timeout_sec) >= 0 ? Number(draft.audit_timeout_sec) : 0
  form.value.is_public = isJobPublic(draft.is_public ?? draft.visiable_mode)
  form.value.description = draft.description || ''
  form.value.icon = draft.icon || ''
  form.value.document_url = draft.document_url || ''
  form.value.readme = draft.readme || ''
  formLabels.value = draft.labels && typeof draft.labels === 'object' ? { ...draft.labels } : {}
  formExtension.value =
    draft.extension && typeof draft.extension === 'object' ? { ...draft.extension } : {}
  mergeRunnerSpecValues(draft.runner_spec || [])
  form.value.input_params = (draft.input_params || []).map((item) => ({
    _key: nextParamKey(),
    number: item.number || 0,
    name: item.name || '',
    value_type: item.value_type || 'text',
    value: item.value || '',
    required: !!item.required,
    is_hidden: !!item.is_hidden,
    name_desc: item.name_desc || '',
    example: item.example || '',
    value_desc: item.value_desc || '',
  }))
  form.value.output_result = (draft.output_result || []).map((item) => ({
    _key: nextOutputKey(),
    number: item.number || 0,
    name: item.name || '',
    value_type: item.value_type || 'text',
    value_example: item.value_example || '',
    name_desc: item.name_desc || '',
    label: item.label || {},
    extensions: item.extensions || {},
  }))
  syncParamNumbers()
  syncOutputNumbers()
}

const bootstrapForm = async () => {
  loading.value = true
  try {
    if (isEditMode.value) {
      const id = editJobId.value
      if (!id) {
        Message.error('缺少插件 Id')
        return
      }
      const detail = await API.flow.JobDetail(id)
      if (!canEditJobDefinition(detail?.status)) {
        Message.warning('仅草案可编辑，请先在详情页撤回为草案')
        goBack()
        return
      }
      if (detail?.runner_type) {
        form.value.runner_type = detail.runner_type
      }
      await loadRunnerCatalog()
      applyImportDraft(detail)
      isImportMode.value = false
      await loadFormSubcategories()
      return
    }

    const draft = takeJobImportDraft()
    if (draft?.runner_type) {
      form.value.runner_type = draft.runner_type
    }
    await loadRunnerCatalog()
    if (draft) {
      applyImportDraft(draft)
    }
    await loadFormSubcategories()
  } catch {
    if (isEditMode.value) {
      Message.error('加载插件详情失败')
    }
  } finally {
    loading.value = false
  }
}

const nextParamKey = () => {
  paramKeySeq += 1
  return `param_${paramKeySeq}`
}

const nextOutputKey = () => {
  outputKeySeq += 1
  return `output_${outputKeySeq}`
}

const syncParamNumbers = () => {
  form.value.input_params.forEach((item, index) => {
    item.number = index + 1
  })
}

const syncOutputNumbers = () => {
  form.value.output_result.forEach((item, index) => {
    item.number = index + 1
  })
}

const addParam = () => {
  form.value.input_params.push({
    _key: nextParamKey(),
    number: form.value.input_params.length + 1,
    name: '',
    value_type: 'text',
    value: '',
    required: false,
    is_hidden: false,
    name_desc: '',
    example: '',
    value_desc: '',
  })
}

const removeParam = (index) => {
  form.value.input_params.splice(index, 1)
  syncParamNumbers()
}

const addOutput = () => {
  form.value.output_result.push({
    _key: nextOutputKey(),
    number: form.value.output_result.length + 1,
    name: '',
    value_type: 'text',
    value_example: '',
    name_desc: '',
    label: {},
    extensions: {},
  })
}

const removeOutput = (index) => {
  form.value.output_result.splice(index, 1)
  syncOutputNumbers()
}

const onDragStart = (index, event) => {
  dragIndex.value = index
  overIndex.value = index
  if (event.dataTransfer) {
    event.dataTransfer.effectAllowed = 'move'
    event.dataTransfer.setData('text/plain', String(index))
  }
}

const onDragOver = (index) => {
  if (dragIndex.value < 0 || dragIndex.value === index) return
  overIndex.value = index
}

const onDrop = (index) => {
  const from = dragIndex.value
  if (from < 0 || from === index) {
    onDragEnd()
    return
  }
  const list = form.value.input_params
  const [moved] = list.splice(from, 1)
  list.splice(index, 0, moved)
  syncParamNumbers()
  onDragEnd()
}

const onDragEnd = () => {
  dragIndex.value = -1
  overIndex.value = -1
}

const onOutputDragStart = (index, event) => {
  outputDragIndex.value = index
  outputOverIndex.value = index
  if (event.dataTransfer) {
    event.dataTransfer.effectAllowed = 'move'
    event.dataTransfer.setData('text/plain', String(index))
  }
}

const onOutputDragOver = (index) => {
  if (outputDragIndex.value < 0 || outputDragIndex.value === index) return
  outputOverIndex.value = index
}

const onOutputDrop = (index) => {
  const from = outputDragIndex.value
  if (from < 0 || from === index) {
    onOutputDragEnd()
    return
  }
  const list = form.value.output_result
  const [moved] = list.splice(from, 1)
  list.splice(index, 0, moved)
  syncOutputNumbers()
  onOutputDragEnd()
}

const onOutputDragEnd = () => {
  outputDragIndex.value = -1
  outputOverIndex.value = -1
}

const handleSubmit = async () => {
  const name = form.value.name.trim()
  if (!name) {
    Message.error('请输入名称')
    return
  }
  if (!form.value.runner_type) {
    Message.error('请选择执行器类型')
    return
  }

  const labelErr = labelEditorRef.value?.validate?.()
  if (labelErr) {
    Message.error(labelErr)
    return
  }

  syncParamNumbers()
  syncOutputNumbers()

  const missingRequired = (form.value.runner_spec || []).find(
    (item) => item.required && !String(item.value || '').trim(),
  )
  if (missingRequired) {
    Message.error(`请填写执行器参数：${missingRequired.name}`)
    return
  }

  const inputParams = form.value.input_params
    .map((item, index) => ({
      number: index + 1,
      name: item.name?.trim(),
      value_type: item.value_type || 'text',
      value: item.value || '',
      required: !!item.required,
      is_hidden: !!item.is_hidden,
      name_desc: item.name_desc || '',
      example: item.example || '',
      value_desc: item.value_desc || '',
    }))
    .filter((item) => item.name)

  const outputResult = form.value.output_result
    .map((item, index) => ({
      number: index + 1,
      name: item.name?.trim(),
      value_type: item.value_type || 'text',
      value_example: item.value_example || '',
      name_desc: item.name_desc || '',
      label: item.label || {},
      extensions: item.extensions || {},
    }))
    .filter((item) => item.name)

  const runnerSpec = (form.value.runner_spec || []).map((item, index) => ({
    number: index + 1,
    name: item.name,
    name_desc: item.name_desc || '',
    value_type: item.value_type || 'text',
    required: !!item.required,
    is_hidden: !!item.is_hidden,
    example: item.example || '',
    value: item.value || '',
    value_desc: item.value_desc || '',
    enum_options: item.enum_options || [],
    label: item.label || {},
    extensions: item.extensions || {},
  }))

  const payload = {
    name,
    display_name: form.value.display_name.trim(),
    purpose: normalizeJobPurpose(form.value.purpose),
    category: normalizeJobCategory(form.value.category),
    subcategory: normalizeJobSubcategory(form.value.subcategory),
    max_retry: Math.max(0, Math.min(10, Number(form.value.max_retry) || 0)),
    on_failure_policy: form.value.on_failure_policy || 'block',
    default_poll_interval_sec: Math.max(
      0,
      Math.min(86400, Number(form.value.default_poll_interval_sec) || 0),
    ),
    audit_timeout_sec: Math.max(0, Math.min(604800, Number(form.value.audit_timeout_sec) || 0)),
    is_public: !!form.value.is_public,
    runner_type: form.value.runner_type,
    description: form.value.description.trim(),
    icon: form.value.icon.trim(),
    document_url: form.value.document_url.trim(),
    readme: form.value.readme,
    input_params: inputParams,
    output_result: outputResult,
    runner_spec: runnerSpec,
    labels: labelEditorRef.value?.rowsToMap?.() || formLabels.value || {},
    extension: formExtension.value || {},
  }

  if (payload.purpose !== 'secret_rotation') {
    const ext = { ...(payload.extension || {}) }
    delete ext.rotation_supports_delete_old_credential
    payload.extension = ext
  } else if (supportsDeleteOldCredential.value) {
    const hasParam = inputParams.some((p) => p.name === 'delete_old_credential')
    if (!hasParam) {
      payload.input_params = [
        ...inputParams,
        {
          number: inputParams.length + 1,
          name: 'delete_old_credential',
          value_type: 'text',
          value: 'false',
          required: false,
          is_hidden: true,
          name_desc: '平台注入：是否删除外部旧凭证',
        },
      ]
    }
  }

  try {
    submitting.value = true
    if (isEditMode.value) {
      await API.flow.UpdateJob(editJobId.value, {
        id: editJobId.value,
        ...payload,
      })
      Message.success('插件已更新')
    } else {
      await API.flow.CreateJob(payload)
      Message.success('插件已上架（草案）')
    }
    goBack()
  } finally {
    submitting.value = false
  }
}

onMounted(async () => {
  await ensureJobEnumCatalog()
  await bootstrapForm()
})
</script>

<style scoped>
.form-spin {
  display: block;
  width: 100%;
  min-height: 320px;
}

.job-form :deep(.arco-form-item-label) {
  font-weight: 500;
}

.exit-code-cheatsheet {
  margin: 0 0 20px;
  padding: 12px 14px;
  border: 1px solid var(--color-border-2);
  background: var(--color-fill-1);
  color: var(--color-text-2);
}

.exit-code-cheatsheet__title {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  font-size: 13px;
  font-weight: 600;
  color: var(--color-text-1);
  margin-bottom: 8px;
}

.exit-code-cheatsheet__link {
  font-size: 12px;
  font-weight: 400;
  color: rgb(var(--primary-6));
}

.exit-code-cheatsheet__list {
  margin: 0;
  padding-left: 18px;
  font-size: 12px;
  line-height: 1.7;
}

.exit-code-cheatsheet__list code {
  font-size: 12px;
  padding: 0 4px;
  background: var(--color-fill-2);
  color: rgb(var(--purple-6));
}

.exit-code-cheatsheet__hint {
  margin: 8px 0 0;
  font-size: 12px;
  line-height: 1.5;
  color: var(--color-text-3);
}

.param-list {
  display: flex;
  flex-direction: column;
  gap: 10px;
  width: 100%;
}

.param-hint {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 4px 8px;
  color: var(--color-text-3);
  font-size: 12px;
  line-height: 1.5;
}

.advanced-toggle {
  margin-left: auto;
  padding: 0 4px;
}

.catalog-spin {
  display: block;
  width: 100%;
  min-height: 48px;
}

.runner-param-row {
  display: grid;
  grid-template-columns: minmax(160px, 1fr) minmax(220px, 1.4fr);
  gap: 12px;
  align-items: center;
  padding: 10px 12px;
  border-radius: 8px;
  background: var(--color-fill-1);
}

.runner-param-meta {
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 0;
}

.runner-param-name {
  font-size: 13px;
  font-weight: 600;
  color: var(--color-text-1);
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
}

.required-mark {
  margin-left: 2px;
  color: rgb(var(--danger-6));
}

.runner-param-desc {
  font-size: 12px;
  color: var(--color-text-3);
  line-height: 1.4;
}

.param-card {
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding: 8px;
  border: 1px solid transparent;
  border-radius: 0;
  background: var(--color-fill-1);
  transition: border-color 0.15s, background 0.15s, opacity 0.15s;
}

.param-card.is-dragging {
  opacity: 0.55;
}

.param-card.is-over:not(.is-dragging) {
  border-color: rgb(var(--primary-6));
  background: rgb(var(--primary-1));
}

.param-row {
  display: grid;
  grid-template-columns: 28px 28px 1.2fr 120px 1fr auto auto auto;
  gap: 8px;
  align-items: center;
}

.param-row.param-meta-row {
  grid-template-columns: 1fr 1fr 1.2fr;
  padding-left: 64px;
}

.param-row.output-row {
  grid-template-columns: 28px 28px 1fr 120px 1fr 1fr auto;
  padding: 6px 8px;
  border: 1px solid transparent;
  border-radius: 0;
  background: var(--color-fill-1);
  transition: border-color 0.15s, background 0.15s, opacity 0.15s;
}

.param-row.output-row.is-dragging {
  opacity: 0.55;
}

.param-row.output-row.is-over:not(.is-dragging) {
  border-color: rgb(var(--primary-6));
  background: rgb(var(--primary-1));
}

.drag-handle {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 28px;
  height: 28px;
  padding: 0;
  border: none;
  border-radius: 6px;
  background: transparent;
  color: var(--color-text-3);
  cursor: grab;
}

.drag-handle:active {
  cursor: grabbing;
}

.drag-handle:hover {
  background: var(--color-fill-2);
  color: var(--color-text-1);
}

.param-number {
  width: 28px;
  text-align: center;
  font-size: 12px;
  font-weight: 600;
  color: var(--color-text-3);
}

@media (max-width: 768px) {
  .param-row {
    grid-template-columns: 28px 28px 1fr;
  }

  .param-row.param-meta-row {
    grid-template-columns: 1fr;
    padding-left: 0;
  }

  .runner-param-row {
    grid-template-columns: 1fr;
  }
}
</style>
