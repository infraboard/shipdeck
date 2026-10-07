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
            <a-tag v-if="form.visibility" size="medium" color="cyan">
              {{ configBlockVisibilityLabel(form.visibility) }}
            </a-tag>
            <a-tag v-if="form.kind" size="medium">
              {{ configBlockKindLabel(form.kind) }}
            </a-tag>
          </div>
          <p class="detail-hero-desc">
            {{
              isPrivate
                ? '私有配置仅归属当前部署单元；保存后需在单元侧发布才会进入期望版本'
                : '公共配置按环境隔离；内容保存即升版，关联单元发布后生效'
            }}
          </p>
        </div>
        <div class="detail-hero-actions">
          <a-button @click="goBack">取消</a-button>
          <PermAction code="mdeploy.deploy:write" :block-reason="submitBlockReason">
            <template #default="{ disabled }">
              <a-button type="primary" :disabled="disabled" :loading="submitting" @click="handleSubmit">
                {{ editMode ? '保存并升版' : '创建' }}
              </a-button>
            </template>
          </PermAction>
        </div>
      </section>

      <div class="detail-body">
        <div class="form-card page-panel">
          <a-form :model="form" layout="vertical" class="block-form">
            <h3 class="section-title">基本信息</h3>
            <p class="section-hint">配置块归属某一环境；公共配置在同环境内按共享范围被多个部署单元挂载，私有配置仅归属单个单元。</p>
            <div class="form-grid">
              <a-form-item
                label="环境"
                required
                tooltip="配置块所属的运行环境；不同环境的配置相互隔离，部署单元只能挂载本环境内的块"
              >
                <a-select
                  v-model="form.environment_id"
                  placeholder="选择环境"
                  allow-search
                  :disabled="editMode || isPrivate"
                  :loading="envsLoading"
                >
                  <a-option
                    v-for="env in envOptions"
                    :key="env.id"
                    :value="env.id"
                    :label="env.display_name || env.name"
                  >
                    {{ env.display_name || env.name }}
                  </a-option>
                </a-select>
                <template v-if="presetEnvId && !editMode" #extra>
                  已从上级入口带入当前环境，一般无需修改
                </template>
              </a-form-item>
              <a-form-item
                label="名称"
                required
                tooltip="环境内唯一标识，创建后不可改；小写字母、数字、下划线或中划线，供挂载与引用"
              >
                <a-input
                  v-model="form.name"
                  placeholder="如 app_datasource、nginx_conf"
                  allow-clear
                  :disabled="editMode"
                />
              </a-form-item>
              <a-form-item
                label="显示名"
                tooltip="列表与详情页展示的友好名称，可随时修改，不影响系统引用"
              >
                <a-input v-model="form.display_name" allow-clear placeholder="如 应用数据源配置" />
              </a-form-item>
              <a-form-item
                label="描述"
                class="is-full"
                tooltip="说明配置用途、适用服务、变更注意事项等，便于团队理解与协作"
              >
                <a-textarea
                  v-model="form.description"
                  placeholder="例：供 order-service 使用的 MySQL 连接配置，密码通过 Secret 引用"
                  :auto-size="{ minRows: 2, maxRows: 4 }"
                  allow-clear
                />
              </a-form-item>
            </div>

            <template v-if="!isPrivate">
              <h3 class="section-title">共享与写入</h3>
              <p class="section-hint">控制同环境内哪些部署单元可以挂载此配置，以及谁可以修改内容。</p>
              <a-alert
                v-if="requireServiceScopeOnCreate"
                type="info"
                class="policy-alert"
              >
                本环境策略要求新建公共配置时使用「指定服务」共享范围，请在下方的「指定服务」中选择可挂载的应用服务。
              </a-alert>
              <div class="form-grid">
                <a-form-item
                  label="共享范围"
                  required
                  tooltip="决定本环境内哪些部署单元可在「配置管理」里关联此块"
                >
                  <a-select
                    v-model="form.share_scope"
                    :trigger-props="catalogSelectTriggerProps"
                    :disabled="requireServiceScopeOnCreate"
                  >
                    <a-option
                      v-for="opt in availableShareScopeOptions"
                      :key="opt.value"
                      :value="opt.value"
                      :label="opt.label"
                    >
                      <div class="catalog-opt">
                        <span class="catalog-opt-title">{{ opt.label }}</span>
                        <span v-if="catalogOptionDesc(opt)" class="catalog-opt-desc">
                          {{ catalogOptionDesc(opt) }}
                        </span>
                      </div>
                    </a-option>
                  </a-select>
                  <template v-if="requireServiceScopeOnCreate" #extra>
                    当前环境已开启「新建须指定服务」策略，不可选择「空间内共享」
                  </template>
                </a-form-item>
                <a-form-item
                  v-if="form.share_scope === 'services'"
                  label="指定服务"
                  required
                  tooltip="仅所选应用服务下的部署单元可挂载；适合多团队共用环境时的按服务隔离"
                >
                  <a-select
                    v-model="form.service_ids"
                    multiple
                    allow-search
                    :loading="servicesLoading"
                    placeholder="选择可挂载的服务"
                    @popup-visible-change="(v) => v && loadServices()"
                  >
                    <a-option
                      v-for="svc in serviceOptions"
                      :key="svc.id"
                      :value="svc.id"
                      :label="svc.name"
                    >
                      {{ svc.name }}
                      <span class="option-muted">{{ svc.app_name }}</span>
                    </a-option>
                  </a-select>
                </a-form-item>
                <a-form-item
                  label="写入模式"
                  tooltip="控制谁可以修改配置块内容（元数据与正文）"
                >
                  <a-select
                    v-model="form.write_mode"
                    :trigger-props="catalogSelectTriggerProps"
                  >
                    <a-option
                      v-for="opt in CONFIG_BLOCK_WRITE_MODE_OPTIONS"
                      :key="opt.value"
                      :value="opt.value"
                      :label="opt.label"
                    >
                      <div class="catalog-opt">
                        <span class="catalog-opt-title">{{ opt.label }}</span>
                        <span v-if="catalogOptionDesc(opt)" class="catalog-opt-desc">
                          {{ catalogOptionDesc(opt) }}
                        </span>
                      </div>
                    </a-option>
                  </a-select>
                </a-form-item>
                <a-form-item
                  v-if="form.write_mode === 'maintainers'"
                  label="维护人"
                  required
                  tooltip="仅列出的平台用户名可编辑；其他人可查看、挂载，但不可改内容"
                >
                  <a-input-tag
                    v-model="form.maintainers"
                    placeholder="输入用户名后回车"
                    allow-clear
                  />
                </a-form-item>
              </div>
            </template>

            <a-form-item
              label="类型"
              required
              class="kind-switch"
              tooltip="环境变量适合键值注入；配置文件适合整文件挂载（如 yaml/toml）。创建后不可切换"
            >
              <a-radio-group v-model="form.kind" :disabled="editMode" type="button">
                <a-radio
                  v-for="opt in CONFIG_BLOCK_KIND_OPTIONS"
                  :key="opt.value"
                  :value="opt.value"
                >
                  {{ opt.label }}
                </a-radio>
              </a-radio-group>
              <template #extra>
                <span v-if="form.kind === 'env'">
                  环境变量：部署时以 KEY=VALUE 注入进程，适合开关、端口、非文件类参数
                </span>
                <span v-else>
                  配置文件：按挂载路径写入文件，适合 application.yaml、datasource.toml 等
                </span>
              </template>
            </a-form-item>

            <template v-if="form.kind === 'env'">
              <h3 class="section-title">环境变量</h3>
              <p class="section-hint">
                每条记录对应一个环境变量 Key。敏感值请选「Secret 引用」，避免明文落库；禁用的条目不会注入部署。
              </p>
              <a-table
                :columns="envColumns"
                :data="form.env_entries"
                :pagination="false"
                row-key="_key"
                size="small"
              >
                <template #key="{ record }">
                  <a-input v-model="record.key" placeholder="KEY" allow-clear />
                </template>
                <template #remark="{ record }">
                  <a-input
                    v-model="record.remark"
                    placeholder="配置项说明，便于协作理解用途"
                    allow-clear
                  />
                </template>
                <template #value_mode="{ record }">
                  <a-select v-model="record.value_mode" style="width: 140px">
                    <a-option
                      v-for="opt in CONFIG_VALUE_MODE_OPTIONS"
                      :key="opt.value"
                      :value="opt.value"
                    >
                      {{ opt.label }}
                    </a-option>
                  </a-select>
                </template>
                <template #value="{ record }">
                  <template v-if="record.value_mode === 'secret'">
                    <a-select
                      v-model="record.secret_name"
                      allow-search
                      allow-clear
                      :loading="secretsLoading"
                      placeholder="选择 Secret"
                      @popup-visible-change="(v) => v && loadSecrets()"
                    >
                      <a-option
                        v-for="s in secretOptions"
                        :key="s.id"
                        :value="s.secret_name"
                        :label="s.secret_name"
                      />
                    </a-select>
                    <div v-if="secretAuthHint(record.secret_name)" class="secret-auth-hint">
                      {{ secretAuthHint(record.secret_name) }}
                    </div>
                  </template>
                  <a-input
                    v-else
                    v-model="record.value"
                    placeholder="明文值"
                    allow-clear
                  />
                </template>
                <template #enabled="{ record }">
                  <a-switch v-model="record.enabled" />
                </template>
                <template #ops="{ rowIndex }">
                  <a-button type="text" status="danger" @click="removeEnvEntry(rowIndex)">
                    <template #icon><icon-delete /></template>
                  </a-button>
                </template>
              </a-table>
              <div class="env-toolbar">
                <a-button type="dashed" long @click="addEnvEntry">
                  <template #icon><icon-plus /></template>
                  添加条目
                </a-button>
              </div>
            </template>

            <template v-else>
              <h3 class="section-title">文件内容</h3>
              <p class="section-hint">
                一个配置块可包含多个文件，适合 Nginx、Lua 插件等需要多配置文件的场景（同一块内格式必须一致）；密码等敏感信息用
                <code>${secret:name}</code> 占位，部署时由平台替换。
              </p>
              <div class="form-grid">
                <a-form-item
                  label="格式"
                  class="is-full"
                  tooltip="选择后编辑器启用对应语法高亮与校验；Nginx 格式支持多文件块"
                >
                  <a-select
                    v-model="form.file_format"
                    :trigger-props="catalogSelectTriggerProps"
                  >
                    <a-option
                      v-for="opt in CONFIG_FILE_FORMAT_OPTIONS"
                      :key="opt.value"
                      :value="opt.value"
                      :label="opt.label"
                    >
                      <div class="catalog-opt">
                        <span class="catalog-opt-title">{{ opt.label }}</span>
                        <span v-if="catalogOptionDesc(opt)" class="catalog-opt-desc">
                          {{ catalogOptionDesc(opt) }}
                        </span>
                      </div>
                    </a-option>
                  </a-select>
                </a-form-item>
                <a-form-item label="配置文件" class="is-full">
                  <ConfigFileEntriesEditor
                    ref="fileEntriesEditorRef"
                    v-model="form.file_entries"
                    :format="form.file_format"
                  />
                  <template #extra>
                    每个文件独立设置挂载路径与权限；工具栏支持搜索、复制、凭证引用；保存前自动校验语法
                  </template>
                </a-form-item>
              </div>
            </template>

            <a-form-item
              v-if="editMode"
              label="变更说明"
              tooltip="简要记录本次修改原因，写入版本历史，便于审计与回滚判断"
            >
              <a-input v-model="form.change_summary" allow-clear placeholder="例：调整数据库连接池大小" />
            </a-form-item>
          </a-form>
        </div>
      </div>
    </a-spin>
  </div>
</template>

<script setup>
import { computed, defineAsyncComponent, onMounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Message } from '@arco-design/web-vue'
import { IconLeft, IconPlus, IconDelete } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import PermAction from '@/components/PermAction.vue'
import { useFootprintBack } from '@/composables/useFootprintBack'
import {
  CONFIG_BLOCK_KIND_OPTIONS,
  CONFIG_BLOCK_SHARE_SCOPE_OPTIONS,
  CONFIG_BLOCK_WRITE_MODE_OPTIONS,
  CONFIG_FILE_FORMAT_OPTIONS,
  CONFIG_FILE_MODE_OPTIONS,
  CONFIG_VALUE_MODE_OPTIONS,
  configBlockKindLabel,
  configBlockVisibilityLabel,
  ensureDeployConfigCatalog,
} from '@/utils/deployConfig'

const ConfigFileEntriesEditor = defineAsyncComponent(
  () => import('@/components/ConfigFileEntriesEditor.vue'),
)

const route = useRoute()
const router = useRouter()

const editMode = computed(
  () =>
    route.name === 'ConfigBlockEdit' ||
    route.name === 'DeployUnitConfigBlockEdit' ||
    !!route.params.blockId,
)
const blockId = computed(() => String(route.params.blockId || (editMode.value ? route.params.id : '') || ''))
const unitIdFromRoute = computed(() => {
  if (
    route.name === 'DeployUnitConfigBlockCreate' ||
    route.name === 'DeployUnitConfigBlockEdit'
  ) {
    return String(route.params.id || '')
  }
  return String(route.query.owner_deploy_unit_id || '')
})
const isPrivateCreate = computed(
  () =>
    route.name === 'DeployUnitConfigBlockCreate' ||
    route.query.visibility === 'private' ||
    !!route.query.owner_deploy_unit_id,
)
const isPrivate = computed(() => form.visibility === 'private')
const presetEnvId = computed(() => String(route.query.environment_id || ''))

const fallback = computed(() => {
  if (route.name === 'DeployUnitConfigBlockCreate' || route.name === 'DeployUnitConfigBlockEdit') {
    return {
      name: 'DeployUnitConfigManage',
      params: { id: route.params.id },
    }
  }
  if (editMode.value && blockId.value) {
    return { name: 'ConfigBlockDetail', params: { id: blockId.value } }
  }
  return { name: 'ConfigBlockManage' }
})
const { goBack } = useFootprintBack(fallback)

const loading = ref(false)
const submitting = ref(false)
const envsLoading = ref(false)
const servicesLoading = ref(false)
const secretsLoading = ref(false)
const envOptions = ref([])
const serviceOptions = ref([])
const secretOptions = ref([])
const baseRevision = ref(null)
const fileEntriesEditorRef = ref(null)
const configPolicy = ref(null)

const catalogSelectTriggerProps = {
  contentClass: 'config-block-catalog-select-dropdown',
}

const catalogOptionDesc = (opt) =>
  String(opt?.description || opt?.hint || opt?.detail || '').trim()

const requireServiceScopeOnCreate = computed(
  () =>
    !isPrivate.value &&
    !editMode.value &&
    !!configPolicy.value?.require_service_scope_on_create,
)

const availableShareScopeOptions = computed(() => {
  const opts = CONFIG_BLOCK_SHARE_SCOPE_OPTIONS || []
  if (requireServiceScopeOnCreate.value) {
    return opts.filter((o) => o.value === 'services')
  }
  return opts
})

const applyConfigPolicy = (policy) => {
  configPolicy.value = policy || null
  if (isPrivate.value || editMode.value) return
  if (policy?.require_service_scope_on_create) {
    form.share_scope = 'services'
    loadServices()
  }
  if (policy?.public_write_mode_default && form.write_mode === 'open') {
    form.write_mode = policy.public_write_mode_default
  }
}

const loadConfigPolicy = async (environmentId) => {
  const envId = String(environmentId || '').trim()
  if (!envId || isPrivate.value) {
    configPolicy.value = null
    return
  }
  try {
    const policy = await API.mdeploy.ConfigPolicyEffective({ environment_id: envId })
    applyConfigPolicy(policy)
  } catch {
    configPolicy.value = null
  }
}

const form = reactive({
  environment_id: undefined,
  name: '',
  display_name: '',
  description: '',
  kind: 'env',
  visibility: 'public',
  owner_deploy_unit_id: '',
  share_scope: 'namespace',
  service_ids: [],
  write_mode: 'open',
  maintainers: [],
  file_format: 'text',
  file_content: '',
  file_entries: [],
  default_mount_path: '',
  file_mode: '0644',
  env_entries: [],
  change_summary: '',
})

const heroTitle = computed(() => {
  if (editMode.value) return form.display_name || form.name || '编辑配置块'
  return isPrivate.value ? '新建私有配置' : '新建公共配置'
})

watch(
  () => form.environment_id,
  (envId) => {
    if (!editMode.value && !isPrivate.value) {
      loadConfigPolicy(envId)
    }
  },
)

watch(
  () => [form.kind, form.name, form.file_format],
  () => {
    if (form.kind !== 'file' || editMode.value) return
    if (!form.file_entries.length) {
      form.file_entries = [{ mount_path: '', file_mode: '0644', content: '' }]
    }
    const name = String(form.name || '').trim()
    const first = form.file_entries[0]
    if (!first || first.mount_path) return
    if (form.file_format === 'nginx') {
      first.mount_path = '/etc/nginx/nginx.conf'
    } else if (form.file_format === 'lua') {
      first.mount_path = '/usr/local/apisix/apisix/plugins/my-plugin.lua'
    } else if (name) {
      first.mount_path = `/etc/app/${name}`
    }
  },
)

const envColumns = [
  { title: 'Key', slotName: 'key', width: 160 },
  { title: '说明', slotName: 'remark', minWidth: 180 },
  { title: '模式', slotName: 'value_mode', width: 140 },
  { title: '值 / Secret', slotName: 'value', minWidth: 180 },
  { title: '启用', slotName: 'enabled', width: 80 },
  { title: '', slotName: 'ops', width: 56, align: 'center' },
]

let envSeq = 0
const nextEnvKey = () => {
  envSeq += 1
  return `e-${envSeq}`
}

const addEnvEntry = () => {
  form.env_entries.push({
    _key: nextEnvKey(),
    key: '',
    value_mode: 'plain',
    value: '',
    secret_name: '',
    enabled: true,
    remark: '',
  })
}

const removeEnvEntry = (index) => {
  form.env_entries.splice(index, 1)
}

const loadEnvs = async () => {
  envsLoading.value = true
  try {
    const resp = await API.cmdb.EnvironmentList({ page_size: 200, page_number: 1 })
    envOptions.value = resp?.items || []
  } catch {
    envOptions.value = []
  } finally {
    envsLoading.value = false
  }
}

const loadServices = async () => {
  if (serviceOptions.value.length) return
  servicesLoading.value = true
  try {
    const apps = await API.flow.ApplicationList({ page_size: 100, page_number: 1 })
    const items = []
    for (const app of apps?.items || []) {
      const svcs = await API.flow.AppServiceList(app.id, { page_size: 100, page_number: 1 })
      for (const s of svcs?.items || []) {
        items.push({ ...s, app_name: app.name || app.display_name || app.id })
      }
    }
    serviceOptions.value = items
  } catch {
    serviceOptions.value = []
  } finally {
    servicesLoading.value = false
  }
}

const loadSecrets = async () => {
  if (secretOptions.value.length) return
  secretsLoading.value = true
  try {
    const resp = await API.flow.SecretList({ page_size: 200, page_number: 1, domain: 'ops' })
    secretOptions.value = resp?.items || []
  } catch {
    secretOptions.value = []
  } finally {
    secretsLoading.value = false
  }
}

const secretAuthHint = (secretName) => {
  const name = String(secretName || '').trim()
  if (!name) return ''
  const sec = (secretOptions.value || []).find((s) => s.secret_name === name)
  if (!sec) return ''
  const domain = String(sec.domain || 'ops').toLowerCase()
  if (domain && domain !== 'ops') {
    return `域不匹配：该 Secret 属于 ${domain}，配置注入期望 ops，部署时将被拒绝。`
  }
  const mode = String(sec.access_policy?.mode || '').toLowerCase()
  const rules = sec.access_policy?.rules || []
  if (mode === 'allowlist' && rules.length === 0 && !sec.owner_service_account_id) {
    return '访问白名单为空：请先在 Secret「访问策略」授权应用/部署单元，否则部署取密会失败。'
  }
  const hasAppOrUnit = rules.some((r) => {
    const k = String(r.resource_kind || '').toLowerCase()
    return k === 'application' || k === 'deploy_unit'
  })
  if (mode === 'allowlist' && rules.length && !hasAppOrUnit && !sec.owner_service_account_id) {
    return '访问策略未包含 application/deploy_unit：部署时可能因未授权被拒绝。'
  }
  return ''
}

const normalizeEntries = (entries) =>
  (entries || []).map((e) => ({
    _key: nextEnvKey(),
    key: e.key || '',
    value_mode: e.value_mode || 'plain',
    value: e.value || '',
    secret_name: e.secret_name || '',
    enabled: e.enabled !== false,
    remark: e.remark || '',
  }))

const normalizeFileEntries = (entries, fallback) => {
  if (entries?.length) {
    return entries.map((e) => ({
      mount_path: e.mount_path || '',
      file_mode: e.file_mode || '0644',
      content: e.content || '',
    }))
  }
  if (fallback?.file_content) {
    return [{
      mount_path: fallback.default_mount_path || '',
      file_mode: fallback.file_mode || '0644',
      content: fallback.file_content || '',
    }]
  }
  return [{ mount_path: '', file_mode: '0644', content: '' }]
}

const buildFilePayload = () => {
  const entries = (form.file_entries || [])
    .filter((e) => String(e.mount_path || '').trim())
    .map((e) => ({
      mount_path: String(e.mount_path).trim(),
      file_mode: e.file_mode || '0644',
      content: e.content || '',
    }))
  const first = entries[0] || {}
  return {
    file_entries: entries,
    file_content: first.content || '',
    default_mount_path: first.mount_path || '',
    file_mode: first.file_mode || '0644',
  }
}

const loadDetail = async () => {
  if (!editMode.value || !blockId.value) return
  loading.value = true
  try {
    const data = await API.mdeploy.ConfigBlockDetail(blockId.value)
    form.environment_id = data.environment_id
    form.name = data.name
    form.display_name = data.display_name || ''
    form.description = data.description || ''
    form.kind = data.kind || 'env'
    form.visibility = data.visibility || 'public'
    form.owner_deploy_unit_id = data.owner_deploy_unit_id || ''
    form.share_scope = data.share_scope || 'namespace'
    form.service_ids = data.service_ids || []
    form.write_mode = data.write_mode || 'open'
    form.maintainers = data.maintainers || []
    form.file_format = data.file_format || 'text'
    form.file_content = data.file_content || ''
    form.file_entries = normalizeFileEntries(data.file_entries, data)
    form.default_mount_path = data.default_mount_path || ''
    form.file_mode = data.file_mode || '0644'
    form.env_entries = normalizeEntries(data.env_entries)
    baseRevision.value = data.revision ?? null
    if (form.kind === 'env' && !form.env_entries.length) addEnvEntry()
    if (form.kind === 'file' && !form.file_entries.length) {
      form.file_entries = [{ mount_path: '', file_mode: '0644', content: '' }]
    }
  } catch (e) {
    Message.error(e?.message || '加载失败')
  } finally {
    loading.value = false
  }
}

const buildEnvPayload = () =>
  form.env_entries
    .filter((e) => String(e.key || '').trim())
    .map((e) => ({
      key: String(e.key).trim(),
      value_mode: e.value_mode || 'plain',
      value: e.value_mode === 'secret' ? '' : e.value || '',
      secret_name: e.value_mode === 'secret' ? String(e.secret_name || '').trim() : '',
      enabled: e.enabled !== false,
      remark: e.remark || '',
    }))

const submitBlockReason = computed(() => {
  if (!form.environment_id) return '请选择环境'
  if (!editMode.value && !String(form.name || '').trim()) return '请填写名称'
  if (form.kind === 'env') {
    for (const e of form.env_entries || []) {
      const key = String(e.key || '').trim()
      if (!key) continue
      if (e.value_mode === 'secret' && !String(e.secret_name || '').trim()) {
        return `条目 ${key} 请选择 Secret`
      }
      if (e.value_mode === 'secret') {
        const hint = secretAuthHint(e.secret_name)
        if (hint.includes('白名单为空') || hint.includes('域不匹配')) {
          return `条目 ${key}：${hint}`
        }
      }
    }
  } else if (form.kind === 'file') {
    const err = fileEntriesEditorRef.value?.getFirstError?.()
    if (err) return err
    const paths = new Set()
    for (const e of form.file_entries || []) {
      const p = String(e.mount_path || '').trim()
      if (!p) continue
      if (paths.has(p)) return `挂载路径重复：${p}`
      paths.add(p)
    }
  }
  if (!isPrivate.value && requireServiceScopeOnCreate.value && form.share_scope !== 'services') {
    return '本环境要求公共配置使用「指定服务」共享范围'
  }
  if (!isPrivate.value && form.share_scope === 'services' && !(form.service_ids || []).length) {
    return '请选择可挂载的服务'
  }
  if (!isPrivate.value && form.write_mode === 'maintainers' && !(form.maintainers || []).length) {
    return '请填写维护人'
  }
  return ''
})

const handleSubmit = async () => {
  if (submitBlockReason.value) {
    Message.warning(submitBlockReason.value)
    return
  }
  if (form.kind === 'file' && !fileEntriesEditorRef.value?.validate?.()) {
    Message.warning(fileEntriesEditorRef.value?.getFirstError?.() || '文件配置有误')
    return
  }

  submitting.value = true
  try {
    const filePayload = form.kind === 'file' ? buildFilePayload() : null
    if (editMode.value) {
      if (!isPrivate.value) {
        await API.mdeploy.UpdateConfigBlockMeta(blockId.value, {
          config_block_id: blockId.value,
          display_name: form.display_name,
          description: form.description,
          share_scope: form.share_scope,
          service_ids: form.share_scope === 'services' ? form.service_ids : [],
          write_mode: form.write_mode,
          maintainers: form.write_mode === 'maintainers' ? form.maintainers : [],
          default_mount_path: filePayload?.default_mount_path || undefined,
          file_mode: filePayload?.file_mode || undefined,
        })
      } else {
        await API.mdeploy.UpdateConfigBlockMeta(blockId.value, {
          config_block_id: blockId.value,
          display_name: form.display_name,
          description: form.description,
          default_mount_path: filePayload?.default_mount_path || undefined,
          file_mode: filePayload?.file_mode || undefined,
        })
      }
      await API.mdeploy.UpdateConfigBlock(blockId.value, {
        config_block_id: blockId.value,
        base_revision: baseRevision.value,
        change_summary: form.change_summary || undefined,
        file_format: form.kind === 'file' ? form.file_format : undefined,
        file_content: filePayload?.file_content,
        file_entries: filePayload?.file_entries,
        env_entries: form.kind === 'env' ? buildEnvPayload() : undefined,
      })
      Message.success('已保存并升版')
      if (isPrivate.value && unitIdFromRoute.value) {
        router.push({
          name: 'DeployUnitConfigManage',
          params: { id: unitIdFromRoute.value },
        })
      } else {
        router.push({ name: 'ConfigBlockDetail', params: { id: blockId.value } })
      }
    } else {
      const payload = {
        environment_id: form.environment_id,
        name: String(form.name).trim(),
        display_name: form.display_name || undefined,
        description: form.description || undefined,
        kind: form.kind,
        visibility: form.visibility,
      }
      if (form.visibility === 'private') {
        payload.owner_deploy_unit_id =
          form.owner_deploy_unit_id || unitIdFromRoute.value
      } else {
        payload.share_scope = form.share_scope
        payload.service_ids = form.share_scope === 'services' ? form.service_ids : []
        payload.write_mode = form.write_mode
        payload.maintainers = form.write_mode === 'maintainers' ? form.maintainers : []
      }
      if (form.kind === 'env') {
        payload.env_entries = buildEnvPayload()
      } else {
        Object.assign(payload, filePayload, { file_format: form.file_format || 'text' })
      }
      const created = await API.mdeploy.CreateConfigBlock(payload)
      Message.success('已创建')
      if (form.visibility === 'private') {
        const uid = form.owner_deploy_unit_id || unitIdFromRoute.value
        // 创建后自动关联到单元
        try {
          await API.mdeploy.CreateAttachment({
            deploy_unit_id: uid,
            config_block_id: created.id,
            enabled: true,
            sort_order: 0,
            mount_path:
              form.kind === 'file'
                ? String(filePayload?.default_mount_path || `/etc/app/${created.name}`).trim()
                : undefined,
          })
        } catch (attachErr) {
          Message.warning(attachErr?.message || '配置已创建，但自动关联失败，请手动关联')
        }
        router.push({
          name: 'DeployUnitConfigManage',
          params: { id: uid },
        })
      } else {
        router.push({ name: 'ConfigBlockDetail', params: { id: created.id } })
      }
    }
  } catch {
    // 请求错误已由 API 拦截器提示
  } finally {
    submitting.value = false
  }
}

onMounted(async () => {
  await ensureDeployConfigCatalog(true)
  await loadEnvs()
  if (isPrivateCreate.value || route.name === 'DeployUnitConfigBlockCreate') {
    form.visibility = 'private'
    form.owner_deploy_unit_id = unitIdFromRoute.value
    if (presetEnvId.value) {
      form.environment_id = presetEnvId.value
    } else if (form.owner_deploy_unit_id) {
      try {
        const unit = await API.mdeploy.DeployUnitDetail(form.owner_deploy_unit_id)
        form.environment_id = unit.environment_id
      } catch {
        /* ignore */
      }
    }
  } else if (presetEnvId.value) {
    form.environment_id = presetEnvId.value
    form.visibility = 'public'
  }
  if (!editMode.value && form.kind === 'env' && !form.env_entries.length) {
    addEnvEntry()
  }
  await loadDetail()
  if (!editMode.value && !isPrivate.value && form.environment_id) {
    await loadConfigPolicy(form.environment_id)
  }
})
</script>

<style scoped>
.form-spin {
  display: block;
  width: 100%;
}
.section-title {
  margin: 0 0 8px;
  font-size: 15px;
  font-weight: 600;
}
.section-hint {
  margin: 0 0 14px;
  font-size: 13px;
  line-height: 1.6;
  color: var(--color-text-3);
}
.policy-alert {
  margin: 0 0 14px;
}
.section-hint code {
  padding: 1px 5px;
  font-size: 12px;
  background: var(--color-fill-2);
  border: 1px solid var(--color-border-2);
}
.kind-switch {
  margin: 20px 0 16px;
  padding-top: 20px;
  border-top: 1px solid var(--color-border-2);
}
.catalog-opt {
  display: flex;
  flex-direction: column;
  gap: 3px;
  padding: 1px 0;
  line-height: 1.4;
  white-space: normal;
}
.catalog-opt-title {
  font-size: 13px;
  font-weight: 500;
  color: var(--color-text-1);
}
.catalog-opt-desc {
  font-size: 12px;
  line-height: 1.5;
  color: var(--color-text-3);
}
.form-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 0 16px;
  margin-bottom: 8px;
}
.form-grid :deep(.is-full),
.form-grid .is-full {
  grid-column: 1 / -1;
}
.env-toolbar {
  margin-top: 12px;
}
.option-muted {
  margin-left: 8px;
  color: var(--color-text-3);
  font-size: 12px;
}
.secret-auth-hint {
  margin-top: 6px;
  color: rgb(var(--orange-6));
  font-size: 12px;
  line-height: 1.4;
}
@media (max-width: 900px) {
  .form-grid {
    grid-template-columns: 1fr;
  }
}
</style>

<style>
/* Select 下拉 teleport 到 body，需非 scoped */
.config-block-catalog-select-dropdown {
  min-width: 320px !important;
  max-width: 480px;
  padding: 4px 0;
}
.config-block-catalog-select-dropdown .arco-select-option {
  height: auto !important;
  min-height: 36px;
  line-height: 1.4;
  padding: 8px 12px !important;
  align-items: flex-start;
}
.config-block-catalog-select-dropdown .arco-select-option-content {
  width: 100%;
  white-space: normal;
}
.config-block-catalog-select-dropdown .arco-select-option-selected {
  background: rgba(var(--primary-6), 0.08);
}
.config-block-catalog-select-dropdown .arco-select-option-selected .catalog-opt-title {
  color: rgb(var(--primary-6));
}
</style>
