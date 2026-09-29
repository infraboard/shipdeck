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
            <a-tag :color="editMode ? 'orangered' : cloneMode ? 'purple' : 'arcoblue'" size="medium">
              {{ editMode ? '编辑' : cloneMode ? '克隆' : '新建' }}
            </a-tag>
          </div>
          <p class="detail-hero-desc">{{ heroDesc }}</p>
        </div>
        <div class="detail-hero-actions">
          <a-button @click="goBack">取消</a-button>
          <PermAction code="flow.application:manage">
            <template #default="{ disabled, reason }">
              <a-tooltip v-if="disabled" :content="reason || '无权限'">
                <span class="disabled-btn-wrap">
                  <a-button type="primary" :disabled="true">
                    {{ editMode ? '保存更改' : '创建服务' }}
                  </a-button>
                </span>
              </a-tooltip>
              <a-button
                v-else
                type="primary"
                :loading="submitting"
                @click="handleSubmit"
              >
                {{ editMode ? '保存更改' : '创建服务' }}
              </a-button>
            </template>
          </PermAction>
        </div>
      </section>

      <div class="detail-body">
        <a-alert
          v-if="!editMode && cloneHint"
          type="info"
          class="space-build-hint"
          show-icon
        >
          {{ cloneHint }}
        </a-alert>
        <a-alert
          v-else-if="!editMode && spaceBuildHint"
          type="info"
          class="space-build-hint"
          show-icon
        >
          {{ spaceBuildHint }}
        </a-alert>
        <div class="form-card page-panel">
          <a-form :model="form" layout="vertical" class="service-form">
            <a-row :gutter="16">
              <a-col :span="12">
                <a-form-item
                  label="服务标识"
                  field="name"
                  :rules="[{ required: true, message: '请输入服务标识' }]"
                >
                  <a-input
                    v-model="form.name"
                    placeholder="如 devops-server"
                    allow-clear
                    :disabled="editMode"
                  />
                </a-form-item>
              </a-col>
              <a-col :span="12">
                <a-form-item
                  label="仓库内路径"
                  field="path"
                  :rules="[{ required: true, message: '请输入仓库内路径' }]"
                >
                  <a-input v-model="form.path" placeholder="/ 或 /server" allow-clear />
                </a-form-item>
              </a-col>
              <a-col :span="24">
                <a-form-item label="展示名称" field="display_name">
                  <a-input v-model="form.display_name" placeholder="可选" allow-clear />
                </a-form-item>
              </a-col>
              <a-col :span="12">
                <a-form-item label="语言" field="language">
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
              </a-col>
              <a-col :span="12">
                <a-form-item label="技术栈" field="tech_stack">
                  <a-select
                    v-model="form.tech_stack"
                    placeholder="先选语言"
                    allow-clear
                    allow-search
                    :disabled="!form.language"
                  >
                    <a-option
                      v-for="item in techStackOptions(form.language)"
                      :key="item.value"
                      :value="item.value"
                      :label="item.label"
                    >
                      {{ item.label }}
                    </a-option>
                  </a-select>
                </a-form-item>
              </a-col>
              <a-col :span="24">
                <a-form-item
                  label="业务关键级"
                  field="criticality"
                  :rules="[{ required: true, message: '请选择业务关键级' }]"
                >
                  <a-select
                    v-model="form.criticality"
                    placeholder="按业务受损程度选择"
                    allow-search
                  >
                    <a-option
                      v-for="item in SERVICE_CRITICALITY_OPTIONS"
                      :key="item.value"
                      :value="item.value"
                      :label="item.label"
                    >
                      <div class="crit-option">
                        <span>{{ item.label }}</span>
                        <span v-if="item.hint" class="crit-option-hint">{{ item.hint }}</span>
                      </div>
                    </a-option>
                  </a-select>
                  <template #extra>
                    <span class="crit-extra">{{ criticalityDesc(form.criticality) || '决定制品质量门禁档位；吃不准选「中」' }}</span>
                  </template>
                </a-form-item>
              </a-col>
              <a-col :span="24">
                <SuiteLocationFields
                  v-model="form.suite_locations"
                  :options="serviceSuiteOptions"
                  :criticality="form.criticality || 'medium'"
                />
              </a-col>
              <a-col :span="24">
                <a-form-item label="构建命令" field="build_command">
                  <a-input
                    v-model="form.build_command"
                    placeholder="如 make build / npm run build"
                    allow-clear
                  />
                </a-form-item>
              </a-col>
              <a-col :span="12">
                <a-form-item label="Dockerfile 路径" field="dockerfile_path">
                  <a-input v-model="form.dockerfile_path" placeholder="Dockerfile" allow-clear />
                </a-form-item>
              </a-col>
              <a-col :span="12">
                <a-form-item label="构建上下文" field="build_context">
                  <a-input
                    v-model="form.build_context"
                    placeholder="默认与路径相同"
                    allow-clear
                  />
                </a-form-item>
              </a-col>
              <a-col :span="12">
                <a-form-item label="产物路径" field="artifact_path">
                  <a-input v-model="form.artifact_path" placeholder="可选" allow-clear />
                </a-form-item>
              </a-col>
              <a-col :span="12">
                <a-form-item label="端口" field="port">
                  <a-input-number
                    v-model="form.port"
                    :min="1"
                    :max="65535"
                    placeholder="可选"
                    style="width: 100%"
                  />
                </a-form-item>
              </a-col>
              <a-col :span="24">
                <a-form-item
                  label="健康检查"
                  field="health_check"
                  extra="留空则使用 /healthz。填写后，工作负载就绪检查和网关主动检查都走这条路径。给人打开的仍是部署单元上的业务地址。"
                >
                  <a-input v-model="form.health_check" placeholder="留空则 /healthz" allow-clear />
                </a-form-item>
              </a-col>
              <a-col :span="24">
                <a-form-item label="描述" field="description">
                  <a-textarea
                    v-model="form.description"
                    placeholder="可选"
                    :auto-size="{ minRows: 2, maxRows: 4 }"
                    allow-clear
                  />
                </a-form-item>
              </a-col>
              <a-col v-if="editMode" :span="24">
                <a-form-item label="状态" field="status">
                  <a-radio-group v-model="form.status">
                    <a-radio value="active">启用</a-radio>
                    <a-radio value="disabled">停用</a-radio>
                  </a-radio-group>
                </a-form-item>
              </a-col>
            </a-row>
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
import { IconLeft } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import PermAction from '@/components/PermAction.vue'
import SuiteLocationFields from '@/components/SuiteLocationFields.vue'
import { useFootprintBack } from '@/composables/useFootprintBack'
import { SERVICE_LANGUAGE_OPTIONS, techStackOptions } from '@/utils/serviceLanguage'
import {
  SERVICE_CRITICALITY_OPTIONS,
  ensureApplicationCatalog,
  criticalityDesc,
  suiteLocationOptions,
} from '@/utils/application'

const NAME_PATTERN = /^[a-z0-9][a-z0-9_-]*$/

const route = useRoute()
const router = useRouter()
const appId = computed(() => route.params.id)
const serviceId = computed(() => route.params.serviceId)
const editMode = computed(() => !!serviceId.value)
const cloneFromId = computed(() =>
  editMode.value ? '' : String(route.query.cloneFrom || '').trim(),
)
const cloneMode = computed(() => !!cloneFromId.value)

const { goBack } = useFootprintBack(
  editMode.value
    ? {
        name: 'AppServiceDetail',
        params: { id: route.params.id, serviceId: route.params.serviceId },
      }
    : cloneMode.value
      ? {
          name: 'AppServiceDetail',
          params: { id: route.params.id, serviceId: cloneFromId.value },
        }
      : {
          name: 'AppDetail',
          params: { id: route.params.id },
          query: { tab: 'services' },
        },
)

const loading = ref(false)
const submitting = ref(false)
const appName = ref('')
const spaceBuildHint = ref('')
const cloneSourceLabel = ref('')

const form = ref({
  name: '',
  display_name: '',
  description: '',
  path: '/',
  language: '',
  tech_stack: '',
  criticality: 'medium',
  build_command: '',
  dockerfile_path: '',
  build_context: '',
  artifact_path: '',
  port: undefined,
  health_check: '',
  suite_locations: [],
  status: 'active',
})

const serviceSuiteOptions = computed(() => suiteLocationOptions('service'))

const heroTitle = computed(() => {
  if (editMode.value) {
    return form.value.display_name.trim() || form.value.name.trim() || '编辑服务'
  }
  if (cloneMode.value) {
    return '克隆服务'
  }
  return '添加服务'
})

const heroDesc = computed(() => {
  const app = appName.value ? `应用 ${appName.value}` : '当前应用'
  if (editMode.value) {
    return `更新 ${app} 下的服务配置与构建信息`
  }
  if (cloneMode.value) {
    const src = cloneSourceLabel.value || '已有服务'
    return `基于「${src}」预填，请修改标识与路径后创建新服务`
  }
  return `为 ${app} 新增可独立构建与部署的服务单元`
})

const cloneHint = computed(() => {
  if (!cloneMode.value || !cloneSourceLabel.value) return ''
  return `已从「${cloneSourceLabel.value}」预填语言、构建与健康检查等字段。服务标识须唯一，请按需改路径 / 端口后创建。`
})

const suggestCloneName = (name) => {
  const base = String(name || '').trim()
  if (!base) return ''
  if (/^(.+)-copy(-\d+)?$/.test(base)) {
    const m = base.match(/^(.*?)-copy(?:-(\d+))?$/)
    const n = m?.[2] ? Number(m[2]) + 1 : 2
    return `${m[1]}-copy-${n}`
  }
  return `${base}-copy`
}

const fillFormFromClone = (data) => {
  const srcName = data.name || ''
  const srcDisplay = data.display_name || srcName
  cloneSourceLabel.value = srcDisplay || srcName
  form.value = {
    name: suggestCloneName(srcName),
    display_name: srcDisplay ? `${srcDisplay}（副本）` : '',
    description: data.description || '',
    path: data.path || '/',
    language: data.language || '',
    tech_stack: data.tech_stack || '',
    criticality: data.criticality || 'medium',
    build_command: data.build_command || '',
    dockerfile_path: data.dockerfile_path || '',
    build_context: data.build_context || '',
    artifact_path: data.artifact_path || '',
    port: data.port ?? undefined,
    health_check: data.health_check || '',
    suite_locations: Array.isArray(data.suite_locations) ? data.suite_locations : [],
    status: 'active',
  }
}

const onLanguageChange = (language) => {
  const options = techStackOptions(language)
  if (!options.some((item) => item.value === form.value.tech_stack)) {
    form.value.tech_stack = ''
  }
}

const fillForm = (data) => {
  form.value = {
    name: data.name || '',
    display_name: data.display_name || '',
    description: data.description || '',
    path: data.path || '/',
    language: data.language || '',
    tech_stack: data.tech_stack || '',
    criticality: data.criticality || 'medium',
    build_command: data.build_command || '',
    dockerfile_path: data.dockerfile_path || '',
    build_context: data.build_context || '',
    artifact_path: data.artifact_path || '',
    port: data.port ?? undefined,
    health_check: data.health_check || '',
    suite_locations: Array.isArray(data.suite_locations) ? data.suite_locations : [],
    status: data.status || 'active',
  }
}

const loadData = async () => {
  try {
    loading.value = true
    await ensureApplicationCatalog()
    const app = await API.flow.ApplicationDetail(appId.value)
    appName.value = app?.display_name || app?.name || ''

    if (!editMode.value && app?.namespace) {
      try {
        const policy = await API.flow.SpaceBuildPolicyDescribe({ namespace: app.namespace })
        const parts = []
        if (policy?.default_build_template_id) {
          parts.push(`默认构建模板 ${policy.default_build_template_id}`)
        }
        if ((policy?.default_agent_labels || []).length) {
          parts.push(`Agent 标签 ${(policy.default_agent_labels || []).join(', ')}`)
        }
        if (policy?.default_artifact_registry_hint) {
          parts.push(`制品约定 ${policy.default_artifact_registry_hint}`)
        }
        if (parts.length) {
          spaceBuildHint.value = `空间已配置构建策略（${parts.join('；')}）。本页 language / Dockerfile 仍按服务填写；若要改空间默认，请到空间详情「交付配置」。`
        }
      } catch {
        spaceBuildHint.value = ''
      }
    }

    if (editMode.value) {
      const svc = await API.flow.AppServiceDetail(appId.value, serviceId.value)
      fillForm(svc || {})
    } else if (cloneFromId.value) {
      const svc = await API.flow.AppServiceDetail(appId.value, cloneFromId.value)
      fillFormFromClone(svc || {})
    }
  } catch {
    Message.error(
      editMode.value ? '加载服务失败' : cloneMode.value ? '加载克隆来源失败' : '加载应用失败',
    )
  } finally {
    loading.value = false
  }
}

const handleSubmit = async () => {
  const name = form.value.name.trim()
  if (!editMode.value) {
    if (!name) {
      Message.error('请输入服务标识')
      return
    }
    if (!NAME_PATTERN.test(name)) {
      Message.error('服务标识只能包含小写字母、数字、下划线、连字符，且以字母或数字开头')
      return
    }
  }
  if (!form.value.path.trim()) {
    Message.error('请输入仓库内路径')
    return
  }

  try {
    submitting.value = true
    const payload = {
      display_name: form.value.display_name.trim(),
      description: form.value.description.trim(),
      path: form.value.path.trim() || '/',
      language: form.value.language.trim(),
      tech_stack: form.value.tech_stack.trim(),
      criticality: form.value.criticality || 'medium',
      build_command: form.value.build_command.trim(),
      dockerfile_path: form.value.dockerfile_path.trim(),
      build_context: form.value.build_context.trim(),
      artifact_path: form.value.artifact_path.trim(),
      port: form.value.port || null,
      health_check: form.value.health_check.trim(),
      suite_locations: form.value.suite_locations || [],
    }

    if (editMode.value) {
      await API.flow.UpdateAppService(appId.value, serviceId.value, {
        ...payload,
        status: form.value.status,
      })
      Message.success('服务已更新')
      goBack()
    } else {
      const created = await API.flow.CreateAppService(appId.value, {
        name,
        ...payload,
      })
      Message.success('服务已创建')
      if (created?.id) {
        router.replace({
          name: 'AppServiceDetail',
          params: { id: appId.value, serviceId: created.id },
        })
      } else {
        goBack()
      }
    }
  } finally {
    submitting.value = false
  }
}

onMounted(loadData)
</script>

<style scoped>
.form-spin {
  display: block;
  width: 100%;
  min-height: 320px;
}

.space-build-hint {
  margin-bottom: 16px;
  font-size: 12px;
  line-height: 1.5;
}

.space-build-hint :deep(.arco-alert-body),
.space-build-hint :deep(.arco-alert-content) {
  font-size: 12px;
  line-height: 1.5;
}

.disabled-btn-wrap {
  display: inline-block;
}

.service-form {
  width: 100%;
}

.crit-option {
  display: flex;
  flex-direction: column;
  gap: 2px;
  padding: 2px 0;
}

.crit-option-hint {
  font-size: 12px;
  color: var(--color-text-3);
  line-height: 18px;
  white-space: normal;
}

.crit-extra {
  font-size: 12px;
  color: var(--color-text-3);
  line-height: 18px;
}
</style>
