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
              extra="调度时按 agent_lable.env_name 匹配在线 Agent；触发策略/模板可留空沿用策略或步骤配置"
            >
              <div class="env-field-row">
                <a-select
                  v-model="form.target.env_name"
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
                <a-button :loading="agentLoading" title="刷新 Agent 环境列表" @click="refreshAgents">
                  <template #icon><icon-refresh /></template>
                </a-button>
              </div>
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
import { ref, computed, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { Message } from '@arco-design/web-vue'
import { IconLeft, IconRefresh } from '@arco-design/web-vue/es/icon'
import API from '@/api'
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

const route = useRoute()
const { goBack } = useFootprintBack({ name: 'CronScheduleList' })
const loading = ref(false)
const submitting = ref(false)
const jobLoading = ref(false)
const agentLoading = ref(false)
const policyLoading = ref(false)
const policyServiceLoading = ref(false)
const jobOptions = ref([])
const agentOptions = ref([])
const policyOptions = ref([])
const policyServiceOptions = ref([])
const form = ref(defaultScheduleForm())

const isEditMode = computed(() => !!route.params.id && route.name === 'CronScheduleEdit')
const pageTitle = computed(() => (isEditMode.value ? form.value.name || '编辑定时任务' : '新建定时任务'))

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

const onJobChange = (id) => {
  const j = jobOptions.value.find((item) => item.id === id)
  if (j) form.value.target.job_name = j.name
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
    // fallback：策略未带 services 时再拉一次带摘要的详情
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

const loadAgents = async ({ preserveSelection = false } = {}) => {
  try {
    agentLoading.value = true
    const prev = String(form.value.target.env_name || '').trim()
    const resp = await API.flow.AgentList({ page_size: 100, page_number: 1 })
    const items = resp?.items || []
    const options = []
    const seen = new Set()
    items.forEach((agent) => {
      const env = String(agent?.label?.env || agent?.label?.env_name || '').trim()
      if (!env || seen.has(env)) return
      seen.add(env)
      const online = String(agent.status || '').toUpperCase() === 'ONLINE'
      options.push({
        value: env,
        label: `${env}${agent.name ? ` · ${agent.name}` : ''}${online ? '' : '（离线）'}`,
        disabled: !online,
      })
    })
    agentOptions.value = options
    const keep = preserveSelection
      ? options.find((item) => item.value === prev && !item.disabled)
      : options.find((item) => item.value === prev)
    const firstOnline = options.find((item) => !item.disabled)
    if (!form.value.target.env_name) {
      form.value.target.env_name = keep?.value || firstOnline?.value || ''
    } else if (preserveSelection && keep) {
      form.value.target.env_name = keep.value
    }
  } finally {
    agentLoading.value = false
  }
}

const refreshAgents = () => loadAgents({ preserveSelection: true })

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
    const payload = buildSchedulePayload(form.value)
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

onMounted(async () => {
  await ensureCrontabCatalog()
  await Promise.all([loadJobs(), loadAgents(), loadPolicies(), loadDetail()])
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
.env-field-row {
  display: flex;
  gap: 8px;
  width: 100%;
}
.env-select {
  flex: 1;
}
</style>
