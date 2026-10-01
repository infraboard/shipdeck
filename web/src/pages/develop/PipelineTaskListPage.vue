<template>
  <div class="list-hero-page page-container">
    <section class="detail-hero">
      <div class="detail-hero-main">
        <div class="detail-hero-title-row">
          <h1 class="detail-hero-title">流水线运行</h1>
          <a-tag v-if="listStreaming" color="arcoblue" size="small">实时</a-tag>
          <a-tag color="arcoblue" size="medium">{{ pagination.total }}</a-tag>
        </div>
        <p class="detail-hero-desc">
          查看流水线 DAG 的一次完整执行记录。按时间窗、状态、异常和墙钟筛记录；图表仍走运行分析。
        </p>
        <div v-if="list.length || admissionStats" class="list-hero-metrics">
          <span
            v-if="pageStats.running"
            class="metric-chip is-running is-clickable"
            @click="applyQuickFilter('running')"
          >
            {{ pageStats.running }} 运行中
          </span>
          <span
            v-if="pageStats.waiting"
            class="metric-chip is-waiting is-clickable"
            @click="applyQuickFilter('waiting')"
          >
            {{ pageStats.waiting }} 等待中
          </span>
          <span
            v-if="pageStats.audit"
            class="metric-chip is-audit is-clickable"
            @click="applyQuickFilter('audit')"
          >
            {{ pageStats.audit }} 待审核
          </span>
          <span
            v-if="pageStats.escalation"
            class="metric-chip is-escalation"
            title="本页含即将超时告警的运行（步骤驻留或整单）"
          >
            {{ pageStats.escalation }} 即将超时
          </span>
          <span
            v-if="pageStats.failed"
            class="metric-chip is-failed is-clickable"
            @click="applyQuickFilter('failed')"
          >
            {{ pageStats.failed }} 失败
          </span>
          <span
            v-if="pageStats.canceled"
            class="metric-chip is-canceled is-clickable"
            @click="applyQuickFilter('canceled')"
          >
            {{ pageStats.canceled }} 已取消
          </span>
          <span
            v-if="pageStats.success"
            class="metric-chip is-success is-clickable"
            @click="applyQuickFilter('success')"
          >
            {{ pageStats.success }} 成功
          </span>
          <span
            v-if="admissionStats"
            class="metric-chip is-admission is-clickable"
            :class="{ 'is-warn': admissionStats.waiting_near_cap }"
            title="当前空间准入等待深度（与 Agent 排队无关）"
            @click="applyQuickFilter('admission')"
          >
            资源组等待 {{ admissionStats.waiting_depth }}/{{ admissionStats.max_waiting_per_namespace }}
          </span>
          <span
            v-if="admissionStats && Number(admissionStats.holding_count || 0) > 0"
            class="metric-chip is-admission-holding"
            title="当前空间持锁运行数（含落步骤中 / 已获锁）"
          >
            资源组持锁 {{ admissionStats.holding_count }}
          </span>
          <span v-if="list.length" class="metric-chip">本页 {{ pageStats.total }} 条</span>
        </div>
      </div>
      <div class="detail-hero-actions">
        <a-button @click="goAnalytics">
          <template #icon><icon-dashboard /></template>
          运行分析
        </a-button>
        <a-button type="primary" @click="goMarket">
          <template #icon><icon-play-arrow /></template>
          发起运行
        </a-button>
      </div>
    </section>

    <div class="list-body">
      <div class="list-panel page-panel">
        <div class="list-toolbar run-filter-bar">
          <div class="run-filter-status">
            <a-input-search
              v-model="searchKey"
              placeholder="搜索运行 ID 或描述"
              allow-clear
              class="search-input"
              @search="handleSearch"
              @press-enter="handleSearch"
              @clear="handleSearch"
            />
            <a-radio-group
              v-model="quickStatus"
              type="button"
              size="medium"
              @change="onQuickStatusChange"
            >
              <a-radio value="">全部</a-radio>
              <a-radio value="running">运行中</a-radio>
              <a-radio value="admission">等资源组</a-radio>
              <a-radio value="waiting">等执行节点</a-radio>
              <a-radio value="audit">待审核</a-radio>
              <a-radio value="failed">失败</a-radio>
              <a-radio value="canceled">已取消</a-radio>
              <a-radio value="success">成功</a-radio>
            </a-radio-group>
            <a-checkbox v-model="filterMine" class="run-filter-mine" @change="handleSearch">
              我发起的
            </a-checkbox>
          </div>
          <div class="run-filter-fields">
            <div class="run-filter-selects">
            <a-select
              v-model="filterWindow"
              placeholder="全部时间"
              allow-clear
              class="run-filter-select"
              @change="handleSearch"
            >
              <a-option
                v-for="opt in catalog.durationWindows"
                :key="opt.value"
                :value="opt.value"
              >
                {{ opt.label }}
              </a-option>
            </a-select>
            <a-select
              v-model="filterTrigger"
              placeholder="触发来源"
              allow-clear
              class="run-filter-select"
              @change="handleSearch"
            >
              <a-option
                v-for="opt in catalog.triggerSources"
                :key="opt.value"
                :value="opt.value"
              >
                {{ opt.label }}
              </a-option>
            </a-select>
            <a-select
              v-model="filterTemplateId"
              placeholder="全部模板"
              allow-clear
              allow-search
              class="run-filter-select is-wide"
              @change="handleSearch"
            >
              <a-option v-for="tpl in templateOptions" :key="tpl.id" :value="tpl.id">
                {{ tpl.name }}
              </a-option>
            </a-select>
            <a-select
              v-model="filterMinRunMs"
              placeholder="全部耗时"
              allow-clear
              class="run-filter-select"
              @change="handleSearch"
            >
              <a-option
                v-for="opt in catalog.slowFilters"
                :key="opt.value"
                :value="opt.value"
              >
                {{ opt.label }}
              </a-option>
            </a-select>
            <a-select
              v-model="filterAnomaly"
              placeholder="全部异常"
              allow-clear
              class="run-filter-select"
              @change="onAnomalyChange"
            >
              <a-option
                v-for="opt in catalog.anomalyKinds"
                :key="opt.value"
                :value="opt.value"
              >
                {{ opt.label }}
              </a-option>
            </a-select>
            <a-select
              v-model="filterOrderBy"
              placeholder="排序"
              class="run-filter-select"
              @change="handleSearch"
            >
              <a-option
                v-for="opt in catalog.durationSorts"
                :key="opt.value"
                :value="opt.value"
              >
                {{ opt.label }}
              </a-option>
            </a-select>
            </div>
            <div class="run-filter-actions">
              <a-button @click="resetFilters">
                <template #icon><icon-refresh /></template>
                重置
              </a-button>
              <a-tooltip :content="batchSyncHint">
                <span>
                  <a-button
                    :loading="batchSyncing"
                    :disabled="!runningOnPageCount"
                    @click="syncAllRunning"
                  >
                    <template #icon><icon-sync /></template>
                    同步进行中
                  </a-button>
                </span>
              </a-tooltip>
            </div>
          </div>
        </div>

        <a-spin :loading="loading" class="table-spin">
          <div class="list-table-wrap">
            <a-table
              :columns="columns"
              :data="list"
              :pagination="false"
              :table-layout-fixed="true"
              :scroll="{ x: 'max-content' }"
              row-key="id"
            >
              <template #id="{ record }">
                <div class="name-cell">
                  <a class="primary-link" href="javascript:;" @click.prevent="goDetail(record)">
                    {{ shortPipelineId(record.id) }}
                  </a>
                  <span class="muted-text">{{ formatTime(record.start_at) }}</span>
                </div>
              </template>
              <template #template="{ record }">
                <a
                  v-if="record.template_id"
                  class="primary-link"
                  href="javascript:;"
                  @click.prevent="filterByTemplate(record.template_id)"
                >
                  {{ record.template_name || shortPipelineId(record.template_id) }}
                </a>
                <span v-else>-</span>
              </template>
              <template #status="{ record }">
                <div class="status-cell">
                  <a-badge
                    :status="pipelineRunStatusBadge(record)"
                    :text="pipelineRunStatusLabel(record, catalog.statusMap, catalog.admissionStateMap)"
                  />
                  <a-tag
                    v-if="pipelineRunIsAdmissionWaiting(record)"
                    size="small"
                    color="arcoblue"
                    class="parked-tag"
                  >
                    {{ pipelineRunParkedHint(record) || '等资源组' }}
                  </a-tag>
                  <a-tag
                    v-else-if="pipelineRunIsAdmissionMaterializing(record)"
                    size="small"
                    color="purple"
                    class="parked-tag"
                  >
                    {{ pipelineRunParkedHint(record) || '落步骤中' }}
                  </a-tag>
                  <a-tag
                    v-else-if="pipelineRunHasAudit(record)"
                    size="small"
                    :color="pipelineRunHasEscalation(record) ? 'red' : 'orangered'"
                    class="parked-tag"
                  >
                    {{ pipelineRunParkedHint(record) }}
                  </a-tag>
                  <a-tag
                    v-else-if="pipelineRunHasWaiting(record)"
                    size="small"
                    :color="pipelineRunHasEscalation(record) ? 'orangered' : 'purple'"
                    class="parked-tag"
                  >
                    {{ pipelineRunParkedHint(record) }}
                  </a-tag>
                  <a-tag
                    v-else-if="pipelineRunHasEscalation(record)"
                    size="small"
                    color="orangered"
                    class="parked-tag"
                  >
                    即将超时
                  </a-tag>
                </div>
              </template>
              <template #progress="{ record }">
                <div class="progress-cell">
                  <div class="progress-bar">
                    <div
                      class="progress-bar-fill"
                      :class="{ 'is-running': isPipelineRunning(record.status) }"
                      :style="{ width: `${progressPercent(record)}%` }"
                    />
                  </div>
                  <span class="progress-text">{{ progressText(record) }}</span>
                </div>
              </template>
              <template #trigger="{ record }">
                <a
                  v-if="resolvePipelineTriggerLink(record)?.routeName"
                  class="primary-link"
                  href="javascript:;"
                  @click.prevent="goTriggerSource(record)"
                >
                  {{ triggerLinkLabel(record, catalog.triggerMap) }}
                </a>
                <span v-else>{{ triggerLinkLabel(record, catalog.triggerMap) }}</span>
              </template>
              <template #run_by="{ record }">
                {{ record.run_by || record.create_by || '-' }}
              </template>
              <template #durationTitle>
                <a-tooltip content="从入队到结束的墙钟，含准入等待">
                  <span>墙钟</span>
                </a-tooltip>
              </template>
              <template #duration="{ record }">
                <a-tooltip content="从入队到结束的墙钟，含准入等待">
                  <span class="duration-cell">
                    <span class="num-duration">{{ runDurationText(record) }}</span>
                    <span v-if="record.duration?.live" class="muted-text">进行中</span>
                  </span>
                </a-tooltip>
              </template>
              <template #actions="{ record }">
                <a-space :size="4">
                  <a-button
                    v-if="isPipelineRunning(record.status)"
                    type="text"
                    size="small"
                    :loading="syncingId === record.id"
                    @click="syncRecord(record)"
                  >
                    <template #icon><icon-sync /></template>
                    同步
                  </a-button>
                  <a-button
                    v-if="isPipelineCancelable(record.status)"
                    type="text"
                    size="small"
                    status="danger"
                    :loading="cancelingId === record.id"
                    @click="handleCancel(record)"
                  >
                    <template #icon><icon-minus-circle /></template>
                    取消
                  </a-button>
                  <a-button
                    v-if="record.template_id"
                    type="text"
                    size="small"
                    @click="goRunAgain(record)"
                  >
                    <template #icon><icon-play-arrow /></template>
                    再运行
                  </a-button>
                </a-space>
              </template>
              <template #empty>
                <a-empty description="暂无流水线运行记录">
                  <a-button type="primary" @click="goMarket">
                    <template #icon><icon-play-arrow /></template>
                    发起运行
                  </a-button>
                </a-empty>
              </template>
            </a-table>
          </div>
        </a-spin>

        <div v-if="pagination.total > pagination.pageSize" class="list-pagination">
          <a-pagination
            v-model:current="pagination.current"
            :total="pagination.total"
            :page-size="pagination.pageSize"
            show-total
            show-jumper
            @change="handlePageChange"
          />
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Message, Modal } from '@arco-design/web-vue'
import { IconDashboard, IconMinusCircle, IconPlayArrow, IconRefresh, IconSync } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import token from '@/stores/token'
import { usePipelineListWatch } from '@/composables/usePipelineListWatch'
import {
  computeProgressPercent,
  countTaskProgress,
  formatDuration,
  pipelineRunHasAudit,
  pipelineRunHasEscalation,
  pipelineRunHasWaiting,
  pipelineRunIsAdmissionWaiting,
  pipelineRunIsAdmissionMaterializing,
  pipelineRunParkedHint,
  pipelineRunStatusBadge,
  pipelineRunStatusLabel,
  summarizePipelineListPage,
} from '@/utils/pipelineRun'
import { formatDurationMs } from '@/utils/task'
import {
  ensurePipelineTaskCatalog,
  isPipelineCancelable,
  isPipelineRunning,
  shortPipelineId,
} from '@/utils/pipelineTask'
import { resolvePipelineTriggerLink, triggerLinkLabel } from '@/utils/pipelineTriggerLink'

const route = useRoute()
const router = useRouter()
const loading = ref(false)
const syncingId = ref('')
const cancelingId = ref('')
const batchSyncing = ref(false)
const list = ref([])
const admissionStats = ref(null)
const searchKey = ref('')
const quickStatus = ref('')
const filterMine = ref(false)
const filterWindow = ref(undefined)
const filterStatus = ref(undefined)
const parkedFilter = ref('')
const filterAdmissionState = ref('')
const filterTrigger = ref(undefined)
const filterTemplateId = ref(undefined)
const filterMinRunMs = ref(undefined)
const filterAnomaly = ref(undefined)
const filterOrderBy = ref('start_at')
const templateOptions = ref([])
const catalog = reactive({
  statuses: [],
  triggerSources: [],
  statusMap: {},
  triggerMap: {},
  admissionStateMap: {},
  slowFilters: [],
  durationSorts: [],
  durationWindows: [],
  anomalyKinds: [],
})

const pagination = reactive({
  current: 1,
  pageSize: 10,
  total: 0,
})

const columns = [
  { title: '运行 ID', slotName: 'id', width: 148 },
  { title: '模板', slotName: 'template', ellipsis: true, minWidth: 160 },
  { title: '状态', slotName: 'status', width: 128, align: 'center' },
  { title: '进度', slotName: 'progress', width: 160 },
  { title: '触发', slotName: 'trigger', width: 110 },
  { title: '发起人', slotName: 'run_by', width: 120, ellipsis: true },
  { title: '墙钟', slotName: 'duration', titleSlotName: 'durationTitle', width: 140, align: 'right' },
  { title: '操作', slotName: 'actions', width: 200, align: 'center' },
]

const mergeListPatch = (patch) => {
  if (!patch?.id) return
  const idx = list.value.findIndex((item) => item.id === patch.id)
  if (idx < 0) return
  list.value[idx] = { ...list.value[idx], ...patch }
}

const { streaming: listStreaming } = usePipelineListWatch(list, {
  onPatch: mergeListPatch,
})

const pageStats = computed(() => summarizePipelineListPage(list.value))

const runningOnPageCount = computed(
  () => list.value.filter((item) => isPipelineRunning(item.status)).length,
)

const batchSyncHint = computed(() => {
  if (!runningOnPageCount.value) return '当前页无等待中或运行中的记录'
  return `同步当前页 ${runningOnPageCount.value} 条进行中运行`
})

const formatTime = (time) => {
  if (!time) return '-'
  return new Date(time).toLocaleString('zh-CN')
}

const runDurationText = (record) => {
  if (record?.duration?.live) {
    return formatDuration(record?.start_at, record?.end_at)
  }
  if (record?.duration && Number.isFinite(Number(record.duration.run_ms))) {
    return formatDurationMs(record.duration.run_ms)
  }
  return formatDuration(record?.start_at, record?.end_at)
}

const hydrateFromQuery = () => {
  const q = route.query || {}
  searchKey.value = String(q.keywords || '')
  const qTemplateId = String(q.template_id || '').trim()
  filterTemplateId.value = qTemplateId || undefined
  filterTrigger.value = q.trigger_source ? String(q.trigger_source) : undefined
  filterOrderBy.value = String(q.order_by || 'start_at')
  filterMinRunMs.value = q.min_run_ms != null && q.min_run_ms !== '' ? String(q.min_run_ms) : undefined
  const win = String(q.window || '').trim()
  filterWindow.value = catalog.durationWindows.some((opt) => opt.value === win) ? win : undefined
  filterMine.value = q.mine === '1' || q.mine === 'true'
  const anomaly = String(q.anomaly || '').trim()
  if (anomaly) {
    filterAnomaly.value = anomaly
    parkedFilter.value = ''
    filterAdmissionState.value = ''
    filterStatus.value = undefined
    quickStatus.value = ''
    return
  }
  filterAnomaly.value = undefined
  if (q.parked === 'audit' || q.parked === 'waiting') {
    parkedFilter.value = String(q.parked)
    filterStatus.value = undefined
    filterAdmissionState.value = ''
    quickStatus.value = String(q.parked)
  } else if (q.admission_state === 'waiting') {
    filterAdmissionState.value = 'waiting'
    filterStatus.value = undefined
    parkedFilter.value = ''
    quickStatus.value = 'admission'
  } else if (q.status) {
    filterStatus.value = String(q.status)
    parkedFilter.value = ''
    filterAdmissionState.value = ''
    quickStatus.value = String(q.status)
  }
}

const persistQuery = () => {
  const next = {}
  if (searchKey.value.trim()) next.keywords = searchKey.value.trim()
  if (filterWindow.value) next.window = String(filterWindow.value)
  if (filterMine.value) next.mine = '1'
  if (filterTemplateId.value) next.template_id = filterTemplateId.value
  if (filterMinRunMs.value) next.min_run_ms = String(filterMinRunMs.value)
  if (filterOrderBy.value && filterOrderBy.value !== 'start_at') next.order_by = filterOrderBy.value
  if (filterAnomaly.value) next.anomaly = String(filterAnomaly.value)
  else if (parkedFilter.value) next.parked = parkedFilter.value
  else if (filterAdmissionState.value) next.admission_state = filterAdmissionState.value
  else if (filterStatus.value) next.status = filterStatus.value
  if (filterTrigger.value) next.trigger_source = filterTrigger.value
  router.replace({ query: next })
}

const progressText = (record) => {
  const { total, done } = countTaskProgress(record.tasks || [])
  if (!total) return '-'
  return `${done}/${total}`
}

const progressPercent = (record) => computeProgressPercent(record.tasks || [])

const onQuickStatusChange = () => {
  const q = String(quickStatus.value || '')
  filterAnomaly.value = undefined
  filterAdmissionState.value = ''
  if (q === 'admission') {
    filterStatus.value = undefined
    parkedFilter.value = ''
    filterAdmissionState.value = 'waiting'
  } else if (q === 'audit' || q === 'waiting') {
    filterStatus.value = undefined
    parkedFilter.value = q
  } else {
    parkedFilter.value = ''
    filterStatus.value = q || undefined
  }
  handleSearch()
}

const onAnomalyChange = () => {
  quickStatus.value = ''
  filterStatus.value = undefined
  parkedFilter.value = ''
  filterAdmissionState.value = ''
  const kind = String(filterAnomaly.value || '')
  if (kind === 'live_slow' || kind === 'escalation' || kind === 'timeout') {
    filterOrderBy.value = 'run_ms'
  }
  handleSearch()
}

const applyQuickFilter = (value) => {
  quickStatus.value = value || ''
  onQuickStatusChange()
}

const loadTemplates = async () => {
  try {
    const resp = await API.flow.PipelineTemplateList({ page_size: 200, page_number: 1 })
    templateOptions.value = resp?.items || []
  } catch {
    templateOptions.value = []
  }
}

const loadAdmissionStats = async () => {
  try {
    const ns = String(token.value?.current_namespace || token.value?.namespace || '').trim()
    const stats = await API.flow.PipelineAdmissionStats(ns ? { namespace: ns } : {})
    admissionStats.value = stats || null
  } catch {
    admissionStats.value = null
  }
}

const loadList = async () => {
  try {
    loading.value = true
    const minRun = filterMinRunMs.value != null && filterMinRunMs.value !== ''
      ? Number(filterMinRunMs.value)
      : undefined
    const resp = await API.flow.PipelineTaskList({
      page_size: pagination.pageSize,
      page_number: pagination.current,
      keywords: searchKey.value.trim() || undefined,
      status: filterStatus.value || undefined,
      parked: parkedFilter.value || undefined,
      admission_state: filterAdmissionState.value || undefined,
      trigger_source: filterTrigger.value || undefined,
      template_id: filterTemplateId.value || undefined,
      run_by: filterMine.value ? String(token.value?.user_name || '').trim() || undefined : undefined,
      order_by: filterOrderBy.value || undefined,
      min_run_ms: Number.isFinite(minRun) && minRun > 0 ? minRun : undefined,
      anomaly: filterAnomaly.value || undefined,
      window: filterWindow.value || undefined,
      with_template_name: true,
      with_tasks: true,
    })
    list.value = resp?.items || []
    pagination.total = Number(resp?.total || 0)
  } finally {
    loading.value = false
  }
  loadAdmissionStats()
}

const handleSearch = () => {
  pagination.current = 1
  persistQuery()
  loadList()
}

const resetFilters = () => {
  searchKey.value = ''
  quickStatus.value = ''
  filterMine.value = false
  filterStatus.value = undefined
  parkedFilter.value = ''
  filterAdmissionState.value = ''
  filterTrigger.value = undefined
  filterTemplateId.value = undefined
  filterMinRunMs.value = undefined
  filterAnomaly.value = undefined
  filterWindow.value = undefined
  filterOrderBy.value = 'start_at'
  handleSearch()
}

const handlePageChange = (page) => {
  pagination.current = page
  persistQuery()
  loadList()
}

const goDetail = (record) =>
  router.push({ name: 'PipelineTaskDetail', params: { id: record.id } })

const goMarket = () => router.push({ name: 'PipelineTemplateMarket' })

const goAnalytics = () => router.push({ name: 'PipelineTaskAnalytics' })

const goRunAgain = (record) => {
  if (!record?.template_id) return
  router.push({ name: 'PipelineRun', params: { templateId: record.template_id } })
}

const filterByTemplate = (templateId) => {
  filterTemplateId.value = templateId
  quickStatus.value = ''
  filterStatus.value = undefined
  parkedFilter.value = ''
  filterAdmissionState.value = ''
  handleSearch()
}

const goTriggerSource = (record) => {
  const link = resolvePipelineTriggerLink(record)
  if (!link?.routeName) return
  router.push({
    name: link.routeName,
    params: link.params,
    query: link.query,
  })
}

const syncRecord = async (record) => {
  try {
    syncingId.value = record.id
    await API.flow.SyncPipeline({ pipeline_task_ids: [record.id] })
    Message.success('已同步')
    await loadList()
  } catch (err) {
    Message.error(err?.message || '同步失败')
  } finally {
    syncingId.value = ''
  }
}

const handleCancel = (record) => {
  if (!record?.id || !isPipelineCancelable(record.status)) return
  Modal.confirm({
    title: '取消流水线运行',
    content: '将停止未完成的步骤并向 Agent 下发取消指令，此操作不可恢复。',
    okText: '确认取消',
    cancelText: '返回',
    okButtonProps: { status: 'danger' },
    onOk: async () => {
      try {
        cancelingId.value = record.id
        await API.flow.CancelPipeline({
          pipeline_task_id: record.id,
          reason: '用户取消',
        })
        Message.success('已取消运行')
        await loadList()
      } catch (err) {
        Message.error(err?.message || '取消失败')
        throw err
      } finally {
        cancelingId.value = ''
      }
    },
  })
}

const syncAllRunning = async () => {
  const ids = list.value
    .filter((item) => isPipelineRunning(item.status))
    .map((item) => item.id)
    .filter(Boolean)
  if (!ids.length) return
  try {
    batchSyncing.value = true
    await API.flow.SyncPipeline({ pipeline_task_ids: ids })
    Message.success(`已同步 ${ids.length} 条运行`)
    await loadList()
  } catch (err) {
    Message.error(err?.message || '批量同步失败')
  } finally {
    batchSyncing.value = false
  }
}

watch(filterStatus, (val) => {
  if (parkedFilter.value) return
  if (val === 'audit' || val === 'waiting') return
  quickStatus.value = val || ''
})

watch(parkedFilter, (val) => {
  if (val === 'audit' || val === 'waiting') {
    quickStatus.value = val
  }
})

onMounted(async () => {
  const cat = await ensurePipelineTaskCatalog()
  catalog.statuses = cat.statuses
  catalog.triggerSources = cat.triggerSources
  catalog.statusMap = cat.statusMap
  catalog.triggerMap = cat.triggerMap
  catalog.admissionStateMap = cat.admissionStateMap || {}
  catalog.slowFilters = cat.slowFilters || []
  catalog.durationSorts = cat.durationSorts || []
  catalog.durationWindows = cat.durationWindows || []
  catalog.anomalyKinds = cat.anomalyKinds || []
  hydrateFromQuery()
  await Promise.all([loadTemplates(), loadList()])
})
</script>

<style scoped>
.run-filter-bar {
  flex-direction: column;
  align-items: stretch;
  gap: 12px;
}

.run-filter-status,
.run-filter-fields {
  display: flex;
  align-items: center;
  gap: 12px;
  min-width: 0;
}

.run-filter-status {
  flex-wrap: wrap;
}

.run-filter-status .search-input {
  width: 220px;
  max-width: 220px;
  flex: 0 0 220px;
}

.run-filter-mine {
  margin-left: auto;
  flex: 0 0 auto;
  white-space: nowrap;
}

.run-filter-fields {
  align-items: flex-start;
}

.run-filter-selects {
  display: grid;
  grid-template-columns: repeat(6, minmax(0, 1fr));
  gap: 12px;
  flex: 1 1 auto;
  min-width: 0;
}

.run-filter-fields :deep(.run-filter-select),
.run-filter-fields :deep(.run-filter-select.is-wide) {
  width: 100%;
}

.run-filter-actions {
  display: flex;
  align-items: center;
  gap: 8px;
  flex: 0 0 auto;
}

@media (max-width: 1100px) {
  .run-filter-fields {
    flex-wrap: wrap;
  }

  .run-filter-selects {
    grid-template-columns: repeat(3, minmax(0, 1fr));
    flex: 1 1 100%;
  }

  .run-filter-actions {
    margin-left: auto;
  }
}

.table-spin {
  display: block;
  min-height: 280px;
}

.list-hero-metrics {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-top: 10px;
}

.metric-chip {
  font-size: 12px;
  line-height: 22px;
  padding: 0 10px;
  border: 1px solid var(--color-border-2);
  background: var(--color-fill-1);
  color: var(--color-text-2);
}

.metric-chip.is-clickable {
  cursor: pointer;
}

.metric-chip.is-clickable:hover {
  border-color: var(--color-border-3);
}

.metric-chip.is-running {
  color: rgb(var(--primary-6));
  border-color: rgb(var(--primary-3));
  background: rgb(var(--primary-1));
}

.metric-chip.is-waiting {
  color: rgb(var(--purple-6));
  border-color: rgb(var(--purple-3));
  background: rgb(var(--purple-1));
}

.metric-chip.is-admission {
  color: rgb(var(--purple-6));
  border-color: rgb(var(--purple-3));
  background: rgb(var(--purple-1));
}

.metric-chip.is-admission.is-warn {
  color: rgb(var(--danger-6));
  border-color: rgb(var(--danger-3));
  background: rgb(var(--danger-1));
}

.metric-chip.is-admission-holding {
  color: rgb(var(--purple-6));
  border-color: rgb(var(--purple-3));
  background: var(--color-bg-2);
}

.metric-chip.is-audit {
  color: rgb(var(--orange-6));
  border-color: rgb(var(--orange-3));
  background: rgb(var(--orange-1));
}

.metric-chip.is-escalation {
  color: rgb(var(--red-6));
  border-color: rgb(var(--red-3));
  background: rgb(var(--red-1));
}

.metric-chip.is-failed {
  color: rgb(var(--danger-6));
  border-color: rgb(var(--danger-3));
  background: rgb(var(--danger-1));
}

.metric-chip.is-success {
  color: rgb(var(--green-6));
  border-color: rgb(var(--green-3));
  background: rgb(var(--green-1));
}

.metric-chip.is-canceled {
  color: var(--color-text-2);
  border-color: var(--color-border-3);
  background: var(--color-fill-2);
}

.status-cell {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 4px;
}

.parked-tag {
  max-width: 160px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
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

.duration-cell {
  display: inline-flex;
  flex-direction: column;
  align-items: flex-end;
  gap: 2px;
  min-width: 0;
}

.num-duration {
  font-variant-numeric: tabular-nums;
}

.progress-cell {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 120px;
}

.progress-bar {
  flex: 1;
  height: 6px;
  background: var(--color-fill-3);
  border-radius: 3px;
  overflow: hidden;
  min-width: 56px;
}

.progress-bar-fill {
  height: 100%;
  background: rgb(var(--green-6));
  border-radius: 3px;
  transition: width 0.25s ease;
}

.progress-bar-fill.is-running {
  background: rgb(var(--primary-6));
}

.progress-text {
  font-size: 12px;
  color: var(--color-text-3);
  white-space: nowrap;
  font-variant-numeric: tabular-nums;
}
</style>
