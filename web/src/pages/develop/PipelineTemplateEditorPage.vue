<template>
  <div class="detail-hero-page page-container pipeline-editor-page">
    <a-spin :loading="bootLoading" class="editor-spin">
      <section class="detail-hero">
        <a-button type="text" class="detail-hero-back" @click="goBack">
          <template #icon><icon-left /></template>
        </a-button>
        <div class="detail-hero-main">
          <div class="detail-hero-title-row">
            <h1 class="detail-hero-title">{{ pageTitle }}</h1>
            <a-tag :color="isEditMode ? 'green' : 'arcoblue'" size="medium">
              {{ isEditMode ? '编辑编排' : '新建编排' }}
            </a-tag>
            <a-tag color="gray" size="medium">{{ nodes.length }} 步骤</a-tag>
            <a-tag v-if="form.fork_meta" color="purple" size="medium">平台冻结</a-tag>
          </div>
          <p class="detail-hero-desc">
            从左侧插件货架挑选步骤，拖拽连线编排 DAG；右侧配置 Agent 环境与入参
          </p>
        </div>
        <div class="detail-hero-actions">
          <a-button :disabled="!nodes.length" @click="openBulkEnvPicker">
            统一 Agent 环境
          </a-button>
          <a-button @click="goBack">取消</a-button>
          <PermAction code="flow.template:manage">
            <template #default="{ disabled }">
              <a-tooltip v-if="disabled" content="无模板管理权限">
                <span class="disabled-btn-wrap">
                  <a-button type="primary" disabled :loading="saving">
                    保存模板
                  </a-button>
                </span>
              </a-tooltip>
              <a-button
                v-else
                type="primary"
                :loading="saving"
                @click="handleSave"
              >
                保存模板
              </a-button>
            </template>
          </PermAction>
        </div>
      </section>

      <a-alert
        v-if="form.fork_meta"
        type="info"
        show-icon
        class="import-checklist"
      >
        本模板由平台 Fork：带「平台冻结」标记的步骤可删不可改体；新增步骤仅本空间 Agent。开启平台选人后，冻结步可「使用平台 CI Runner」。
      </a-alert>

      <a-alert
        v-if="importChecklistVisible"
        type="warning"
        show-icon
        closable
        class="import-checklist"
        @close="importChecklistVisible = false"
      >
        <template #title>导入检查清单</template>
        <ul class="import-checklist-list">
          <li>
            当前步骤 Agent 环境：
            <code>{{ envSummaryText }}</code>
            —— 请点「统一 Agent 环境」改成实际在线标签（模板默认多为
            <code>dev</code>）
          </li>
          <li>确认插件市场已导入并<strong>发布</strong>模板引用的 Job</li>
          <li>确认 Secret <code>devops_api_token</code>（及可选 <code>registry</code>）已创建</li>
          <li>Agent 主机需已构建对应 Job 镜像（如 <code>make build-go</code>）</li>
        </ul>
      </a-alert>

      <div v-show="!isFullscreen" class="editor-meta page-panel">
        <header class="editor-section-head">
          <div>
            <h3 class="editor-section-title">模板信息</h3>
            <p class="editor-section-desc">名称与权限策略；编排步骤在下方画布完成</p>
          </div>
          <div class="editor-meta-enabled">
            <span class="editor-meta-enabled-label">启用模板</span>
            <a-switch v-model="form.enabled" />
          </div>
        </header>

        <a-form :model="form" layout="vertical" class="meta-form">
          <div class="meta-grid">
            <a-form-item
              field="name"
              label="模板名称"
              required
              class="meta-cell"
            >
              <a-input
                v-model="form.name"
                placeholder="例如：标准 Go 服务构建发布"
                allow-clear
                maxlength="120"
                show-word-limit
              />
            </a-form-item>

            <a-form-item
              field="description"
              label="描述"
              class="meta-cell"
            >
              <a-input
                v-model="form.description"
                placeholder="可选，说明适用场景与使用约束"
                allow-clear
                maxlength="200"
                show-word-limit
              />
            </a-form-item>

            <a-form-item
              field="run_roles"
              label="可运行角色"
              class="meta-cell"
            >
              <a-select
                v-model="form.run_roles"
                placeholder="留空表示空间成员均可运行"
                multiple
                allow-clear
                allow-search
                :loading="roleLoading"
              >
                <a-option
                  v-for="role in roleOptions"
                  :key="role.id || role.name"
                  :value="role.name"
                >
                  {{ role.display_name || role.name }}
                </a-option>
              </a-select>
            </a-form-item>

            <a-form-item
              field="audit_roles"
              label="人审角色"
              class="meta-cell"
              tooltip="放行/重试/终止所需角色；留空则回退「可运行角色」。手动唤醒仍只用可运行角色"
            >
              <a-select
                v-model="form.audit_roles"
                placeholder="留空则与可运行角色相同"
                multiple
                allow-clear
                allow-search
                :loading="roleLoading"
              >
                <a-option
                  v-for="role in roleOptions"
                  :key="`audit-${role.id || role.name}`"
                  :value="role.name"
                >
                  {{ role.display_name || role.name }}
                </a-option>
              </a-select>
            </a-form-item>

            <a-form-item
              field="timeout_second"
              label="整单超时"
              class="meta-cell"
              tooltip="从开始运行起计时；超时后整单失败并取消未完成步骤。0 表示不限制"
            >
              <a-input-number
                v-model="form.timeout_second"
                :min="0"
                :max="604800"
                :step="60"
                placeholder="0 表示不限制"
                style="width: min(100%, 240px)"
              >
                <template #suffix>秒</template>
              </a-input-number>
            </a-form-item>

            <a-form-item
              field="concurrency_group"
              label="并发组"
              class="meta-cell"
              tooltip="同空间同组只允许一条未结束运行。填写后优先生效（覆盖下方锁作用域）。留空则按锁作用域"
            >
              <a-input
                v-model="form.concurrency_group"
                placeholder="留空则按锁作用域"
                allow-clear
                maxlength="100"
              />
            </a-form-item>

            <a-form-item
              field="lock_scope"
              label="锁作用域"
              class="meta-cell"
              tooltip="template=整模板串行；template_app=同模板不同应用可并行（需 labels/params 带 application_id）；有并发组时忽略此项"
            >
              <a-select
                v-model="form.lock_scope"
                :loading="workspaceCatalogLoading"
                allow-clear
                placeholder="按模板串行"
              >
                <a-option
                  v-for="opt in lockScopeOptions"
                  :key="opt.value"
                  :value="opt.value"
                >
                  {{ opt.label }}
                </a-option>
              </a-select>
            </a-form-item>

            <a-form-item
              field="overlap_policy"
              label="撞锁策略"
              class="meta-cell"
              tooltip="forbid=立即拒绝；queue=有界排队；allow=跳过互斥；replace=仅手动可打断持锁（系统触发降级排队）"
            >
              <div class="meta-cell-stack">
                <a-select
                  v-model="form.overlap_policy"
                  :loading="workspaceCatalogLoading"
                  placeholder="拒绝"
                >
                  <a-option
                    v-for="opt in overlapPolicyOptions"
                    :key="opt.value"
                    :value="opt.value"
                  >
                    {{ opt.label }}
                  </a-option>
                </a-select>
                <a-button
                  v-if="webhookAdmissionPreset"
                  type="text"
                  size="small"
                  @click="applyWebhookAdmissionHint"
                >
                  应用 {{ webhookAdmissionPreset.label || 'Webhook 推荐' }}
                </a-button>
              </div>
            </a-form-item>

            <a-form-item
              v-if="form.overlap_policy === 'replace'"
              field="replace_after_gate"
              label="门禁后仍替换"
              class="meta-cell"
              tooltip="关闭后：持锁运行处于待审核/人工门禁时，replace 降级为排队，不打断门禁"
            >
              <a-switch v-model="form.replace_after_gate" />
            </a-form-item>

            <a-form-item
              v-if="form.overlap_policy === 'queue'"
              field="coalesce_policy"
              label="等待合并"
              class="meta-cell"
              tooltip="同指纹等待如何合并：none=各排各的；same_fingerprint=拒绝重复；keep_latest=只留最新（webhook 推荐）"
            >
              <a-select
                v-model="form.coalesce_policy"
                :loading="workspaceCatalogLoading"
                placeholder="不合并"
              >
                <a-option
                  v-for="opt in coalescePolicyOptions"
                  :key="opt.value"
                  :value="opt.value"
                >
                  {{ opt.label }}
                </a-option>
              </a-select>
            </a-form-item>

            <a-form-item
              v-if="form.overlap_policy === 'queue' && form.coalesce_policy && form.coalesce_policy !== 'none'"
              field="coalesce_dims"
              label="合并指纹维度"
              class="meta-cell"
              tooltip="参与指纹的 labels/params 键；空则用平台默认 application_id/git_ref/commit_sha"
            >
              <a-select
                v-model="form.coalesce_dims"
                multiple
                allow-create
                allow-clear
                placeholder="默认维度"
              >
                <a-option
                  v-for="d in coalesceDimPresets"
                  :key="d"
                  :value="d"
                >
                  {{ d }}
                </a-option>
              </a-select>
            </a-form-item>

            <a-form-item
              v-if="form.overlap_policy === 'queue'"
              field="max_admission_waiting"
              label="同锁等待上限"
              class="meta-cell"
              tooltip="0=平台默认（通常 20）；不可超过全局 per-key cap"
            >
              <a-input-number
                v-model="form.max_admission_waiting"
                :min="0"
                :max="20"
                placeholder="0=默认"
              />
            </a-form-item>

            <a-form-item
              v-if="form.overlap_policy === 'queue'"
              field="admission_wait_sec"
              label="等待时限（秒）"
              class="meta-cell"
              tooltip="0=默认 3600；受全局 cap（通常 86400）钳制"
            >
              <a-input-number
                v-model="form.admission_wait_sec"
                :min="0"
                :max="86400"
                placeholder="0=默认"
              />
            </a-form-item>

            <a-form-item
              field="workspace_backend"
              label="共享目录后端"
              class="meta-cell"
              tooltip="local=本机 SharedDir（硬亲和）；object_storage=对象存储同步（软亲和，可换机）"
            >
              <a-select
                v-model="form.workspace_backend"
                :loading="workspaceCatalogLoading"
                placeholder="本机 SharedDir"
              >
                <a-option
                  v-for="opt in workspaceBackendOptions"
                  :key="opt.value"
                  :value="opt.value"
                >
                  {{ opt.label }}
                </a-option>
              </a-select>
            </a-form-item>

            <a-form-item
              field="workspace_gc"
              label="SharedDir 回收"
              class="meta-cell"
              tooltip="流水线终态后是否删除 Agent 上的 shared/<runId>（及对象存储副本）"
            >
              <a-select
                v-model="form.workspace_gc"
                :loading="workspaceCatalogLoading"
                placeholder="成功后回收"
              >
                <a-option
                  v-for="opt in workspaceGcOptions"
                  :key="opt.value"
                  :value="opt.value"
                >
                  {{ opt.label }}
                </a-option>
              </a-select>
            </a-form-item>

            <a-form-item
              v-if="form.workspace_backend === 'object_storage'"
              field="workspace_object_uri"
              label="对象存储 URI"
              class="meta-cell is-full"
              tooltip="http(s) 前缀；完整对象为 {uri}/{pipeline_run_id}.tar.gz。暂不支持原生 s3://"
            >
              <a-input
                v-model="form.workspace_object_uri"
                placeholder="https://blob.example/shipdeck/ws"
                allow-clear
              />
            </a-form-item>

            <a-form-item
              field="workspace_affinity"
              label="默认共享目录亲和"
              class="meta-cell"
              tooltip="运行级默认；步骤未声明时继承。none=不粘滞；pipeline=同 run sticky"
            >
              <a-select
                v-model="form.workspace_affinity"
                :loading="workspaceCatalogLoading"
                placeholder="不亲和"
              >
                <a-option
                  v-for="opt in workspaceAffinityOptions"
                  :key="opt.value"
                  :value="opt.value"
                  :disabled="String(opt.value || '').includes('<')"
                >
                  {{ opt.label }}
                </a-option>
              </a-select>
            </a-form-item>

            <a-form-item
              field="notify_webhook_url"
              label="告警 Webhook"
              class="meta-cell is-full"
              tooltip="等待中/待审核/整单即将超时时推送；留空则用平台 FLOW_ESCALATION_WEBHOOK_URL。填飞书自定义机器人地址"
            >
              <a-input
                v-model="form.notify_webhook_url"
                placeholder="https://open.feishu.cn/open-apis/bot/v2/hook/..."
                allow-clear
              />
            </a-form-item>
          </div>
        </a-form>
      </div>

      <div v-show="!isFullscreen" class="editor-params page-panel">
        <header class="editor-section-head">
          <div>
            <h3 class="editor-section-title">运行参数</h3>
            <p class="editor-section-desc">
              声明一次运行需填写的变量，供 when 表达式与各步骤引用
            </p>
          </div>
        </header>
        <RunParamsEditor v-model="runParams" mode="define" />
      </div>

      <div
        ref="workspaceRef"
        class="editor-workspace page-panel"
        :class="{ 'is-fullscreen': isFullscreen }"
      >
        <div class="workspace-bar">
          <div class="workspace-bar-title">
            <span class="workspace-bar-mark" aria-hidden="true" />
            <strong>{{ isFullscreen ? pageTitle : '编排画布' }}</strong>
            <a-tag size="small" color="arcoblue">{{ nodes.length }} 步骤</a-tag>
          </div>
          <div class="workspace-bar-actions">
            <div class="ws-tool-group">
              <button type="button" class="ws-tool" :disabled="!nodes.length" @click="openBulkEnvPicker">
                <icon-storage />
                <span>统一环境</span>
              </button>
              <button
                type="button"
                class="ws-tool"
                :disabled="!nodes.length"
                title="按依赖分层：并发并排、流向自上而下"
                @click="autoLayoutCanvas()"
              >
                <icon-mind-mapping />
                <span>自动排布</span>
              </button>
              <button type="button" class="ws-tool" @click="fitCanvas">
                <icon-expand />
                <span>适应画布</span>
              </button>
              <button
                type="button"
                class="ws-tool"
                :class="{ 'is-active': isFullscreen }"
                @click="toggleFullscreen"
              >
                <icon-fullscreen-exit v-if="isFullscreen" />
                <icon-fullscreen v-else />
                <span>{{ isFullscreen ? '退出全屏' : '全屏编排' }}</span>
              </button>
            </div>
            <a-button
              v-if="isFullscreen"
              type="primary"
              class="ws-save"
              :loading="saving"
              @click="handleSave"
            >
              保存模板
            </a-button>
          </div>
        </div>

        <div class="editor-workspace-body">
          <PluginPickerPanel @add="addPlugin" />

          <div
            class="editor-canvas"
            @dragover="onCanvasDragOver"
            @drop="onCanvasDrop"
          >
            <VueFlow
              v-if="!bootLoading"
              :key="graphEpoch"
              :nodes="nodes"
              :edges="edges"
              :node-types="nodeTypes"
              :default-viewport="defaultViewport"
              :min-zoom="0.45"
              :max-zoom="1.6"
              :delete-key-code="null"
              class="pipeline-vue-flow"
              @node-click="onNodeClick"
              @pane-click="selectedNodeId = null"
              @connect="onConnect"
              @node-drag-stop="onNodeDragStop"
            >
              <Background :gap="18" pattern-color="#e5e6eb" />
              <Controls position="bottom-left" :show-fit-view="false" />
              <MiniMap position="bottom-right" pannable zoomable />
              <PipelineFlowBridge ref="flowBridgeRef" />
            </VueFlow>
            <div v-if="!bootLoading && !nodes.length" class="canvas-empty-hint">
              从左侧点击或拖入插件，开始编排流水线
            </div>
          </div>

          <div class="node-config-shell" :class="{ collapsed: configCollapsed }">
            <button
              type="button"
              class="node-config-toggle"
              :title="configCollapsed ? '展开步骤配置' : '收起步骤配置'"
              @click="configCollapsed = !configCollapsed"
            >
              <icon-right v-if="configCollapsed" />
              <icon-left v-else />
            </button>
            <div v-show="!configCollapsed" class="node-config-scroll">
              <NodeConfigPanel
                :key="selectedNodeId || 'empty'"
                :node="selectedNode"
                @update="updateNodeData"
                @remove="confirmRemoveNode"
              />
            </div>
          </div>
        </div>
      </div>

      <AgentEnvPickerModal
        v-model:visible="bulkEnvModalVisible"
        :model-value="bulkEnvDraft"
        @update:model-value="(v) => (bulkEnvDraft = v || '')"
        @confirm="applyBulkEnv"
      />
    </a-spin>
  </div>
</template>

<script setup>
import { computed, markRaw, ref, reactive, onMounted, onBeforeUnmount, provide, nextTick } from 'vue'
import { useRoute } from 'vue-router'
import { Message, Modal } from '@arco-design/web-vue'
import {
  IconLeft,
  IconRight,
  IconExpand,
  IconFullscreen,
  IconFullscreenExit,
  IconStorage,
  IconMindMapping,
} from '@arco-design/web-vue/es/icon'
import { VueFlow } from '@vue-flow/core'
import { Background } from '@vue-flow/background'
import { Controls } from '@vue-flow/controls'
import { MiniMap } from '@vue-flow/minimap'
import '@vue-flow/core/dist/style.css'
import '@vue-flow/core/dist/theme-default.css'
import '@vue-flow/controls/dist/style.css'
import '@vue-flow/minimap/dist/style.css'

import API from '@/api'
import PermAction from '@/components/PermAction.vue'
import AgentEnvPickerModal from '@/components/AgentEnvPickerModal.vue'
import { useFootprintBack } from '@/composables/useFootprintBack'
import PluginPickerPanel from './pipeline/PluginPickerPanel.vue'
import PluginFlowNode from './pipeline/PluginFlowNode.vue'
import NodeConfigPanel from './pipeline/NodeConfigPanel.vue'
import PipelineFlowBridge from './pipeline/PipelineFlowBridge.vue'
import RunParamsEditor from '@/components/RunParamsEditor.vue'
import {
  flowToTasks,
  tasksToEditorFlow,
} from '@/utils/pipelineTemplate'
import { takePipelineImportDraft } from '@/utils/pipelineImportExport'
import { ensurePipelineTaskCatalog } from '@/utils/pipelineTask'
import { EDITOR_OVERLAY_KEY } from '@/composables/useEditorOverlay'
import { usePipelineFlowEditor } from './pipeline/usePipelineFlowEditor'

const route = useRoute()
const { goBack } = useFootprintBack({ name: 'PipelineManage' })

const isEditMode = computed(() => route.name === 'PipelineTemplateEdit')
const editId = computed(() => (isEditMode.value ? String(route.params.id || '') : ''))
const pageTitle = computed(() => form.name || (isEditMode.value ? '编辑流水线模板' : '新建流水线模板'))

const bootLoading = ref(route.name === 'PipelineTemplateEdit')
/** 结构变更时递增，重挂 VueFlow；视口由 defaultViewport 保留，避免自动 fit 晃动 */
const graphEpoch = ref(0)
const defaultViewport = ref({ x: 0, y: 0, zoom: 0.9 })
const saving = ref(false)
const isFullscreen = ref(false)
/** 默认收起右侧配置，给 DAG 画布留宽；点选节点时再展开 */
const configCollapsed = ref(true)
const importChecklistVisible = ref(false)
const bulkEnvModalVisible = ref(false)
const bulkEnvDraft = ref('')
const workspaceRef = ref(null)
const flowBridgeRef = ref(null)
const nodes = ref([])
const edges = ref([])
const selectedNodeId = ref(null)

const form = reactive({
  name: '',
  description: '',
  enabled: true,
  catalog: '*',
  sub_catalog: [],
  strict: false,
  run_roles: [],
  audit_roles: [],
  notify_webhook_url: '',
  timeout_second: 0,
  concurrency_group: '',
  lock_scope: '',
  overlap_policy: 'forbid',
  coalesce_policy: 'none',
  coalesce_dims: [],
  max_admission_waiting: 0,
  admission_wait_sec: 0,
  replace_after_gate: true,
  workspace_backend: 'local',
  workspace_gc: 'on_success',
  workspace_object_uri: '',
  workspace_affinity: 'none',
  labels: {},
  extras: {},
  fork_meta: null,
})

const runParams = ref([])
const roleOptions = ref([])
const roleLoading = ref(false)
const workspaceCatalogLoading = ref(false)
const lockScopeOptions = ref([
  { value: 'template', label: '按模板' },
  { value: 'group', label: '按并发组' },
  { value: 'template_app', label: '按模板+应用' },
])
const overlapPolicyOptions = ref([
  { value: 'forbid', label: '拒绝' },
  { value: 'queue', label: '排队等待' },
  { value: 'allow', label: '允许并行' },
  { value: 'replace', label: '替换进行中' },
])
const coalescePolicyOptions = ref([
  { value: 'none', label: '不合并' },
  { value: 'same_fingerprint', label: '同指纹拒绝重复' },
  { value: 'keep_latest', label: '同指纹只留最新' },
])
const coalesceDimPresets = ref([
  'application_id',
  'git_ref',
  'commit_sha',
  'service_id',
  'blueprint_entity',
  'params_hash',
])
const admissionPresets = ref([])
const webhookAdmissionPreset = computed(
  () =>
    (admissionPresets.value || []).find((p) => String(p?.value || '') === 'webhook') ||
    (admissionPresets.value || [])[0] ||
    null,
)
const workspaceBackendOptions = ref([
  { value: 'local', label: '本机 SharedDir' },
  { value: 'object_storage', label: '对象存储' },
])
const workspaceGcOptions = ref([
  { value: 'on_success', label: '成功后回收' },
  { value: 'on_terminal', label: '终态后回收' },
  { value: 'retain', label: '保留不回收' },
])
const workspaceAffinityOptions = ref([
  { value: 'none', label: '不亲和' },
  { value: 'pipeline', label: '流水线粘滞' },
])

const nodeTypes = {
  plugin: markRaw(PluginFlowNode),
}

const selectedNode = computed(() =>
  nodes.value.find((n) => n.id === selectedNodeId.value) || null,
)

const envSummaryText = computed(() => {
  const set = new Set()
  for (const n of nodes.value) {
    const env = String(n.data?.env_name || '').trim()
    set.add(env || '（未设置）')
  }
  return [...set].join('、') || '（无步骤）'
})

provide(EDITOR_OVERLAY_KEY, {
  isFullscreen,
  getPopupContainer: () => workspaceRef.value || document.body,
})

const {
  addPlugin,
  removeNode,
  onConnect,
  onNodeDragStop,
  updateNodeData,
  onNodeClick,
  dropAtClientPoint,
  fitCanvas,
  autoLayoutCanvas,
  dispose: disposeFlowEditor,
} = usePipelineFlowEditor({
  nodes,
  edges,
  selectedNodeId,
  graphEpoch,
  configCollapsed,
  getBridge: () => flowBridgeRef.value,
  defaultViewport,
})

const confirmRemoveNode = (id) => {
  const node = nodes.value.find((n) => n.id === id)
  if (!node) return
  if (node.data?.frozen) {
    Modal.confirm({
      title: '删除平台冻结步？',
      content:
        '删除后该步将失去平台 CI Runner 资格快照中的对应项；可继续编排本空间步骤。此操作保存后生效。',
      okText: '删除',
      okButtonProps: { status: 'danger' },
      onOk: () => removeNode(id),
    })
    return
  }
  removeNode(id)
}

const openBulkEnvPicker = () => {
  if (!nodes.value.length) {
    Message.warning('请先添加步骤')
    return
  }
  const first = String(nodes.value[0]?.data?.env_name || '').trim()
  bulkEnvDraft.value = first
  bulkEnvModalVisible.value = true
}

const applyBulkEnv = (picked) => {
  const env = String(picked || bulkEnvDraft.value || '').trim()
  if (!env) {
    Message.warning('请选择 Agent 环境')
    return
  }
  let applied = 0
  let skipped = 0
  for (const n of nodes.value) {
    if (n.data?.frozen) {
      skipped += 1
      continue
    }
    updateNodeData(n.id, { env_name: env })
    applied += 1
  }
  if (!applied) {
    Message.warning('所选步骤均为平台冻结步，不可批量改环境')
    return
  }
  const skipHint = skipped ? `（跳过 ${skipped} 个冻结步）` : ''
  Message.success(`已将 ${applied} 个步骤的 Agent 环境设为「${env}」${skipHint}`)
  importChecklistVisible.value = false
}

const onCanvasDragOver = (event) => {
  event.preventDefault()
  if (event.dataTransfer) {
    event.dataTransfer.dropEffect = 'copy'
  }
}

const onCanvasDrop = (event) => {
  event.preventDefault()
  const raw = event.dataTransfer.getData('application/pipeline-plugin')
  if (!raw) return
  try {
    const job = JSON.parse(raw)
    dropAtClientPoint(job, event.clientX, event.clientY)
  } catch {
    Message.error('拖入插件失败')
  }
}

let fullscreenFitObserver = null
let fullscreenFitQuietTimer = null
let fullscreenFitDeadline = null
let fullscreenFitToken = 0

const clearFullscreenFitWatch = () => {
  if (fullscreenFitQuietTimer) {
    window.clearTimeout(fullscreenFitQuietTimer)
    fullscreenFitQuietTimer = null
  }
  if (fullscreenFitDeadline) {
    window.clearTimeout(fullscreenFitDeadline)
    fullscreenFitDeadline = null
  }
  if (fullscreenFitObserver) {
    fullscreenFitObserver.disconnect()
    fullscreenFitObserver = null
  }
}

/**
 * 等全屏/退出后画布容器尺寸真正稳定，再 fit。
 * 过早 fit 会按中间态高度算缩放，最终画面偏小、不居中。
 */
const scheduleFitAfterFullscreen = (active) => {
  clearFullscreenFitWatch()
  const token = ++fullscreenFitToken

  const canvasEl = () =>
    workspaceRef.value?.querySelector?.('.editor-canvas') ||
    workspaceRef.value?.querySelector?.('.pipeline-vue-flow') ||
    workspaceRef.value

  const runFit = () => {
    if (token !== fullscreenFitToken) return
    fitCanvas({
      padding: active ? 0.12 : 0.16,
      duration: 280,
      maxZoom: 1,
      minZoom: 0.2,
    })
  }

  const isReadySize = (el) => {
    if (!el) return false
    const rect = el.getBoundingClientRect()
    if (rect.width < 120 || rect.height < 120) return false
    // 全屏后工作区应接近视口高度；未到位说明布局还在变
    if (active && rect.height < window.innerHeight * 0.72) return false
    return true
  }

  const armQuietFit = () => {
    if (token !== fullscreenFitToken) return
    const el = canvasEl()
    if (!isReadySize(el)) return
    if (fullscreenFitQuietTimer) window.clearTimeout(fullscreenFitQuietTimer)
    // 尺寸不再变化后再等一拍，给 Vue Flow 内部 ResizeObserver 收口
    fullscreenFitQuietTimer = window.setTimeout(() => {
      if (token !== fullscreenFitToken) return
      if (!isReadySize(canvasEl())) return
      clearFullscreenFitWatch()
      requestAnimationFrame(() => {
        requestAnimationFrame(runFit)
      })
    }, 140)
  }

  nextTick(() => {
    if (token !== fullscreenFitToken) return
    const el = canvasEl()
    if (!el || typeof ResizeObserver === 'undefined') {
      fullscreenFitDeadline = window.setTimeout(runFit, 360)
      return
    }

    let lastKey = ''
    fullscreenFitObserver = new ResizeObserver(() => {
      if (token !== fullscreenFitToken) return
      const target = canvasEl()
      if (!target) return
      const rect = target.getBoundingClientRect()
      const key = `${Math.round(rect.width)}x${Math.round(rect.height)}`
      if (key !== lastKey) {
        lastKey = key
      }
      armQuietFit()
    })
    fullscreenFitObserver.observe(el)

    // 已达最终尺寸时可能不再触发 resize，主动再探两次
    armQuietFit()
    fullscreenFitDeadline = window.setTimeout(() => {
      if (token !== fullscreenFitToken) return
      clearFullscreenFitWatch()
      runFit()
    }, 900)
    window.setTimeout(() => {
      if (token === fullscreenFitToken) armQuietFit()
    }, 100)
    window.setTimeout(() => {
      if (token === fullscreenFitToken) armQuietFit()
    }, 280)
  })
}

const setFullscreenState = (active) => {
  if (isFullscreen.value === active) return
  isFullscreen.value = active
  document.body.classList.toggle('pipeline-editor-fullscreen', active)
  document.body.style.overflow = active ? 'hidden' : ''
  scheduleFitAfterFullscreen(active)
}

const toggleFullscreen = () => {
  setFullscreenState(!isFullscreen.value)
}

const isEditableKeyTarget = (el) => {
  if (!el || !(el instanceof Element)) return false
  const tag = el.tagName
  if (tag === 'INPUT' || tag === 'TEXTAREA' || tag === 'SELECT' || tag === 'BUTTON') {
    return true
  }
  if (el.isContentEditable) return true
  return !!el.closest(
    'input, textarea, select, button, [contenteditable="true"], .arco-input, .arco-textarea, .arco-select, .arco-input-tag',
  )
}

/** 与右侧「移除」同一路径：改父级 nodes/edges 再 bump，禁止走 VueFlow 内置删除 */
const onKeydown = (e) => {
  if (e.key === 'Escape' && isFullscreen.value) {
    setFullscreenState(false)
    return
  }
  const deleteKeys = new Set(['Backspace', 'Delete', 'Enter'])
  if (!deleteKeys.has(e.key) || !selectedNodeId.value) return
  if (isEditableKeyTarget(e.target)) return
  e.preventDefault()
  confirmRemoveNode(selectedNodeId.value)
}

const validateBeforeSave = () => {
  if (!String(form.name || '').trim()) {
    Message.warning('请填写模板名称')
    return false
  }
  if (!nodes.value.length) {
    Message.warning('请至少添加一个插件步骤')
    return false
  }
  for (const n of nodes.value) {
    if (!n.data?.ref_job_name) {
      Message.warning(`步骤「${n.id}」缺少引用插件`)
      selectedNodeId.value = n.id
      return false
    }
    if (!String(n.data?.env_name || '').trim()) {
      Message.warning(`步骤「${n.data.display_name || n.id}」请配置 Agent 环境`)
      selectedNodeId.value = n.id
      return false
    }
  }
  if (form.workspace_backend === 'object_storage') {
    const uri = String(form.workspace_object_uri || '').trim()
    if (!uri) {
      Message.warning('对象存储后端请填写 workspace_object_uri（http/https）')
      return false
    }
    if (!/^https?:\/\//i.test(uri)) {
      Message.warning('对象存储 URI 仅支持 http/https 前缀')
      return false
    }
  }
  return true
}

const buildPayload = () => {
  // 父级为唯一真相（拖拽坐标已在 node-drag-stop 写回）
  const tasks = flowToTasks(nodes.value, edges.value)
  return {
    name: String(form.name || '').trim(),
    description: String(form.description || '').trim(),
    enabled: !!form.enabled,
    catalog: form.catalog || '*',
    strict: !!form.strict,
    run_roles: (form.run_roles || []).filter((r) => String(r || '').trim()),
    audit_roles: (form.audit_roles || []).filter((r) => String(r || '').trim()),
    notify_webhook_url: String(form.notify_webhook_url || '').trim(),
    timeout_second: Number(form.timeout_second || 0),
    concurrency_group: String(form.concurrency_group || '').trim(),
    lock_scope: String(form.lock_scope || '').trim(),
    overlap_policy: String(form.overlap_policy || 'forbid').trim() || 'forbid',
    coalesce_policy:
      form.overlap_policy === 'queue'
        ? String(form.coalesce_policy || 'none').trim() || 'none'
        : 'none',
    coalesce_dims:
      form.overlap_policy === 'queue' && form.coalesce_policy && form.coalesce_policy !== 'none'
        ? (Array.isArray(form.coalesce_dims) ? form.coalesce_dims : [])
            .map((d) => String(d || '').trim())
            .filter(Boolean)
        : [],
    max_admission_waiting:
      form.overlap_policy === 'queue' ? Number(form.max_admission_waiting || 0) || 0 : 0,
    admission_wait_sec:
      form.overlap_policy === 'queue' ? Number(form.admission_wait_sec || 0) || 0 : 0,
    replace_after_gate: form.overlap_policy === 'replace' ? !!form.replace_after_gate : true,
    workspace_backend: String(form.workspace_backend || 'local').trim() || 'local',
    workspace_gc: String(form.workspace_gc || 'on_success').trim() || 'on_success',
    workspace_object_uri:
      form.workspace_backend === 'object_storage'
        ? String(form.workspace_object_uri || '').trim()
        : '',
    workspace_affinity: String(form.workspace_affinity || 'none').trim() || 'none',
    tasks,
    labels: form.labels && typeof form.labels === 'object' ? { ...form.labels } : {},
    extras: form.extras && typeof form.extras === 'object' ? { ...form.extras } : {},
    sub_catalog: Array.isArray(form.sub_catalog)
      ? form.sub_catalog.map((s) => String(s || '').trim()).filter(Boolean)
      : [],
    params: (runParams.value || []).filter((item) => String(item?.name || '').trim()),
  }
}

const applyWebhookAdmissionHint = () => {
  const preset = webhookAdmissionPreset.value
  form.overlap_policy = String(preset?.overlap_policy || 'queue')
  form.coalesce_policy = String(preset?.coalesce_policy || 'keep_latest')
  const dims = Array.isArray(preset?.coalesce_dims) ? preset.coalesce_dims.filter(Boolean) : []
  if (!Array.isArray(form.coalesce_dims) || form.coalesce_dims.length === 0) {
    form.coalesce_dims = dims.length
      ? [...dims]
      : (coalesceDimPresets.value || []).filter((d) => d).slice(0, 3)
  }
  Message.success(
    `已套用 ${preset?.label || 'Webhook 推荐'}：${form.overlap_policy} + ${form.coalesce_policy}`,
  )
}

const handleSave = async () => {
  if (!validateBeforeSave()) return
  try {
    saving.value = true
    const payload = buildPayload()
    if (isEditMode.value) {
      await API.flow.UpdatePipelineTemplate(editId.value, {
        id: editId.value,
        ...payload,
      })
      Message.success('模板已保存')
    } else {
      await API.flow.CreatePipelineTemplate(payload)
      Message.success('模板已创建')
    }
    goBack()
  } catch (err) {
    Message.error(err?.message || '保存失败')
  } finally {
    saving.value = false
  }
}

const loadRoles = async () => {
  try {
    roleLoading.value = true
    const resp = await API.mcenter.RoleList({ page_size: 1000, page_number: 1 })
    roleOptions.value = (resp?.items || []).filter((r) => r.enabled !== false)
  } catch {
    roleOptions.value = []
  } finally {
    roleLoading.value = false
  }
}

const loadWorkspaceCatalog = async () => {
  try {
    workspaceCatalogLoading.value = true
    const cat = await ensurePipelineTaskCatalog()
    if (cat.workspaceBackends?.length) {
      workspaceBackendOptions.value = cat.workspaceBackends
        .filter((o) => o?.value && !String(o.value).includes('<'))
        .map((o) => ({ value: o.value, label: o.label || o.value }))
    }
    if (cat.workspaceGcPolicies?.length) {
      workspaceGcOptions.value = cat.workspaceGcPolicies.map((o) => ({
        value: o.value,
        label: o.label || o.value,
      }))
    }
    if (cat.workspaceAffinities?.length) {
      workspaceAffinityOptions.value = cat.workspaceAffinities
        .filter((o) => o?.value && !String(o.value).includes('<'))
        .map((o) => ({ value: o.value, label: o.label || o.value }))
    }
    if (cat.lockScopes?.length) {
      lockScopeOptions.value = cat.lockScopes.map((o) => ({
        value: o.value,
        label: o.label || o.value,
      }))
    }
    if (cat.overlapPolicies?.length) {
      overlapPolicyOptions.value = cat.overlapPolicies.map((o) => ({
        value: o.value,
        label: o.label || o.value,
      }))
    }
    if (cat.coalescePolicies?.length) {
      coalescePolicyOptions.value = cat.coalescePolicies.map((o) => ({
        value: o.value,
        label: o.label || o.value,
      }))
    }
    if (Array.isArray(cat.admissionPresets)) {
      admissionPresets.value = cat.admissionPresets
    }
    if (Array.isArray(cat.coalesceDimPresets) && cat.coalesceDimPresets.length) {
      coalesceDimPresets.value = cat.coalesceDimPresets
        .map((o) => String(o?.value || o?.label || '').trim())
        .filter(Boolean)
    }
  } catch {
    /* keep fallbacks */
  } finally {
    workspaceCatalogLoading.value = false
  }
}

const applyImportDraft = (draft) => {
  if (!draft) return
  form.name = draft.name || ''
  form.description = draft.description || ''
  form.enabled = draft.enabled !== false
  form.catalog = draft.catalog || '*'
  form.sub_catalog = Array.isArray(draft.sub_catalog)
    ? draft.sub_catalog.map((s) => String(s || '').trim()).filter(Boolean)
    : []
  form.strict = !!draft.strict
  form.run_roles = [...(draft.run_roles || [])]
  form.audit_roles = [...(draft.audit_roles || [])]
  form.notify_webhook_url = draft.notify_webhook_url || ''
  form.timeout_second = Number(draft.timeout_second) > 0 ? Number(draft.timeout_second) : 0
  form.concurrency_group = String(draft.concurrency_group || '').trim()
  form.lock_scope = String(draft.lock_scope || '').trim()
  form.overlap_policy = String(draft.overlap_policy || 'forbid').trim() || 'forbid'
  form.coalesce_policy = String(draft.coalesce_policy || 'none').trim() || 'none'
  form.coalesce_dims = Array.isArray(draft.coalesce_dims)
    ? draft.coalesce_dims.map((d) => String(d || '').trim()).filter(Boolean)
    : []
  form.max_admission_waiting = Number(draft.max_admission_waiting) > 0 ? Number(draft.max_admission_waiting) : 0
  form.admission_wait_sec = Number(draft.admission_wait_sec) > 0 ? Number(draft.admission_wait_sec) : 0
  form.replace_after_gate = draft.replace_after_gate !== false
  form.workspace_backend = String(draft.workspace_backend || 'local').trim() || 'local'
  form.workspace_gc = String(draft.workspace_gc || 'on_success').trim() || 'on_success'
  form.workspace_object_uri = String(draft.workspace_object_uri || '').trim()
  form.workspace_affinity = String(draft.workspace_affinity || 'none').trim() || 'none'
  form.labels = draft.labels && typeof draft.labels === 'object' ? { ...draft.labels } : {}
  form.extras = draft.extras && typeof draft.extras === 'object' ? { ...draft.extras } : {}
  form.fork_meta = draft.fork_meta || null
  runParams.value = (draft.params || []).map((item) => ({ ...item }))
  const flow = tasksToEditorFlow(draft.tasks || [], { forkMeta: form.fork_meta })
  nodes.value = flow.nodes
  edges.value = flow.edges
}

const bootstrap = async () => {
  let didImport = false
  if (!isEditMode.value) {
    const draft = takePipelineImportDraft()
    if (draft) {
      applyImportDraft(draft)
      importChecklistVisible.value = true
      didImport = true
      Message.success(`已载入导入草稿「${draft.name}」，请确认后保存`)
    }
    bootLoading.value = false
    graphEpoch.value += 1
    if (didImport) {
      await nextTick()
      requestAnimationFrame(() => {
        fitCanvas({ padding: 0.16, duration: 280 })
      })
    }
    return
  }
  try {
    bootLoading.value = true
    const detail = await API.flow.PipelineTemplateDetail(editId.value)
    applyImportDraft(detail)
  } catch (err) {
    Message.error(err?.message || '加载模板失败')
    goBack()
  } finally {
    bootLoading.value = false
    graphEpoch.value += 1
    await nextTick()
    requestAnimationFrame(() => {
      fitCanvas({ padding: 0.16, duration: 280 })
    })
  }
}

onMounted(() => {
  window.addEventListener('keydown', onKeydown)
  loadRoles()
  loadWorkspaceCatalog()
  bootstrap()
})

onBeforeUnmount(() => {
  clearFullscreenFitWatch()
  fullscreenFitToken += 1
  window.removeEventListener('keydown', onKeydown)
  document.body.classList.remove('pipeline-editor-fullscreen')
  document.body.style.overflow = ''
  disposeFlowEditor()
})
</script>

<style scoped>
.pipeline-editor-page {
  display: flex;
  flex-direction: column;
  min-height: calc(100vh - 120px);
}

.editor-spin {
  display: flex;
  flex-direction: column;
  flex: 1;
  min-height: 0;
  height: 100%;
}

.import-checklist {
  margin-bottom: 16px;
}

.import-checklist-list {
  margin: 8px 0 0;
  padding-left: 18px;
  line-height: 1.7;
  color: var(--color-text-2);
}

.import-checklist-list code {
  font-size: 12px;
}

.editor-spin :deep(.arco-spin-container) {
  display: flex;
  flex-direction: column;
  flex: 1;
  min-height: 0;
  height: 100%;
}

.editor-meta {
  margin-bottom: 12px;
  padding: 16px 20px 8px;
}

.editor-section-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 16px;
  margin-bottom: 16px;
  padding-bottom: 12px;
  border-bottom: 1px solid var(--color-border-2);
}

.editor-section-title {
  margin: 0;
  font-size: 15px;
  font-weight: 600;
  color: var(--color-text-1);
  line-height: 1.4;
}

.editor-section-desc {
  margin: 4px 0 0;
  font-size: 12px;
  line-height: 1.5;
  color: var(--color-text-3);
}

.editor-meta-enabled {
  display: inline-flex;
  align-items: center;
  gap: 10px;
  flex-shrink: 0;
  padding: 6px 12px;
  background: #f7f8fa;
  border: 1px solid var(--color-border-2);
}

.editor-meta-enabled-label {
  font-size: 13px;
  font-weight: 500;
  color: var(--color-text-2);
  white-space: nowrap;
}

.meta-form {
  width: 100%;
}

.meta-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  column-gap: 24px;
  row-gap: 0;
}

.meta-cell {
  min-width: 0;
  margin-bottom: 16px;
}

.meta-cell-stack {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 4px;
  width: 100%;
}

.meta-cell.is-full {
  grid-column: 1 / -1;
}

.meta-form :deep(.arco-form-item-label-col > .arco-form-item-label) {
  font-weight: 500;
  color: var(--color-text-2);
}

.meta-form :deep(.arco-input-wrapper),
.meta-form :deep(.arco-select-view-single),
.meta-form :deep(.arco-select-view-multiple) {
  background: #fff;
  border-color: var(--color-border-2);
}

.meta-form :deep(.arco-input-wrapper:hover),
.meta-form :deep(.arco-select-view-single:hover),
.meta-form :deep(.arco-select-view-multiple:hover) {
  border-color: #c396ed;
}

.meta-form :deep(.arco-input-wrapper.arco-input-focus),
.meta-form :deep(.arco-select-view-focus) {
  border-color: #722ed1;
}

.editor-params {
  margin-bottom: 12px;
  padding: 16px 20px;
}

.editor-params .editor-section-head {
  margin-bottom: 12px;
}

@media (max-width: 960px) {
  .meta-grid {
    grid-template-columns: 1fr;
  }

  .editor-section-head {
    flex-direction: column;
  }
}

.editor-workspace {
  display: flex;
  flex-direction: column;
  flex: 1;
  min-height: 480px;
  height: calc(100vh - 260px);
  max-height: calc(100vh - 200px);
  padding: 0;
  overflow: hidden;
}

.editor-workspace.is-fullscreen {
  position: fixed;
  inset: 0;
  z-index: 1100;
  height: 100vh;
  max-height: none;
  min-height: 100vh;
  margin: 0;
  border: none;
  background: #fff;
  isolation: isolate;
}

.workspace-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  padding: 10px 16px;
  border-bottom: 1px solid var(--color-border-2);
  background: linear-gradient(180deg, #ffffff 0%, #fafbfc 100%);
  flex-shrink: 0;
}

.workspace-bar-title {
  display: flex;
  align-items: center;
  gap: 10px;
  min-width: 0;
}

.workspace-bar-mark {
  flex-shrink: 0;
  width: 3px;
  height: 16px;
  background: #722ed1;
}

.workspace-bar-title strong {
  font-size: 15px;
  font-weight: 600;
  color: var(--color-text-1);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.workspace-bar-actions {
  display: inline-flex;
  align-items: center;
  gap: 10px;
  flex-shrink: 0;
}

.workspace-bar-actions .ws-tool-group {
  display: inline-flex;
  align-items: stretch;
  border: 1px solid var(--color-border-2);
  background: #fff;
}

.ws-tool {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  height: 32px;
  padding: 0 14px;
  margin: 0;
  border: none;
  background: transparent;
  color: var(--color-text-2);
  font-size: 13px;
  font-weight: 500;
  line-height: 1;
  cursor: pointer;
  transition: color 0.15s ease, background 0.15s ease;
}

.ws-tool + .ws-tool {
  border-left: 1px solid var(--color-border-2);
}

.ws-tool :deep(.arco-icon),
.ws-tool svg {
  font-size: 14px;
  color: inherit;
}

.ws-tool:hover {
  color: #722ed1;
  background: #f9f0ff;
}

.ws-tool:active,
.ws-tool.is-active {
  color: #5b1fb8;
  background: #f2e3ff;
}

.ws-save {
  margin-left: 2px;
}

.editor-workspace-body {
  display: flex;
  flex: 1 1 auto;
  min-height: 0;
  height: 0; /* 强制 flex 子项占满剩余高度，避免被内容撑开 */
  overflow: visible;
  align-items: stretch;
}

.editor-canvas {
  position: relative;
  flex: 1 1 360px;
  min-width: 280px;
  min-height: 0;
  background: #f7f8fa;
  overflow: hidden;
  z-index: 1;
}

.pipeline-vue-flow {
  width: 100%;
  height: 100%;
}

.pipeline-vue-flow :deep(.vue-flow__node-plugin) {
  padding: 0;
  border: none;
  background: transparent;
  box-shadow: none;
  width: auto;
  height: auto;
  font-size: inherit;
}

.canvas-empty-hint {
  position: absolute;
  left: 50%;
  top: 42%;
  transform: translate(-50%, -50%);
  z-index: 2;
  pointer-events: none;
  padding: 12px 16px;
  font-size: 13px;
  color: var(--color-text-3);
  background: rgba(255, 255, 255, 0.9);
  border: 1px dashed var(--color-border-2);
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

.editor-workspace.is-fullscreen .node-config-shell {
  z-index: 20;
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

.node-config-shell :deep(.node-config) {
  width: 100%;
  min-width: 0;
  height: auto;
  min-height: 100%;
  border-left: none;
  overflow: visible;
}

:deep(.vue-flow__controls) {
  border-radius: 0;
  box-shadow: none;
  border: 1px solid var(--color-border-2);
}

:deep(.vue-flow__minimap) {
  border-radius: 0;
  border: 1px solid var(--color-border-2);
}
</style>
