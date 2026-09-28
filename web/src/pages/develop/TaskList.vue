<template>
  <div class="list-hero-page page-container">
    <section class="detail-hero">
      <div class="detail-hero-main">
        <div class="detail-hero-title-row">
          <h1 class="detail-hero-title">任务执行</h1>
          <a-tag color="arcoblue" size="medium">{{ pagination.total }}</a-tag>
        </div>
        <p class="detail-hero-desc">
          查看独立调试与流水线产生的任务运行记录。按时间窗、状态、排队原因、Agent 和耗时筛记录；图表仍走执行分析。
        </p>
      </div>
      <div class="detail-hero-actions">
        <a-button @click="goJobs">
          <template #icon><icon-bug /></template>
          去调试
        </a-button>
        <a-button type="primary" @click="goAnalytics">
          <template #icon><icon-dashboard /></template>
          执行分析
        </a-button>
      </div>
    </section>

    <div class="list-body">
      <div class="list-panel page-panel">
        <div class="list-toolbar">
          <a-input-search
            v-model="filterRefJob"
            placeholder="按关联 Job 名称过滤"
            allow-clear
            class="search-input"
            @search="handleSearch"
            @press-enter="handleSearch"
            @clear="handleSearch"
          />
          <a-space :size="12" wrap>
            <a-select
              v-model="filterWindow"
              placeholder="全部时间"
              allow-clear
              style="width: 140px"
              @change="handleSearch"
            >
              <a-option
                v-for="opt in TASK_DURATION_WINDOW_OPTIONS"
                :key="opt.value"
                :value="opt.value"
              >
                {{ opt.label }}
              </a-option>
            </a-select>
            <a-select
              v-model="filterStatus"
              placeholder="全部状态"
              allow-clear
              style="width: 150px"
              @change="handleSearch"
            >
              <a-option
                v-for="opt in TASK_STATUS_OPTIONS"
                :key="opt.value"
                :value="opt.value"
              >
                {{ opt.label }}
              </a-option>
            </a-select>
            <a-select
              v-model="filterWaitReason"
              placeholder="全部排队原因"
              allow-clear
              style="width: 160px"
              @change="handleSearch"
            >
              <a-option
                v-for="opt in TASK_WAIT_REASON_OPTIONS"
                :key="opt.value"
                :value="opt.value"
              >
                {{ opt.label }}
              </a-option>
            </a-select>
            <a-select
              v-model="filterMinRunMs"
              placeholder="全部执行耗时"
              allow-clear
              style="width: 160px"
              @change="handleSearch"
            >
              <a-option
                v-for="opt in TASK_SLOW_FILTER_OPTIONS"
                :key="opt.value"
                :value="opt.value"
              >
                {{ opt.label }}
              </a-option>
            </a-select>
            <a-select
              v-model="filterMinQueueMs"
              placeholder="全部排队耗时"
              allow-clear
              style="width: 160px"
              @change="handleSearch"
            >
              <a-option
                v-for="opt in TASK_SLOW_QUEUE_FILTER_OPTIONS"
                :key="opt.value"
                :value="opt.value"
              >
                {{ opt.label }}
              </a-option>
            </a-select>
            <a-select
              v-model="filterAgent"
              placeholder="全部 Agent"
              allow-clear
              allow-search
              style="width: 200px"
              @change="handleSearch"
            >
              <a-option
                v-for="agent in agentSelectOptions"
                :key="agent.id"
                :value="agent.id"
              >
                {{ agentOptionLabel(agent) }}
              </a-option>
            </a-select>
            <a-select
              v-model="filterOrderBy"
              placeholder="排序"
              style="width: 150px"
              @change="handleSearch"
            >
              <a-option
                v-for="opt in TASK_DURATION_SORT_OPTIONS"
                :key="opt.value"
                :value="opt.value"
              >
                {{ opt.label }}
              </a-option>
            </a-select>
            <a-button @click="resetFilters">
              <template #icon><icon-refresh /></template>
              重置
            </a-button>
          </a-space>
        </div>

        <a-spin :loading="loading" class="table-spin">
          <div class="list-table-wrap">
            <a-table
              :columns="columns"
              :data="taskList"
              :pagination="false"
              :table-layout-fixed="true"
              row-key="id"
            >
              <template #name="{ record }">
                <div class="name-cell">
                  <a class="primary-link" href="javascript:;" @click.prevent="goDetail(record)">
                    {{ record.ref_job_name || record.name }}
                  </a>
                  <span class="muted-text">{{ record.name }}</span>
                </div>
              </template>
              <template #pipeline="{ record }">
                <a
                  v-if="record.pipeline_task_id"
                  class="primary-link"
                  href="javascript:;"
                  @click.prevent="goPipeline(record.pipeline_task_id)"
                >
                  {{ shortPipelineId(record.pipeline_task_id) }}
                </a>
                <span v-else class="muted-text">-</span>
              </template>
              <template #status="{ record }">
                <div class="status-cell">
                  <a-badge :status="statusBadge(record.status)" :text="record.status || '-'" />
                  <span v-if="record.wait_reason" class="muted-text">
                    {{ taskWaitReasonLabel(record.wait_reason) }}
                  </span>
                </div>
              </template>
              <template #agent="{ record }">
                <a
                  v-if="record.scheduled_agent"
                  class="primary-link"
                  href="javascript:;"
                  @click.prevent="filterByAgent(record.scheduled_agent)"
                >
                  {{ agentLabel(record.scheduled_agent) }}
                </a>
                <span v-else class="muted-text">-</span>
              </template>
              <template #durationTitle>
                <a-tooltip content="脚本真正跑了多久，不含排队。悬停单元格可看排队与合计。">
                  <span>执行耗时</span>
                </a-tooltip>
              </template>
              <template #duration="{ record }">
                <a-tooltip :content="taskDurationTooltip(record.duration)">
                  <span class="duration-cell">
                    <span class="num-duration">{{ formatDurationMs(record.duration?.run_ms) }}</span>
                    <span v-if="record.duration?.live" class="muted-text">进行中</span>
                  </span>
                </a-tooltip>
              </template>
              <template #create_at="{ record }">
                {{ formatTime(record.create_at) }}
              </template>
              <template #empty>
                <a-empty description="暂无任务执行记录">
                  <a-button type="primary" @click="goJobs">
                    <template #icon><icon-bug /></template>
                    去 Job 管理调试运行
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
import { computed, reactive, ref, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { IconBug, IconDashboard, IconRefresh } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import { shortPipelineId } from '@/utils/pipelineTask'
import { fetchAgentList } from '@/utils/agentEnv'
import {
  TASK_DURATION_SORT_OPTIONS,
  TASK_DURATION_WINDOW_OPTIONS,
  TASK_SLOW_FILTER_OPTIONS,
  TASK_SLOW_QUEUE_FILTER_OPTIONS,
  TASK_STATUS_OPTIONS,
  TASK_WAIT_REASON_OPTIONS,
  ensureTaskCatalog,
  formatDurationMs,
  taskDurationTooltip,
  taskWaitReasonLabel,
} from '@/utils/task'

const router = useRouter()
const route = useRoute()
const loading = ref(false)
const taskList = ref([])
const agentOptions = ref([])
const filterWindow = ref(undefined)
const filterStatus = ref(undefined)
const filterRefJob = ref('')
const filterWaitReason = ref(undefined)
const filterMinRunMs = ref(undefined)
const filterMinQueueMs = ref(undefined)
const filterOrderBy = ref('create_at')
const filterAgent = ref(undefined)

const pagination = reactive({
  current: 1,
  pageSize: 20,
  total: 0,
})

const columns = [
  { title: '任务', slotName: 'name' },
  { title: '所属流水线', slotName: 'pipeline', width: 120 },
  { title: '状态', slotName: 'status', width: 128, align: 'center' },
  { title: 'Agent', slotName: 'agent', width: 180 },
  { title: '执行耗时', slotName: 'duration', titleSlotName: 'durationTitle', width: 140, align: 'right' },
  { title: '创建时间', slotName: 'create_at', width: 170 },
]

const formatTime = (time) => {
  if (!time) return '-'
  return new Date(time).toLocaleString('zh-CN')
}

const statusBadge = (status) => {
  if (status === '成功') return 'success'
  if (status === '失败') return 'danger'
  if (status === '运行中') return 'processing'
  if (status === '取消' || status === '忽略执行') return 'warning'
  return 'normal'
}

const shortAgentId = (id) => {
  const s = String(id || '')
  if (!s) return '-'
  return s.length > 10 ? `${s.slice(0, 8)}…` : s
}

const agentOptionLabel = (agent) => {
  const name = String(agent?.name || '').trim()
  const short = shortAgentId(agent?.id)
  if (name && name !== agent?.id) return `${name} · ${short}`
  return short
}

const agentLabel = (id) => {
  const hit = agentOptions.value.find((item) => item.id === id)
  if (hit) return agentOptionLabel(hit)
  return shortAgentId(id)
}

const agentSelectOptions = computed(() => {
  const items = [...agentOptions.value]
  if (filterAgent.value && !items.some((item) => item.id === filterAgent.value)) {
    items.unshift({ id: filterAgent.value, name: '' })
  }
  return items
})

const knownWindow = (value) =>
  TASK_DURATION_WINDOW_OPTIONS.some((opt) => opt.value === value)

const hydrateFromQuery = () => {
  const q = route.query || {}
  filterRefJob.value = String(q.ref_job_name || '')
  const win = String(q.window || '').trim()
  filterWindow.value = knownWindow(win) ? win : undefined
  filterStatus.value = q.status ? String(q.status) : undefined
  filterWaitReason.value = q.wait_reason ? String(q.wait_reason) : undefined
  filterMinRunMs.value = q.min_run_ms != null && q.min_run_ms !== '' ? String(q.min_run_ms) : undefined
  filterMinQueueMs.value = q.min_queue_ms != null && q.min_queue_ms !== '' ? String(q.min_queue_ms) : undefined
  filterOrderBy.value = String(q.order_by || 'create_at')
  filterAgent.value = String(q.scheduled_agent_id || '').trim() || undefined
  const page = Number(q.page_number || 1)
  pagination.current = Number.isFinite(page) && page > 0 ? page : 1
}

const persistQuery = () => {
  const next = {}
  const job = filterRefJob.value.trim()
  if (job) next.ref_job_name = job
  if (filterWindow.value) next.window = String(filterWindow.value)
  if (filterStatus.value) next.status = filterStatus.value
  if (filterWaitReason.value) next.wait_reason = String(filterWaitReason.value)
  if (filterMinRunMs.value) next.min_run_ms = String(filterMinRunMs.value)
  if (filterMinQueueMs.value) next.min_queue_ms = String(filterMinQueueMs.value)
  if (filterOrderBy.value && filterOrderBy.value !== 'create_at') next.order_by = filterOrderBy.value
  if (filterAgent.value) next.scheduled_agent_id = filterAgent.value
  if (pagination.current > 1) next.page_number = String(pagination.current)
  router.replace({ query: next })
}

const parseMsFilter = (value) => {
  const n = Number(value)
  return Number.isFinite(n) && n > 0 ? n : undefined
}

const loadTasks = async () => {
  try {
    loading.value = true
    const resp = await API.flow.TaskList({
      page_size: pagination.pageSize,
      page_number: pagination.current,
      status: filterStatus.value || undefined,
      ref_job_name: filterRefJob.value.trim() || undefined,
      wait_reason: filterWaitReason.value || undefined,
      order_by: filterOrderBy.value || undefined,
      min_run_ms: parseMsFilter(filterMinRunMs.value),
      min_queue_ms: parseMsFilter(filterMinQueueMs.value),
      scheduled_agent_id: filterAgent.value || undefined,
      window: filterWindow.value || undefined,
    })
    taskList.value = resp?.items || []
    pagination.total = Number(resp?.total || 0)
  } finally {
    loading.value = false
  }
}

const handleSearch = () => {
  pagination.current = 1
  persistQuery()
  loadTasks()
}

const resetFilters = () => {
  filterWindow.value = undefined
  filterStatus.value = undefined
  filterRefJob.value = ''
  filterWaitReason.value = undefined
  filterMinRunMs.value = undefined
  filterMinQueueMs.value = undefined
  filterOrderBy.value = 'create_at'
  filterAgent.value = undefined
  handleSearch()
}

const filterByAgent = (agentId) => {
  const id = String(agentId || '').trim()
  if (!id) return
  filterAgent.value = id
  handleSearch()
}

const handlePageChange = (page) => {
  pagination.current = page
  persistQuery()
  loadTasks()
}

const goDetail = (record) => router.push({ name: 'TaskDetail', params: { id: record.id } })
const goPipeline = (id) => router.push({ name: 'PipelineTaskDetail', params: { id } })
const goJobs = () => router.push({ name: 'JobList' })
const goAnalytics = () => router.push({ name: 'TaskAnalytics' })

onMounted(async () => {
  await ensureTaskCatalog()
  hydrateFromQuery()
  try {
    agentOptions.value = await fetchAgentList()
  } catch {
    agentOptions.value = []
  }
  loadTasks()
})
</script>

<style scoped>
.table-spin {
  display: block;
  width: 100%;
  min-height: 280px;
}

.name-cell {
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 0;
}

.muted-text {
  color: var(--color-text-3);
  font-size: 12px;
}

.status-cell {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 2px;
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

@media (max-width: 768px) {
  .list-toolbar {
    flex-direction: column;
    align-items: stretch;
  }

  .list-toolbar .search-input {
    max-width: none;
  }
}
</style>
