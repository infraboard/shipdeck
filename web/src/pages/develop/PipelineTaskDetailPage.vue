<template>
  <div class="detail-hero-page page-container">
    <a-spin :loading="loading" class="detail-spin">
      <template v-if="detail">
        <section class="detail-hero">
          <a-button type="text" class="detail-hero-back" @click="goBack">
            <template #icon><icon-left /></template>
          </a-button>
          <div class="detail-hero-main">
            <div class="detail-hero-title-row">
              <h1 class="detail-hero-title">流水线运行</h1>
              <a-tag :color="statusTagColor" size="medium">
                {{ pipelineRunStatusLabel(detail, catalog.statusMap, catalog.admissionStateMap) }}
              </a-tag>
              <a-tag v-if="detail.template_name" color="arcoblue" size="medium">
                {{ detail.template_name }}
              </a-tag>
              <a-tag v-if="streamEnabled" size="medium" color="arcoblue">实时</a-tag>
            </div>
            <p class="detail-hero-desc">
              <code class="run-id-chip">{{ detail.id }}</code>
              <a-button type="text" size="mini" class="copy-id-btn" @click="copyRunId">复制</a-button>
              <span class="dot-sep">·</span>
              {{ detail.description || detail.message || shortPipelineId(detail.id) }}
            </p>
            <p
              v-if="parkedHeroHint || pipelineTimeoutHint"
              class="detail-hero-parked"
              :class="{ 'is-escalation': parkedEscalationActive }"
            >
              {{ parkedHeroHint || pipelineTimeoutHint }}
            </p>
          </div>
          <div class="detail-hero-actions">
            <a-button v-if="detail.template_id" @click="goRunAgain">
              <template #icon><icon-play-arrow /></template>
              再次运行
            </a-button>
            <a-tooltip v-if="!canOpenCheckpointRerun" :content="rerunCheckpointBlockReason">
              <span>
                <a-button v-if="isFailedRun" disabled>
                  从检查点重跑
                </a-button>
              </span>
            </a-tooltip>
            <a-button
              v-else-if="isFailedRun"
              type="primary"
              @click="openCheckpointModal"
            >
              从检查点重跑
            </a-button>
            <a-button
              v-if="isFailedRun && failedTasks.length"
              @click="askAssistant()"
            >
              <template #icon><icon-bulb /></template>
              问助手
            </a-button>
            <a-tooltip v-if="!canCancelPipeline" :content="cancelPipelineBlockReason">
              <span>
                <a-button v-if="isCancelableRun" disabled status="danger">
                  {{ cancelLabel }}
                </a-button>
              </span>
            </a-tooltip>
            <a-button
              v-else-if="isCancelableRun"
              status="danger"
              :loading="canceling"
              @click="handleCancelPipeline(false)"
            >
              {{ cancelLabel }}
            </a-button>
            <a-tooltip v-if="forceCancelPipelineBlockReason" :content="forceCancelPipelineBlockReason">
              <span>
                <a-button
                  v-if="isCancelableRun || isPipelineEnded"
                  status="danger"
                  disabled
                >
                  {{ forceCancelLabel }}
                </a-button>
              </span>
            </a-tooltip>
            <a-button
              v-else-if="isCancelableRun"
              status="danger"
              :loading="forceCanceling"
              @click="handleCancelPipeline(true)"
            >
              {{ forceCancelLabel }}
            </a-button>
            <a-button :loading="syncing" @click="handleSync">
              <template #icon><icon-refresh /></template>
              同步状态
            </a-button>
            <a-button @click="loadDetail">
              <template #icon><icon-refresh /></template>
              刷新
            </a-button>
          </div>
        </section>

        <div class="detail-body">
          <div class="detail-tabs-card page-panel">
            <a-tabs v-model:active-key="activeTab" type="line">
              <a-tab-pane key="run" title="运行视图">
                <div class="detail-tab-panel">
                  <DetailTabOverviewShell
                    title="运行概览"
                    subtitle="DAG 为主视野；点击节点后，在下方节点视图查看运行日志"
                  >
                    <template #metrics>
                      <DetailTabMetricChip
                        label="状态"
                        :value="pipelineRunStatusLabel(detail, catalog.statusMap, catalog.admissionStateMap)"
                        highlight
                      />
                      <DetailTabMetricChip
                        v-if="admissionWaitText"
                        label="准入等待"
                        :value="admissionWaitText"
                      />
                      <DetailTabMetricChip
                        label="步骤进度"
                        :value="progressText"
                      />
                      <DetailTabMetricChip
                        label="触发来源"
                        :value="triggerDisplayText"
                      />
                      <DetailTabMetricChip
                        v-if="workspaceAnchorText"
                        label="Workspace 锚点"
                        :value="workspaceAnchorText"
                        mono
                      />
                      <DetailTabMetricChip
                        v-if="workspaceGcText"
                        label="SharedDir 回收"
                        :value="workspaceGcText"
                      />
                      <DetailTabMetricChip
                        label="Workspace 后端"
                        :value="workspaceBackendText"
                      />
                      <DetailTabStatusPanel label="耗时">
                        <span>{{ liveDurationText }}</span>
                        <span v-if="timeoutBudgetText" class="timeout-budget"> / {{ timeoutBudgetText }}</span>
                      </DetailTabStatusPanel>
                    </template>
                  </DetailTabOverviewShell>

                  <PipelineFailedStepsPanel
                    v-if="isFailedRun && failedTasks.length"
                    :tasks="failedTasks"
                    @focus="focusFailedStep"
                    @ask="askAssistant"
                  />

                  <section class="run-workbench">
                    <div
                      class="run-dag-stage detail-block"
                      :class="{ 'is-fullscreen': dagFullscreen }"
                    >
                      <header class="run-dag-toolbar">
                        <div class="run-dag-toolbar-main">
                          <h3 class="detail-block-title">执行 DAG</h3>
                          <span class="run-dag-meta">{{ taskCount }} 个步骤</span>
                        </div>
                        <a-space :size="8" wrap class="run-dag-toolbar-actions">
                          <span class="dag-follow-wrap">
                            <span class="dag-follow-label">跟随运行中</span>
                            <a-switch
                              v-model="autoFollowRunning"
                              size="small"
                              :disabled="!streamEnabled"
                            />
                          </span>
                          <a-button size="small" @click="refitDagCanvas">
                            <template #icon><icon-expand /></template>
                            适应画布
                          </a-button>
                          <a-button
                            size="small"
                            :type="dagFullscreen ? 'primary' : 'outline'"
                            :title="dagFullscreen ? '退出全屏（Esc）' : '全屏查看 DAG'"
                            @click="toggleDagFullscreen"
                          >
                            <template #icon>
                              <icon-fullscreen-exit v-if="dagFullscreen" />
                              <icon-fullscreen v-else />
                            </template>
                            {{ dagFullscreen ? '退出全屏' : '全屏' }}
                          </a-button>
                          <a-button size="small" :disabled="!hasPrevStep" @click="goPrevStep">
                            <template #icon><icon-left /></template>
                            上一步
                          </a-button>
                          <a-button size="small" :disabled="!hasNextStep" @click="goNextStep">
                            下一步
                          </a-button>
                        </a-space>
                      </header>

                      <div class="run-dag-filter-row">
                        <a-input-search
                          ref="dagSearchInputRef"
                          v-model="dagSearchQuery"
                          size="small"
                          allow-clear
                          placeholder="搜索节点 / 插件 / 任务 ID"
                          class="dag-search-input"
                        />
                        <a-radio-group v-model="dagStatusFilter" type="button" size="small">
                          <a-radio value="">全部</a-radio>
                          <a-radio value="failed">失败</a-radio>
                          <a-radio value="running">运行中</a-radio>
                          <a-radio value="success">成功</a-radio>
                          <a-radio value="pending">等待</a-radio>
                          <a-radio value="skipped">跳过</a-radio>
                        </a-radio-group>
                        <a-button
                          size="small"
                          type="outline"
                          :disabled="!hasRunningStep"
                          @click="jumpToRunning"
                        >
                          定位运行中
                        </a-button>
                        <a-button
                          size="small"
                          type="outline"
                          :disabled="!failedTasks.length"
                          @click="jumpToFirstFailed"
                        >
                          定位失败
                        </a-button>
                        <span v-if="dagFilterActive" class="dag-filter-hint">
                          {{ dagVisibleCount }} / {{ taskCount }} 可见
                        </span>
                      </div>

                      <PipelineRunProgressStrip
                        class="run-dag-progress"
                        :tasks="detail.tasks || []"
                        :selected-task-id="selectedDagTaskId"
                        @select="selectStepManual"
                      />

                      <PipelineRunStepStrip
                        v-show="!dagFullscreen"
                        :tasks="detail.tasks || []"
                        :selected-task-id="selectedDagTaskId"
                        @select="selectStepManual"
                      />

                      <PipelineRunDagView
                        class="run-dag-canvas"
                        v-model:selected-task-id="selectedDagTaskId"
                        :tasks="detail.tasks || []"
                        :clear-selection-on-pane-click="false"
                        primary
                        :fullscreen="dagFullscreen"
                        :fit-trigger="dagFitTrigger"
                        :focus-node-id="focusDagNodeName"
                        :search-query="dagSearchQuery"
                        :status-filter="dagStatusFilter"
                        @node-click="onDagNodeClick"
                      />
                    </div>

                    <PipelineStepDetailPanel
                      v-if="selectedDagTask"
                      compact
                      :task="selectedDagTask"
                      :initial-log-search="stepLogSearch"
                      :panel-active="activeTab === 'run'"
                      :rerunning="rerunningTaskId === selectedDagTask.id"
                      :can-rerun="canRerunStep(selectedDagTask)"
                      :rerun-block-reason="rerunStepBlockReason(selectedDagTask)"
                      :step-index="currentStepIndex"
                      :step-total="sortedTasks.length"
                      :has-prev="hasPrevStep"
                      :has-next="hasNextStep"
                      @rerun="handleRerunStep"
                      @open-task="goTask"
                      @prev="goPrevStep"
                      @next="goNextStep"
                    />
                    <section v-else class="step-panel-empty detail-block">
                      <a-empty description="点击 DAG 节点查看下方节点视图（默认运行日志）" />
                    </section>
                  </section>
                </div>
              </a-tab-pane>

              <a-tab-pane key="steps" title="步骤列表">
                <div class="detail-tab-panel">
                  <DetailTabOverviewShell
                    title="全部步骤"
                    subtitle="表格视图便于批量浏览；点击「查看日志」可回到运行视图并定位该步骤"
                  />
                  <section class="detail-block">
                    <a-table
                      :columns="stepColumns"
                      :data="detail.tasks || []"
                      :pagination="false"
                      row-key="id"
                      :row-class="stepRowClass"
                      @row-click="onStepRowClick"
                    >
                      <template #node="{ record }">
                        <div class="name-cell">
                          <strong>{{ record.node_name || record.name }}</strong>
                          <span class="muted-text">{{ record.ref_job_name }}</span>
                        </div>
                      </template>
                      <template #status="{ record }">
                        <div class="status-cell">
                          <a-badge :status="taskStatusBadge(record.status)" :text="record.status || '-'" />
                          <span v-if="stepAuditReason(record)" class="muted-text status-sub">
                            {{ stepAuditReason(record) }}
                          </span>
                        </div>
                      </template>
                      <template #progress="{ record }">
                        {{ stepProgressText(record) || '-' }}
                      </template>
                      <template #wake_at="{ record }">
                        {{ formatTime(record.wake_at) }}
                      </template>
                      <template #agent="{ record }">
                        {{ record.scheduled_agent || record.agent_lable?.env_name || '-' }}
                      </template>
                      <template #start_at="{ record }">
                        {{ formatTime(record.start_at) }}
                      </template>
                      <template #duration="{ record }">
                        {{ formatDuration(record.start_at, record.end_at) }}
                      </template>
                      <template #actions="{ record }">
                        <a-space :size="4">
                          <a-button type="text" size="small" @click.stop="focusStep(record)">
                            查看日志
                          </a-button>
                          <a-button type="text" size="small" @click.stop="goTask(record)">
                            任务
                          </a-button>
                          <a-tooltip v-if="!canRerunStep(record)" :content="rerunStepBlockReason(record)">
                            <span>
                              <a-button type="text" size="small" disabled>
                                重跑
                              </a-button>
                            </span>
                          </a-tooltip>
                          <a-button
                            v-else
                            type="text"
                            size="small"
                            :loading="rerunningTaskId === record.id"
                            @click.stop="handleRerunStep(record)"
                          >
                            重跑
                          </a-button>
                          <template v-if="isAuditStep(record)">
                            <a-tooltip
                              v-if="auditBlockReason"
                              :content="auditBlockReason"
                            >
                              <span>
                                <a-button type="text" size="small" status="success" disabled>放行</a-button>
                              </span>
                            </a-tooltip>
                            <a-button
                              v-else
                              type="text"
                              size="small"
                              status="success"
                              :loading="auditingTaskId === record.id"
                              @click.stop="handleAudit(record, 'approve')"
                            >
                              放行
                            </a-button>
                            <a-tooltip v-if="auditBlockReason" :content="auditBlockReason">
                              <span>
                                <a-button type="text" size="small" disabled>重试</a-button>
                              </span>
                            </a-tooltip>
                            <a-button
                              v-else
                              type="text"
                              size="small"
                              :loading="auditingTaskId === record.id"
                              @click.stop="handleAudit(record, 'retry')"
                            >
                              重试
                            </a-button>
                            <a-tooltip v-if="auditBlockReason" :content="auditBlockReason">
                              <span>
                                <a-button type="text" size="small" status="danger" disabled>终止</a-button>
                              </span>
                            </a-tooltip>
                            <a-button
                              v-else
                              type="text"
                              size="small"
                              status="danger"
                              :loading="auditingTaskId === record.id"
                              @click.stop="handleAudit(record, 'reject')"
                            >
                              终止
                            </a-button>
                          </template>
                            <a-tooltip
                            v-if="isWaitingStep(record) && operateBlockReason"
                            :content="operateBlockReason"
                          >
                            <span>
                              <a-button type="text" size="small" disabled>立即唤醒</a-button>
                            </span>
                          </a-tooltip>
                          <a-button
                            v-else-if="isWaitingStep(record)"
                            type="text"
                            size="small"
                            :loading="resumingTaskId === record.id"
                            @click.stop="handleResumeWaiting(record)"
                          >
                            立即唤醒
                          </a-button>
                        </a-space>
                      </template>
                    </a-table>
                  </section>
                </div>
              </a-tab-pane>

              <a-tab-pane key="params" title="运行参数">
                <div class="detail-tab-panel">
                  <section class="detail-block">
                    <h3 class="detail-block-title">运行参数</h3>
                    <div v-if="paramRows.length" class="param-stack">
                      <div v-for="item in paramRows" :key="item.name" class="param-item">
                        <code class="param-name">{{ item.name }}</code>
                        <div class="param-value">{{ item.value || '-' }}</div>
                      </div>
                    </div>
                    <div v-else class="is-muted">暂无运行参数</div>
                  </section>

                  <section class="detail-block">
                    <h3 class="detail-block-title">运行输出</h3>
                    <div v-if="outputRows.length" class="param-stack">
                      <div v-for="item in outputRows" :key="item.key" class="param-item">
                        <code class="param-name">{{ item.key }}</code>
                        <div class="param-value">{{ item.value }}</div>
                      </div>
                    </div>
                    <div v-else class="is-muted">暂无输出</div>
                  </section>

                  <section class="detail-block">
                    <h3 class="detail-block-title">基本信息</h3>
                    <div class="detail-fields">
                      <div class="detail-field is-full">
                        <div class="detail-field-label">运行 ID</div>
                        <div class="detail-field-value"><code>{{ detail.id }}</code></div>
                      </div>
                      <div class="detail-field">
                        <div class="detail-field-label">模板</div>
                        <div class="detail-field-value">
                          <a
                            v-if="detail.template_id"
                            class="primary-link"
                            href="javascript:;"
                            @click.prevent="goTemplate"
                          >
                            {{ detail.template_name || detail.template_id }}
                          </a>
                          <span v-else>-</span>
                        </div>
                      </div>
                      <div class="detail-field">
                        <div class="detail-field-label">触发来源</div>
                        <div class="detail-field-value">
                          <template v-if="triggerLink && !triggerLink.disabled">
                            <a
                              class="primary-link"
                              href="javascript:;"
                              @click.prevent="goTriggerSource"
                            >
                              {{ triggerDisplayText }}
                            </a>
                          </template>
                          <span v-else>{{ triggerDisplayText }}</span>
                        </div>
                      </div>
                      <div class="detail-field">
                        <div class="detail-field-label">发起人</div>
                        <div class="detail-field-value">{{ detail.run_by || detail.create_by || '-' }}</div>
                      </div>
                      <div class="detail-field is-full">
                        <div class="detail-field-label">告警 Webhook</div>
                        <div class="detail-field-value">
                          <code v-if="notifyWebhookDisplay">{{ notifyWebhookDisplay }}</code>
                          <span v-else class="muted-text">未配置（回退平台默认）</span>
                        </div>
                      </div>
                      <div class="detail-field">
                        <div class="detail-field-label">整单超时</div>
                        <div class="detail-field-value">{{ timeoutBudgetText || '不限制' }}</div>
                      </div>
                      <div class="detail-field">
                        <div class="detail-field-label">并发组</div>
                        <div class="detail-field-value">
                          <code v-if="detail.concurrency_group">{{ detail.concurrency_group }}</code>
                          <span v-else class="muted-text">按本模板串行</span>
                        </div>
                      </div>
                      <div class="detail-field">
                        <div class="detail-field-label">开始时间</div>
                        <div class="detail-field-value">{{ formatTime(detail.start_at) }}</div>
                      </div>
                      <div class="detail-field">
                        <div class="detail-field-label">结束时间</div>
                        <div class="detail-field-value">{{ formatTime(detail.end_at) }}</div>
                      </div>
                      <div v-if="detail.message" class="detail-field is-full">
                        <div class="detail-field-label">消息</div>
                        <div class="detail-field-value">{{ detail.message }}</div>
                      </div>
                    </div>
                  </section>
                </div>
              </a-tab-pane>
            </a-tabs>
          </div>
        </div>
      </template>
      <a-empty v-else-if="!loading" description="运行记录不存在或已删除" />
    </a-spin>

    <a-modal
      v-model:visible="checkpointModalVisible"
      title="从检查点重跑"
      :ok-loading="checkpointSubmitting"
      :ok-button-props="{ disabled: Boolean(checkpointSubmitBlockReason) }"
      @ok="submitCheckpointRerun"
      @cancel="closeCheckpointModal"
    >
      <p class="modal-hint">
        选择失败步骤与上游检查点，将从检查点起回退并重跑至失败节点（含中间步骤）。
      </p>
      <a-form :model="checkpointForm" layout="vertical">
        <a-form-item label="失败步骤" required>
          <a-select v-model="checkpointForm.failedTaskId" placeholder="选择失败步骤">
            <a-option v-for="item in failedTasks" :key="item.id" :value="item.id">
              {{ dagNodeName(item) }} · {{ item.ref_job_name || item.status }}
            </a-option>
          </a-select>
        </a-form-item>
        <a-form-item label="检查点（上游成功节点）" required>
          <a-select
            v-model="checkpointForm.checkpointName"
            placeholder="选择检查点"
            :disabled="!checkpointOptions.length"
          >
            <a-option v-for="opt in checkpointOptions" :key="opt.value" :value="opt.value">
              {{ opt.label }}
            </a-option>
          </a-select>
          <div v-if="checkpointForm.failedTaskId && !checkpointOptions.length" class="field-hint">
            该失败步骤没有可用的上游成功节点作为检查点
          </div>
        </a-form-item>
      </a-form>
      <div v-if="checkpointSubmitBlockReason" class="submit-block-reason">
        {{ checkpointSubmitBlockReason }}
      </div>
    </a-modal>
  </div>
</template>

<script setup>
import { computed, onMounted, onUnmounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Message, Modal } from '@arco-design/web-vue'
import {
  IconBulb,
  IconExpand,
  IconFullscreen,
  IconFullscreenExit,
  IconLeft,
  IconPlayArrow,
  IconRefresh,
} from '@arco-design/web-vue/es/icon'
import API from '@/api'
import DetailTabMetricChip from '@/components/shared/DetailTabMetricChip.vue'
import DetailTabOverviewShell from '@/components/shared/DetailTabOverviewShell.vue'
import DetailTabStatusPanel from '@/components/shared/DetailTabStatusPanel.vue'
import { useAssistant } from '@/composables/useAssistant'
import { useFootprintBack } from '@/composables/useFootprintBack'
import { usePipelineRunStream } from '@/composables/usePipelineRunStream'
import { useTabAnchor } from '@/composables/useTabAnchor'
import token from '@/stores/token'
import PipelineRunDagView from './pipeline/PipelineRunDagView.vue'
import PipelineFailedStepsPanel from './pipeline/PipelineFailedStepsPanel.vue'
import PipelineRunProgressStrip from './pipeline/PipelineRunProgressStrip.vue'
import PipelineRunStepStrip from './pipeline/PipelineRunStepStrip.vue'
import PipelineStepDetailPanel from './pipeline/PipelineStepDetailPanel.vue'
import {
  countTaskProgress,
  findActivePipelineTask,
  formatDuration,
  formatDurationSeconds,
  maskNotifyWebhookURL,
  pipelineRunStatusBadge,
  pipelineRunStatusLabel,
  topoSortPipelineTasks,
} from '@/utils/pipelineRun'
import {
  ensurePipelineTaskCatalog,
  isPipelineCancelable,
  isPipelineRunning,
  shortPipelineId,
} from '@/utils/pipelineTask'
import {
  ensureTaskCatalog,
  taskCancelModeLabel,
} from '@/utils/task'
import {
  canRerunPipelineTask,
  checkpointOptions as buildCheckpointOptions,
  dagNodeName,
  findFailedTasks,
} from '@/utils/pipelineCheckpoint'
import { resolvePipelineTriggerLink, triggerLinkLabel } from '@/utils/pipelineTriggerLink'
import { normalizeRunStatus, isTaskWaitingStatus, isTaskAuditStatus } from '@/utils/pipelineRunDag'
import { auditReasonLabel, auditRunBlockReason, operateRunBlockReason, taskEscalationHint } from '@/utils/pipelineRunAuth'
import {
  findFirstFailedTaskId,
  findFirstRunningTaskId,
  hasRunningTask,
  nodeMatchesStatusFilter,
  taskMatchesDagQuery,
} from '@/utils/pipelineDagSearch'

const route = useRoute()
const router = useRouter()
const runId = computed(() => String(route.params.id || ''))
const { goBack } = useFootprintBack({ name: 'PipelineTaskList' })
const assistant = useAssistant()

const askAssistant = (task) => {
  const step = task || failedTasks.value[0]
  if (!step?.id) {
    Message.warning('未找到失败步骤')
    return
  }
  assistant.open({
    namespace: token.value?.namespace_name || 'default',
    surface: 'pipeline_task_failed',
    resource_kind: 'pipeline_task',
    resource_id: step.id,
    hints: {
      failed_step_id: step.id,
      pipeline_task_id: detail.value?.id || '',
    },
    preset_prompt: '解释这次失败，并给出可执行的下一步',
  })
}

const loading = ref(false)
const syncing = ref(false)
const canceling = ref(false)
const forceCanceling = ref(false)
const rerunningTaskId = ref('')
const auditingTaskId = ref('')
const resumingTaskId = ref('')
const userProfile = ref(null)
const checkpointModalVisible = ref(false)
const checkpointSubmitting = ref(false)
const selectedDagTaskId = ref('')
const suppressStepQuerySync = ref(false)
const autoFollowRunning = ref(true)
const liveNow = ref(Date.now())
const dagFitTrigger = ref(0)
const dagFullscreen = ref(false)
const dagSearchQuery = ref('')
const dagStatusFilter = ref('')
const stepLogSearch = ref('')
const dagSearchInputRef = ref(null)
let dagFullscreenFitTimers = []
let liveTimer = null
const checkpointForm = reactive({
  failedTaskId: '',
  checkpointName: '',
})
const detail = ref(null)
const catalog = reactive({
  statusMap: {},
  triggerMap: {},
  workspaceGcMap: {},
  workspaceBackendMap: {},
  admissionStateMap: {},
})

const { activeTab } = useTabAnchor(['run', 'steps', 'params'], {
  defaultTab: 'run',
  legacyTabMap: { overview: 'run' },
})

const streamEnabled = computed(
  () => !!detail.value && isPipelineRunning(detail.value.status),
)

usePipelineRunStream(runId, {
  enabled: streamEnabled,
  onSnapshot: (data) => {
    detail.value = data
  },
  onDone: (data) => {
    detail.value = data
  },
})

const stepColumns = [
  { title: '节点', slotName: 'node', ellipsis: true },
  { title: '状态', slotName: 'status', width: 110, align: 'center' },
  { title: '进度', slotName: 'progress', width: 120, ellipsis: true },
  { title: '下次检查', slotName: 'wake_at', width: 168 },
  { title: 'Agent', slotName: 'agent', width: 140, ellipsis: true },
  { title: '开始', slotName: 'start_at', width: 168 },
  { title: '耗时', slotName: 'duration', width: 100 },
  { title: '操作', slotName: 'actions', width: 240, align: 'center' },
]

const isFailedRun = computed(() => String(detail.value?.status || '').toLowerCase() === 'failed')

const isCancelableRun = computed(() => isPipelineCancelable(detail.value?.status))

const isPipelineEnded = computed(() => Boolean(detail.value) && !isCancelableRun.value)

const canCancelPipeline = computed(() => isCancelableRun.value && !canceling.value)

const cancelLabel = computed(() => taskCancelModeLabel('graceful'))

const forceCancelLabel = computed(() => taskCancelModeLabel('force'))

const cancelPipelineBlockReason = computed(() => {
  if (!detail.value) return '运行记录未加载'
  if (!isCancelableRun.value) return '流水线已结束'
  if (canceling.value) return '正在取消…'
  return ''
})

const forceCancelPipelineBlockReason = computed(() => {
  if (!detail.value) return '运行记录未加载'
  if (!isCancelableRun.value) return '流水线已结束'
  if (forceCanceling.value) return '正在强制取消…'
  return ''
})

const failedTasks = computed(() => findFailedTasks(detail.value?.tasks || []))

const hasRunningStep = computed(() => hasRunningTask(detail.value?.tasks || []))

const triggerLink = computed(() => resolvePipelineTriggerLink(detail.value))

const triggerDisplayText = computed(() =>
  triggerLinkLabel(detail.value, catalog.triggerMap),
)

const workspaceAnchorText = computed(() => {
  const id = String(detail.value?.workspace_anchor_agent_id || '').trim()
  return id || ''
})

const workspaceGcText = computed(() => {
  const raw = String(detail.value?.workspace_gc || 'on_success').trim()
  return (
    catalog.workspaceGcMap[raw] ||
    ({ on_success: '成功后回收', on_terminal: '终态回收', retain: '保留' }[raw] || raw)
  )
})

const workspaceBackendText = computed(() => {
  const raw = String(detail.value?.workspace_backend || 'local').trim()
  return (
    catalog.workspaceBackendMap[raw] ||
    (raw === 'object_storage' ? '对象存储（软亲和）' : '本机 SharedDir')
  )
})

const notifyWebhookDisplay = computed(() => {
  const raw =
    detail.value?.notify_webhook_url ||
    (String(detail.value?.lark_notify_group_id || '').startsWith('http')
      ? detail.value.lark_notify_group_id
      : '')
  return maskNotifyWebhookURL(raw)
})

const selectedDagTask = computed(() => {
  const id = String(selectedDagTaskId.value || '').trim()
  if (!id) return null
  return (detail.value?.tasks || []).find((task) => task.id === id) || null
})

const sortedTasks = computed(() => topoSortPipelineTasks(detail.value?.tasks || [], dagNodeName))

const taskCount = computed(() => (detail.value?.tasks || []).length)

const dagFilterActive = computed(
  () => Boolean(String(dagSearchQuery.value || '').trim() || dagStatusFilter.value),
)

const dagVisibleCount = computed(() =>
  (detail.value?.tasks || []).filter(
    (task) =>
      taskMatchesDagQuery(task, dagSearchQuery.value) &&
      nodeMatchesStatusFilter(task.status, dagStatusFilter.value),
  ).length,
)

const focusDagNodeName = computed(() => {
  if (!selectedDagTask.value) return ''
  return dagNodeName(selectedDagTask.value)
})

const refitDagCanvas = () => {
  dagFitTrigger.value += 1
}

const clearDagFullscreenFitTimers = () => {
  dagFullscreenFitTimers.forEach((id) => window.clearTimeout(id))
  dagFullscreenFitTimers = []
}

const scheduleDagFitAfterFullscreen = () => {
  clearDagFullscreenFitTimers()
  // 等 fixed 布局尺寸稳定后再 fit，避免仍按旧高度缩放
  ;[60, 180, 360].forEach((ms) => {
    dagFullscreenFitTimers.push(window.setTimeout(() => {
      refitDagCanvas()
    }, ms))
  })
}

const setDagFullscreen = (active) => {
  if (dagFullscreen.value === active) return
  dagFullscreen.value = active
  document.body.classList.toggle('pipeline-editor-fullscreen', active)
  document.body.style.overflow = active ? 'hidden' : ''
  scheduleDagFitAfterFullscreen()
}

const toggleDagFullscreen = () => {
  setDagFullscreen(!dagFullscreen.value)
}

const jumpToFirstFailed = () => {
  const id = findFirstFailedTaskId(detail.value?.tasks || [])
  if (!id) {
    Message.info('当前运行没有失败步骤')
    return
  }
  dagStatusFilter.value = 'failed'
  dagSearchQuery.value = ''
  stepLogSearch.value = 'ERROR'
  selectStepWithLogs({ id })
  refitDagCanvas()
}

const jumpToRunning = () => {
  const tasks = detail.value?.tasks || []
  const id = findFirstRunningTaskId(tasks)
  if (!id) {
    Message.info('当前没有活跃中的步骤')
    return
  }
  const target = tasks.find((t) => t?.id === id)
  const cls = normalizeRunStatus(target?.status)
  dagStatusFilter.value = cls === 'pending' ? 'pending' : 'running'
  dagSearchQuery.value = ''
  stepLogSearch.value = ''
  selectStepWithLogs(target)
  refitDagCanvas()
}

const selectStepWithLogs = (record) => {
  if (!record?.id) return
  autoFollowRunning.value = false
  applySelectedStep(record.id, { resetStepTab: false })
  router.replace({ query: { ...route.query, step: record.id, stepTab: 'logs' } })
}

const currentStepIndex = computed(() => {
  const idx = sortedTasks.value.findIndex((task) => task.id === selectedDagTaskId.value)
  return idx >= 0 ? idx + 1 : 0
})

const hasPrevStep = computed(() => currentStepIndex.value > 1)
const hasNextStep = computed(
  () => currentStepIndex.value > 0 && currentStepIndex.value < sortedTasks.value.length,
)

const liveDurationText = computed(() => {
  if (!detail.value) return '-'
  if (isPipelineRunning(detail.value.status)) {
    liveNow.value
    return formatDuration(detail.value.start_at, null)
  }
  return formatDuration(detail.value.start_at, detail.value.end_at)
})

const timeoutBudgetText = computed(() => formatDurationSeconds(detail.value?.timeout_second))

const selectedFailedTask = computed(() =>
  failedTasks.value.find((item) => item.id === checkpointForm.failedTaskId) || null,
)

const checkpointOptions = computed(() => {
  if (!selectedFailedTask.value) return []
  return buildCheckpointOptions(detail.value?.tasks || [], selectedFailedTask.value)
})

const hasAnyCheckpoint = computed(() =>
  failedTasks.value.some(
    (task) => buildCheckpointOptions(detail.value?.tasks || [], task).length > 0,
  ),
)

const canOpenCheckpointRerun = computed(
  () => isFailedRun.value && failedTasks.value.length > 0 && hasAnyCheckpoint.value,
)

const rerunCheckpointBlockReason = computed(() => {
  if (!isFailedRun.value) return '仅失败状态的运行可使用检查点重跑'
  if (!failedTasks.value.length) return '未找到失败步骤，请先同步状态'
  if (!hasAnyCheckpoint.value) return '没有可用的上游成功检查点，请尝试对失败步骤单独重跑'
  return ''
})

const checkpointSubmitBlockReason = computed(() => {
  if (!checkpointForm.failedTaskId) return '请选择失败步骤'
  if (!checkpointForm.checkpointName) return '请选择检查点'
  return ''
})

const statusTagColor = computed(() => {
  const badge = pipelineRunStatusBadge(detail.value)
  if (badge === 'success') return 'green'
  if (badge === 'danger') return 'red'
  if (badge === 'processing') return 'arcoblue'
  if (badge === 'warning') return 'orangered'
  return 'gray'
})

const progressText = computed(() => {
  const { total, done } = countTaskProgress(detail.value?.tasks || [])
  if (!total) return '-'
  return `${done} / ${total}`
})

const admissionWaitText = computed(() => {
  const d = detail.value
  if (!d || String(d.admission_state || '').toLowerCase() !== 'waiting') return ''
  const parts = []
  const pos = Number(d.admission_queue_position || 0)
  if (pos > 0) parts.push(`第 ${pos} 位`)
  if (d.admission_waits_on) parts.push(`持锁 ${String(d.admission_waits_on).slice(0, 8)}…`)
  if (d.admission_deadline) {
    try {
      parts.push(`截止 ${new Date(d.admission_deadline).toLocaleString('zh-CN')}`)
    } catch {
      /* ignore */
    }
  }
  return parts.length ? parts.join(' · ') : '排队等待资源组'
})

/** 设计 §10：等待中 / 待审核 Hero 提示 */
const parkedHeroHint = computed(() => {
  const d = detail.value
  if (d && String(d.admission_state || '').toLowerCase() === 'waiting') {
    const pos = Number(d.admission_queue_position || 0)
    const rank = pos > 0 ? `第 ${pos} 位` : '排队中'
    const holder = d.admission_waits_on
      ? ` · 持锁运行 ${String(d.admission_waits_on).slice(0, 8)}…`
      : ''
    return `等待资源组（准入闸）${rank}${holder} · 未占用 Agent 槽`
  }
  if (d && String(d.admission_state || '').toLowerCase() === 'materializing') {
    return '已获锁，正在落步骤（materializing）· 尚未领取 Agent 槽'
  }
  const tasks = detail.value?.tasks || []
  const audit = tasks.find((t) => isTaskAuditStatus(t?.status))
  if (audit) {
    const reason = auditReasonLabel(audit.status_extras?.audit_reason)
    const esc = taskEscalationHint(audit)
    const base = `等待人工审核 · 步骤 ${dagNodeName(audit)} · ${reason} · 可在步骤列表放行 / 重试 / 终止`
    return esc ? `${base} · ${esc}` : base
  }
  const waiting = tasks.find((t) => isTaskWaitingStatus(t?.status))
  if (waiting) {
    const progress = String(
      waiting.status_extras?.progress || waiting.output?._progress || '',
    ).trim()
    let when = ''
    if (waiting.wake_at) {
      try {
        when = new Date(waiting.wake_at).toLocaleString('zh-CN', {
          hour: '2-digit',
          minute: '2-digit',
        })
      } catch {
        when = ''
      }
    }
    const bits = [`等执行节点 · 步骤 ${dagNodeName(waiting)}`]
    if (progress) bits.push(progress)
    if (when) bits.push(`预计 ${when}`)
    const esc = taskEscalationHint(waiting)
    const base = bits.join(' · ')
    return esc ? `${base} · ${esc}` : base
  }
  return ''
})

const pipelineTimeoutHint = computed(() => {
  if (!detail.value?.escalation_at) return ''
  if (!isPipelineRunning(detail.value.status)) return ''
  return String(detail.value.message || '').trim() || '整单即将超时'
})

const parkedEscalationActive = computed(() => {
  const tasks = detail.value?.tasks || []
  return tasks.some((t) => !!taskEscalationHint(t)) || !!pipelineTimeoutHint.value
})

const durationText = computed(() => liveDurationText.value)

const selectStepManual = (record) => {
  if (!record?.id) return
  stepLogSearch.value = ''
  autoFollowRunning.value = false
  applySelectedStep(record.id, { resetStepTab: true })
}

const onDagNodeClick = () => {
  autoFollowRunning.value = false
}

const goPrevStep = () => {
  const idx = currentStepIndex.value - 1
  if (idx <= 0) return
  selectStepManual(sortedTasks.value[idx - 2])
}

const goNextStep = () => {
  const idx = currentStepIndex.value
  if (idx <= 0 || idx >= sortedTasks.value.length) return
  selectStepManual(sortedTasks.value[idx])
}

const copyRunId = async () => {
  if (!detail.value?.id) return
  try {
    await navigator.clipboard.writeText(detail.value.id)
    Message.success('已复制运行 ID')
  } catch {
    Message.error('复制失败')
  }
}

const goRunAgain = () => {
  if (!detail.value?.template_id) return
  router.push({ name: 'PipelineRun', params: { templateId: detail.value.template_id } })
}

const handleGlobalKeydown = (ev) => {
  if (activeTab.value !== 'run') return
  if (ev.key === 'Escape' && dagFullscreen.value) {
    ev.preventDefault()
    setDagFullscreen(false)
    return
  }
  const tag = String(ev.target?.tagName || '').toLowerCase()
  const inInput = tag === 'input' || tag === 'textarea' || ev.target?.isContentEditable
  if (inInput) return
  if (ev.key === 'ArrowLeft') {
    ev.preventDefault()
    goPrevStep()
  } else if (ev.key === 'ArrowRight') {
    ev.preventDefault()
    goNextStep()
  } else if (ev.key === '/' && !ev.metaKey && !ev.ctrlKey) {
    ev.preventDefault()
    dagSearchInputRef.value?.$el?.querySelector('input')?.focus()
  } else if (ev.key === 'Escape' && (dagFilterActive.value || dagSearchQuery.value)) {
    ev.preventDefault()
    dagSearchQuery.value = ''
    dagStatusFilter.value = ''
  }
}

const startLiveTimer = () => {
  stopLiveTimer()
  if (!isPipelineRunning(detail.value?.status)) return
  liveTimer = window.setInterval(() => {
    liveNow.value = Date.now()
  }, 1000)
}

const stopLiveTimer = () => {
  if (liveTimer) {
    clearInterval(liveTimer)
    liveTimer = null
  }
}

const canRerunStep = (record) => {
  if (!isFailedRun.value && !isPipelineRunning(detail.value?.status)) {
    return canRerunPipelineTask(record)
  }
  if (isFailedRun.value) return canRerunPipelineTask(record)
  return false
}

const rerunStepBlockReason = (record) => {
  if (isPipelineRunning(detail.value?.status)) return '流水线仍在运行中，请等待结束或先同步状态'
  if (!canRerunPipelineTask(record)) return '仅失败或已取消的步骤可重跑'
  if (!isFailedRun.value) return '当前流水线未处于失败状态'
  return '无法重跑该步骤'
}

const paramRows = computed(() => detail.value?.params || [])

const outputRows = computed(() => {
  const output = detail.value?.output || {}
  return Object.entries(output).map(([key, value]) => ({ key, value: String(value ?? '') }))
})

const formatTime = (time) => {
  if (!time) return '-'
  return new Date(time).toLocaleString('zh-CN')
}

const stepProgressText = (record) =>
  String(record?.status_extras?.progress || record?.output?._progress || '').trim()

const taskStatusBadge = (status) => {
  if (status === '成功') return 'success'
  if (status === '失败') return 'danger'
  if (status === '运行中' || status === '等待中' || status === '待审核') return 'processing'
  if (status === '取消' || status === '忽略执行') return 'warning'
  return 'normal'
}

const pickDefaultStepId = (tasks = [], preferredId = '') => {
  const list = tasks || []
  const preferred = String(preferredId || '').trim()
  if (preferred && list.some((task) => task.id === preferred)) return preferred

  const running = list.find(
    (task) =>
      task.status === '运行中' ||
      task.status === '等待处理' ||
      task.status === '等待中' ||
      task.status === '待审核',
  )
  if (running?.id) return running.id

  const failed = list.find((task) => task.status === '失败')
  if (failed?.id) return failed.id

  return list[0]?.id || ''
}

const syncStepQuery = (taskId, { resetStepTab = false } = {}) => {
  const query = { ...route.query }
  const id = String(taskId || '').trim()
  if (id) query.step = id
  else delete query.step
  if (resetStepTab) delete query.stepTab
  router.replace({ query })
}

const applySelectedStep = (taskId, { resetStepTab = false, writeQuery = true } = {}) => {
  const id = String(taskId || '').trim()
  selectedDagTaskId.value = id
  if (writeQuery) syncStepQuery(id, { resetStepTab })
}

const focusStep = (record, { logSearch = '' } = {}) => {
  if (!record?.id) return
  stepLogSearch.value = logSearch
  activeTab.value = 'run'
  selectStepWithLogs(record)
}

const focusFailedStep = (record, options = {}) => {
  focusStep(record, { logSearch: options.logSearch || 'ERROR' })
}

const onStepRowClick = (record) => {
  stepLogSearch.value = ''
  focusStep(record)
}

const stepRowClass = (record) =>
  record?.id && record.id === selectedDagTaskId.value ? 'step-row-selected' : ''

const loadDetail = async () => {
  try {
    loading.value = true
    detail.value = await API.flow.PipelineTaskDetail(runId.value, { with_template_name: true })
    const tasks = detail.value?.tasks || []
    const fromQuery = String(route.query.step || '').trim()
    const nextId = pickDefaultStepId(tasks, fromQuery || selectedDagTaskId.value)
    if (nextId) {
      suppressStepQuerySync.value = true
      applySelectedStep(nextId, { writeQuery: !fromQuery && !selectedDagTaskId.value })
      suppressStepQuerySync.value = false
    }
  } catch {
    detail.value = null
  } finally {
    loading.value = false
  }
}

const handleSync = async () => {
  if (!detail.value?.id) return
  try {
    syncing.value = true
    await API.flow.SyncPipeline({ pipeline_task_ids: [detail.value.id] })
    Message.success('已同步')
    await loadDetail()
  } catch (err) {
    Message.error(err?.message || '同步失败')
  } finally {
    syncing.value = false
  }
}

const handleCancelPipeline = (force = false) => {
  if (!detail.value?.id) return
  if (force && forceCancelPipelineBlockReason.value) return
  if (!force && !canCancelPipeline.value) return
  Modal.confirm({
    title: force ? forceCancelLabel.value : '取消流水线运行',
    content: force
      ? '将立刻 SIGKILL 仍占槽的步骤。此操作不可恢复。'
      : '将停止未完成的步骤并向 Agent 下发取消指令，此操作不可恢复。',
    okText: '确认',
    cancelText: '返回',
    okButtonProps: { status: 'danger' },
    onOk: async () => {
      try {
        if (force) forceCanceling.value = true
        else canceling.value = true
        await API.flow.CancelPipeline({
          pipeline_task_id: detail.value.id,
          reason: force ? '强制取消' : '用户取消',
          force,
        })
        Message.success(force ? '已强制取消运行' : '已取消运行')
        await loadDetail()
      } catch (err) {
        Message.error(err?.message || '取消失败')
        throw err
      } finally {
        canceling.value = false
        forceCanceling.value = false
      }
    },
  })
}

const goTask = (record) => {
  if (!record?.id) return
  router.push({ name: 'TaskDetail', params: { id: record.id }, query: { tab: 'logs' } })
}

const goTemplate = () => {
  if (!detail.value?.template_id) return
  router.push({ name: 'PipelineTemplateEdit', params: { id: detail.value.template_id } })
}

const goTriggerSource = () => {
  const link = triggerLink.value
  if (!link?.routeName) return
  router.push({
    name: link.routeName,
    params: link.params,
    query: link.query,
  })
}

const openCheckpointModal = () => {
  const tasks = detail.value?.tasks || []
  const first =
    failedTasks.value.find((task) => buildCheckpointOptions(tasks, task).length > 0) ||
    failedTasks.value[0]
  checkpointForm.failedTaskId = first?.id || ''
  const opts = first ? buildCheckpointOptions(tasks, first) : []
  checkpointForm.checkpointName = opts[0]?.value || ''
  checkpointModalVisible.value = true
}

const closeCheckpointModal = () => {
  checkpointModalVisible.value = false
}

watch(
  () => checkpointForm.failedTaskId,
  (id) => {
    const task = failedTasks.value.find((item) => item.id === id)
    const opts = task ? buildCheckpointOptions(detail.value?.tasks || [], task) : []
    checkpointForm.checkpointName = opts.some((opt) => opt.value === checkpointForm.checkpointName)
      ? checkpointForm.checkpointName
      : opts[0]?.value || ''
  },
)

watch(selectedDagTaskId, (id, oldId) => {
  if (suppressStepQuerySync.value) return
  if (id === oldId) return
  syncStepQuery(id, { resetStepTab: true })
})

watch(
  () => route.query.step,
  (step) => {
    const id = String(step || '').trim()
    if (!id || id === selectedDagTaskId.value) return
    const exists = (detail.value?.tasks || []).some((task) => task.id === id)
    if (exists) {
      suppressStepQuerySync.value = true
      selectedDagTaskId.value = id
      suppressStepQuerySync.value = false
    }
  },
)

/** P3：助手深链 ?action=rerun → 打开步骤重跑确认（仍人在环）。 */
watch(
  () => [detail.value?.id, route.query.action, route.query.step],
  () => {
    if (String(route.query.action || '') !== 'rerun') return
    if (!detail.value?.id) return
    const stepId = String(route.query.step || selectedDagTaskId.value || '').trim()
    const tasks = detail.value.tasks || []
    const record =
      (stepId && tasks.find((t) => t.id === stepId)) ||
      findFailedTasks(tasks)[0] ||
      null
    const q = { ...route.query }
    delete q.action
    router.replace({ query: q })
    if (!record) {
      Message.warning('未找到可重跑的失败步骤')
      return
    }
    if (stepId && record.id === stepId) {
      selectedDagTaskId.value = stepId
    }
    handleRerunStep(record)
  },
)

watch(
  () => detail.value?.tasks,
  (tasks) => {
    if (!selectedDagTaskId.value) {
      const nextId = pickDefaultStepId(tasks || [], String(route.query.step || ''))
      if (nextId) applySelectedStep(nextId, { writeQuery: !route.query.step })
      return
    }
    const stillExists = (tasks || []).some((item) => item.id === selectedDagTaskId.value)
    if (!stillExists) {
      applySelectedStep(pickDefaultStepId(tasks || []), { resetStepTab: true })
    }
  },
  { deep: true },
)

watch(
  () => findActivePipelineTask(detail.value?.tasks || [])?.id,
  (activeId) => {
    if (!autoFollowRunning.value || !streamEnabled.value || !activeId) return
    if (activeId === selectedDagTaskId.value) return
    suppressStepQuerySync.value = true
    applySelectedStep(activeId, { resetStepTab: false })
    suppressStepQuerySync.value = false
  },
)

watch(
  () => detail.value?.status,
  () => {
    startLiveTimer()
  },
)

const submitCheckpointRerun = async () => {
  if (checkpointSubmitBlockReason.value) return
  try {
    checkpointSubmitting.value = true
    await API.flow.PipelineTaskRerunFromCheckpoint({
      failed_task_id: checkpointForm.failedTaskId,
      checkpoint_name: checkpointForm.checkpointName,
    })
    Message.success('已从检查点发起重跑')
    checkpointModalVisible.value = false
    await loadDetail()
  } catch (err) {
    Message.error(err?.message || '检查点重跑失败')
  } finally {
    checkpointSubmitting.value = false
  }
}

const handleRerunStep = (record) => {
  if (!record?.id || !canRerunStep(record)) return
  Modal.confirm({
    title: '重跑步骤',
    content: `确定重跑步骤「${dagNodeName(record)}」吗？`,
    onOk: async () => {
      try {
        rerunningTaskId.value = record.id
        await API.flow.PipelineTaskRerun({ task_id: record.id, clone: false })
        Message.success('已发起步骤重跑')
        await loadDetail()
      } catch (err) {
        Message.error(err?.message || '重跑失败')
      } finally {
        rerunningTaskId.value = ''
      }
    },
  })
}

const isAuditStep = (record) => isTaskAuditStatus(record?.status)
const isWaitingStep = (record) => isTaskWaitingStatus(record?.status)

const auditBlockReason = computed(() => auditRunBlockReason(detail.value, userProfile.value))
const operateBlockReason = computed(() => operateRunBlockReason(detail.value, userProfile.value))

const stepAuditReason = (record) => {
  if (!isAuditStep(record)) return ''
  return auditReasonLabel(record?.status_extras?.audit_reason)
}

const handleAudit = (record, action) => {
  if (!record?.id || !detail.value?.id) return
  if (auditBlockReason.value) {
    Message.warning(auditBlockReason.value)
    return
  }
  const labels = { approve: '放行继续', retry: '重试步骤', reject: '终止流水线' }
  Modal.confirm({
    title: labels[action] || '审核',
    content: `对步骤「${dagNodeName(record)}」执行「${labels[action]}」？`,
    onOk: async () => {
      try {
        auditingTaskId.value = record.id
        await API.flow.PipelineTaskAudit({
          pipeline_task_id: detail.value.id,
          task_id: record.id,
          action,
        })
        Message.success('审核操作已提交')
        await loadDetail()
      } catch (err) {
        Message.error(err?.message || '审核失败')
      } finally {
        auditingTaskId.value = ''
      }
    },
  })
}

const handleResumeWaiting = async (record) => {
  if (!record?.id) return
  if (operateBlockReason.value) {
    Message.warning(operateBlockReason.value)
    return
  }
  try {
    resumingTaskId.value = record.id
    await API.flow.PipelineTaskResumeWaiting({ task_id: record.id })
    Message.success('已唤醒等待中步骤')
    await loadDetail()
  } catch (err) {
    Message.error(err?.message || '唤醒失败')
  } finally {
    resumingTaskId.value = ''
  }
}

onMounted(async () => {
  window.addEventListener('keydown', handleGlobalKeydown)
  try {
    userProfile.value = await API.mcenter.UserProfile()
  } catch {
    userProfile.value = null
  }
  const cat = await ensurePipelineTaskCatalog()
  await ensureTaskCatalog()
  catalog.statusMap = cat.statusMap
  catalog.triggerMap = cat.triggerMap
  catalog.admissionStateMap = cat.admissionStateMap || {}
  catalog.workspaceGcMap = cat.workspaceGcMap || {}
  catalog.workspaceBackendMap = cat.workspaceBackendMap || {}
  await loadDetail()
  startLiveTimer()
})

onUnmounted(() => {
  window.removeEventListener('keydown', handleGlobalKeydown)
  stopLiveTimer()
  clearDagFullscreenFitTimers()
  document.body.classList.remove('pipeline-editor-fullscreen')
  document.body.style.overflow = ''
})
</script>

<style scoped>
.detail-spin {
  display: block;
  width: 100%;
}

.name-cell {
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.muted-text {
  color: var(--color-text-3);
  font-size: 12px;
}

.timeout-budget {
  color: var(--color-text-3);
}

.status-cell {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 2px;
}

.status-sub {
  font-size: 11px;
}

.modal-hint {
  margin: 0 0 12px;
  font-size: 13px;
  color: var(--color-text-3);
  line-height: 1.6;
}

.field-hint {
  margin-top: 6px;
  font-size: 12px;
  color: rgb(var(--orange-6));
}

.submit-block-reason {
  margin-top: 8px;
  font-size: 13px;
  color: rgb(var(--danger-6));
}

.run-workbench {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.run-dag-stage {
  margin-bottom: 0;
  padding: 12px 16px 16px;
}

.run-dag-stage.is-fullscreen {
  position: fixed;
  inset: 0;
  z-index: 1100;
  display: flex;
  flex-direction: column;
  margin: 0;
  padding: 12px 16px 16px;
  border: none;
  border-radius: 0;
  background: #fff;
  overflow: hidden;
  isolation: isolate;
}

.run-dag-stage.is-fullscreen .run-dag-toolbar,
.run-dag-stage.is-fullscreen .run-dag-filter-row,
.run-dag-stage.is-fullscreen .run-dag-progress {
  flex-shrink: 0;
}

.run-dag-stage.is-fullscreen :deep(.run-dag-canvas) {
  flex: 1 1 auto;
  min-height: 0;
  height: auto !important;
}

.run-dag-toolbar {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 16px;
  margin-bottom: 4px;
}

.run-dag-toolbar-main {
  display: flex;
  align-items: baseline;
  gap: 10px;
  flex-wrap: wrap;
}

.run-dag-toolbar-main .detail-block-title {
  margin-bottom: 0;
}

.run-dag-meta {
  font-size: 12px;
  color: var(--color-text-3);
}

.run-dag-toolbar-actions {
  flex-shrink: 0;
}

.run-dag-progress {
  margin-bottom: 0;
}

.run-dag-filter-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 10px;
  margin: 8px 0 10px;
}

.dag-search-input {
  width: min(280px, 100%);
  flex-shrink: 0;
}

.dag-filter-hint {
  font-size: 12px;
  color: var(--color-text-3);
  font-variant-numeric: tabular-nums;
}

.dag-follow-wrap {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  font-size: 12px;
  color: var(--color-text-2);
}

.dag-follow-label {
  white-space: nowrap;
}

.run-id-chip {
  font-size: 12px;
  margin-right: 4px;
}

.copy-id-btn {
  padding: 0 4px;
  height: auto;
  vertical-align: baseline;
}

.detail-hero-parked {
  margin: 8px 0 0;
  font-size: 13px;
  line-height: 1.5;
  color: #722ed1;
}

.detail-hero-parked.is-escalation {
  color: rgb(var(--orange-6));
  font-weight: 500;
}

.dot-sep {
  margin: 0 6px;
  color: var(--color-text-4);
}

.run-workbench-dag {
  margin-bottom: 0;
}

.step-panel-empty {
  padding: 32px 16px;
  text-align: center;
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

:deep(.step-row-selected .arco-table-td) {
  background: rgb(var(--primary-1));
}
</style>
