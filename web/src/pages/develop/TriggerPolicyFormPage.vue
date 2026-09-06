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
            策略绑定应用内服务；Webhook 按变更路径命中服务 Path 后派发对应流水线
          </p>
        </div>
        <div class="detail-hero-actions">
          <a-button @click="goBack">取消</a-button>
          <PermAction code="flow.trigger:manage" :disabled="!canSubmit" :block-reason="submitBlockReason">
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
          <a-form :model="form" layout="vertical">
            <a-divider orientation="left">基本信息</a-divider>
            <a-row :gutter="16">
              <a-col :span="12">
                <a-form-item label="名称" required>
                  <a-input v-model="form.name" placeholder="例如：gitlab-main-ci" allow-clear />
                </a-form-item>
              </a-col>
              <a-col :span="4">
                <a-form-item label="启用">
                  <a-switch v-model="form.enabled" />
                </a-form-item>
              </a-col>
              <a-col :span="4">
                <a-form-item label="公开" help="公开策略的触发记录可被更广范围查看">
                  <a-switch v-model="form.is_public" />
                </a-form-item>
              </a-col>
              <a-col :span="4">
                <a-form-item label="优先级" help="越大越优先">
                  <a-input-number v-model="form.priority" :min="0" :max="9999" style="width: 100%" />
                </a-form-item>
              </a-col>
            </a-row>
            <a-form-item label="描述">
              <a-textarea v-model="form.description" :auto-size="{ minRows: 2, maxRows: 4 }" allow-clear />
            </a-form-item>

            <a-divider orientation="left">事件匹配</a-divider>
            <a-row :gutter="16">
              <a-col :span="12">
                <a-form-item label="事件提供方" required>
                  <a-select v-model="form.event_provider">
                    <a-option
                      v-for="opt in EVENT_PROVIDER_OPTIONS"
                      :key="opt.value"
                      :value="opt.value"
                    >
                      {{ opt.label }}
                    </a-option>
                  </a-select>
                </a-form-item>
              </a-col>
              <a-col :span="12">
                <a-form-item label="事件类型" required>
                  <a-select v-model="form.event_type" allow-create>
                    <a-option
                      v-for="opt in EVENT_TYPE_OPTIONS"
                      :key="opt.value"
                      :value="opt.value"
                    >
                      {{ opt.label }}
                    </a-option>
                  </a-select>
                </a-form-item>
              </a-col>
            </a-row>
            <a-form-item v-if="form.event_type === 'merge_request'" label="子事件（可选）">
              <a-select v-model="form.sub_event_types" multiple allow-clear placeholder="空表示全部 MR 动作">
                <a-option
                  v-for="opt in SUB_EVENT_TYPE_OPTIONS"
                  :key="opt.value"
                  :value="opt.value"
                >
                  {{ opt.label }}
                </a-option>
              </a-select>
            </a-form-item>
            <a-row :gutter="16">
              <a-col :span="12">
                <a-form-item label="分支模式（可选）">
                  <a-select
                    v-model="form.branch_patterns"
                    multiple
                    allow-create
                    allow-clear
                    placeholder="如 main、release/*；空不限"
                  />
                </a-form-item>
              </a-col>
              <a-col :span="12">
                <a-form-item label="Tag 模式（可选）">
                  <a-select
                    v-model="form.tag_patterns"
                    multiple
                    allow-create
                    allow-clear
                    placeholder="如 v*；空不限"
                  />
                </a-form-item>
              </a-col>
            </a-row>
            <a-row :gutter="16">
              <a-col :span="12">
                <a-form-item label="路径 include（可选）" help="额外路径过滤；通常可空，由服务 Path 自动区分">
                  <a-select
                    v-model="form.path_patterns"
                    multiple
                    allow-create
                    allow-clear
                    placeholder="空则按绑定服务 Path 命中即可"
                  />
                </a-form-item>
              </a-col>
              <a-col :span="12">
                <a-form-item label="路径 ignore（可选）" help="全部命中 ignore 则不触发">
                  <a-select
                    v-model="form.path_ignore_patterns"
                    multiple
                    allow-create
                    allow-clear
                    placeholder="如 **/*.md"
                  />
                </a-form-item>
              </a-col>
            </a-row>
            <a-form-item label="按应用筛选（仅辅助）">
              <a-select
                v-model="filterAppId"
                allow-clear
                allow-search
                :loading="appLoading"
                placeholder="可选：缩小服务列表"
              >
                <a-option v-for="app in appOptions" :key="app.id" :value="app.id">
                  {{ app.display_name || app.name }}
                </a-option>
              </a-select>
            </a-form-item>
            <a-form-item
              label="绑定服务"
              required
              help="必填。同一仓库多技术栈请为不同服务分别建策略或同模板多选"
            >
              <a-select
                v-model="form.service_ids"
                multiple
                allow-clear
                allow-search
                :loading="serviceLoading"
                placeholder="选择一个或多个服务"
              >
                <a-option v-for="svc in filteredServiceOptions" :key="svc.id" :value="svc.id">
                  {{ svcLabel(svc) }}
                </a-option>
              </a-select>
            </a-form-item>

            <a-divider orientation="left">目标流水线</a-divider>
            <a-form-item label="流水线模板" required>
              <a-select
                v-model="form.pipeline_template_id"
                :loading="tplLoading"
                allow-search
                placeholder="选择流水线模板"
              >
                <a-option v-for="tpl in templateOptions" :key="tpl.id" :value="tpl.id">
                  {{ tpl.name }}
                </a-option>
              </a-select>
            </a-form-item>
          </a-form>
        </div>
      </div>
    </a-spin>
  </div>
</template>

<script setup>
import { computed, onMounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import { Message } from '@arco-design/web-vue'
import { IconLeft } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import PermAction from '@/components/PermAction.vue'
import { useFootprintBack } from '@/composables/useFootprintBack'
import {
  EVENT_PROVIDER_OPTIONS,
  EVENT_TYPE_OPTIONS,
  SUB_EVENT_TYPE_OPTIONS,
  defaultTriggerPolicyForm,
  ensureTriggerCatalog,
} from '@/utils/trigger'

const route = useRoute()
const { goBack } = useFootprintBack({ name: 'TriggerPolicyList' })
const loading = ref(false)
const submitting = ref(false)
const tplLoading = ref(false)
const appLoading = ref(false)
const serviceLoading = ref(false)
const templateOptions = ref([])
const appOptions = ref([])
const serviceOptions = ref([])
const form = ref(defaultTriggerPolicyForm())

const appNameById = computed(() => {
  const m = {}
  for (const app of appOptions.value) {
    if (app?.id) m[app.id] = app.display_name || app.name || app.id
  }
  return m
})

const svcLabel = (svc) => {
  const app = appNameById.value[svc.application_id] || ''
  const path = svc.path || '/'
  const stack = [svc.language, svc.tech_stack].filter(Boolean).join('/')
  const name = svc.display_name || svc.name
  const disabled = svc.status && svc.status !== 'active' ? '· 已停用' : ''
  const parts = [app && `${app} /`, name, `(${path})`, stack && `· ${stack}`, disabled].filter(Boolean)
  return parts.join(' ')
}

const filterAppId = ref(undefined)

const filteredServiceOptions = computed(() => {
  if (!filterAppId.value) return serviceOptions.value
  return serviceOptions.value.filter((s) => s.application_id === filterAppId.value)
})

const isEditMode = computed(() => !!route.params.id && route.name === 'TriggerPolicyEdit')
const pageTitle = computed(() => (isEditMode.value ? form.value.name || '编辑触发策略' : '新建触发策略'))

const canSubmit = computed(() => {
  return !!(
    form.value.name?.trim() &&
    form.value.event_provider &&
    form.value.event_type &&
    form.value.pipeline_template_id &&
    (form.value.service_ids || []).length
  )
})

const submitBlockReason = computed(() => {
  if (!form.value.name?.trim()) return '请填写名称'
  if (!form.value.event_provider) return '请选择事件提供方'
  if (!form.value.event_type) return '请选择事件类型'
  if (!form.value.pipeline_template_id) return '请选择流水线模板'
  if (!(form.value.service_ids || []).length) return '请至少绑定一个服务'
  return ''
})

const loadTemplates = async () => {
  try {
    tplLoading.value = true
    const resp = await API.flow.PipelineTemplateList({ page_size: 200, page_number: 1 })
    templateOptions.value = resp?.items || []
  } finally {
    tplLoading.value = false
  }
}

const loadAppsAndServices = async () => {
  try {
    appLoading.value = true
    serviceLoading.value = true
    const resp = await API.flow.ApplicationList({ page_size: 200, page_number: 1, status: 'active' })
    appOptions.value = resp?.items || []
    const lists = await Promise.all(
      appOptions.value.map((app) =>
        API.flow.AppServiceList(app.id, { page_size: 200, page_number: 1 }),
      ),
    )
    const items = []
    lists.forEach((listResp, idx) => {
      const appId = appOptions.value[idx]?.id
      for (const svc of listResp?.items || []) {
        items.push({ ...svc, application_id: svc.application_id || appId })
      }
    })
    serviceOptions.value = items
  } catch {
    appOptions.value = []
    serviceOptions.value = []
  } finally {
    appLoading.value = false
    serviceLoading.value = false
  }
}

const loadDetail = async () => {
  if (!isEditMode.value) return
  try {
    loading.value = true
    const detail = await API.flow.TriggerPolicyDetail(route.params.id)
    form.value = {
      ...defaultTriggerPolicyForm(),
      name: detail.name || '',
      description: detail.description || '',
      enabled: detail.enabled !== false,
      is_public: !!detail.is_public,
      priority: Number(detail.priority || 0),
      event_provider: detail.event_provider || 'gitlab',
      event_type: detail.event_type || 'push_request',
      sub_event_types: detail.sub_event_types || [],
      pipeline_template_id: detail.pipeline_template_id || '',
      service_ids: detail.service_ids || [],
      branch_patterns: detail.branch_patterns || [],
      tag_patterns: detail.tag_patterns || [],
      path_patterns: detail.path_patterns || [],
      path_ignore_patterns: detail.path_ignore_patterns || [],
      custom_labels: detail.custom_labels || {},
    }
  } catch {
    Message.error('加载失败')
  } finally {
    loading.value = false
  }
}

const handleSubmit = async () => {
  if (!canSubmit.value) {
    Message.error(submitBlockReason.value || '请完善表单')
    return
  }
  try {
    submitting.value = true
    const payload = {
      name: form.value.name.trim(),
      description: form.value.description,
      enabled: form.value.enabled,
      is_public: form.value.is_public,
      priority: Number(form.value.priority || 0),
      event_provider: form.value.event_provider,
      event_type: form.value.event_type,
      sub_event_types: form.value.sub_event_types || [],
      pipeline_template_id: form.value.pipeline_template_id,
      service_ids: form.value.service_ids || [],
      branch_patterns: form.value.branch_patterns || [],
      tag_patterns: form.value.tag_patterns || [],
      path_patterns: form.value.path_patterns || [],
      path_ignore_patterns: form.value.path_ignore_patterns || [],
      custom_labels: form.value.custom_labels || {},
    }
    if (isEditMode.value) {
      await API.flow.UpdateTriggerPolicy(route.params.id, payload)
      Message.success('已保存')
    } else {
      await API.flow.CreateTriggerPolicy(payload)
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
  await ensureTriggerCatalog()
  await Promise.all([loadTemplates(), loadAppsAndServices(), loadDetail()])
})
</script>

<style scoped>
.form-spin {
  display: block;
  width: 100%;
}
</style>
