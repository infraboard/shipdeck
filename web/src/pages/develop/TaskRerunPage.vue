<template>
  <div class="detail-hero-page page-container">
    <a-spin :loading="loading" class="form-spin">
      <template v-if="job && sourceTask">
        <section class="detail-hero">
          <a-button type="text" class="detail-hero-back" @click="goBack">
            <template #icon><icon-left /></template>
          </a-button>
          <div class="detail-hero-main">
            <div class="detail-hero-title-row">
              <h1 class="detail-hero-title">重新运行</h1>
              <a-tag color="orangered" size="medium">Rerun</a-tag>
              <a-tag color="arcoblue" size="medium">
                {{ runnerTypeLabel(job.runner_type) }}
              </a-tag>
            </div>
            <p class="detail-hero-desc">
              基于历史任务预填参数，提交后创建新的独立任务（不修改原任务）
            </p>
          </div>
          <div class="detail-hero-actions">
            <a-button @click="goBack">取消</a-button>
            <a-button type="primary" :loading="submitting" @click="handleRun">
              开始运行
            </a-button>
          </div>
        </section>

        <div class="detail-body">
          <div class="form-card page-panel">
            <a-form layout="vertical" class="debug-form">
              <a-form-item label="来源任务">
                <div class="job-meta">
                  <code>{{ sourceTask.id }}</code>
                  <span class="muted">{{ sourceTask.status || '-' }}</span>
                </div>
              </a-form-item>

              <a-form-item label="目标 Job">
                <div class="job-meta">
                  <code>{{ job.name }}</code>
                  <span v-if="job.display_name" class="muted">{{ job.display_name }}</span>
                </div>
              </a-form-item>

              <a-form-item
                label="Agent 环境 (env_name)"
                required
                extra="调度时按 agent_lable.env_name 匹配在线 Agent"
              >
                <div class="env-field-row">
                  <a-select
                    v-model="envName"
                    placeholder="选择 Agent 标签环境"
                    allow-search
                    :loading="agentLoading"
                    class="env-select"
                  >
                    <a-option
                      v-for="item in agentOptions"
                      :key="item.value"
                      :value="item.value"
                      :disabled="item.disabled"
                    >
                      {{ item.label }}
                    </a-option>
                  </a-select>
                  <a-button
                    :loading="agentLoading"
                    title="刷新 Agent 环境列表"
                    @click="refreshAgents"
                  >
                    <template #icon><icon-refresh /></template>
                  </a-button>
                </div>
              </a-form-item>

              <a-form-item label="任务描述">
                <a-input
                  v-model="description"
                  placeholder="可选，默认自动生成"
                  allow-clear
                />
              </a-form-item>

              <a-form-item label="超时时间（秒）">
                <a-input-number v-model="timeoutSecond" :min="60" :max="86400" style="width: 200px" />
              </a-form-item>

              <a-form-item
                label="存储等级"
                extra="决定本任务历史在全局数据保留策略下的清理优先级"
              >
                <a-select v-model="storagePriority" style="width: 240px">
                  <a-option
                    v-for="opt in STORAGE_PRIORITY_OPTIONS"
                    :key="opt.value"
                    :value="opt.value"
                  >
                    {{ opt.label }} — {{ opt.hint }}
                  </a-option>
                </a-select>
              </a-form-item>

              <a-divider orientation="left">运行入参</a-divider>
              <div v-if="inputFields.length" class="param-stack">
                <div v-for="item in inputFields" :key="item.name" class="param-row">
                  <div class="param-meta">
                    <span class="param-name">
                      {{ item.name }}
                      <span v-if="item.required" class="required-mark">*</span>
                    </span>
                    <span class="param-desc">{{ item.name_desc || '' }}</span>
                  </div>
                  <SecretRefPicker
                    v-if="item.value_type === 'secret'"
                    v-model="inputValues[item.name]"
                    :secrets="secretOptions"
                    :loading="secretLoading"
                    expected-domain="delivery"
                    resource-kind="job"
                    :resource-id="String(job?.id || '')"
                    :resource-name="jobCode"
                  />
                  <a-select
                    v-else-if="item.value_type === 'boolean'"
                    v-model="inputValues[item.name]"
                    :placeholder="item.example || `请选择 ${item.name}`"
                    allow-clear
                  >
                    <a-option value="true">true</a-option>
                    <a-option value="false">false</a-option>
                  </a-select>
                  <a-input
                    v-else
                    v-model="inputValues[item.name]"
                    :placeholder="item.example || `请输入 ${item.name}`"
                    allow-clear
                  />
                </div>
              </div>
              <div v-else class="muted">该 Job 无入参定义</div>

              <a-divider orientation="left">执行器参数</a-divider>
              <div class="param-stack">
                <div v-for="item in visibleRunnerFields" :key="item.name" class="param-row">
                  <div class="param-meta">
                    <span class="param-name">
                      {{ item.name }}
                      <span v-if="item.required" class="required-mark">*</span>
                    </span>
                    <span class="param-desc">{{ item.name_desc || item.value_desc || '' }}</span>
                  </div>
                  <SecretRefPicker
                    v-if="item.value_type === 'secret'"
                    v-model="runnerValues[item.name]"
                    :secrets="secretOptions"
                    :loading="secretLoading"
                    expected-domain="delivery"
                    resource-kind="job"
                    :resource-id="String(job?.id || '')"
                    :resource-name="jobCode"
                  />
                  <a-select
                    v-else-if="item.value_type === 'boolean'"
                    v-model="runnerValues[item.name]"
                    :placeholder="item.example || `请选择 ${item.name}`"
                    allow-clear
                  >
                    <a-option value="true">true</a-option>
                    <a-option value="false">false</a-option>
                  </a-select>
                  <a-input
                    v-else
                    v-model="runnerValues[item.name]"
                    :placeholder="item.example || `请输入 ${item.name}`"
                    allow-clear
                  />
                </div>
              </div>
              <a-button
                v-if="hiddenRunnerFields.length"
                type="text"
                size="mini"
                class="advanced-toggle"
                @click="showAdvanced = !showAdvanced"
              >
                {{ showAdvanced ? '收起高级参数' : `显示高级参数（${hiddenRunnerFields.length}）` }}
              </a-button>
              <div v-if="showAdvanced" class="param-stack advanced">
                <div v-for="item in hiddenRunnerFields" :key="item.name" class="param-row">
                  <div class="param-meta">
                    <span class="param-name">{{ item.name }}</span>
                    <span class="param-desc">{{ item.name_desc || item.value_desc || '' }}</span>
                  </div>
                  <SecretRefPicker
                    v-if="item.value_type === 'secret'"
                    v-model="runnerValues[item.name]"
                    :secrets="secretOptions"
                    :loading="secretLoading"
                    expected-domain="delivery"
                    resource-kind="job"
                    :resource-id="String(job?.id || '')"
                    :resource-name="jobCode"
                  />
                  <a-select
                    v-else-if="item.value_type === 'boolean'"
                    v-model="runnerValues[item.name]"
                    :placeholder="item.example || `请选择 ${item.name}`"
                    allow-clear
                  >
                    <a-option value="true">true</a-option>
                    <a-option value="false">false</a-option>
                  </a-select>
                  <a-input
                    v-else
                    v-model="runnerValues[item.name]"
                    :placeholder="item.example || `请输入 ${item.name}`"
                    allow-clear
                  />
                </div>
              </div>
            </a-form>
          </div>
        </div>
      </template>
      <a-empty v-else-if="!loading" :description="emptyHint" />
    </a-spin>
  </div>
</template>

<script setup>
import { computed, onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Message } from '@arco-design/web-vue'
import { IconLeft, IconRefresh } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import SecretRefPicker from '@/components/SecretRefPicker.vue'
import { useFootprintBack } from '@/composables/useFootprintBack'
import {
  buildRunTaskPayload,
  taskInputParamsSource,
  taskRunnerValuesSource,
} from '@/utils/jobRunTask'
import { STORAGE_PRIORITY_OPTIONS } from '@/utils/storagegrade'

const route = useRoute()
const router = useRouter()
const { goBack } = useFootprintBack({ name: 'TaskList' })

const loading = ref(false)
const submitting = ref(false)
const agentLoading = ref(false)
const secretLoading = ref(false)
const sourceTask = ref(null)
const job = ref(null)
const jobCode = computed(() => String(job.value?.name || '').trim())
const envName = ref('')
const description = ref('')
const timeoutSecond = ref(3600)
const storagePriority = ref(1)
const agentOptions = ref([])
const secretOptions = ref([])
const inputValues = reactive({})
const runnerValues = reactive({})
const showAdvanced = ref(false)
const loadError = ref('')

const emptyHint = computed(() => loadError.value || '任务不存在或关联 Job 已删除')

const needsSecretPicker = computed(() => {
  const params = [
    ...(job.value?.input_params || []),
    ...(job.value?.runner_spec || []),
  ]
  return params.some((p) => p?.value_type === 'secret')
})

const inputFields = computed(() =>
  (job.value?.input_params || []).filter((item) => item?.name && !item.is_hidden),
)

const visibleRunnerFields = computed(() =>
  (job.value?.runner_spec || []).filter((item) => item?.name && !item.is_hidden),
)

const hiddenRunnerFields = computed(() =>
  (job.value?.runner_spec || []).filter((item) => item?.name && item.is_hidden),
)

const runnerTypeLabel = (type) => {
  if (type === 'k8s_runner') return 'Kubernetes'
  if (type === 'docker_runner') return 'Docker'
  return type || '-'
}

const hydrateForm = (task, detail) => {
  job.value = detail
  sourceTask.value = task

  const prevEnv = String(task.agent_lable?.env_name || task.agent_lable?.env || '').trim()
  envName.value = prevEnv
  description.value = task.description
    ? String(task.description)
    : `rerun: ${detail.display_name || detail.name}`
  timeoutSecond.value = Number(task.timeout_second) > 0 ? Number(task.timeout_second) : 3600
  storagePriority.value = Number(task.storage_priority) || 1

  Object.keys(inputValues).forEach((key) => delete inputValues[key])
  Object.keys(runnerValues).forEach((key) => delete runnerValues[key])

  const fromTask = taskInputParamsSource(task)
  ;(detail.input_params || []).forEach((item) => {
    if (!item?.name) return
    if (Object.prototype.hasOwnProperty.call(fromTask, item.name)) {
      inputValues[item.name] = fromTask[item.name] == null ? '' : String(fromTask[item.name])
    } else {
      inputValues[item.name] = item.value != null ? String(item.value) : ''
    }
  })

  const runnerFromTask = taskRunnerValuesSource(task, detail)
  ;(detail.runner_spec || []).forEach((item) => {
    if (!item?.name) return
    if (Object.prototype.hasOwnProperty.call(runnerFromTask, item.name)) {
      runnerValues[item.name] = runnerFromTask[item.name]
    } else {
      runnerValues[item.name] = item.value != null ? String(item.value) : ''
    }
  })
}

const loadAgents = async ({ preserveSelection = false } = {}) => {
  try {
    agentLoading.value = true
    const prev = String(envName.value || '').trim()
    const resp = await API.flow.AgentList({ page_size: 100, page_number: 1 })
    const items = resp?.items || []
    const options = []
    const seen = new Set()
    const missingEnv = []
    items.forEach((agent) => {
      const env = String(agent?.label?.env || agent?.label?.env_name || '').trim()
      if (!env) {
        if (agent?.name) missingEnv.push(agent.name)
        return
      }
      if (seen.has(env)) return
      seen.add(env)
      const online = String(agent.status || '').toUpperCase() === 'ONLINE'
      options.push({
        value: env,
        label: `${env}${agent.name ? ` · ${agent.name}` : ''}${online ? '' : '（离线）'}`,
        disabled: !online,
      })
    })
    agentOptions.value = options
    const keep = options.find((item) => item.value === prev && !item.disabled)
    if (keep) {
      envName.value = keep.value
    } else if (!preserveSelection || !prev) {
      const firstOnline = options.find((item) => !item.disabled)
      envName.value = firstOnline ? firstOnline.value : prev
    }
    if (!options.length && missingEnv.length) {
      Message.warning(
        `以下 Agent 未配置环境标签(label.env)：${missingEnv.join('、')}。请先编辑 Agent 填写环境，例如 local`,
      )
    }
  } finally {
    agentLoading.value = false
  }
}

const refreshAgents = () => loadAgents({ preserveSelection: true })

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

const resolveJobIdOrName = (task) => {
  const byId = String(task.ref_job_id || task.job_id || task.label?.job_id || task.extras?.job_id || '').trim()
  if (byId) return byId
  return String(task.ref_job_name || '').trim()
}

const loadPage = async () => {
  try {
    loading.value = true
    loadError.value = ''
    sourceTask.value = null
    job.value = null
    const task = await API.flow.TaskDetail(route.params.id)
    const jobKey = resolveJobIdOrName(task)
    if (!jobKey) {
      loadError.value = '该任务未关联 Job，无法重新运行'
      return
    }
    const detail = await API.flow.JobDetail(jobKey)
    hydrateForm(task, detail)
    await loadAgents({ preserveSelection: true })
    if (needsSecretPicker.value) {
      await loadSecrets()
    }
  } catch (err) {
    loadError.value = err?.message || '加载失败'
    sourceTask.value = null
    job.value = null
  } finally {
    loading.value = false
  }
}

const handleRun = async () => {
  if (!job.value || !sourceTask.value) return
  if (!envName.value) {
    Message.error('请选择 Agent 环境')
    return
  }
  const missingInput = (job.value.input_params || []).find(
    (item) => item.required && !String(inputValues[item.name] || '').trim(),
  )
  if (missingInput) {
    Message.error(`请填写入参：${missingInput.name}`)
    return
  }
  const missingRunner = (job.value.runner_spec || []).find(
    (item) => item.required && !String(runnerValues[item.name] || '').trim(),
  )
  if (missingRunner) {
    Message.error(`请填写执行器参数：${missingRunner.name}`)
    return
  }

  try {
    submitting.value = true
    const payload = buildRunTaskPayload({
      job: job.value,
      inputValues,
      runnerValues,
      envName: envName.value,
      description: description.value,
      timeoutSecond: timeoutSecond.value,
      storagePriority: storagePriority.value,
      label: {
        source: 'task_rerun',
        from_task_id: sourceTask.value.id,
      },
    })
    const task = await API.flow.RunTask(payload)
    Message.success('任务已提交')
    router.replace({ name: 'TaskDetail', params: { id: task.id } })
  } finally {
    submitting.value = false
  }
}

onMounted(() => {
  loadPage()
})
</script>

<style scoped>
.form-spin {
  display: block;
  width: 100%;
  min-height: 320px;
}

.debug-form :deep(.arco-form-item-label) {
  font-weight: 500;
}

.job-meta {
  display: flex;
  align-items: center;
  gap: 10px;
}

.muted,
.param-desc {
  color: var(--color-text-3);
  font-size: 12px;
}

.env-field-row {
  display: flex;
  align-items: center;
  gap: 8px;
  width: 100%;
}

.env-select {
  flex: 1;
  min-width: 0;
}

.param-stack {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.param-stack.advanced {
  margin-top: 10px;
}

.param-row {
  display: grid;
  grid-template-columns: minmax(160px, 1fr) minmax(220px, 1.4fr);
  gap: 12px;
  align-items: start;
  padding: 10px 12px;
  border-radius: 0;
  background: var(--color-fill-1);
  border: 1px solid var(--color-border-2);
}

.param-row :deep(.arco-input-wrapper),
.param-row :deep(.arco-textarea-wrapper),
.param-row :deep(.arco-select-view-single),
.param-row :deep(.arco-select-view-multiple),
.param-row :deep(.arco-input-number),
.param-row :deep(.arco-radio-group-button .arco-radio-button) {
  background-color: #fff;
}

.param-row :deep(.arco-input-wrapper:hover),
.param-row :deep(.arco-input-wrapper.arco-input-focus),
.param-row :deep(.arco-select-view-single:hover),
.param-row :deep(.arco-select-view-single.arco-select-view-focus) {
  background-color: #fff;
}

.param-row > .param-meta {
  padding-top: 6px;
}

.param-meta {
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 0;
}

.param-name {
  font-size: 13px;
  font-weight: 600;
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
}

.required-mark {
  color: rgb(var(--danger-6));
}

.advanced-toggle {
  margin-top: 8px;
  padding: 0 4px;
}

@media (max-width: 768px) {
  .param-row {
    grid-template-columns: 1fr;
  }
}
</style>
