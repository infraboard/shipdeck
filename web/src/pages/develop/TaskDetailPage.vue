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
              <h1 class="detail-hero-title">
                {{ detail.ref_job_name || detail.name || detail.id }}
              </h1>
              <a-tag :color="statusColor(detail.status)" size="medium">
                {{ detail.status || '-' }}
              </a-tag>
              <a-tag v-if="isCancelRequested" color="orangered" size="medium">
                取消中
              </a-tag>
              <a-tag v-if="waitReasonLabel" color="orangered" size="medium">
                {{ waitReasonLabel }}
              </a-tag>
              <a-tag v-if="awaitingReleaseProgram" color="orangered" size="medium">
                等待全链路发布
              </a-tag>
              <a-tag v-else-if="awaitingReleaseSession" color="orangered" size="medium">
                等待发布会话
              </a-tag>
            </div>
            <p class="detail-hero-desc">
              {{ detail.description || '暂无描述' }}
            </p>
          </div>
          <div class="detail-hero-actions">
            <a-button
              v-if="pipelineTaskId"
              type="outline"
              @click="goPipelineTask"
            >
              所属流水线运行
            </a-button>
            <a-button
              v-if="releaseProgramId"
              type="outline"
              @click="goReleaseProgram"
            >
              进入全链路发布
            </a-button>
            <a-button
              v-if="releaseSessionId"
              type="outline"
              @click="goReleaseSession"
            >
              进入发布会话
            </a-button>
            <a-tooltip v-if="cancelBlockReason" :content="cancelBlockReason">
              <span>
                <a-button
                  v-if="showCancelActions"
                  status="danger"
                  disabled
                >
                  {{ cancelLabel }}
                </a-button>
              </span>
            </a-tooltip>
            <a-button
              v-else-if="showCancelActions"
              status="danger"
              :loading="canceling"
              @click="handleCancel(false)"
            >
              {{ cancelLabel }}
            </a-button>
            <a-tooltip v-if="forceCancelBlockReason" :content="forceCancelBlockReason">
              <span>
                <a-button
                  v-if="showCancelActions || isTaskEnded"
                  status="danger"
                  disabled
                >
                  {{ forceCancelLabel }}
                </a-button>
              </span>
            </a-tooltip>
            <a-button
              v-else-if="showCancelActions"
              status="danger"
              :loading="forceCanceling"
              @click="handleCancel(true)"
            >
              {{ forceCancelLabel }}
            </a-button>
            <a-button
              v-if="canRerun"
              type="primary"
              @click="goRerun"
            >
              <template #icon><icon-play-arrow /></template>
              重新运行
            </a-button>
            <a-button v-if="isFailedTask" @click="askAssistant">
              <template #icon><icon-bulb /></template>
              问助手
            </a-button>
            <a-button @click="loadAll">
              <template #icon><icon-refresh /></template>
              刷新
            </a-button>
          </div>
        </section>

        <div class="detail-body">
          <div class="detail-tabs-card page-panel">
            <a-tabs v-model:active-key="activeTab" type="line">
              <a-tab-pane key="basic" title="运行信息">
                <div class="detail-tab-panel">
                  <div class="detail-blocks">
                    <section class="detail-block">
                      <h3 class="detail-block-title">基本信息</h3>
                      <div class="detail-fields">
                        <div class="detail-field is-full">
                          <div class="detail-field-label">任务 ID</div>
                          <div class="detail-field-value"><code>{{ detail.id }}</code></div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">Runner</div>
                          <div class="detail-field-value">{{ detail.name || '-' }}</div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">所属空间</div>
                          <div class="detail-field-value">
                            <code>{{ detail.namespace || 'default' }}</code>
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">关联 Job</div>
                          <div class="detail-field-value">
                            <a
                              v-if="refJobId"
                              class="primary-link"
                              href="javascript:;"
                              @click.prevent="goJobDetail"
                            >
                              {{ detail.ref_job_name || refJobId }}
                            </a>
                            <span v-else-if="detail.ref_job_name">{{ detail.ref_job_name }}</span>
                            <span v-else class="is-muted">-</span>
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">状态</div>
                          <div class="detail-field-value">
                            <a-badge
                              :status="statusBadge(detail.status)"
                              :text="detail.status || '-'"
                            />
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">排队原因</div>
                          <div class="detail-field-value" :class="{ 'is-muted': !waitReasonLabel }">
                            {{ waitReasonLabel || '-' }}
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">退出码</div>
                          <div class="detail-field-value">{{ detail.exit_code ?? '-' }}</div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">调度 Agent</div>
                          <div class="detail-field-value">
                            {{ detail.scheduled_agent || '-' }}
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">启动人</div>
                          <div class="detail-field-value">{{ detail.run_by || '-' }}</div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">创建时间</div>
                          <div class="detail-field-value">{{ formatTime(detail.create_at) }}</div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">开始时间</div>
                          <div class="detail-field-value">{{ formatTime(detail.start_at) }}</div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">结束时间</div>
                          <div class="detail-field-value">{{ formatTime(detail.end_at) }}</div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">排队耗时</div>
                          <div class="detail-field-value num-duration">
                            {{ formatDurationMs(detail.duration?.queue_ms) }}
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">执行耗时</div>
                          <div class="detail-field-value">
                            <span class="num-duration">{{ formatDurationMs(detail.duration?.run_ms) }}</span>
                            <span v-if="detail.duration?.live" class="is-muted"> 进行中</span>
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">端到端耗时</div>
                          <div class="detail-field-value num-duration">
                            {{ formatDurationMs(detail.duration?.total_ms) }}
                          </div>
                        </div>
                        <div class="detail-field is-full">
                          <div class="detail-field-label">消息</div>
                          <div class="detail-field-value" :class="{ 'is-muted': !detail.message }">
                            {{ detail.message || '-' }}
                          </div>
                        </div>
                      </div>
                    </section>

                    <section class="detail-block">
                      <h3 class="detail-block-title">调度足迹</h3>
                      <div v-if="dispatchHops.length" class="param-stack">
                        <div
                          v-for="(hop, idx) in dispatchHops"
                          :key="`${hop.hop}-${hop.at}-${idx}`"
                          class="param-item"
                        >
                          <code class="param-name">{{ taskHopLabel(hop.hop) }}</code>
                          <div class="param-value">
                            {{ hop.code || '-' }}
                            <span v-if="hop.agent_id"> · {{ hop.agent_id }}</span>
                            <span v-if="hop.path"> · {{ hop.path }}</span>
                            <span v-if="hop.at"> · {{ formatTime(hop.at) }}</span>
                          </div>
                        </div>
                      </div>
                      <div v-else class="is-muted">暂无足迹</div>
                    </section>

                    <section class="detail-block">
                      <h3 class="detail-block-title">入参</h3>
                      <div v-if="paramEntries(detail.input_params).length" class="param-stack">
                        <div
                          v-for="item in paramEntries(detail.input_params)"
                          :key="item.key"
                          class="param-item"
                        >
                          <code class="param-name">{{ item.key }}</code>
                          <div class="param-value">{{ item.value }}</div>
                        </div>
                      </div>
                      <div v-else class="is-muted">暂无入参</div>
                    </section>

                    <section class="detail-block">
                      <h3 class="detail-block-title">执行器配置</h3>
                      <div v-if="paramEntries(detail.runner_spec).length" class="param-stack">
                        <div
                          v-for="item in paramEntries(detail.runner_spec)"
                          :key="item.key"
                          class="param-item"
                        >
                          <code class="param-name">{{ item.key }}</code>
                          <pre class="param-value pre">{{ formatMaybeJson(item.value) }}</pre>
                        </div>
                      </div>
                      <div v-else class="is-muted">暂无执行器配置</div>
                    </section>

                    <section class="detail-block">
                      <h3 class="detail-block-title">输出</h3>
                      <div v-if="paramEntries(detail.output).length" class="param-stack">
                        <div
                          v-for="item in paramEntries(detail.output)"
                          :key="item.key"
                          class="param-item"
                        >
                          <code class="param-name">{{ item.key }}</code>
                          <div class="param-value">{{ item.value }}</div>
                        </div>
                      </div>
                      <div v-else class="is-muted">暂无输出</div>
                    </section>
                  </div>
                </div>
              </a-tab-pane>

              <a-tab-pane key="logs" title="运行日志">
                <div class="detail-tab-panel">
                  <PipelineStepLogPanel
                    v-if="detail"
                    :task="detail"
                    :active="activeTab === 'logs'"
                    @stream-done="loadDetail"
                  />
                </div>
              </a-tab-pane>
            </a-tabs>
          </div>
        </div>
      </template>
      <a-empty v-else-if="!loading" description="任务不存在或已删除" />
    </a-spin>
  </div>
</template>

<script setup>
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Message, Modal } from '@arco-design/web-vue'
import { IconBulb, IconLeft, IconPlayArrow } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import { useAssistant } from '@/composables/useAssistant'
import { useFootprintBack } from '@/composables/useFootprintBack'
import { useTabAnchor } from '@/composables/useTabAnchor'
import token from '@/stores/token'
import PipelineStepLogPanel from './pipeline/PipelineStepLogPanel.vue'
import {
  ensureTaskCatalog,
  formatDurationMs,
  isTaskCompleteStatus,
  parseDispatchHops,
  taskCancelModeLabel,
  taskHopLabel,
  taskWaitReasonLabel,
} from '@/utils/task'

const route = useRoute()
const router = useRouter()
const { goBack } = useFootprintBack({ name: 'TaskList' })
const assistant = useAssistant()
const loading = ref(false)
const detail = ref(null)
const canceling = ref(false)
const forceCanceling = ref(false)
const { activeTab } = useTabAnchor(['basic', 'logs'], { defaultTab: 'logs' })
let detailPollTimer = null

const taskId = computed(() => String(route.params.id || '').trim())

const refJobId = computed(() => {
  const task = detail.value
  if (!task) return ''
  return String(task.ref_job_id || task.job_id || task.label?.job_id || task.extras?.job_id || '').trim()
})

const pipelineTaskId = computed(() => {
  const task = detail.value
  if (!task) return ''
  return String(task.pipeline_task_id || '').trim()
})

const releaseProgramId = computed(() => {
  const task = detail.value
  if (!task) return ''
  return String(task.output?.release_program_id || task.label?.release_program_id || '').trim()
})

const releaseSessionId = computed(() => {
  const task = detail.value
  if (!task) return ''
  return String(task.output?.release_session_id || task.label?.release_session_id || '').trim()
})

const awaitingReleaseProgram = computed(() => {
  const task = detail.value
  if (!task) return false
  if (task.output?.awaiting_program === 'true') return true
  return Boolean(releaseProgramId.value) && task.status === '运行中'
})

const awaitingReleaseSession = computed(() => {
  const task = detail.value
  if (!task) return false
  if (awaitingReleaseProgram.value) return false
  if (task.output?.awaiting_session === 'true') return true
  return Boolean(releaseSessionId.value) && task.status === '运行中'
})

const goPipelineTask = () => {
  const id = pipelineTaskId.value
  if (!id) return
  router.push({ name: 'PipelineTaskDetail', params: { id } })
}

const goReleaseProgram = () => {
  if (!releaseProgramId.value) return
  router.push({ name: 'ReleaseProgramDetail', params: { id: releaseProgramId.value } })
}

const goReleaseSession = () => {
  if (!releaseSessionId.value) return
  router.push({ name: 'ReleaseSessionDetail', params: { id: releaseSessionId.value } })
}

const isTaskEnded = computed(() => isTaskCompleteStatus(detail.value?.status))

const isCancelRequested = computed(() => Boolean(detail.value?.cancel_requested_at))

const waitReasonLabel = computed(() => {
  const reason = String(detail.value?.wait_reason || '').trim()
  if (!reason) return ''
  return taskWaitReasonLabel(reason)
})

const showCancelActions = computed(() => Boolean(detail.value) && !isTaskEnded.value)

const cancelLabel = computed(() => taskCancelModeLabel('graceful'))

const forceCancelLabel = computed(() => taskCancelModeLabel('force'))

const cancelBlockReason = computed(() => {
  if (!detail.value) return '任务未加载'
  if (isTaskEnded.value) return '任务已结束'
  if (canceling.value) return '正在取消…'
  return ''
})

const forceCancelBlockReason = computed(() => {
  if (!detail.value) return '任务未加载'
  if (isTaskEnded.value) return '任务已结束'
  if (forceCanceling.value) return '正在强制取消…'
  return ''
})

const dispatchHops = computed(() => parseDispatchHops(detail.value?.status_extras))

const canRerun = computed(() => {
  const task = detail.value
  if (!task) return false
  if (refJobId.value) return true
  return Boolean(String(task.ref_job_name || '').trim())
})

const isFailedTask = computed(() => String(detail.value?.status || '') === '失败')

const askAssistant = () => {
  const task = detail.value
  if (!task?.id) {
    Message.warning('任务未加载')
    return
  }
  assistant.open({
    namespace: token.value?.namespace_name || 'default',
    surface: 'pipeline_task_failed',
    resource_kind: 'pipeline_task',
    resource_id: task.id,
    hints: {
      failed_step_id: task.id,
      pipeline_task_id: String(task.pipeline_task_id || ''),
    },
    preset_prompt: '解释这次失败，并给出可执行的下一步',
  })
}

const goJobDetail = () => {
  if (!refJobId.value) return
  router.push({ name: 'JobDetail', params: { id: refJobId.value } })
}

const goRerun = () => {
  if (!detail.value?.id) return
  router.push({ name: 'TaskRerun', params: { id: detail.value.id } })
}

const handleCancel = (force) => {
  if (!detail.value?.id) return
  if (force ? forceCancelBlockReason.value : cancelBlockReason.value) return
  Modal.confirm({
    title: force ? forceCancelLabel.value : cancelLabel.value,
    content: force
      ? '将立刻 SIGKILL 正在执行的进程/容器。此操作不可恢复。'
      : '将先 SIGTERM，宽限后再 SIGKILL。排队中的任务会立刻取消。',
    okText: '确认',
    cancelText: '返回',
    okButtonProps: { status: 'danger' },
    onOk: async () => {
      if (force) forceCanceling.value = true
      else canceling.value = true
      try {
        await API.flow.CancelTask(detail.value.id, { force, reason: force ? '强制取消' : '用户取消' })
        Message.success(force ? '已强制取消' : '已取消')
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

const formatTime = (time) => {
  if (!time) return '-'
  return new Date(time).toLocaleString('zh-CN')
}

const statusColor = (status) => {
  if (status === '成功') return 'green'
  if (status === '失败') return 'red'
  if (status === '运行中') return 'arcoblue'
  if (status === '取消' || status === '忽略执行') return 'orangered'
  return 'gray'
}

const statusBadge = (status) => {
  if (status === '成功') return 'success'
  if (status === '失败') return 'danger'
  if (status === '运行中') return 'processing'
  if (status === '取消' || status === '忽略执行') return 'warning'
  return 'normal'
}

const paramEntries = (map) => {
  if (!map || typeof map !== 'object') return []
  return Object.keys(map).map((key) => ({ key, value: map[key] }))
}

const formatMaybeJson = (value) => {
  if (value == null) return ''
  const text = String(value)
  try {
    return JSON.stringify(JSON.parse(text), null, 2)
  } catch {
    return text
  }
}

const isRunning = (status) =>
  ['运行中', '已下发', '调度中', '排队中', '等待处理'].includes(status)

const loadDetail = async () => {
  detail.value = await API.flow.TaskDetail(route.params.id)
}

const loadAll = async () => {
  try {
    loading.value = true
    await loadDetail()
  } catch {
    detail.value = null
  } finally {
    loading.value = false
  }
}

const stopDetailPoll = () => {
  if (detailPollTimer) {
    clearInterval(detailPollTimer)
    detailPollTimer = null
  }
}

const startDetailPoll = () => {
  stopDetailPoll()
  if (!isRunning(detail.value?.status)) return
  detailPollTimer = setInterval(async () => {
    if (!isRunning(detail.value?.status)) {
      stopDetailPoll()
      return
    }
    try {
      await loadDetail()
    } catch {
      /* keep polling until unmount */
    }
  }, 5000)
}

watch(
  () => detail.value?.status,
  (status) => {
    if (isRunning(status)) {
      startDetailPoll()
    } else {
      stopDetailPoll()
    }
  },
)

onMounted(async () => {
  await ensureTaskCatalog()
  await loadAll()
  if (isRunning(detail.value?.status)) {
    startDetailPoll()
  }
  if (String(route.query.action || '') === 'rerun') {
    const q = { ...route.query }
    delete q.action
    router.replace({ query: q })
    goRerun()
  }
})

onUnmounted(() => {
  stopDetailPoll()
})
</script>

<style scoped>
.detail-spin {
  display: block;
  width: 100%;
  min-height: 320px;
}

.param-stack {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.param-item {
  padding: 12px 14px;
  border-radius: 8px;
  background: var(--color-fill-1);
}

.param-name {
  font-size: 13px;
  font-weight: 600;
  background: transparent;
  padding: 0;
}

.param-value {
  margin-top: 8px;
  font-size: 13px;
  word-break: break-all;
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
}

.param-value.pre {
  margin: 8px 0 0;
  white-space: pre-wrap;
}

.log-toolbar {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 12px;
}

.is-muted {
  color: var(--color-text-3);
}

.num-duration {
  font-variant-numeric: tabular-nums;
}

.primary-link {
  color: rgb(var(--link-6));
  text-decoration: none;
  cursor: pointer;
}

.primary-link:hover {
  color: rgb(var(--link-5));
}

@media (max-width: 768px) {
  :deep(.detail-fields) {
    grid-template-columns: 1fr;
  }
}
</style>
