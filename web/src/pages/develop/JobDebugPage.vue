<template>
  <div class="detail-hero-page page-container">
    <a-spin :loading="loading" class="form-spin">
      <template v-if="job">
        <section class="detail-hero">
          <a-button type="text" class="detail-hero-back" @click="goBack">
            <template #icon><icon-left /></template>
          </a-button>
          <div class="detail-hero-main">
            <div class="detail-hero-title-row">
              <h1 class="detail-hero-title">调试运行</h1>
              <a-tag color="orangered" size="medium">Debug</a-tag>
              <a-tag color="arcoblue" size="medium">
                {{ runnerTypeLabel(job.runner_type) }}
              </a-tag>
            </div>
            <p class="detail-hero-desc">
              基于插件「{{ job.display_name || job.name }}」发起独立任务，提交后跳转任务详情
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
              <a-form-item label="目标插件">
                <div class="job-meta">
                  <code>{{ job.name }}</code>
                  <span v-if="job.display_name" class="muted">{{ job.display_name }}</span>
                </div>
              </a-form-item>

              <a-alert
                v-if="isImageBuildJob"
                type="info"
                show-icon
                class="build-cache-tip"
              >
                保持 <code>mount_build_cache=true</code> 以复用 Agent
                <code>cache/buildkit</code>。业务 Dockerfile 需
                <code>RUN --mount=type=cache</code>（Go/Maven/pip）；跨 Agent 可填
                <code>cache_ref</code>。
              </a-alert>

              <a-form-item
                label="Agent 环境 (env_name)"
                required
                extra="调度时按 agent_lable.env_name 匹配在线 Agent"
              >
                <AgentEnvField v-model="envName" layout="inline" />
              </a-form-item>

              <a-form-item label="Runtime Token">
                <div class="runtime-token-box">
                  <a-checkbox v-model="issueRuntimeToken">
                    调试前签发短时 Runtime Token（写入入参 DEVOPS_RUNTIME_TOKEN，TTL 30 分钟）
                  </a-checkbox>
                  <p class="param-desc">
                    临时调用开放 API 请用 Runtime Token；长期脚本请用「API Key 同步的交付密钥」+
                    AccessPolicy 白名单注入（统一 SecretRef），勿把长期 Key 写进 Agent 环境变量。
                  </p>
                  <a-select
                    v-if="issueRuntimeToken"
                    v-model="runtimeSaId"
                    placeholder="选择 Service Account"
                    allow-search
                    :loading="saLoading"
                    style="width: 320px; margin-top: 8px"
                    @popup-visible-change="(v) => v && loadServiceAccounts()"
                  >
                    <a-option
                      v-for="sa in saOptions"
                      :key="sa.id"
                      :value="sa.id"
                      :label="sa.label"
                    >
                      {{ sa.label }}
                    </a-option>
                  </a-select>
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
                    :resource-id="String(job?.id || route.params.id || '')"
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
              <div v-else class="muted">该插件无入参定义</div>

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
                    :resource-id="String(job?.id || route.params.id || '')"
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
                    :resource-id="String(job?.id || route.params.id || '')"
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
      <a-empty v-else-if="!loading" description="插件不存在或已删除" />
    </a-spin>
  </div>
</template>

<script setup>
import { computed, onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Message } from '@arco-design/web-vue'
import { IconLeft } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import AgentEnvField from '@/components/AgentEnvField.vue'
import SecretRefPicker from '@/components/SecretRefPicker.vue'
import { useFootprintBack } from '@/composables/useFootprintBack'
import { buildAgentEnvOptions, fetchAgentList } from '@/utils/agentEnv'
import { buildRunTaskPayload } from '@/utils/jobRunTask'
import { STORAGE_PRIORITY_OPTIONS } from '@/utils/storagegrade'
import token from '@/stores/token'

const route = useRoute()
const router = useRouter()
const { goBack } = useFootprintBack({ name: 'JobList' })

const loading = ref(false)
const submitting = ref(false)
const secretLoading = ref(false)
const job = ref(null)
const jobCode = computed(() => String(job.value?.name || '').trim())
const isImageBuildJob = computed(() => {
  const name = jobCode.value.toLowerCase()
  return name === 'image_build' || name.endsWith('/image_build')
})
const envName = ref('')
const issueRuntimeToken = ref(false)
const runtimeSaId = ref(undefined)
const saLoading = ref(false)
const saOptions = ref([])
const nsIdCache = ref('')
const description = ref('')
const timeoutSecond = ref(3600)
const storagePriority = ref(1)
const secretOptions = ref([])
const inputValues = reactive({})
const runnerValues = reactive({})
const showAdvanced = ref(false)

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

const hydrateFromJob = (detail) => {
  job.value = detail
  description.value = `debug: ${detail.display_name || detail.name}`
  Object.keys(inputValues).forEach((key) => delete inputValues[key])
  Object.keys(runnerValues).forEach((key) => delete runnerValues[key])
  ;(detail.input_params || []).forEach((item) => {
    if (!item?.name) return
    inputValues[item.name] = item.value != null ? String(item.value) : ''
  })
  ;(detail.runner_spec || []).forEach((item) => {
    if (!item?.name) return
    runnerValues[item.name] = item.value != null ? String(item.value) : ''
  })
}

const initDefaultEnv = async () => {
  if (envName.value) return
  try {
    const items = await fetchAgentList()
    const options = buildAgentEnvOptions(items)
    const firstOnline = options.find((item) => !item.disabled)
    if (firstOnline) envName.value = firstOnline.value
  } catch {
    /* ignore */
  }
}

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

const loadJob = async () => {
  try {
    loading.value = true
    const detail = await API.flow.JobDetail(route.params.id)
    hydrateFromJob(detail)
    if (needsSecretPicker.value) {
      await loadSecrets()
    }
  } catch {
    job.value = null
  } finally {
    loading.value = false
  }
}

const loadServiceAccounts = async () => {
  if (saOptions.value.length) return
  saLoading.value = true
  try {
    const code = job.value?.namespace || token.value?.namespace_name || ''
    if (!nsIdCache.value) {
      const list = await API.mcenter.MyNamespaceList()
      const items = list?.items || list || []
      const hit = (Array.isArray(items) ? items : []).find((n) => n.code === code || n.name === code)
      nsIdCache.value = hit?.id ? String(hit.id) : ''
    }
    if (!nsIdCache.value) {
      saOptions.value = []
      return
    }
    const resp = await API.mcenter.ServiceAccountList(nsIdCache.value, {
      page_size: 100,
      page_number: 1,
    })
    saOptions.value = (resp?.items || [])
      .filter((sa) => sa.enabled !== false)
      .map((sa) => ({
        id: Number(sa.id),
        label: sa.display_name || sa.user_name || String(sa.id),
      }))
    if (!runtimeSaId.value && saOptions.value.length === 1) {
      runtimeSaId.value = saOptions.value[0].id
    }
  } catch {
    saOptions.value = []
  } finally {
    saLoading.value = false
  }
}

const issueRuntimeTokenForRun = async () => {
  if (!issueRuntimeToken.value) return ''
  if (!runtimeSaId.value || !nsIdCache.value) {
    await loadServiceAccounts()
  }
  if (!runtimeSaId.value || !nsIdCache.value) {
    throw new Error('请选择 Service Account 以签发 Runtime Token')
  }
  // 最小只读起步：交给后端校验 scopes ⊆ SA；空 scopes 不允许，取 scope_options 中全部 open 只读
  const opts = await API.mcenter.ServiceAccountAPIKeyScopeOptions(
    nsIdCache.value,
    runtimeSaId.value,
  )
  const scopes = (opts?.items || [])
    .filter((it) => it.has_open_api && (it.access_mode === 'read' || it.action === 'read'))
    .map((it) => it.code)
  const fallback = (opts?.presets || []).find((p) => /read|只读/i.test(`${p.key}${p.label}`))
  const useScopes = scopes.length
    ? scopes.slice(0, 20)
    : fallback?.scopes || (opts?.items || []).filter((i) => i.has_open_api).slice(0, 8).map((i) => i.code)
  if (!useScopes.length) {
    throw new Error('该 Service Account 无可用于开放 API 的 scopes')
  }
  const resp = await API.mcenter.IssueServiceAccountRuntimeToken(
    nsIdCache.value,
    runtimeSaId.value,
    { scopes: useScopes, ttl_second: 1800 },
  )
  const tokenPlain = resp?.access_token || ''
  if (!tokenPlain) throw new Error('Runtime Token 签发失败')
  return tokenPlain
}

const handleRun = async () => {
  if (!job.value) return
  if (!envName.value) {
    Message.error('请选择 Agent 环境')
    return
  }
  if (issueRuntimeToken.value && !runtimeSaId.value) {
    Message.error('请选择 Service Account')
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
    const runInputs = { ...inputValues }
    if (issueRuntimeToken.value) {
      const rt = await issueRuntimeTokenForRun()
      runInputs.DEVOPS_RUNTIME_TOKEN = rt
      Message.info('已签发 Runtime Token 并写入入参 DEVOPS_RUNTIME_TOKEN')
    }
    const payload = buildRunTaskPayload({
      job: job.value,
      inputValues: runInputs,
      runnerValues,
      envName: envName.value,
      description: description.value,
      timeoutSecond: timeoutSecond.value,
      storagePriority: storagePriority.value,
    })
    if (issueRuntimeToken.value && runInputs.DEVOPS_RUNTIME_TOKEN) {
      payload.input_params = {
        ...(payload.input_params || {}),
        DEVOPS_RUNTIME_TOKEN: runInputs.DEVOPS_RUNTIME_TOKEN,
      }
    }
    const task = await API.flow.RunTask(payload)
    Message.success('任务已提交')
    router.replace({ name: 'TaskDetail', params: { id: task.id } })
  } catch (e) {
    Message.error(e?.message || '提交失败')
  } finally {
    submitting.value = false
  }
}

onMounted(async () => {
  await Promise.all([loadJob(), initDefaultEnv()])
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

.build-cache-tip {
  margin-bottom: 16px;
  font-size: 13px;
  line-height: 1.5;
}

.build-cache-tip code {
  font-size: 12px;
}

.muted,
.param-desc {
  color: var(--color-text-3);
  font-size: 12px;
}

.runtime-token-box {
  width: 100%;
}

.runtime-token-box .param-desc {
  margin: 6px 0 0;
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

/* 灰底行内控件用白底，避免与行背景糊成一片 */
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
