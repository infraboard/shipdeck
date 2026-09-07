<template>
  <section class="pipeline-step-detail-panel" :class="{ compact }">
    <header class="step-panel-head">
      <div class="step-panel-head-main">
        <p v-if="compact" class="step-panel-eyebrow">节点视图</p>
        <div class="step-panel-title-row">
          <h3 class="step-panel-title">{{ stepTitle }}</h3>
          <a-badge :status="statusBadge" :text="task?.status || '-'" />
          <a-tag v-if="agentLabel" size="small" color="arcoblue">{{ agentLabel }}</a-tag>
        </div>
        <p class="step-panel-subtitle">
          <code>{{ task?.ref_job_name || '-' }}</code>
          <span v-if="durationText" class="dot-sep">·</span>
          <span v-if="durationText">{{ durationText }}</span>
          <span v-if="progressText" class="dot-sep">·</span>
          <span v-if="progressText" class="step-progress">进度 {{ progressText }}</span>
          <span v-if="escalationText" class="dot-sep">·</span>
          <span v-if="escalationText" class="step-escalation">{{ escalationText }}</span>
          <span v-if="auditReasonText" class="dot-sep">·</span>
          <span v-if="auditReasonText">{{ auditReasonText }}</span>
          <span v-if="wakeAtText" class="dot-sep">·</span>
          <span v-if="wakeAtText">下次检查 {{ wakeAtText }}</span>
          <span v-if="task?.message" class="dot-sep">·</span>
          <span v-if="task?.message" class="step-message">{{ task.message }}</span>
        </p>
      </div>
      <div class="step-panel-actions">
        <a-space v-if="stepTotal > 1" :size="4" class="step-nav">
          <a-tooltip content="上一步（←）">
            <a-button size="medium" :disabled="!hasPrev" @click="$emit('prev')">
              <template #icon><icon-left /></template>
            </a-button>
          </a-tooltip>
          <span class="step-nav-label">{{ stepIndex }} / {{ stepTotal }}</span>
          <a-tooltip content="下一步（→）">
            <a-button size="medium" :disabled="!hasNext" @click="$emit('next')">
              <template #icon><icon-right /></template>
            </a-button>
          </a-tooltip>
        </a-space>
        <a-tooltip v-if="!canRerun" :content="rerunBlockReason">
          <span>
            <a-button size="medium" disabled>重跑步骤</a-button>
          </span>
        </a-tooltip>
        <a-button
          v-else
          size="medium"
          type="primary"
          :loading="rerunning"
          @click="$emit('rerun', task)"
        >
          重跑步骤
        </a-button>
        <a-button size="medium" @click="$emit('open-task', task)">完整任务页</a-button>
      </div>
    </header>

    <div v-if="!compact" class="step-panel-metrics">
      <DetailTabMetricChip label="节点" :value="nodeName" highlight mono />
      <DetailTabMetricChip label="开始" :value="startText" />
      <DetailTabMetricChip label="结束" :value="endText" />
      <DetailTabStatusPanel label="任务 ID">
        <code class="task-id-code">{{ shortTaskId }}</code>
      </DetailTabStatusPanel>
    </div>

    <div class="step-panel-tabs-card">
      <a-tabs v-model:active-key="activeStepTab" type="line">
        <a-tab-pane key="logs" title="运行日志">
          <div class="step-tab-body is-logs">
            <PipelineStepLogPanel
              v-if="task?.id"
              :task="task"
              :active="panelActive && activeStepTab === 'logs'"
              :initial-search="initialLogSearch"
              embedded
            />
            <a-empty v-else description="请选择 DAG 中的步骤" />
          </div>
        </a-tab-pane>

        <a-tab-pane key="info" title="步骤信息">
          <div class="step-tab-body">
            <div class="detail-fields">
              <div class="detail-field">
                <div class="detail-field-label">DAG 节点</div>
                <div class="detail-field-value">{{ nodeName }}</div>
              </div>
              <div class="detail-field">
                <div class="detail-field-label">关联插件</div>
                <div class="detail-field-value">{{ task?.ref_job_name || '-' }}</div>
              </div>
              <div class="detail-field">
                <div class="detail-field-label">状态</div>
                <div class="detail-field-value">{{ task?.status || '-' }}</div>
              </div>
              <div v-if="progressText" class="detail-field">
                <div class="detail-field-label">进度</div>
                <div class="detail-field-value">{{ progressText }}</div>
              </div>
              <div v-if="escalationText" class="detail-field is-full">
                <div class="detail-field-label">超时前告警</div>
                <div class="detail-field-value step-escalation">{{ escalationText }}</div>
              </div>
              <div v-if="auditReasonText" class="detail-field">
                <div class="detail-field-label">审核原因</div>
                <div class="detail-field-value">{{ auditReasonText }}</div>
              </div>
              <div v-if="wakeAtText" class="detail-field">
                <div class="detail-field-label">下次检查</div>
                <div class="detail-field-value">{{ wakeAtText }}</div>
              </div>
              <div v-if="callbackToken" class="detail-field is-full">
                <div class="detail-field-label">Callback Token</div>
                <div class="detail-field-value">
                  <code>{{ callbackToken }}</code>
                  <span class="field-hint">
                    POST /pipeline_task/callback · action=resume|heartbeat|success|failure
                  </span>
                </div>
              </div>
              <div v-if="stateArtifactId" class="detail-field is-full">
                <div class="detail-field-label">State Artifact</div>
                <div class="detail-field-value">
                  <code>{{ stateArtifactId }}</code>
                  <span class="field-hint">大体量 state 已外置，Resume 时自动还原</span>
                </div>
              </div>
              <div class="detail-field">
                <div class="detail-field-label">Agent 环境</div>
                <div class="detail-field-value">{{ agentLabel || '-' }}</div>
              </div>
              <div class="detail-field">
                <div class="detail-field-label">调度 Agent</div>
                <div class="detail-field-value">{{ task?.scheduled_agent || '-' }}</div>
              </div>
              <div v-if="task?.uses_workspace || task?.workspace_affinity" class="detail-field">
                <div class="detail-field-label">共享目录</div>
                <div class="detail-field-value">
                  {{ task.uses_workspace ? 'uses_workspace' : '-' }}
                  <span v-if="task.workspace_affinity"> · {{ task.workspace_affinity }}</span>
                </div>
              </div>
              <div class="detail-field">
                <div class="detail-field-label">开始时间</div>
                <div class="detail-field-value">{{ startText }}</div>
              </div>
              <div class="detail-field">
                <div class="detail-field-label">结束时间</div>
                <div class="detail-field-value">{{ endText }}</div>
              </div>
              <div class="detail-field">
                <div class="detail-field-label">耗时</div>
                <div class="detail-field-value">{{ durationText || '-' }}</div>
              </div>
              <div v-if="dependsText" class="detail-field is-full">
                <div class="detail-field-label">上游依赖</div>
                <div class="detail-field-value">{{ dependsText }}</div>
              </div>
              <div v-if="task?.message" class="detail-field is-full">
                <div class="detail-field-label">消息</div>
                <div class="detail-field-value">{{ task.message }}</div>
              </div>
              <div class="detail-field is-full">
                <div class="detail-field-label">任务 ID</div>
                <div class="detail-field-value"><code>{{ task?.id || '-' }}</code></div>
              </div>
            </div>
          </div>
        </a-tab-pane>

        <a-tab-pane key="params" title="输入参数">
          <div class="step-tab-body">
            <div v-if="inputParamRows.length" class="param-stack">
              <div v-for="item in inputParamRows" :key="item.key" class="param-item">
                <code class="param-name">{{ item.key }}</code>
                <pre class="param-value pre">{{ item.value }}</pre>
              </div>
            </div>
            <a-empty v-else description="该步骤无额外输入参数" />
          </div>
        </a-tab-pane>

        <a-tab-pane key="output" title="输出">
          <div class="step-tab-body">
            <div v-if="outputRows.length" class="param-stack">
              <div v-for="item in outputRows" :key="item.key" class="param-item">
                <code class="param-name">{{ item.key }}</code>
                <div class="param-value">{{ item.value }}</div>
              </div>
            </div>
            <a-empty v-else description="暂无步骤输出" />
          </div>
        </a-tab-pane>
      </a-tabs>
    </div>
  </section>
</template>

<script setup>
import { computed } from 'vue'
import { IconLeft, IconRight } from '@arco-design/web-vue/es/icon'
import DetailTabMetricChip from '@/components/shared/DetailTabMetricChip.vue'
import DetailTabStatusPanel from '@/components/shared/DetailTabStatusPanel.vue'
import { useTabAnchor } from '@/composables/useTabAnchor'
import { dagNodeName } from '@/utils/pipelineCheckpoint'
import { formatDuration } from '@/utils/pipelineRun'
import { auditReasonLabel, taskEscalationHint } from '@/utils/pipelineRunAuth'
import PipelineStepLogPanel from './PipelineStepLogPanel.vue'

const props = defineProps({
  task: { type: Object, default: null },
  panelActive: { type: Boolean, default: true },
  rerunning: { type: Boolean, default: false },
  canRerun: { type: Boolean, default: false },
  rerunBlockReason: { type: String, default: '' },
  stepIndex: { type: Number, default: 1 },
  stepTotal: { type: Number, default: 1 },
  hasPrev: { type: Boolean, default: false },
  hasNext: { type: Boolean, default: false },
  /** 运行视图内嵌时隐藏重复指标格 */
  compact: { type: Boolean, default: false },
  /** 打开时预填日志搜索（如 ERROR） */
  initialLogSearch: { type: String, default: '' },
})

defineEmits(['rerun', 'open-task', 'prev', 'next'])

const { activeTab: activeStepTab } = useTabAnchor(['logs', 'info', 'params', 'output'], {
  defaultTab: 'logs',
  queryKey: 'stepTab',
})

const nodeName = computed(() => dagNodeName(props.task) || '-')

const stepTitle = computed(() => nodeName.value)

const agentLabel = computed(
  () => props.task?.scheduled_agent || props.task?.agent_lable?.env_name || '',
)

const shortTaskId = computed(() => {
  const id = String(props.task?.id || '')
  if (!id) return '-'
  return id.length > 12 ? `${id.slice(0, 8)}…` : id
})

const statusBadge = computed(() => {
  const status = props.task?.status
  if (status === '成功') return 'success'
  if (status === '失败') return 'danger'
  if (status === '运行中' || status === '等待中' || status === '待审核') return 'processing'
  if (status === '取消' || status === '忽略执行') return 'warning'
  return 'normal'
})

const formatTime = (time) => {
  if (!time) return '-'
  return new Date(time).toLocaleString('zh-CN')
}

const progressText = computed(() =>
  String(props.task?.status_extras?.progress || props.task?.output?._progress || '').trim(),
)

const escalationText = computed(() => taskEscalationHint(props.task))

const wakeAtText = computed(() => {
  if (!props.task?.wake_at) return ''
  return formatTime(props.task.wake_at)
})

const auditReasonText = computed(() => {
  if (props.task?.status !== '待审核') return ''
  return auditReasonLabel(props.task?.status_extras?.audit_reason)
})

const callbackToken = computed(() => {
  if (props.task?.status !== '等待中') return ''
  return String(
    props.task?.callback_token ||
      props.task?.status_extras?.callback_token ||
      props.task?.output?._callback_token ||
      '',
  ).trim()
})

const stateArtifactId = computed(() =>
  String(
    props.task?.task_state?._state_artifact ||
      props.task?.status_extras?.state_artifact ||
      '',
  ).trim(),
)

const startText = computed(() => formatTime(props.task?.start_at))
const endText = computed(() => formatTime(props.task?.end_at))

const durationText = computed(() => {
  if (!props.task) return ''
  return formatDuration(props.task.start_at, props.task.end_at)
})

const dependsText = computed(() => {
  const deps = (props.task?.depends_tasks || []).filter(Boolean)
  if (!deps.length) return ''
  return deps.join('、')
})

const inputParamRows = computed(() => {
  const params = props.task?.input_params || props.task?.params || {}
  if (!params || typeof params !== 'object') return []
  return Object.entries(params).map(([key, value]) => ({
    key,
    value: formatMaybeJson(value),
  }))
})

const outputRows = computed(() => {
  const output = props.task?.output || {}
  return Object.entries(output).map(([key, value]) => ({
    key,
    value: String(value ?? ''),
  }))
})

const formatMaybeJson = (value) => {
  if (value == null) return '-'
  const text = String(value)
  try {
    return JSON.stringify(JSON.parse(text), null, 2)
  } catch {
    return text
  }
}
</script>

<style scoped>
.pipeline-step-detail-panel {
  display: flex;
  flex-direction: column;
  gap: 12px;
  border: 1px solid var(--color-border-2);
  background: #fff;
}

.step-panel-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 16px;
  padding: 14px 16px 0;
}

.step-panel-title-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}

.step-panel-title {
  margin: 0;
  font-size: 15px;
  font-weight: 600;
}

.step-panel-eyebrow {
  margin: 0 0 4px;
  font-size: 11px;
  font-weight: 600;
  letter-spacing: 0.04em;
  text-transform: uppercase;
  color: rgb(var(--primary-6));
}

.step-panel-subtitle {
  margin: 6px 0 0;
  font-size: 12px;
  color: var(--color-text-3);
  line-height: 1.5;
}

.step-panel-subtitle code {
  font-size: 12px;
}

.dot-sep {
  margin: 0 4px;
}

.step-message {
  color: rgb(var(--danger-6));
}

.step-progress {
  color: #722ed1;
}

.step-escalation {
  color: rgb(var(--orange-6));
  font-weight: 500;
}

.field-hint {
  margin-left: 8px;
  font-size: 12px;
  color: var(--color-text-3);
}

.step-panel-actions {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
  flex-shrink: 0;
}

.step-nav-label {
  font-size: 12px;
  color: var(--color-text-3);
  min-width: 42px;
  text-align: center;
}

.step-panel-metrics {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 10px;
  padding: 0 16px;
}

@media (max-width: 960px) {
  .step-panel-metrics {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

@media (max-width: 560px) {
  .step-panel-metrics {
    grid-template-columns: 1fr;
  }

  .step-panel-head {
    flex-direction: column;
  }
}

.task-id-code {
  font-size: 12px;
  word-break: break-all;
}

.step-panel-tabs-card {
  padding: 0;
  border-top: 1px solid var(--color-border-2);
}

.step-panel-tabs-card :deep(.arco-tabs-nav) {
  padding: 0 16px;
}

.step-panel-tabs-card :deep(.arco-tabs-content) {
  padding: 0;
}

.pipeline-step-detail-panel.compact .step-panel-head {
  padding: 12px 16px 0;
}

.pipeline-step-detail-panel.compact .step-tab-body {
  min-height: 220px;
}

/* 仅日志 Tab 通栏，与上方 DAG 同宽瀑布衔接 */
.pipeline-step-detail-panel.compact .step-tab-body.is-logs {
  padding: 0;
}

.pipeline-step-detail-panel.compact .step-tab-body.is-logs :deep(.pipeline-step-log-panel) {
  gap: 0;
}

.pipeline-step-detail-panel.compact .step-tab-body.is-logs :deep(.log-toolbar) {
  padding: 8px 12px;
  border-bottom: 1px solid var(--color-border-2);
  background: var(--color-fill-1);
}

.pipeline-step-detail-panel.compact .step-tab-body.is-logs :deep(.log-spin .terminal-log) {
  border-radius: 0;
  min-height: 280px;
  height: clamp(320px, 42vh, 560px);
  max-height: none;
}

.step-tab-body {
  padding: 12px 16px 16px;
  min-height: 280px;
}

.param-stack {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.param-item {
  padding: 12px 14px;
  border: 1px solid var(--color-border-2);
  background: var(--color-fill-1);
}

.param-name {
  font-size: 13px;
  font-weight: 600;
}

.param-value {
  margin-top: 8px;
  font-size: 13px;
  word-break: break-all;
}

.param-value.pre {
  margin: 8px 0 0;
  white-space: pre-wrap;
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
}
</style>
