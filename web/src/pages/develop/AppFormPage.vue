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
          </div>
          <p class="detail-hero-desc">{{ heroDesc }}</p>
        </div>
        <div class="detail-hero-actions">
          <a-button @click="goBack">取消</a-button>
          <PermAction code="flow.application:manage">
            <template #default="{ disabled }">
              <a-button type="primary" :disabled="disabled" :loading="submitting" @click="handleSubmit">
                {{ editMode ? '保存更改' : '创建应用' }}
              </a-button>
            </template>
          </PermAction>
        </div>
      </section>

      <div class="detail-body">
        <div class="form-card page-panel">
          <a-form :model="form" layout="vertical" class="app-form">
            <h3 class="form-section-title">基本信息</h3>
            <a-form-item
              label="应用标识"
              field="name"
              :rules="[{ required: true, message: '请输入应用标识' }]"
            >
              <a-input
                v-model="form.name"
                placeholder="小写字母开头，如 devops-platform"
                allow-clear
                :disabled="editMode"
              />
            </a-form-item>

            <a-form-item label="展示名称" field="display_name">
              <a-input
                v-model="form.display_name"
                placeholder="例如：研发交付平台"
                allow-clear
              />
            </a-form-item>

            <a-form-item
              label="用途说明"
              field="description"
              :rules="[{ required: true, message: '请说明应用用途' }]"
            >
              <a-textarea
                v-model="form.description"
                placeholder="说明这个应用做什么、覆盖哪些业务，方便团队理解"
                :auto-size="{ minRows: 3, maxRows: 6 }"
                allow-clear
              />
            </a-form-item>

            <h3 class="form-section-title">代码仓库</h3>
            <a-form-item
              label="仓库地址"
              field="repo_url"
              :rules="[{ required: true, message: '请输入仓库地址' }]"
            >
              <a-input
                v-model="form.repo_url"
                placeholder="https://github.com/org/repo.git"
                allow-clear
              />
            </a-form-item>

            <a-row :gutter="16">
              <a-col :span="12">
                <a-form-item label="默认分支" field="repo_branch">
                  <a-input v-model="form.repo_branch" placeholder="main" allow-clear />
                </a-form-item>
              </a-col>
              <a-col :span="12">
                <a-form-item label="克隆凭证 (Secret)" field="repo_secret_id">
                  <a-select
                    v-model="form.repo_secret_id"
                    placeholder="可选，私有仓库时选择"
                    allow-clear
                    allow-search
                    :loading="secretLoading"
                  >
                    <a-option
                      v-for="item in secretOptions"
                      :key="item.id"
                      :value="item.id"
                      :label="item.secret_name"
                    >
                      {{ item.secret_name }}
                    </a-option>
                  </a-select>
                </a-form-item>
              </a-col>
            </a-row>

            <SuiteLocationFields
              v-model="form.suite_locations"
              :options="appSuiteOptions"
              :criticality="appSuiteCriticality"
            />

            <template v-if="!editMode">
              <h3 class="form-section-title">服务模式</h3>
              <a-form-item field="service_mode">
                <a-radio-group
                  :model-value="form.service_mode"
                  type="button"
                  @change="handleModeChange"
                >
                  <a-radio value="single">单仓单服</a-radio>
                  <a-radio value="multi">单仓多服</a-radio>
                </a-radio-group>
              </a-form-item>

              <p class="form-hint multi-hint">
                {{
                  form.service_mode === 'single'
                    ? '仓库根目录对应一个默认服务，可补充构建相关信息'
                    : '为仓库内每个可部署单元添加一条服务；路径相对仓库根目录，如 /server、/web'
                }}
              </p>

              <div class="service-card-list">
                <section
                  v-for="(svc, index) in serviceDrafts"
                  :key="svc._key"
                  class="service-card"
                >
                  <div class="service-card-head">
                    <span class="service-card-title">
                      {{ form.service_mode === 'single' ? '默认服务' : `服务 ${index + 1}` }}
                    </span>
                    <a-button
                      v-if="form.service_mode === 'multi'"
                      type="text"
                      size="small"
                      status="danger"
                      @click="removeServiceDraft(index)"
                    >
                      移除
                    </a-button>
                  </div>
                  <a-row :gutter="16">
                    <a-col :span="12">
                      <a-form-item label="服务标识" required>
                        <a-input
                          v-model="svc.name"
                          :placeholder="form.name || '如 devops-server'"
                          allow-clear
                        />
                      </a-form-item>
                    </a-col>
                    <a-col :span="12">
                      <a-form-item label="仓库内路径" required>
                        <a-input
                          v-model="svc.path"
                          :placeholder="form.service_mode === 'single' ? '/' : '/server'"
                          :disabled="form.service_mode === 'single'"
                          allow-clear
                        />
                      </a-form-item>
                    </a-col>
                    <a-col :span="24">
                      <a-form-item label="展示名称">
                        <a-input v-model="svc.display_name" placeholder="可选" allow-clear />
                      </a-form-item>
                    </a-col>
                    <a-col :span="12">
                      <a-form-item label="语言">
                        <a-select
                          v-model="svc.language"
                          placeholder="选择语言"
                          allow-clear
                          allow-search
                          @change="(val) => onLanguageChange(svc, val)"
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
                      <a-form-item label="技术栈">
                        <a-select
                          v-model="svc.tech_stack"
                          placeholder="先选语言"
                          allow-clear
                          allow-search
                          :disabled="!svc.language"
                        >
                          <a-option
                            v-for="item in techStackOptions(svc.language)"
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
                      <a-form-item label="业务关键级">
                        <a-select v-model="svc.criticality" placeholder="按业务受损程度选择" allow-search>
                          <a-option
                            v-for="item in SERVICE_CRITICALITY_OPTIONS"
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
                      <SuiteLocationFields
                        v-model="svc.suite_locations"
                        :options="serviceSuiteOptions"
                        :criticality="svc.criticality || 'medium'"
                      />
                    </a-col>
                    <a-col :span="24">
                      <a-form-item label="构建命令">
                        <a-input
                          v-model="svc.build_command"
                          placeholder="如 make build"
                          allow-clear
                        />
                      </a-form-item>
                    </a-col>
                    <a-col :span="12">
                      <a-form-item label="Dockerfile 路径">
                        <a-input
                          v-model="svc.dockerfile_path"
                          placeholder="Dockerfile"
                          allow-clear
                        />
                      </a-form-item>
                    </a-col>
                    <a-col :span="12">
                      <a-form-item label="构建上下文">
                        <a-input
                          v-model="svc.build_context"
                          placeholder="默认与路径相同"
                          allow-clear
                        />
                      </a-form-item>
                    </a-col>
                    <a-col :span="12">
                      <a-form-item label="产物路径">
                        <a-input v-model="svc.artifact_path" placeholder="可选" allow-clear />
                      </a-form-item>
                    </a-col>
                    <a-col :span="12">
                      <a-form-item label="端口">
                        <a-input-number
                          v-model="svc.port"
                          :min="1"
                          :max="65535"
                          placeholder="可选"
                          style="width: 100%"
                        />
                      </a-form-item>
                    </a-col>
                    <a-col :span="24">
                      <a-form-item label="健康检查">
                        <a-input
                          v-model="svc.health_check"
                          placeholder="留空则 /healthz"
                          allow-clear
                        />
                      </a-form-item>
                    </a-col>
                    <a-col :span="24">
                      <a-form-item label="描述">
                        <a-textarea
                          v-model="svc.description"
                          placeholder="可选"
                          :auto-size="{ minRows: 2, maxRows: 4 }"
                          allow-clear
                        />
                      </a-form-item>
                    </a-col>
                  </a-row>
                </section>
              </div>
              <a-button
                v-if="form.service_mode === 'multi'"
                type="outline"
                long
                class="add-service-btn"
                @click="addServiceDraft"
              >
                <template #icon><icon-plus /></template>
                添加服务
              </a-button>
            </template>

            <a-form-item v-if="editMode" label="状态" field="status">
              <a-radio-group v-model="form.status">
                <a-radio value="active">启用</a-radio>
                <a-radio value="disabled">停用</a-radio>
              </a-radio-group>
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
import { Message, Modal } from '@arco-design/web-vue'
import { IconLeft, IconPlus } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import PermAction from '@/components/PermAction.vue'
import SuiteLocationFields from '@/components/SuiteLocationFields.vue'
import { useFootprintBack } from '@/composables/useFootprintBack'
import {
  SERVICE_CRITICALITY_OPTIONS,
  ensureApplicationCatalog,
  strictestCriticality,
  suiteLocationOptions,
} from '@/utils/application'
import { SERVICE_LANGUAGE_OPTIONS, techStackOptions } from '@/utils/serviceLanguage'

const NAME_PATTERN = /^[a-z0-9][a-z0-9_-]*$/

const route = useRoute()
const router = useRouter()
const { goBack } = useFootprintBack({ name: 'AppList' })

const loading = ref(false)
const submitting = ref(false)
const secretLoading = ref(false)
const secretOptions = ref([])
const serviceDrafts = ref([])
const existingServiceCriticalities = ref([])
let serviceKeySeq = 0

const appSuiteOptions = computed(() => suiteLocationOptions('application'))
const serviceSuiteOptions = computed(() => suiteLocationOptions('service'))
const appSuiteCriticality = computed(() => {
  if (editMode.value) return strictestCriticality(existingServiceCriticalities.value)
  return strictestCriticality(serviceDrafts.value.map((svc) => svc.criticality))
})

const appId = computed(() => route.params.id)
const editMode = computed(() => !!appId.value)

const form = ref({
  name: '',
  display_name: '',
  description: '',
  repo_url: '',
  repo_branch: 'main',
  repo_secret_id: undefined,
  suite_locations: [],
  service_mode: 'single',
  status: 'active',
})

const heroTitle = computed(() => (editMode.value ? '编辑应用' : '新建应用'))
const heroDesc = computed(() =>
  editMode.value
    ? '更新应用描述与仓库信息；服务请在详情页管理'
    : '先写清用途并绑定代码仓库，再选择单仓单服或单仓多服',
)

const emptyServiceDraft = (path = '') => ({
  _key: `svc-${++serviceKeySeq}`,
  name: '',
  display_name: '',
  description: '',
  path,
  language: '',
  tech_stack: '',
  build_command: '',
  dockerfile_path: '',
  build_context: '',
  artifact_path: '',
  port: undefined,
  health_check: '',
  criticality: 'medium',
  suite_locations: [],
})

const onLanguageChange = (svc, language) => {
  const options = techStackOptions(language)
  if (!options.some((item) => item.value === svc.tech_stack)) {
    svc.tech_stack = ''
  }
}

const ensureSingleDefaultDraft = () => {
  serviceDrafts.value = [emptyServiceDraft('/')]
}

const addServiceDraft = () => {
  serviceDrafts.value.push(emptyServiceDraft())
}

const removeServiceDraft = (index) => {
  if (serviceDrafts.value.length <= 1) {
    Message.warning('至少保留一个服务')
    return
  }
  serviceDrafts.value.splice(index, 1)
}

const normalizePath = (path) => {
  let value = String(path || '').trim()
  if (!value) return '/'
  if (!value.startsWith('/')) value = `/${value}`
  if (value !== '/') value = value.replace(/\/+$/, '')
  return value
}

const hasFilledServiceDraft = () =>
  serviceDrafts.value.some((svc) =>
    [svc.name, svc.display_name, svc.description, svc.language, svc.tech_stack, svc.build_command]
      .some((v) => String(v || '').trim())
    || (svc.path && svc.path !== '/' && form.value.service_mode === 'multi'),
  )

const applyMode = (mode) => {
  form.value.service_mode = mode
  if (mode === 'single') {
    ensureSingleDefaultDraft()
    return
  }
  if (serviceDrafts.value.length === 0) {
    addServiceDraft()
  }
}

const handleModeChange = (mode) => {
  if (mode === form.value.service_mode) return
  if (mode === 'single' && form.value.service_mode === 'multi' && hasFilledServiceDraft()) {
    Modal.warning({
      title: '切换到单仓单服',
      content: '将清空当前已添加的多服务草稿，是否继续？',
      hideCancel: false,
      onOk: () => applyMode('single'),
      onCancel: () => {
        // keep current mode; radio uses :model-value so UI stays
      },
    })
    return
  }
  applyMode(mode)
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

const loadDetail = async () => {
  if (!editMode.value) return
  loading.value = true
  try {
    const data = await API.flow.ApplicationDetail(appId.value)
    form.value = {
      name: data.name || '',
      display_name: data.display_name || '',
      description: data.description || '',
      repo_url: data.repo_url || '',
      repo_branch: data.repo_branch || 'main',
      repo_secret_id: data.repo_secret_id || undefined,
      suite_locations: Array.isArray(data.suite_locations) ? data.suite_locations : [],
      service_mode: 'single',
      status: data.status || 'active',
    }
    const listed = await API.flow.AppServiceList(appId.value, { page_size: 200, page_number: 1 })
    existingServiceCriticalities.value = (listed?.items || []).map((svc) => svc.criticality || 'medium')
  } finally {
    loading.value = false
  }
}

const validateCreatePayload = () => {
  const appName = form.value.name.trim()
  if (!appName) {
    Message.error('请输入应用标识')
    return null
  }
  if (!NAME_PATTERN.test(appName)) {
    Message.error('应用标识只能包含小写字母、数字、下划线、连字符，且以字母或数字开头')
    return null
  }
  if (!form.value.description?.trim()) {
    Message.error('请说明应用用途')
    return null
  }
  if (!form.value.repo_url?.trim()) {
    Message.error('请输入仓库地址')
    return null
  }
  if (!serviceDrafts.value.length) {
    Message.error('请至少配置一个服务')
    return null
  }

  const isMulti = form.value.service_mode === 'multi'
  const services = []
  const names = new Set()
  const paths = new Set()

  for (let i = 0; i < serviceDrafts.value.length; i += 1) {
    const svc = serviceDrafts.value[i]
    const label = isMulti ? `服务 ${i + 1}` : '默认服务'
    const name = (svc.name || '').trim() || (!isMulti ? appName : '')
    const path = isMulti ? normalizePath(svc.path) : '/'

    if (!name) {
      Message.error(`请填写${label}的标识`)
      return null
    }
    if (!NAME_PATTERN.test(name)) {
      Message.error(`${label}标识格式不正确`)
      return null
    }
    if (!path) {
      Message.error(`请填写${label}的仓库内路径`)
      return null
    }
    if (names.has(name)) {
      Message.error(`服务标识重复: ${name}`)
      return null
    }
    if (paths.has(path)) {
      Message.error(`仓库路径重复: ${path}`)
      return null
    }
    names.add(name)
    paths.add(path)

    services.push({
      name,
      display_name: (svc.display_name || '').trim(),
      description: (svc.description || '').trim(),
      path,
      language: (svc.language || '').trim(),
      tech_stack: (svc.tech_stack || '').trim(),
      build_command: (svc.build_command || '').trim(),
      dockerfile_path: (svc.dockerfile_path || '').trim(),
      build_context: (svc.build_context || '').trim(),
      artifact_path: (svc.artifact_path || '').trim(),
      port: svc.port || null,
      health_check: (svc.health_check || '').trim(),
      criticality: svc.criticality || 'medium',
      suite_locations: Array.isArray(svc.suite_locations) ? svc.suite_locations : [],
    })
  }

  return {
    name: appName,
    display_name: form.value.display_name.trim(),
    description: form.value.description.trim(),
    repo_url: form.value.repo_url.trim(),
    repo_branch: form.value.repo_branch.trim() || 'main',
    repo_secret_id: form.value.repo_secret_id || '',
    suite_locations: form.value.suite_locations || [],
    create_default_service: false,
    services,
  }
}

const handleSubmit = async () => {
  try {
    submitting.value = true
    if (editMode.value) {
      if (!form.value.description?.trim()) {
        Message.error('请说明应用用途')
        return
      }
      if (!form.value.repo_url?.trim()) {
        Message.error('请输入仓库地址')
        return
      }
      await API.flow.UpdateApplication(appId.value, {
        display_name: form.value.display_name.trim(),
        description: form.value.description.trim(),
        repo_url: form.value.repo_url.trim(),
        repo_branch: form.value.repo_branch.trim() || 'main',
        repo_secret_id: form.value.repo_secret_id || '',
        suite_locations: form.value.suite_locations || [],
        status: form.value.status,
      })
      Message.success('已保存')
      router.replace({ name: 'AppDetail', params: { id: appId.value } })
      return
    }

    const payload = validateCreatePayload()
    if (!payload) return

    const created = await API.flow.CreateApplication(payload)
    Message.success(`应用已创建，并添加 ${payload.services.length} 个服务`)
    router.replace({
      name: 'AppDetail',
      params: { id: created.id },
      query: form.value.service_mode === 'multi' ? { tab: 'services' } : undefined,
    })
  } finally {
    submitting.value = false
  }
}

onMounted(async () => {
  if (!editMode.value) {
    ensureSingleDefaultDraft()
  }
  await Promise.all([loadSecrets(), loadDetail(), ensureApplicationCatalog()])
})
</script>

<style scoped>
.form-spin {
  display: block;
  width: 100%;
  min-height: 320px;
}

.app-form {
  width: 100%;
}

.form-section-title {
  margin: 8px 0 16px;
  font-size: 15px;
  font-weight: 600;
  color: var(--color-text-1);
}

.form-section-title:not(:first-child) {
  margin-top: 28px;
  padding-top: 20px;
  border-top: 1px solid var(--color-border-2);
}

.form-hint {
  margin: -4px 0 12px;
  font-size: 12px;
  color: var(--color-text-3);
}

.multi-hint {
  margin-top: 4px;
}

.service-card-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
  margin-bottom: 12px;
}

.service-card {
  padding: 16px 18px 4px;
  border: 1px solid var(--color-border-2);
  border-radius: 0;
  background: var(--color-fill-2);
}

.service-card-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 8px;
}

.service-card-title {
  font-size: 14px;
  font-weight: 600;
  color: var(--color-text-1);
}

/* 输入区白底，避免与区块灰底融在一起 */
.service-card :deep(.arco-input-wrapper),
.service-card :deep(.arco-textarea-wrapper),
.service-card :deep(.arco-select-view-single),
.service-card :deep(.arco-select-view-multiple),
.service-card :deep(.arco-input-number) {
  background-color: #fff;
}

.service-card :deep(.arco-input-wrapper:hover),
.service-card :deep(.arco-input-wrapper.arco-input-focus),
.service-card :deep(.arco-textarea-wrapper:hover),
.service-card :deep(.arco-textarea-wrapper.arco-textarea-focus),
.service-card :deep(.arco-select-view-single:hover),
.service-card :deep(.arco-select-view-single.arco-select-view-focus),
.service-card :deep(.arco-select-view-multiple:hover),
.service-card :deep(.arco-select-view-multiple.arco-select-view-focus),
.service-card :deep(.arco-input-number:hover),
.service-card :deep(.arco-input-number.arco-input-number-focus) {
  background-color: #fff;
}

.service-card :deep(.arco-input-wrapper.arco-input-disabled),
.service-card :deep(.arco-select-view-single.arco-select-view-disabled) {
  background-color: var(--color-fill-1);
}

.add-service-btn {
  margin-bottom: 8px;
}
</style>
