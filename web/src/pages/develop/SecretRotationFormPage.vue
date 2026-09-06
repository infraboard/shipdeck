<template>
  <div class="detail-hero-page page-container">
    <a-spin :loading="loading" class="form-spin">
      <section class="detail-hero">
        <a-button type="text" class="detail-hero-back" @click="goBack">
          <template #icon><icon-left /></template>
        </a-button>
        <div class="detail-hero-main">
          <div class="detail-hero-title-row">
            <h1 class="detail-hero-title">{{ secretName || '配置轮转' }}</h1>
            <a-tag color="orangered" size="medium">轮转配置</a-tag>
            <a-tag
              :color="form.mode === 'automatic' ? 'green' : 'gray'"
              size="medium"
            >
              {{ form.mode === 'automatic' ? '自动' : '手动' }}
            </a-tag>
          </div>
          <p class="detail-hero-desc">
            配置自动轮转绑定的 Job 与定时调度；与密钥值、访问策略分离。
          </p>
        </div>
        <div class="detail-hero-actions">
          <a-button @click="goBack">取消</a-button>
          <PermAction code="flow.secret:manage">
            <template #default="{ disabled }">
              <a-button type="primary" :disabled="disabled" :loading="submitting" @click="handleSubmit">
                保存轮转配置
              </a-button>
            </template>
          </PermAction>
        </div>
      </section>

      <div class="detail-body">
        <div class="form-card page-panel">
          <a-form :model="form" layout="vertical" class="rotation-form">
            <div class="detail-blocks">
              <section class="detail-block">
                <h3 class="detail-block-title">轮转模式</h3>
                <p class="block-lead">手动不调度；自动由绑定的 Schedule 触发轮转 Job。</p>
                <div class="mode-grid">
                  <button
                    v-for="opt in modeCards"
                    :key="opt.value"
                    type="button"
                    class="mode-card"
                    :class="{ 'is-active': form.mode === opt.value }"
                    @click="form.mode = opt.value"
                  >
                    <div class="mode-card-top">
                      <span class="mode-card-title">{{ opt.label }}</span>
                      <span
                        v-if="form.mode === opt.value"
                        class="mode-card-check"
                        aria-hidden="true"
                      />
                    </div>
                    <p class="mode-card-desc">{{ opt.desc }}</p>
                  </button>
                </div>
              </section>

              <section v-if="form.mode === 'manual'" class="detail-block">
                <h3 class="detail-block-title">手动模式说明</h3>
                <div class="info-banner">
                  <div class="info-banner-title">不会自动调度轮转</div>
                  <p class="info-banner-text">
                    密钥值仍可通过编辑或版本回滚更新。若从自动切回手动，将解绑 Schedule 标签并吊销进行中的轮转 Token。
                  </p>
                </div>
              </section>

              <template v-else>
                <section class="detail-block">
                  <h3 class="detail-block-title">绑定资源</h3>
                  <p class="block-lead">
                    Job 须同空间、purpose=secret_rotation、已发布；禁止跨空间公开 Job。
                  </p>
                  <div class="bind-fields">
                    <a-form-item
                      label="轮转 Job"
                      field="job_id"
                      :rules="[{ required: true, message: '请选择轮转 Job' }]"
                    >
                      <a-select
                        v-model="form.job_id"
                        allow-search
                        allow-clear
                        placeholder="选择 purpose=secret_rotation 的 Job"
                        :loading="jobLoading"
                      >
                        <a-option v-for="j in jobOptions" :key="j.id" :value="j.id">
                          {{ formatJobOption(j) }}
                        </a-option>
                      </a-select>
                      <template #extra>
                        <span v-if="!jobLoading && !jobOptions.length" class="hint-warn">
                          当前空间暂无可用轮转 Job，请先创建并发布
                        </span>
                      </template>
                    </a-form-item>

                    <a-form-item
                      label="定时调度"
                      field="schedule_id"
                      tooltip="target 须指向所选 Job；保存后回写 labels"
                      :rules="[{ required: true, message: '请选择定时调度' }]"
                    >
                      <a-select
                        v-model="form.schedule_id"
                        allow-search
                        allow-clear
                        placeholder="选择定时调度"
                        :loading="scheduleLoading"
                      >
                        <a-option v-for="s in scheduleOptions" :key="s.id" :value="s.id">
                          {{ s.name || s.id }}
                          <span class="option-muted">{{ s.cron_expr }}</span>
                        </a-option>
                      </a-select>
                    </a-form-item>

                    <a-form-item
                      label="删除旧凭证"
                      tooltip="要求 Job 在平台回写成功后删除外部旧凭证"
                    >
                      <a-switch
                        v-model="form.delete_old_credential"
                        :disabled="!selectedJobSupportsDeleteOld"
                      />
                      <template #extra>
                        <span class="option-muted">
                          <template v-if="!selectedJobSupportsDeleteOld">
                            当前 Job 未声明支持删旧，开关不可用
                          </template>
                          <template v-else>
                            默认关闭；开启后平台注入 delete_old_credential=true
                          </template>
                        </span>
                      </template>
                    </a-form-item>
                  </div>
                </section>
              </template>

              <section class="detail-block">
                <h3 class="detail-block-title">备注</h3>
                <a-form-item hide-label>
                  <a-input
                    v-model="form.note"
                    allow-clear
                    placeholder="可选，说明轮转用途或联系人"
                  />
                </a-form-item>
              </section>

              <section class="detail-block">
                <h3 class="detail-block-title">运行要求</h3>
                <ul class="hint-list">
                  <li>
                    Agent 须能访问平台 Rotate API（环境变量
                    <code>SECRET_ROTATION_API_BASE</code>，建议绝对 URL）。
                  </li>
                  <li>改为「手动」会解绑 Schedule 标签并吊销进行中的轮转 Token。</li>
                </ul>
              </section>
            </div>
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
import PermAction from '@/components/PermAction.vue'
import { useFootprintBack } from '@/composables/useFootprintBack'
import { useSecretDomain } from '@/composables/useSecretDomain'
import {
  defaultRotationPolicy,
  normalizeRotationPolicy,
} from '@/utils/secret'
import { jobPurposeLabel } from '@/utils/job'

const route = useRoute()
const secretId = computed(() => String(route.params.id || ''))
const { routes } = useSecretDomain()
const { goBack } = useFootprintBack({
  name: routes.value.detail,
  params: { id: String(route.params.id || '') },
  query: { tab: 'rotation' },
})

const loading = ref(false)
const submitting = ref(false)
const jobLoading = ref(false)
const scheduleLoading = ref(false)
const secretName = ref('')
const jobOptions = ref([])
const scheduleOptions = ref([])

const form = ref({
  mode: 'manual',
  job_id: '',
  schedule_id: '',
  note: '',
  delete_old_credential: false,
})

const modeCards = [
  {
    value: 'manual',
    label: '手动',
    desc: '不自动调度；通过编辑密钥或版本回滚更新',
  },
  {
    value: 'automatic',
    label: '自动',
    desc: '绑定轮转 Job + 定时调度，按计划换发新凭证',
  },
]

const formatJobOption = (j) => {
  const name = j?.display_name || j?.name || j?.id || '-'
  if (!j?.purpose || j.purpose === 'general') return name
  return `${name} · ${jobPurposeLabel(j.purpose)}`
}

const selectedRotationJob = computed(() =>
  jobOptions.value.find((j) => j.id === form.value.job_id),
)

const selectedJobSupportsDeleteOld = computed(() => {
  const j = selectedRotationJob.value
  if (!j) return false
  const ext = j.extension || {}
  if (String(ext.rotation_supports_delete_old_credential || '').toLowerCase() === 'true') {
    return true
  }
  const params = Array.isArray(j.input_params) ? j.input_params : []
  return params.some((p) => String(p?.name || '') === 'delete_old_credential')
})

const loadJobs = async () => {
  try {
    jobLoading.value = true
    const res = await API.flow.JobList({ page_size: 200, page_number: 1 })
    const items = res?.items || []
    jobOptions.value = items.filter(
      (j) => String(j?.purpose || '').toLowerCase() === 'secret_rotation',
    )
  } catch {
    jobOptions.value = []
  } finally {
    jobLoading.value = false
  }
}

const loadSchedules = async () => {
  try {
    scheduleLoading.value = true
    const res = await API.flow.ScheduleList({ page_size: 200, page_number: 1 })
    scheduleOptions.value = res?.items || []
  } catch {
    scheduleOptions.value = []
  } finally {
    scheduleLoading.value = false
  }
}

const loadDetail = async () => {
  if (!secretId.value) return
  try {
    loading.value = true
    const data = await API.flow.SecretDetail(secretId.value)
    secretName.value = data?.secret_name || ''
    const pol = normalizeRotationPolicy(data?.rotation_policy || defaultRotationPolicy())
    form.value = {
      mode: pol.mode || 'manual',
      job_id: pol.job_id || '',
      schedule_id: pol.schedule_id || '',
      note: pol.note || '',
      delete_old_credential: !!pol.delete_old_credential,
    }
    if (form.value.mode === 'automatic') {
      await Promise.all([loadJobs(), loadSchedules()])
    }
  } finally {
    loading.value = false
  }
}

watch(
  () => form.value.mode,
  (mode) => {
    if (mode === 'automatic') {
      if (!jobOptions.value.length) loadJobs()
      if (!scheduleOptions.value.length) loadSchedules()
    } else {
      form.value.job_id = ''
      form.value.schedule_id = ''
      form.value.delete_old_credential = false
    }
  },
)

watch(
  () => [form.value.job_id, selectedJobSupportsDeleteOld.value],
  () => {
    if (!selectedJobSupportsDeleteOld.value) {
      form.value.delete_old_credential = false
    }
  },
)

const handleSubmit = async () => {
  if (form.value.mode === 'automatic') {
    if (!form.value.job_id || !form.value.schedule_id) {
      Message.error('自动轮转必须同时选择 Job 与定时调度')
      return
    }
  }
  try {
    submitting.value = true
    await API.flow.UpdateSecretRotation(secretId.value, {
      mode: form.value.mode,
      job_id: form.value.mode === 'automatic' ? form.value.job_id : '',
      schedule_id: form.value.mode === 'automatic' ? form.value.schedule_id : '',
      note: form.value.note || '',
      delete_old_credential:
        form.value.mode === 'automatic' ? !!form.value.delete_old_credential : false,
    })
    Message.success('轮转配置已保存')
    goBack()
  } catch (e) {
    Message.error(e?.message || '保存失败')
  } finally {
    submitting.value = false
  }
}

onMounted(loadDetail)
</script>

<style scoped>
.form-spin {
  display: block;
  width: 100%;
  min-height: 320px;
}

.rotation-form {
  width: 100%;
}

.block-lead {
  margin: -4px 0 14px;
  font-size: 13px;
  line-height: 1.5;
  color: var(--color-text-3);
}

.mode-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px;
}

.mode-card {
  display: block;
  width: 100%;
  margin: 0;
  padding: 14px 16px;
  text-align: left;
  border: 1px solid var(--color-border-2);
  border-radius: 0;
  background: var(--color-bg-2);
  cursor: pointer;
  font: inherit;
  color: inherit;
  transition: border-color 0.15s ease, background 0.15s ease;
}

.mode-card:hover {
  border-color: rgb(var(--primary-5));
}

.mode-card.is-active {
  border-color: rgb(var(--primary-6));
  background: var(--color-primary-light-1);
}

.mode-card-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  margin-bottom: 6px;
}

.mode-card-title {
  font-size: 15px;
  font-weight: 600;
  color: var(--color-text-1);
}

.mode-card-check {
  width: 8px;
  height: 8px;
  background: rgb(var(--primary-6));
}

.mode-card-desc {
  margin: 0;
  font-size: 12px;
  line-height: 1.5;
  color: var(--color-text-3);
}

.info-banner {
  padding: 14px 16px;
  border: 1px solid var(--color-border-2);
  background: var(--color-fill-1);
}

.info-banner-title {
  margin-bottom: 6px;
  font-size: 14px;
  font-weight: 600;
  color: var(--color-text-1);
}

.info-banner-text {
  margin: 0;
  font-size: 13px;
  line-height: 1.6;
  color: var(--color-text-2);
}

.bind-fields {
  max-width: 560px;
}

.option-muted {
  margin-left: 8px;
  color: var(--color-text-3);
  font-size: 12px;
}

.hint-warn {
  color: rgb(var(--orange-6));
  font-size: 12px;
}

.hint-list {
  margin: 0;
  padding: 0;
  list-style: none;
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.hint-list li {
  font-size: 13px;
  line-height: 1.55;
  color: var(--color-text-2);
}

.hint-list code {
  font-size: 11px;
  padding: 1px 4px;
  background: var(--color-fill-2);
}

@media (max-width: 768px) {
  .mode-grid {
    grid-template-columns: 1fr;
  }
}
</style>
