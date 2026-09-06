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
          </div>
          <p class="detail-hero-desc">
            从左侧插件货架挑选步骤，拖拽连线编排 DAG；右侧配置 Agent 环境与入参
          </p>
        </div>
        <div class="detail-hero-actions">
          <a-button @click="goBack">取消</a-button>
          <PermAction code="flow.pipeline:manage">
            <template #default="{ disabled }">
              <a-button type="primary" :disabled="disabled" :loading="saving" @click="handleSave">
                保存模板
              </a-button>
            </template>
          </PermAction>
        </div>
      </section>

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
              tooltip="同空间同组只允许一条未结束运行。留空则只按本模板串行，不取消进行中的运行"
            >
              <a-input
                v-model="form.concurrency_group"
                placeholder="留空则按本模板串行"
                allow-clear
                maxlength="100"
              />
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
                @remove="removeNode"
              />
            </div>
          </div>
        </div>
      </div>
    </a-spin>
  </div>
</template>

<script setup>
import { computed, markRaw, ref, reactive, onMounted, onBeforeUnmount, provide } from 'vue'
import { useRoute } from 'vue-router'
import { Message } from '@arco-design/web-vue'
import {
  IconLeft,
  IconRight,
  IconExpand,
  IconFullscreen,
  IconFullscreenExit,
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
import { useFootprintBack } from '@/composables/useFootprintBack'
import PluginPickerPanel from './pipeline/PluginPickerPanel.vue'
import PluginFlowNode from './pipeline/PluginFlowNode.vue'
import NodeConfigPanel from './pipeline/NodeConfigPanel.vue'
import PipelineFlowBridge from './pipeline/PipelineFlowBridge.vue'
import RunParamsEditor from '@/components/RunParamsEditor.vue'
import {
  flowToTasks,
  tasksToFlow,
} from '@/utils/pipelineTemplate'
import { takePipelineImportDraft } from '@/utils/pipelineImportExport'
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
  strict: false,
  run_roles: [],
  audit_roles: [],
  notify_webhook_url: '',
  timeout_second: 0,
  concurrency_group: '',
})

const runParams = ref([])
const roleOptions = ref([])
const roleLoading = ref(false)

const nodeTypes = {
  plugin: markRaw(PluginFlowNode),
}

const selectedNode = computed(() =>
  nodes.value.find((n) => n.id === selectedNodeId.value) || null,
)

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

const setFullscreenState = (active) => {
  isFullscreen.value = active
  document.body.classList.toggle('pipeline-editor-fullscreen', active)
  document.body.style.overflow = active ? 'hidden' : ''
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
  removeNode(selectedNodeId.value)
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
    tasks,
    labels: {},
    extras: {},
    params: (runParams.value || []).filter((item) => String(item?.name || '').trim()),
  }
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

const applyImportDraft = (draft) => {
  if (!draft) return
  form.name = draft.name || ''
  form.description = draft.description || ''
  form.enabled = draft.enabled !== false
  form.catalog = draft.catalog || '*'
  form.strict = !!draft.strict
  form.run_roles = [...(draft.run_roles || [])]
  form.audit_roles = [...(draft.audit_roles || [])]
  form.notify_webhook_url = draft.notify_webhook_url || ''
  form.timeout_second = Number(draft.timeout_second) > 0 ? Number(draft.timeout_second) : 0
  form.concurrency_group = String(draft.concurrency_group || '').trim()
  runParams.value = (draft.params || []).map((item) => ({ ...item }))
  const flow = tasksToFlow(draft.tasks || [])
  nodes.value = flow.nodes
  edges.value = flow.edges
}

const bootstrap = async () => {
  if (!isEditMode.value) {
    const draft = takePipelineImportDraft()
    if (draft) {
      applyImportDraft(draft)
      Message.success(`已载入导入草稿「${draft.name}」，请确认后保存`)
    }
    bootLoading.value = false
    graphEpoch.value += 1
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
  }
}

onMounted(() => {
  window.addEventListener('keydown', onKeydown)
  loadRoles()
  bootstrap()
})

onBeforeUnmount(() => {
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
