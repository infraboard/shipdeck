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
            <a-tag :color="isEditMode ? 'orangered' : 'green'" size="medium">
              {{ isEditMode ? '编辑' : '新建' }}
            </a-tag>
          </div>
          <p class="detail-hero-desc">
            配置 Cron、触发目标与重叠/漏跑策略；任务与事件历史由系统「数据保留」统一清理
          </p>
        </div>
        <div class="detail-hero-actions">
          <a-button @click="goBack">取消</a-button>
          <PermAction code="flow.crontab:manage">
            <template #default="{ disabled }">
              <a-button type="primary" :disabled="disabled" :loading="submitting" @click="handleSubmit">
                {{ isEditMode ? '保存修改' : '创建' }}
              </a-button>
            </template>
          </PermAction>
        </div>
      </section>

      <div class="detail-body">
        <div class="form-card page-panel">
          <a-form :model="form" layout="vertical" class="schedule-form">
            <a-divider orientation="left">基本信息</a-divider>
            <a-row :gutter="16">
              <a-col :span="12">
                <a-form-item label="名称" field="name" required>
                  <a-input v-model="form.name" placeholder="例如：nightly-build" allow-clear />
                </a-form-item>
              </a-col>
              <a-col :span="12">
                <a-form-item label="启用">
                  <a-switch v-model="form.enabled" />
                </a-form-item>
              </a-col>
            </a-row>
            <a-form-item label="描述">
              <a-textarea v-model="form.description" :auto-size="{ minRows: 2, maxRows: 4 }" allow-clear />
            </a-form-item>
            <a-row :gutter="16">
              <a-col :span="12">
                <a-form-item label="Cron 表达式" field="cron_expr" required>
                  <a-input v-model="form.cron_expr" placeholder="0 */5 * * * 或 @every 5m" allow-clear />
                </a-form-item>
              </a-col>
              <a-col :span="12">
                <a-form-item label="时区">
                  <a-input v-model="form.timezone" placeholder="Asia/Shanghai" allow-clear />
                </a-form-item>
              </a-col>
            </a-row>

            <a-divider orientation="left">触发目标</a-divider>
            <a-form-item label="目标类型" required>
              <a-radio-group v-model="form.target_type" type="button">
                <a-radio
                  v-for="opt in TARGET_TYPE_OPTIONS"
                  :key="opt.value"
                  :value="opt.value"
                >
                  {{ opt.label }}
                </a-radio>
              </a-radio-group>
            </a-form-item>

            <template v-if="form.target_type === 'job'">
              <a-form-item label="目标 Job" required>
                <a-select
                  v-model="form.target.job_id"
                  placeholder="选择 Job"
                  allow-search
                  :loading="jobLoading"
                  @change="onJobChange"
                >
                  <a-option v-for="j in jobOptions" :key="j.id" :value="j.id">
                    {{ formatJobOption(j) }}
                  </a-option>
                </a-select>
              </a-form-item>
              <a-form-item
                v-if="selectedJobInputParams.length"
                label="Job 入参覆盖"
                class="is-full"
                extra="仅填需覆盖的项；留空沿用 Job 默认值（含 Secret 引用）。资源同步常用：environment、facility_ref、instance_ids、dry_run"
              >
                <div class="input-params-grid">
                  <div
                    v-for="p in selectedJobInputParams"
                    :key="p.name"
                    class="input-param-row"
                  >
                    <label class="input-param-label">
                      {{ p.name_desc || p.name }}
                      <span v-if="p.required" class="is-required">*</span>
                    </label>
                    <a-input
                      v-if="p.value_type !== 'boolean'"
                      :model-value="form.target.input_params?.[p.name] ?? ''"
                      :placeholder="p.example || p.value || p.value_desc || p.name"
                      allow-clear
                      @update:model-value="(v) => setInputParam(p.name, v)"
                    />
                    <a-select
                      v-else
                      :model-value="form.target.input_params?.[p.name]"
                      allow-clear
                      placeholder="沿用默认"
                      @update:model-value="(v) => setInputParam(p.name, v)"
                    >
                      <a-option value="true">true</a-option>
                      <a-option value="false">false</a-option>
                    </a-select>
                    <div v-if="p.value_desc" class="input-param-hint">{{ p.value_desc }}</div>
                  </div>
                </div>
              </a-form-item>
            </template>
            <template v-else-if="form.target_type === 'trigger_policy'">
              <a-form-item label="触发策略" required>
                <a-select
                  v-model="form.target.policy_id"
                  placeholder="选择 Webhook 触发策略"
                  allow-search
                  :loading="policyLoading"
                  @change="onPolicyChange"
                >
                  <a-option v-for="p in policyOptions" :key="p.id" :value="p.id">
                    {{ formatPolicyOption(p) }}
                  </a-option>
                </a-select>
              </a-form-item>
              <a-form-item
                v-if="policyServiceOptions.length"
                label="服务"
                :required="policyServiceOptions.length > 1"
                help="策略绑定多个服务时须指定；单个服务可自动填充"
              >
                <a-select
                  v-model="form.target.service_id"
                  :placeholder="policyServiceOptions.length > 1 ? '选择服务' : '默认使用该服务'"
                  allow-search
                  allow-clear
                  :loading="policyServiceLoading"
                >
                  <a-option v-for="svc in policyServiceOptions" :key="svc.id" :value="svc.id">
                    {{ svc.display_name || svc.name }} ({{ svc.path || '/' }})
                  </a-option>
                </a-select>
              </a-form-item>
            </template>
            <template v-else>
              <a-form-item label="流水线模板 ID" required>
                <a-input v-model="form.target.template_id" placeholder="template uuid" allow-clear />
              </a-form-item>
            </template>

            <a-form-item
              :label="form.target_type === 'job' ? 'Agent 环境 (env_name)' : 'Agent 环境 (可选)'"
              :required="form.target_type === 'job'"
            >
              <AgentEnvField v-model="form.target.env_name" />
            </a-form-item>

            <a-divider orientation="left">调度策略</a-divider>
            <a-row :gutter="16">
              <a-col :span="12">
                <a-form-item label="重叠策略">
                  <a-select v-model="form.overlap_policy">
                    <a-option
                      v-for="opt in OVERLAP_POLICY_OPTIONS"
                      :key="opt.value"
                      :value="opt.value"
                    >
                      {{ opt.label }}
                    </a-option>
                  </a-select>
                  <template #extra>
                    {{ OVERLAP_POLICY_OPTIONS.find((o) => o.value === form.overlap_policy)?.hint }}
                  </template>
                </a-form-item>
              </a-col>
              <a-col :span="12">
                <a-form-item label="漏跑策略">
                  <a-select v-model="form.misfire_policy">
                    <a-option
                      v-for="opt in MISFIRE_POLICY_OPTIONS"
                      :key="opt.value"
                      :value="opt.value"
                    >
                      {{ opt.label }}
                    </a-option>
                  </a-select>
                  <template #extra>
                    {{ MISFIRE_POLICY_OPTIONS.find((o) => o.value === form.misfire_policy)?.hint }}
                  </template>
                </a-form-item>
              </a-col>
            </a-row>
            <a-form-item v-if="form.misfire_policy === 'fire_all'" label="补跑上限 (max_catch_up)">
              <a-input-number v-model="form.max_catch_up" :min="1" :max="100" style="width: 200px" />
            </a-form-item>
          </a-form>
        </div>
      </div>
    </a-spin>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, watch } from 'vue'
import { useRoute } from 'vue-router'
import { Message } from '@arco-design/web-vue'
import { IconLeft } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import AgentEnvField from '@/components/AgentEnvField.vue'
import PermAction from '@/components/PermAction.vue'
import { useFootprintBack } from '@/composables/useFootprintBack'
import {
  MISFIRE_POLICY_OPTIONS,
  OVERLAP_POLICY_OPTIONS,
  TARGET_TYPE_OPTIONS,
  buildSchedulePayload,
  defaultScheduleForm,
  ensureCrontabCatalog,
  hydrateScheduleForm,
} from '@/utils/crontab'
import { jobPurposeLabel } from '@/utils/job'
import token from '@/stores/token'

const route = useRoute()
const { goBack } = useFootprintBack({ name: 'CronScheduleList' })
const loading = ref(false)
const submitting = ref(false)
const jobLoading = ref(false)
const policyLoading = ref(false)
const policyServiceLoading = ref(false)
const jobOptions = ref([])
const policyOptions = ref([])
const policyServiceOptions = ref([])
const form = ref(defaultScheduleForm())
const selectedJobDetail = ref(null)

const isEditMode = computed(() => !!route.params.id && route.name === 'CronScheduleEdit')
const pageTitle = computed(() => (isEditMode.value ? form.value.name || '编辑定时任务' : '新建定时任务'))

/** 资源同步等场景优先展示的入参；其余折叠为「高级」时可后续扩展 */
const SYNC_PARAM_PRIORITY = [
  'environment',
  'facility_ref',
  'instance_ids',
  'region',
  'sync_records',
  'dry_run',
  'debug',
]

const selectedJobInputParams = computed(() => {
  const params = selectedJobDetail.value?.input_params || []
  const list = params.filter((p) => p && p.name && !p.is_hidden)
  const rank = (name) => {
    const i = SYNC_PARAM_PRIORITY.indexOf(name)
    return i >= 0 ? i : 100
  }
  return [...list].sort((a, b) => rank(a.name) - rank(b.name) || (a.number || 0) - (b.number || 0))
})

const formatJobOption = (j) => {
  const name = j?.display_name || j?.name || j?.id || '-'
  if (!j?.purpose || j.purpose === 'general') return name
  return `${name} · ${jobPurposeLabel(j.purpose)}`
}

const formatPolicyOption = (p) => {
  const name = p?.name || p?.id || '-'
  const n = (p?.service_ids || []).length
  const svc = n ? ` · ${n} 服务` : ''
  const provider = p?.event_provider ? ` · ${p.event_provider}` : ''
  return `${name}${svc}${provider}`
}

const selectedPolicy = computed(() =>
  policyOptions.value.find((p) => p.id === form.value.target.policy_id),
)

const setInputParam = (name, value) => {
  if (!form.value.target.input_params) form.value.target.input_params = {}
  const v = value == null ? '' : String(value)
  if (!v) {
    delete form.value.target.input_params[name]
  } else {
    form.value.target.input_params[name] = v
  }
}

const loadJobs = async () => {
  try {
    jobLoading.value = true
    const resp = await API.flow.JobList({ page_size: 200, page_number: 1 })
    const items = resp?.items || []
    jobOptions.value = [...items].sort((a, b) => {
      const score = (p) => (p === 'cron' ? 0 : p === 'general' || !p ? 1 : 2)
      return score(a.purpose) - score(b.purpose)
    })
  } finally {
    jobLoading.value = false
  }
}

const loadSelectedJobDetail = async (id) => {
  if (!id) {
    selectedJobDetail.value = null
    return
  }
  const cached = jobOptions.value.find((j) => j.id === id)
  if (cached?.input_params?.length) {
    selectedJobDetail.value = cached
    return
  }
  try {
    selectedJobDetail.value = await API.flow.JobDetail(id)
  } catch {
    selectedJobDetail.value = cached || null
  }
}

const onJobChange = async (id) => {
  const j = jobOptions.value.find((item) => item.id === id)
  if (j) {
    form.value.target.job_name = j.name
    // 系统空间公开 Job（如 resource_sync）须带 namespace，否则定时执行按当前空间查不到
    form.value.target.namespace = j.namespace || ''
    if (j.labels?.purpose === 'resource_sync' || (j.namespace === 'system' && /_sync$/.test(j.name || ''))) {
      form.value.labels = {
        ...(form.value.labels || {}),
        purpose: 'resource_sync',
        plugin: j.labels?.plugin || j.name || '',
      }
      form.value.is_public = true
    }
  }
  await loadSelectedJobDetail(id)
}

const loadPolicyServices = async (policy) => {
  const refs = policy?.services || []
  if (refs.length) {
    policyServiceOptions.value = refs
    const ids = policy?.service_ids || []
    if (ids.length === 1 && !form.value.target.service_id) {
      form.value.target.service_id = ids[0]
    }
    return
  }
  const ids = policy?.service_ids || []
  if (!ids.length) {
    policyServiceOptions.value = []
    return
  }
  try {
    policyServiceLoading.value = true
    const detail = await API.flow.TriggerPolicyDetail(policy.id, { with_services: true })
    policyServiceOptions.value = detail?.services || []
    if (ids.length === 1 && !form.value.target.service_id) {
      form.value.target.service_id = ids[0]
    }
  } catch {
    policyServiceOptions.value = []
  } finally {
    policyServiceLoading.value = false
  }
}

const onPolicyChange = async (policyId) => {
  form.value.target.service_id = ''
  const p = policyOptions.value.find((item) => item.id === policyId)
  await loadPolicyServices(p)
}

const loadPolicies = async () => {
  try {
    policyLoading.value = true
    const resp = await API.flow.TriggerPolicyList({
      page_size: 200,
      page_number: 1,
      enabled: true,
      with_services: true,
    })
    policyOptions.value = resp?.items || []
  } catch {
    policyOptions.value = []
  } finally {
    policyLoading.value = false
  }
}

const loadDetail = async () => {
  if (!isEditMode.value) return
  try {
    loading.value = true
    const detail = await API.flow.ScheduleDetail(route.params.id)
    form.value = hydrateScheduleForm(detail)
  } catch {
    Message.error('加载失败')
  } finally {
    loading.value = false
  }
}

const handleSubmit = async () => {
  if (!form.value.name?.trim()) {
    Message.error('请填写名称')
    return
  }
  if (!form.value.cron_expr?.trim()) {
    Message.error('请填写 Cron 表达式')
    return
  }
  if (form.value.target_type === 'job' && !form.value.target.job_id && !form.value.target.job_name) {
    Message.error('请选择目标 Job')
    return
  }
  if (form.value.target_type === 'pipeline_template' && !form.value.target.template_id?.trim()) {
    Message.error('请填写流水线模板 ID')
    return
  }
  if (form.value.target_type === 'trigger_policy' && !form.value.target.policy_id?.trim()) {
    Message.error('请填写触发策略 ID')
    return
  }
  if (
    form.value.target_type === 'trigger_policy' &&
    (selectedPolicy.value?.service_ids || []).length > 1 &&
    !form.value.target.service_id?.trim()
  ) {
    Message.error('请选择要触发的服务')
    return
  }
  if (form.value.target_type === 'job' && !form.value.target.env_name?.trim()) {
    Message.error('请选择 Agent 环境')
    return
  }
  try {
    submitting.value = true
    const payload = buildSchedulePayload(form.value, {
      job: selectedJobDetail.value || jobOptions.value.find((j) => j.id === form.value.target.job_id),
      agentNamespace: token.value?.namespace_name || 'default',
    })
    if (isEditMode.value) {
      await API.flow.UpdateSchedule(route.params.id, payload)
      Message.success('已保存')
    } else {
      await API.flow.CreateSchedule(payload)
      Message.success('已创建')
    }
    goBack()
  } catch (e) {
    Message.error(e?.message || '保存失败')
  } finally {
    submitting.value = false
  }
}

watch(
  () => form.value.target.job_id,
  (id) => {
    if (id) loadSelectedJobDetail(id)
  },
)

onMounted(async () => {
  await ensureCrontabCatalog()
  await Promise.all([loadJobs(), loadPolicies(), loadDetail()])
  if (form.value.target.job_id) await loadSelectedJobDetail(form.value.target.job_id)
  if (form.value.target_type === 'trigger_policy' && form.value.target.policy_id) {
    const p = policyOptions.value.find((item) => item.id === form.value.target.policy_id)
    await loadPolicyServices(p)
  }
})
</script>

<style scoped>
.form-spin {
  display: block;
  width: 100%;
}

.input-params-grid {
  display: flex;
  flex-direction: column;
  gap: 12px;
  width: 100%;
}

.input-param-row {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.input-param-label {
  font-size: 13px;
  color: var(--color-text-2);
}

.input-param-label .is-required {
  color: rgb(var(--red-6));
  margin-left: 2px;
}

.input-param-hint {
  font-size: 12px;
  color: var(--color-text-3);
  line-height: 1.4;
}
</style>
