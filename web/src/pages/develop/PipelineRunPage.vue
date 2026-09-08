<template>
  <div class="detail-hero-page page-container pipeline-run-page">
    <a-spin :loading="loading" class="page-spin">
      <template v-if="template">
        <section class="detail-hero">
          <a-button type="text" class="detail-hero-back" @click="goBack">
            <template #icon><icon-left /></template>
          </a-button>
          <div class="detail-hero-main">
            <div class="detail-hero-title-row">
              <h1 class="detail-hero-title">{{ template.name }}</h1>
              <a-tag color="arcoblue" size="medium">发起运行</a-tag>
              <a-tag v-if="!template.enabled" color="orangered" size="medium">未启用</a-tag>
            </div>
            <p class="detail-hero-desc">
              {{ template.description || '填写运行参数，确认编排后发起一次 DAG 执行' }}
            </p>
          </div>
          <div class="detail-hero-actions">
            <a-button @click="goEditTemplate">
              <template #icon><icon-branch /></template>
              查看编排
            </a-button>
            <a-button @click="goBack">取消</a-button>
            <a-tooltip v-if="submitBlockReason" :content="submitBlockReason">
              <span class="disabled-btn-wrap">
                <a-button type="primary" disabled>开始运行</a-button>
              </span>
            </a-tooltip>
            <a-button
              v-else
              v-perm="'flow.pipeline:run'"
              type="primary"
              :loading="submitting"
              @click="openConfirmModal"
            >
              <template #icon><icon-play-arrow /></template>
              开始运行
            </a-button>
          </div>
        </section>

        <div class="run-metrics">
          <button type="button" class="metric-hit" @click="scrollToSection('section-steps')">
            <DetailTabMetricChip label="步骤" :value="stepCount" highlight />
          </button>
          <button type="button" class="metric-hit" @click="scrollToSection('section-params')">
            <DetailTabMetricChip label="运行参数" :value="paramSummary" />
          </button>
          <DetailTabMetricChip
            label="命名空间"
            :value="template.namespace || '默认'"
            mono
          />
          <a-tooltip
            :content="spotlightRunHint"
          >
            <button
              type="button"
              class="metric-hit"
              :class="{ 'is-disabled': !spotlightRun }"
              :disabled="!spotlightRun"
              @click="goSpotlightRun"
            >
              <DetailTabMetricChip :label="spotlightRunTitle" :value="spotlightRunLabel">
                <template v-if="spotlightRun" #icon>
                  <a-badge :status="spotlightRunBadge" />
                </template>
              </DetailTabMetricChip>
            </button>
          </a-tooltip>
        </div>

        <a-alert
          v-if="ciGuide.needsGuide"
          type="warning"
          show-icon
          class="platform-ci-guide"
        >
          <div class="platform-ci-guide-row">
            <p>{{ ciGuide.guideText }}</p>
            <a-space>
              <a-button size="small" @click="ciGuide.goSecrets">凭证管理</a-button>
              <a-button
                v-if="ciGuide.canProvision"
                type="primary"
                size="small"
                :loading="ciGuide.provisioning"
                @click="ciGuide.provision"
              >
                开通平台 CI
              </a-button>
            </a-space>
          </div>
        </a-alert>

        <div class="run-workbench">
          <div class="run-main">
            <section class="run-section page-panel">
              <header class="run-section-head">
                <div>
                  <h2 class="run-section-title">运行说明</h2>
                  <p class="run-section-desc">用于运行记录列表展示，便于区分多次手动触发</p>
                </div>
              </header>
              <a-input
                v-model="description"
                placeholder="例如：manual: 预发验证 / hotfix 回归"
                allow-clear
                :max-length="200"
                show-word-limit
              />
            </section>

            <section id="section-params" class="run-section page-panel">
              <header class="run-section-head">
                <div>
                  <h2 class="run-section-title">运行参数</h2>
                  <p class="run-section-desc">
                    {{
                      hasParams
                        ? '必填优先展示；可选参数默认折叠，展开后填写'
                        : '该模板未声明运行参数，可直接发起'
                    }}
                  </p>
                </div>
                <a-tag v-if="requiredParamCount" size="small" color="orangered">
                  {{ requiredParamCount }} 项必填
                </a-tag>
              </header>
              <RunParamsEditor
                v-model="paramValues"
                mode="fill"
                grouped
                :fields="template.params || []"
                :secrets="secretOptions"
                :secret-loading="secretLoading"
              />
            </section>

            <section class="run-section page-panel run-section-compact">
              <button
                type="button"
                class="run-section-toggle"
                @click="advancedOpen = !advancedOpen"
              >
                <div>
                  <h2 class="run-section-title">高级选项</h2>
                  <p class="run-section-desc">日志存储等级与整单超时，一般保持默认即可</p>
                </div>
                <span class="run-section-toggle-meta">
                  {{ advancedOpen ? '收起' : '展开' }}
                  <icon-down class="run-section-chevron" :class="{ open: advancedOpen }" />
                </span>
              </button>
              <div v-show="advancedOpen" class="advanced-body">
                <a-form layout="vertical" class="advanced-form">
                  <a-form-item label="存储等级">
                    <a-select v-model="storagePriority" style="width: min(100%, 360px)">
                      <a-option
                        v-for="opt in STORAGE_PRIORITY_OPTIONS"
                        :key="opt.value"
                        :value="opt.value"
                      >
                        {{ opt.label }} — {{ opt.hint }}
                      </a-option>
                    </a-select>
                  </a-form-item>
                  <a-form-item
                    label="整单超时"
                    tooltip="从开始运行起计时；超时后整单失败并取消未完成步骤。0 表示沿用模板（模板为 0 则不限制）"
                  >
                    <a-input-number
                      v-model="timeoutSecond"
                      :min="0"
                      :max="604800"
                      :step="60"
                      style="width: min(100%, 240px)"
                    >
                      <template #suffix>秒</template>
                    </a-input-number>
                  </a-form-item>
                </a-form>
              </div>
            </section>

            <p v-if="submitBlockReason" class="submit-block-hint">{{ submitBlockReason }}</p>
          </div>

          <aside class="run-aside">
            <section id="section-steps" class="run-aside-card page-panel">
              <header class="run-aside-head">
                <div>
                  <h3 class="run-aside-title">编排预览</h3>
                  <p class="run-aside-desc">{{ stepCount }} 个步骤 · 只读 DAG</p>
                </div>
                <div class="run-aside-actions">
                  <div class="ws-tool-group">
                    <button type="button" class="ws-tool" title="适应画布" @click="fitAsidePreview">
                      <icon-expand />
                      <span>适应</span>
                    </button>
                    <button type="button" class="ws-tool" title="全屏预览" @click="openDagFullscreen">
                      <icon-fullscreen />
                      <span>全屏</span>
                    </button>
                  </div>
                  <a-button type="text" size="small" @click="goEditTemplate">编辑</a-button>
                </div>
              </header>
              <PipelineTemplateDagPreview
                ref="asidePreviewRef"
                :tasks="template.tasks || []"
                :height="320"
                interactive
                :show-toolbar="false"
              />
            </section>

            <section class="run-aside-card page-panel">
              <header class="run-aside-head">
                <div>
                  <h3 class="run-aside-title">执行顺序</h3>
                  <p class="run-aside-desc">拓扑序，与实际运行步骤一致</p>
                </div>
              </header>
              <ol class="step-order-list">
                <li
                  v-for="(task, index) in sortedTasks"
                  :key="task.node_name"
                  class="step-order-item"
                >
                  <span class="step-order-index">{{ index + 1 }}</span>
                  <div class="step-order-body">
                    <strong>{{ task.description || task.ref_job_name || task.node_name }}</strong>
                    <code>{{ task.node_name }}</code>
                    <div class="step-order-tags">
                      <span class="step-tag">{{ task.ref_job_name }}</span>
                      <span v-if="task.agent_lable?.env_name" class="step-tag is-env">
                        {{ task.agent_lable.env_name }}
                      </span>
                    </div>
                  </div>
                </li>
              </ol>
            </section>

            <section
              v-if="spotlightRun"
              class="run-aside-card page-panel run-last-card is-clickable"
              role="button"
              tabindex="0"
              @click="goSpotlightRun"
              @keydown.enter="goSpotlightRun"
            >
              <header class="run-aside-head">
                <div>
                  <h3 class="run-aside-title">{{ spotlightRunTitle }}</h3>
                  <p class="run-aside-desc">{{ formatRelativeRunTime(spotlightRun.start_at) }}</p>
                </div>
                <a-button type="text" size="small" @click.stop="goSpotlightRun">查看</a-button>
              </header>
              <div class="last-run-meta">
                <a-badge :status="spotlightRunBadge" :text="spotlightRun.status || '-'" />
                <code class="last-run-id">{{ shortPipelineId(spotlightRun.id) }}</code>
              </div>
            </section>
          </aside>
        </div>

        <a-modal
          v-model:visible="confirmVisible"
          title="确认发起运行"
          :width="560"
          :mask-closable="!submitting"
          :esc-to-close="!submitting"
          unmount-on-close
        >
          <div class="confirm-summary">
            <p class="confirm-lead">
              即将以当前参数发起一次流水线运行，提交后将跳转到运行详情。
            </p>
            <div class="confirm-grid">
              <div class="confirm-field">
                <div class="confirm-label">模板</div>
                <div class="confirm-value">{{ template.name }}</div>
              </div>
              <div class="confirm-field">
                <div class="confirm-label">步骤</div>
                <div class="confirm-value">{{ stepCount }} 个</div>
              </div>
              <div class="confirm-field is-full">
                <div class="confirm-label">运行说明</div>
                <div class="confirm-value">{{ description || '-' }}</div>
              </div>
              <div class="confirm-field">
                <div class="confirm-label">存储等级</div>
                <div class="confirm-value">{{ storagePriorityLabel }}</div>
              </div>
              <div class="confirm-field">
                <div class="confirm-label">命名空间</div>
                <div class="confirm-value mono">{{ template.namespace || '默认' }}</div>
              </div>
            </div>

            <div class="confirm-params">
              <div class="confirm-params-title">运行参数（{{ confirmParamRows.length }}）</div>
              <div v-if="!confirmParamRows.length" class="confirm-empty">无运行参数</div>
              <div v-else class="confirm-param-list">
                <div v-for="row in confirmParamRows" :key="row.name" class="confirm-param-row">
                  <code class="confirm-param-name">
                    {{ row.name }}
                    <span v-if="row.required" class="required-mark">*</span>
                  </code>
                  <span class="confirm-param-value" :class="{ muted: !row.display }">
                    {{ row.display || '（空）' }}
                  </span>
                </div>
              </div>
            </div>
          </div>

          <template #footer>
            <ModalSubmitFooter
              ok-text="确认运行"
              :loading="submitting"
              :block-reason="submitBlockReason"
              @cancel="confirmVisible = false"
              @ok="confirmAndRun"
            />
          </template>
        </a-modal>

        <Teleport to="body">
          <div
            v-if="dagFullscreen"
            class="dag-fullscreen"
            role="dialog"
            aria-modal="true"
            aria-label="编排全屏预览"
          >
            <div class="dag-fullscreen-bar">
              <div class="dag-fullscreen-title">
                <span class="dag-fullscreen-mark" aria-hidden="true" />
                <strong>{{ template.name }}</strong>
                <a-tag size="small" color="arcoblue">{{ stepCount }} 步骤</a-tag>
                <span class="dag-fullscreen-hint">只读预览 · 选中节点展开右侧详情</span>
              </div>
              <div class="dag-fullscreen-actions">
                <div class="ws-tool-group">
                  <button type="button" class="ws-tool" @click="fitFullscreenPreview">
                    <icon-expand />
                    <span>适应画布</span>
                  </button>
                  <button type="button" class="ws-tool is-active" @click="closeDagFullscreen">
                    <icon-fullscreen-exit />
                    <span>退出全屏</span>
                  </button>
                </div>
              </div>
            </div>
            <div class="dag-fullscreen-body">
              <div class="dag-fullscreen-canvas">
                <PipelineTemplateDagPreview
                  ref="fullscreenPreviewRef"
                  v-model:selected-node-id="previewSelectedId"
                  :tasks="template.tasks || []"
                  height="100%"
                  interactive
                  :show-toolbar="false"
                  @node-click="onFullscreenNodeClick"
                  @pane-click="onFullscreenPaneClick"
                />
              </div>

              <div
                class="node-config-shell"
                :class="{ collapsed: previewDetailCollapsed }"
              >
                <button
                  type="button"
                  class="node-config-toggle"
                  :title="previewDetailCollapsed ? '展开步骤详情' : '收起步骤详情'"
                  @click="previewDetailCollapsed = !previewDetailCollapsed"
                >
                  <icon-right v-if="previewDetailCollapsed" />
                  <icon-left v-else />
                </button>
                <div v-show="!previewDetailCollapsed" class="node-config-scroll">
                  <aside class="preview-step-panel">
                    <div class="preview-step-head">
                      <h3>步骤详情</h3>
                      <p>只读查看，修改请进入编排</p>
                    </div>
                    <div v-if="previewSelectedTask" class="dag-detail-fields">
                      <div class="dag-detail-field">
                        <div class="dag-detail-label">展示名</div>
                        <div class="dag-detail-value">
                          {{
                            previewSelectedTask.description
                              || previewSelectedTask.ref_job_name
                              || '-'
                          }}
                        </div>
                      </div>
                      <div class="dag-detail-field">
                        <div class="dag-detail-label">节点名称</div>
                        <div class="dag-detail-value">
                          <code>{{ previewSelectedTask.node_name || '-' }}</code>
                        </div>
                      </div>
                      <div class="dag-detail-field">
                        <div class="dag-detail-label">引用插件</div>
                        <div class="dag-detail-value">
                          <code>{{ previewSelectedTask.ref_job_name || '-' }}</code>
                        </div>
                      </div>
                      <div class="dag-detail-field">
                        <div class="dag-detail-label">Agent 环境</div>
                        <div class="dag-detail-value">
                          {{ previewSelectedTask.agent_lable?.env_name || '-' }}
                        </div>
                      </div>
                      <div class="dag-detail-field">
                        <div class="dag-detail-label">失败策略</div>
                        <div class="dag-detail-value">
                          {{ failurePolicyLabel(previewSelectedTask) }}
                        </div>
                      </div>
                      <div class="dag-detail-field">
                        <div class="dag-detail-label">执行条件 when</div>
                        <div
                          class="dag-detail-value"
                          :class="{ muted: !previewSelectedTask.when_condition }"
                        >
                          <code v-if="previewSelectedTask.when_condition">
                            {{ previewSelectedTask.when_condition }}
                          </code>
                          <template v-else>未设置</template>
                        </div>
                      </div>
                      <div class="dag-detail-field">
                        <div class="dag-detail-label">依赖步骤</div>
                        <div class="dag-detail-value">
                          <template v-if="previewDepends.length">
                            <a-space wrap :size="4">
                              <a-tag
                                v-for="dep in previewDepends"
                                :key="dep"
                                size="small"
                                color="arcoblue"
                              >
                                {{ dep }}
                              </a-tag>
                            </a-space>
                          </template>
                          <span v-else class="muted">无（入口步骤）</span>
                        </div>
                      </div>
                      <div class="dag-detail-field">
                        <div class="dag-detail-label">入参覆盖</div>
                        <div class="dag-detail-value">
                          <template v-if="previewInputRows.length">
                            <div class="dag-param-list">
                              <div
                                v-for="row in previewInputRows"
                                :key="row.key"
                                class="dag-param-row"
                              >
                                <code>{{ row.key }}</code>
                                <span :class="{ muted: !row.value }">
                                  {{ row.value || '（空）' }}
                                </span>
                              </div>
                            </div>
                          </template>
                          <span v-else class="muted">无入参覆盖</span>
                        </div>
                      </div>
                    </div>
                    <div v-else class="preview-step-empty">
                      <a-empty description="选中画布中的节点后查看步骤详情" />
                    </div>
                  </aside>
                </div>
              </div>
            </div>
          </div>
        </Teleport>
      </template>
      <a-empty v-else-if="!loading" description="模板不存在或已删除">
        <a-button type="primary" @click="goBack">返回模板列表</a-button>
      </a-empty>
    </a-spin>
  </div>
</template>

<script setup>
import { computed, nextTick, onBeforeUnmount, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Message } from '@arco-design/web-vue'
import {
  IconBranch,
  IconDown,
  IconExpand,
  IconFullscreen,
  IconFullscreenExit,
  IconLeft,
  IconRight,
  IconPlayArrow,
} from '@arco-design/web-vue/es/icon'
import API from '@/api'
import DetailTabMetricChip from '@/components/shared/DetailTabMetricChip.vue'
import ModalSubmitFooter from '@/components/ModalSubmitFooter.vue'
import RunParamsEditor from '@/components/RunParamsEditor.vue'
import { useFootprintBack } from '@/composables/useFootprintBack'
import { usePlatformCiCredentialGuide } from '@/composables/usePlatformCiCredentialGuide'
import PipelineTemplateDagPreview from './pipeline/PipelineTemplateDagPreview.vue'
import { formatRelativeRunTime } from '@/utils/pipelineCheckpoint'
import {
  buildRunPipelinePayload,
  paramValuesFromTemplate,
  pipelineStatusBadge,
  topoSortPipelineTasks,
} from '@/utils/pipelineRun'
import { shortPipelineId, ensurePipelineTaskCatalog, isPipelineRunning } from '@/utils/pipelineTask'
import { STORAGE_PRIORITY_OPTIONS } from '@/utils/storagegrade'
import { templateRunBlockReason } from '@/utils/pipelineRunAuth'

const route = useRoute()
const router = useRouter()
const templateId = computed(() => String(route.params.templateId || ''))
const { goBack } = useFootprintBack({ name: 'PipelineManage' })
const ciGuide = usePlatformCiCredentialGuide({ domain: 'delivery' })

const loading = ref(false)
const submitting = ref(false)
const confirmVisible = ref(false)
const advancedOpen = ref(false)
const dagFullscreen = ref(false)
const previewSelectedId = ref('')
const previewDetailCollapsed = ref(true)
const asidePreviewRef = ref(null)
const fullscreenPreviewRef = ref(null)
/** 避免 node-click 后立刻 pane-click 把选中清掉 */
let ignorePaneClearUntil = 0
const template = ref(null)
const profile = ref(null)
const latestRun = ref(null)
const busyRun = ref(null)
const description = ref('')
const paramValues = ref({})
const storagePriority = ref(1)
const timeoutSecond = ref(0)
const secretOptions = ref([])
const secretLoading = ref(false)

const visibleParams = computed(() =>
  (template.value?.params || []).filter((item) => item?.name && !item.is_hidden),
)

const hasParams = computed(() => visibleParams.value.length > 0)

const requiredParamCount = computed(
  () => visibleParams.value.filter((item) => item.required).length,
)

const paramSummary = computed(() => {
  const total = visibleParams.value.length
  if (!total) return '无'
  const req = requiredParamCount.value
  return req ? `${total} 项 · ${req} 必填` : `${total} 项`
})

const stepCount = computed(() => (template.value?.tasks || []).length)

const previewSelectedTask = computed(() => {
  const id = String(previewSelectedId.value || '').trim()
  if (!id) return null
  return (template.value?.tasks || []).find(
    (t) => String(t?.node_name || t?.name || '').trim() === id,
  ) || null
})

const onFullscreenNodeClick = ({ id }) => {
  if (!id) return
  ignorePaneClearUntil = Date.now() + 250
  previewSelectedId.value = id
  previewDetailCollapsed.value = false
}

const onFullscreenPaneClick = () => {
  if (Date.now() < ignorePaneClearUntil) return
  previewSelectedId.value = ''
  previewDetailCollapsed.value = true
}

const previewDepends = computed(() => {
  const deps = previewSelectedTask.value?.depends_tasks
  return Array.isArray(deps) ? deps.map((d) => String(d || '').trim()).filter(Boolean) : []
})

const previewInputRows = computed(() => {
  const params = previewSelectedTask.value?.input_params || {}
  return Object.keys(params)
    .sort()
    .map((key) => ({
      key,
      value: params[key] == null || params[key] === '' ? '' : String(params[key]),
    }))
})

const failurePolicyLabel = (task) => {
  const policy = String(task?.on_failure_policy || '').trim()
  if (policy === 'continue' || task?.ignore_error) return '继续'
  if (policy === 'pause') return '暂停审核'
  if (policy === 'block' || !policy) return '阻断'
  return policy
}

const sortedTasks = computed(() =>
  topoSortPipelineTasks(template.value?.tasks || [], (task) => task.node_name || task.name),
)

const spotlightRun = computed(() => busyRun.value || latestRun.value)

const spotlightRunBusy = computed(() => isPipelineRunning(busyRun.value?.status))

const spotlightRunTitle = computed(() => (spotlightRunBusy.value ? '进行中' : '最近运行'))

const spotlightRunHint = computed(() => {
  if (!spotlightRun.value) return '暂无历史运行'
  return spotlightRunBusy.value ? '点击查看占用中的运行' : '点击查看最近一次运行详情'
})

const spotlightRunBadge = computed(() => pipelineStatusBadge(spotlightRun.value?.status))

const spotlightRunLabel = computed(() => {
  if (!spotlightRun.value) return '暂无'
  return spotlightRun.value.status || '—'
})

const storagePriorityLabel = computed(() => {
  const opt = STORAGE_PRIORITY_OPTIONS.find((item) => item.value === storagePriority.value)
  return opt ? `${opt.label}` : String(storagePriority.value)
})

const confirmParamRows = computed(() =>
  visibleParams.value.map((item) => {
    const raw = String(paramValues.value[item.name] ?? '')
    let display = raw
    if (item.value_type === 'secret' && raw) {
      display = raw.length > 18 ? `${raw.slice(0, 10)}…` : raw
      if (raw.startsWith('secret://') || raw.includes('/')) {
        display = raw
      } else {
        display = '******'
      }
    }
    return {
      name: item.name,
      required: !!item.required,
      display,
    }
  }),
)

const needsSecret = computed(() =>
  visibleParams.value.some((item) => item?.value_type === 'secret'),
)

const submitBlockReason = computed(() => {
  if (!template.value) return '模板加载中'
  const busyReason = spotlightRunBusy.value
    ? template.value?.concurrency_group
      ? `并发组「${template.value.concurrency_group}」已有未结束的运行，请等待结束或点击「进行中」查看`
      : '该模板已有未结束的运行，请等待结束或点击「进行中」查看'
    : ''
  const missing = visibleParams.value.find(
    (item) => item?.required && !String(paramValues.value[item.name] || '').trim(),
  )
  const paramReason = missing ? `请填写运行参数：${missing.name}` : ''
  return templateRunBlockReason(template.value, profile.value, busyReason || paramReason)
})

const loadSecrets = async () => {
  try {
    secretLoading.value = true
    const resp = await API.flow.SecretList({ page_size: 200, page_number: 1, domain: 'delivery' })
    secretOptions.value = resp?.items || []
  } catch {
    secretOptions.value = []
  } finally {
    secretLoading.value = false
  }
}

const loadLatestRun = async () => {
  try {
    const group = String(template.value?.concurrency_group || '').trim()
    const resp = await API.flow.PipelineTaskList({
      ...(group ? { concurrency_group: group } : { template_id: templateId.value }),
      page_size: 30,
      page_number: 1,
    })
    const items = resp?.items || []
    latestRun.value = items[0] || null
    busyRun.value = items.find((item) => isPipelineRunning(item.status)) || null
  } catch {
    latestRun.value = null
    busyRun.value = null
  }
}

const loadTemplate = async () => {
  try {
    loading.value = true
    const sn = String(route.query.source_namespace || '').trim()
    const detail = await API.flow.PipelineTemplateDetail(
      templateId.value,
      sn ? { source_namespace: sn } : undefined,
    )
    template.value = detail
    description.value = `manual: ${detail.name || detail.id}`
    paramValues.value = paramValuesFromTemplate(detail.params || [])
    timeoutSecond.value = Number(detail.timeout_second) > 0 ? Number(detail.timeout_second) : 0
  await Promise.all([
    needsSecret.value ? loadSecrets() : Promise.resolve(),
    loadLatestRun(),
    ensurePipelineTaskCatalog().catch(() => null),
    ciGuide.refresh(),
  ])
  } catch {
    template.value = null
  } finally {
    loading.value = false
  }
}

const goEditTemplate = () => {
  if (!template.value?.id) return
  router.push({ name: 'PipelineTemplateEdit', params: { id: template.value.id } })
}

const fitAsidePreview = () => {
  asidePreviewRef.value?.fitView?.()
}

const fitFullscreenPreview = () => {
  fullscreenPreviewRef.value?.fitView?.()
}

const setDagFullscreen = (active) => {
  dagFullscreen.value = active
  document.body.classList.toggle('pipeline-dag-preview-fullscreen', active)
  document.body.style.overflow = active ? 'hidden' : ''
}

const openDagFullscreen = async () => {
  previewSelectedId.value = ''
  previewDetailCollapsed.value = true
  setDagFullscreen(true)
  await nextTick()
  await new Promise((resolve) =>
    requestAnimationFrame(() => requestAnimationFrame(resolve)),
  )
  fullscreenPreviewRef.value?.fitView?.({ padding: 0.18, duration: 240 })
}

const closeDagFullscreen = () => {
  previewSelectedId.value = ''
  previewDetailCollapsed.value = true
  setDagFullscreen(false)
}

const onDagPreviewKeydown = (e) => {
  if (e.key !== 'Escape' || !dagFullscreen.value) return
  if (!previewDetailCollapsed.value || previewSelectedId.value) {
    previewSelectedId.value = ''
    previewDetailCollapsed.value = true
    return
  }
  closeDagFullscreen()
}

const goSpotlightRun = () => {
  if (!spotlightRun.value?.id) return
  router.push({ name: 'PipelineTaskDetail', params: { id: spotlightRun.value.id } })
}

const scrollToSection = (id) => {
  const el = document.getElementById(id)
  el?.scrollIntoView({ behavior: 'smooth', block: 'start' })
}

const openConfirmModal = () => {
  if (submitBlockReason.value) return
  confirmVisible.value = true
}

const confirmAndRun = async () => {
  if (!template.value || submitBlockReason.value) return
  try {
    submitting.value = true
    const payload = buildRunPipelinePayload({
      templateId: template.value.id,
      namespace: template.value.namespace,
      description: description.value,
      paramValues: paramValues.value,
      storagePriority: storagePriority.value,
      timeoutSecond: timeoutSecond.value,
    })
    const run = await API.flow.RunPipeline(payload)
    Message.success('流水线已提交')
    confirmVisible.value = false
    router.replace({ name: 'PipelineTaskDetail', params: { id: run.id } })
  } catch {
    await loadLatestRun()
  } finally {
    submitting.value = false
  }
}

onMounted(async () => {
  window.addEventListener('keydown', onDagPreviewKeydown)
  try {
    profile.value = await API.mcenter.UserProfile()
  } catch {
    profile.value = null
  }
  await loadTemplate()
})

onBeforeUnmount(() => {
  window.removeEventListener('keydown', onDagPreviewKeydown)
  document.body.classList.remove('pipeline-dag-preview-fullscreen')
  document.body.style.overflow = ''
})
</script>

<style scoped>
.page-spin {
  display: block;
  min-height: 480px;
}

.platform-ci-guide {
  margin-bottom: 12px;
}

.platform-ci-guide-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
}

.platform-ci-guide-row p {
  margin: 0;
  flex: 1;
  min-width: 200px;
}

.run-metrics {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 12px;
  margin-bottom: 16px;
}

.metric-hit {
  display: block;
  width: 100%;
  margin: 0;
  padding: 0;
  border: none;
  background: transparent;
  text-align: left;
  cursor: pointer;
}

.metric-hit :deep(.dt-metric-chip) {
  transition: border-color 0.15s ease, background 0.15s ease;
}

.metric-hit:hover:not(.is-disabled) :deep(.dt-metric-chip) {
  border-color: rgb(var(--primary-3));
  background: rgb(var(--primary-1));
}

.metric-hit.is-disabled {
  cursor: default;
}

.run-workbench {
  display: grid;
  grid-template-columns: minmax(0, 1fr) min(360px, 34%);
  gap: 16px;
  align-items: start;
}

.run-main {
  display: flex;
  flex-direction: column;
  gap: 12px;
  min-width: 0;
}

.run-section {
  padding: 16px 20px;
}

.run-section-compact {
  padding-bottom: 12px;
}

.run-section-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 14px;
}

.run-section-toggle {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  width: 100%;
  margin: 0;
  padding: 0;
  border: none;
  background: transparent;
  text-align: left;
  cursor: pointer;
}

.run-section-toggle-meta {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  flex-shrink: 0;
  font-size: 12px;
  color: var(--color-text-3);
  margin-top: 2px;
}

.run-section-chevron {
  transition: transform 0.15s ease;
}

.run-section-chevron.open {
  transform: rotate(180deg);
}

.run-section-title {
  margin: 0;
  font-size: 15px;
  font-weight: 600;
  color: var(--color-text-1);
}

.run-section-desc {
  margin: 4px 0 0;
  font-size: 12px;
  color: var(--color-text-3);
  line-height: 1.5;
}

.advanced-body {
  margin-top: 14px;
  padding-top: 12px;
  border-top: 1px solid var(--color-border-2);
}

.advanced-form :deep(.arco-form-item) {
  margin-bottom: 0;
}

.run-aside {
  display: flex;
  flex-direction: column;
  gap: 12px;
  position: sticky;
  top: 12px;
}

.run-aside-card {
  padding: 14px 16px;
}

.run-aside-card.is-clickable {
  cursor: pointer;
  transition: border-color 0.15s ease;
}

.run-aside-card.is-clickable:hover {
  border-color: rgb(var(--primary-3));
}

.run-aside-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 8px;
  margin-bottom: 10px;
}

.run-aside-actions {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  flex-shrink: 0;
}

.run-aside-title {
  margin: 0;
  font-size: 14px;
  font-weight: 600;
}

.run-aside-desc {
  margin: 2px 0 0;
  font-size: 12px;
  color: var(--color-text-3);
}

.ws-tool-group {
  display: inline-flex;
  align-items: stretch;
  border: 1px solid var(--color-border-2);
  background: #fff;
}

.ws-tool {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 4px;
  height: 28px;
  padding: 0 10px;
  margin: 0;
  border: none;
  background: transparent;
  color: var(--color-text-2);
  font-size: 12px;
  font-weight: 500;
  line-height: 1;
  cursor: pointer;
  transition: color 0.15s ease, background 0.15s ease;
}

.ws-tool + .ws-tool {
  border-left: 1px solid var(--color-border-2);
}

.ws-tool:hover {
  color: #722ed1;
  background: #f9f0ff;
}

.ws-tool.is-active,
.ws-tool:active {
  color: #5b1fb8;
  background: #f2e3ff;
}

.dag-fullscreen {
  position: fixed;
  inset: 0;
  z-index: 1200;
  display: flex;
  flex-direction: column;
  background: #fff;
}

.dag-fullscreen-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  padding: 10px 16px;
  border-bottom: 1px solid var(--color-border-2);
  background: linear-gradient(180deg, #ffffff 0%, #fafbfc 100%);
  flex-shrink: 0;
}

.dag-fullscreen-title {
  display: flex;
  align-items: center;
  gap: 10px;
  min-width: 0;
}

.dag-fullscreen-mark {
  flex-shrink: 0;
  width: 3px;
  height: 16px;
  background: #722ed1;
}

.dag-fullscreen-title strong {
  font-size: 15px;
  font-weight: 600;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.dag-fullscreen-hint {
  font-size: 12px;
  color: var(--color-text-3);
  white-space: nowrap;
}

.dag-fullscreen-actions {
  display: inline-flex;
  align-items: center;
  flex-shrink: 0;
}

.dag-fullscreen-body {
  display: flex;
  flex: 1 1 auto;
  min-height: 0;
  align-items: stretch;
  padding: 0;
}

.dag-fullscreen-canvas {
  position: relative;
  flex: 1 1 auto;
  min-width: 0;
  min-height: 0;
  overflow: hidden;
}

.dag-fullscreen-canvas :deep(.pipeline-template-dag-preview) {
  height: 100% !important;
  min-height: 0;
  border: none;
}

.node-config-shell {
  position: relative;
  flex: 0 0 300px;
  width: 300px;
  min-width: 0;
  min-height: 0;
  align-self: stretch;
  border-left: 1px solid var(--color-border-2);
  background: #fff;
  overflow: visible;
  z-index: 5;
  pointer-events: auto;
  transition: flex-basis 0.15s ease, width 0.15s ease;
}

.node-config-shell.collapsed {
  flex-basis: 36px;
  width: 36px;
}

.node-config-scroll {
  position: absolute;
  inset: 0;
  overflow-x: hidden;
  overflow-y: auto;
  overscroll-behavior: contain;
  background: #fff;
  pointer-events: auto;
}

.node-config-toggle {
  position: absolute;
  left: 0;
  top: 50%;
  transform: translate(-50%, -50%);
  z-index: 8;
  width: 28px;
  height: 28px;
  display: flex;
  align-items: center;
  justify-content: center;
  border: 1px solid var(--color-border-2);
  background: #fff;
  color: var(--color-text-2);
  cursor: pointer;
  border-radius: 0;
  padding: 0;
  box-shadow: 0 1px 4px rgba(0, 0, 0, 0.08);
}

.node-config-toggle:hover {
  color: rgb(var(--primary-6));
  border-color: rgb(var(--primary-6));
}

.node-config-shell.collapsed .node-config-toggle {
  left: 50%;
  transform: translate(-50%, -50%);
}

.preview-step-panel {
  padding: 16px;
  min-height: 100%;
}

.preview-step-head {
  margin-bottom: 14px;
  padding-bottom: 12px;
  border-bottom: 1px solid var(--color-border-2);
}

.preview-step-head h3 {
  margin: 0;
  font-size: 15px;
  font-weight: 600;
  color: var(--color-text-1);
}

.preview-step-head p {
  margin: 4px 0 0;
  font-size: 12px;
  color: var(--color-text-3);
}

.preview-step-empty {
  padding: 32px 8px;
}

.dag-detail-fields {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.dag-detail-field {
  padding: 10px 12px;
  border: 1px solid var(--color-border-2);
  background: #fafbfc;
}

.dag-detail-label {
  font-size: 12px;
  color: var(--color-text-3);
  margin-bottom: 4px;
}

.dag-detail-value {
  font-size: 13px;
  color: var(--color-text-1);
  word-break: break-all;
  line-height: 1.5;
}

.dag-detail-value.muted,
.muted {
  color: var(--color-text-3);
}

.dag-detail-value code {
  font-size: 12px;
}

.dag-param-list {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.dag-param-row {
  display: flex;
  flex-direction: column;
  gap: 2px;
  padding: 6px 8px;
  background: #fff;
  border: 1px solid var(--color-border-1);
}

.dag-param-row code {
  font-size: 12px;
  color: rgb(var(--primary-6));
}

.submit-block-hint {
  margin: 0;
  font-size: 13px;
  color: rgb(var(--danger-6));
}

.disabled-btn-wrap {
  display: inline-flex;
}

.confirm-summary {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.confirm-lead {
  margin: 0;
  font-size: 13px;
  color: var(--color-text-2);
  line-height: 1.6;
}

.confirm-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 10px;
}

.confirm-field {
  padding: 10px 12px;
  border: 1px solid var(--color-border-2);
  background: var(--color-fill-1);
}

.confirm-field.is-full {
  grid-column: 1 / -1;
}

.confirm-label {
  font-size: 12px;
  color: var(--color-text-3);
  margin-bottom: 4px;
}

.confirm-value {
  font-size: 13px;
  color: var(--color-text-1);
  word-break: break-all;
}

.confirm-value.mono {
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
}

.confirm-params-title {
  font-size: 13px;
  font-weight: 600;
  margin-bottom: 8px;
}

.confirm-empty {
  font-size: 13px;
  color: var(--color-text-3);
}

.confirm-param-list {
  display: flex;
  flex-direction: column;
  gap: 6px;
  max-height: 220px;
  overflow-y: auto;
}

.confirm-param-row {
  display: flex;
  justify-content: space-between;
  gap: 12px;
  padding: 8px 10px;
  border: 1px solid var(--color-border-2);
  background: #fff;
}

.confirm-param-name {
  font-size: 12px;
  color: var(--color-text-2);
  flex-shrink: 0;
}

.confirm-param-value {
  font-size: 12px;
  color: var(--color-text-1);
  text-align: right;
  word-break: break-all;
}

.confirm-param-value.muted {
  color: var(--color-text-3);
}

.required-mark {
  color: rgb(var(--danger-6));
}

@media (max-width: 1100px) {
  .run-metrics {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }

  .run-workbench {
    grid-template-columns: 1fr;
  }

  .run-aside {
    position: static;
  }
}
</style>
