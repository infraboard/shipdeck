<template>
  <div class="detail-hero-page page-container">
    <a-spin :loading="loading" class="detail-spin">
      <section class="detail-hero">
        <a-button type="text" class="detail-hero-back" @click="goBack">
          <template #icon><icon-left /></template>
        </a-button>
        <div class="detail-hero-main">
          <div class="detail-hero-title-row">
            <h1 class="detail-hero-title">任务执行分析</h1>
            <a-tag v-if="windowLabel" color="arcoblue" size="medium">{{ windowLabel }}</a-tag>
            <a-tag v-if="analytics?.capped" color="orangered" size="medium">样本截断</a-tag>
          </div>
          <p class="detail-hero-desc">
            用分布图和排行对照慢 Job 与慢 Agent：执行看脚本，排队看容量。点图或表可拉回任务列表。
          </p>
        </div>
        <div class="detail-hero-actions">
          <a-select
            v-model="windowKey"
            style="width: 160px"
            :placeholder="windowSelectPlaceholder"
            @change="handleWindowChange"
          >
            <a-option
              v-for="opt in durationWindows"
              :key="opt.value"
              :value="opt.value"
            >
              {{ opt.label }}
            </a-option>
          </a-select>
          <a-button @click="loadAnalytics">
            <template #icon><icon-refresh /></template>
            刷新
          </a-button>
        </div>
      </section>

      <div class="detail-body">
        <a-alert
          v-if="analytics?.capped"
          type="warning"
          class="sample-alert"
        >
          已达 {{ sampleCap }} 条样本上限，百分位按窗口内最近任务计算。
        </a-alert>

        <div class="detail-blocks">
          <section class="detail-block">
            <DetailTabOverviewShell
              title="窗口概览"
              :subtitle="overviewSubtitle"
            >
              <template #metrics>
                <DetailTabMetricChip
                  label="已完成"
                  :value="analytics?.completed ?? 0"
                  highlight
                  mono
                />
                <DetailTabMetricChip
                  label="失败率"
                  :value="formatFailRate(analytics?.fail_rate)"
                />
                <DetailTabMetricChip
                  label="执行 P50"
                  :value="formatDurationMs(analytics?.run_p50_ms)"
                  mono
                />
                <DetailTabMetricChip
                  label="执行 P95"
                  :value="formatDurationMs(analytics?.run_p95_ms)"
                  mono
                />
                <DetailTabMetricChip
                  label="排队 P95"
                  :value="formatDurationMs(analytics?.queue_p95_ms)"
                  mono
                />
                <DetailTabMetricChip
                  label="进行中"
                  :value="analytics?.live ?? 0"
                  mono
                />
              </template>
            </DetailTabOverviewShell>
          </section>

          <div class="chart-split">
            <section class="detail-block">
              <h3 class="detail-block-title">执行耗时分布</h3>
              <p class="block-hint">已完成任务的脚本耗时落在哪一档。从短到长，长尾在下方，优先优化 P95。</p>
              <AnalyticsBarChart
                horizontal
                height="260px"
                :categories="runHist.categories"
                :series="runHist.series"
                :value-formatter="formatCount"
                empty-text="该时间窗暂无已完成任务"
              />
            </section>
            <section class="detail-block">
              <h3 class="detail-block-title">排队耗时分布</h3>
              <p class="block-hint">等 Agent / 占槽时间。长尾在下方说明容量或调度需要看。</p>
              <AnalyticsBarChart
                horizontal
                height="260px"
                :categories="queueHist.categories"
                :series="queueHist.series"
                :value-formatter="formatCount"
                empty-text="该时间窗暂无已完成任务"
              />
            </section>
          </div>

          <section class="detail-block">
            <h3 class="detail-block-title">结果构成</h3>
            <p class="block-hint">窗口内各状态条数。点状态拉回任务列表。</p>
            <AnalyticsBarChart
              horizontal
              height="220px"
              :categories="statusChart.categories"
              :series="statusChart.series"
              :value-formatter="formatCount"
              clickable
              empty-text="该时间窗暂无任务"
              @select="openStatus"
            />
          </section>

          <section class="detail-block">
            <h3 class="detail-block-title">慢 Job 排行</h3>
            <p class="block-hint">
              按已完成任务的执行 P95 排序。条形对照执行与排队；点 Job 名或图拉出该 Job 记录。
            </p>
            <AnalyticsBarChart
              horizontal
              :height="jobChartHeight"
              :categories="jobChart.categories"
              :series="jobChart.series"
              :value-formatter="formatDurationMs"
              :axis-formatter="formatAxisMs"
              clickable
              empty-text="该时间窗暂无已完成任务"
              @select="openJob"
            />
            <a-table
              class="chart-table"
              :columns="jobColumns"
              :data="analytics?.slow_jobs || []"
              :pagination="false"
              :table-layout-fixed="true"
              row-key="job_key"
            >
              <template #job_key="{ record }">
                <a class="primary-link" href="javascript:;" @click.prevent="openJob(record.job_key)">
                  {{ record.job_key }}
                </a>
              </template>
              <template #count="{ record }">
                <span class="num-duration">{{ record.count }}</span>
              </template>
              <template #run_p50="{ record }">
                <span class="num-duration">{{ formatDurationMs(record.run_p50_ms) }}</span>
              </template>
              <template #run_p95="{ record }">
                <span class="num-duration">{{ formatDurationMs(record.run_p95_ms) }}</span>
              </template>
              <template #run_max="{ record }">
                <span class="num-duration">{{ formatDurationMs(record.run_max_ms) }}</span>
              </template>
              <template #queue_p95="{ record }">
                <span class="num-duration">{{ formatDurationMs(record.queue_p95_ms) }}</span>
              </template>
              <template #empty>
                <a-empty description="该时间窗暂无已完成任务" />
              </template>
            </a-table>
          </section>

          <section class="detail-block">
            <h3 class="detail-block-title">慢 Agent 排行</h3>
            <p class="block-hint">
              按已完成任务的排队 P95 排序。条形对照排队与执行；点 Agent 拉出该机记录。
            </p>
            <AnalyticsBarChart
              horizontal
              :height="agentChartHeight"
              :categories="agentChart.categories"
              :series="agentChart.series"
              :value-formatter="formatDurationMs"
              :axis-formatter="formatAxisMs"
              clickable
              empty-text="该时间窗暂无带 Agent 的已完成任务"
              @select="openAgentByLabel"
            />
            <a-table
              class="chart-table"
              :columns="agentColumns"
              :data="analytics?.slow_agents || []"
              :pagination="false"
              :table-layout-fixed="true"
              row-key="agent_id"
            >
              <template #agent_id="{ record }">
                <a class="primary-link" href="javascript:;" @click.prevent="openAgent(record.agent_id)">
                  {{ shortAgentId(record.agent_id) }}
                </a>
              </template>
              <template #count="{ record }">
                <span class="num-duration">{{ record.count }}</span>
              </template>
              <template #queue_p95="{ record }">
                <span class="num-duration">{{ formatDurationMs(record.queue_p95_ms) }}</span>
              </template>
              <template #run_p50="{ record }">
                <span class="num-duration">{{ formatDurationMs(record.run_p50_ms) }}</span>
              </template>
              <template #run_p95="{ record }">
                <span class="num-duration">{{ formatDurationMs(record.run_p95_ms) }}</span>
              </template>
              <template #run_max="{ record }">
                <span class="num-duration">{{ formatDurationMs(record.run_max_ms) }}</span>
              </template>
              <template #empty>
                <a-empty description="该时间窗暂无带 Agent 的已完成任务" />
              </template>
            </a-table>
          </section>

          <section class="detail-block">
            <h3 class="detail-block-title">最慢任务</h3>
            <p class="block-hint">
              含进行中任务。点名称进详情看日志与参数；需要同类对比时用「拉出同类」。
            </p>
            <a-table
              :columns="taskColumns"
              :data="analytics?.slowest || []"
              :pagination="false"
              :table-layout-fixed="true"
              row-key="id"
            >
              <template #name="{ record }">
                <div class="name-cell">
                  <a class="primary-link" href="javascript:;" @click.prevent="goTask(record.id)">
                    {{ record.ref_job_name || record.name }}
                  </a>
                  <span class="muted-text">{{ record.name }}</span>
                </div>
              </template>
              <template #status="{ record }">
                <a-badge :status="statusBadge(record.status)" :text="record.status || '-'" />
              </template>
              <template #agent="{ record }">
                <a
                  v-if="record.scheduled_agent"
                  class="primary-link"
                  href="javascript:;"
                  @click.prevent="openAgent(record.scheduled_agent)"
                >
                  {{ shortAgentId(record.scheduled_agent) }}
                </a>
                <span v-else class="muted-text">-</span>
              </template>
              <template #duration="{ record }">
                <a-tooltip :content="taskDurationTooltip(record.duration)">
                  <span class="duration-cell">
                    <span class="num-duration">{{ formatDurationMs(record.duration?.run_ms) }}</span>
                    <span v-if="record.duration?.live" class="muted-text">进行中</span>
                  </span>
                </a-tooltip>
              </template>
              <template #actions="{ record }">
                <a-button type="text" size="small" @click="openJob(record.ref_job_name || record.name)">
                  拉出同类
                </a-button>
              </template>
              <template #empty>
                <a-empty description="该时间窗暂无任务" />
              </template>
            </a-table>
          </section>
        </div>
      </div>
    </a-spin>
  </div>
</template>

<script setup>
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { IconLeft, IconRefresh } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import AnalyticsBarChart from '@/components/charts/AnalyticsBarChart.vue'
import DetailTabMetricChip from '@/components/shared/DetailTabMetricChip.vue'
import DetailTabOverviewShell from '@/components/shared/DetailTabOverviewShell.vue'
import { CHART_BRAND, CHART_SERIES } from '@/charts/register'
import { useFootprintBack } from '@/composables/useFootprintBack'
import {
  TASK_DURATION_HIST_OPTIONS,
  TASK_DURATION_WINDOW_OPTIONS,
  ensureTaskCatalog,
  formatAxisMs,
  formatDurationMs,
  formatFailRate,
  labelOf,
  taskDurationTooltip,
  taskStatusLabel,
} from '@/utils/task'

const sampleCap = 8000
const route = useRoute()
const router = useRouter()
const { goBack } = useFootprintBack({ name: 'TaskList' })
const loading = ref(false)
const analytics = ref(null)
const windowKey = ref('24h')

const durationWindows = ref([])
const durationHistOptions = ref([])

const windowSelectPlaceholder = computed(() => '时间窗')
const windowLabel = computed(() => {
  const hit = durationWindows.value.find((opt) => opt.value === windowKey.value)
  return hit?.label || ''
})

const overviewSubtitle = computed(() => {
  const n = Number(analytics.value?.sampled || 0)
  const win = windowLabel.value || '当前窗口'
  return `${win} 共采样 ${n} 条。执行看脚本，排队看容量；P95 是优化优先级。`
})

const histLabel = (kind) => labelOf(durationHistOptions.value, kind, kind || '-')

const formatCount = (v) => {
  if (v == null || Number.isNaN(Number(v))) return '-'
  return `${Math.round(Number(v))} 次`
}

const histSeries = (rows) => {
  const list = Array.isArray(rows) ? rows : []
  const opts = durationHistOptions.value
  const cats = opts.length
    ? opts.map((opt) => opt.label || opt.value)
    : list.map((row) => histLabel(row.kind))
  const keys = opts.length
    ? opts.map((opt) => opt.value)
    : list.map((row) => row.kind)
  const countOf = (key) => {
    const hit = list.find((row) => row.kind === key)
    return Number(hit?.count || 0)
  }
  // 横条图 category 从下到上，反转后短档在上、长尾在下。
  return {
    categories: [...cats].reverse(),
    series: [{ name: '次数', data: keys.map(countOf).reverse(), color: CHART_BRAND }],
  }
}

const runHist = computed(() => histSeries(analytics.value?.run_hist))
const queueHist = computed(() => histSeries(analytics.value?.queue_hist))

const statusColor = (status) => {
  if (status === '成功') return '#00B42A'
  if (status === '失败') return '#F53F3F'
  if (status === '取消' || status === '忽略执行') return '#F77234'
  if (status === '运行中') return CHART_BRAND
  return '#86909c'
}

const statusChart = computed(() => {
  const rows = [...(analytics.value?.statuses || [])].sort(
    (a, b) => Number(a.count || 0) - Number(b.count || 0),
  )
  return {
    categories: rows.map((row) => taskStatusLabel(row.kind)),
    series: [
      {
        name: '次数',
        data: rows.map((row) => Number(row.count || 0)),
        itemColors: rows.map((row) => statusColor(row.kind)),
      },
    ],
  }
})

const jobChartRows = computed(() => [...(analytics.value?.slow_jobs || [])].slice(0, 12).reverse())

const jobChart = computed(() => {
  const rows = jobChartRows.value
  return {
    categories: rows.map((row) => row.job_key),
    series: [
      {
        name: '执行 P95',
        data: rows.map((row) => Number(row.run_p95_ms || 0)),
        color: CHART_BRAND,
      },
      {
        name: '排队 P95',
        data: rows.map((row) => Number(row.queue_p95_ms || 0)),
        color: CHART_SERIES[1],
      },
    ],
  }
})

const jobChartHeight = computed(() => {
  const n = jobChartRows.value.length
  return `${Math.min(480, Math.max(220, n * 28 + 56))}px`
})

const shortAgentId = (id) => {
  const s = String(id || '')
  if (!s) return '-'
  return s.length > 10 ? `${s.slice(0, 8)}…` : s
}

const agentChartRows = computed(() => [...(analytics.value?.slow_agents || [])].slice(0, 12).reverse())

const agentChart = computed(() => {
  const rows = agentChartRows.value
  return {
    categories: rows.map((row) => shortAgentId(row.agent_id)),
    series: [
      {
        name: '排队 P95',
        data: rows.map((row) => Number(row.queue_p95_ms || 0)),
        color: CHART_SERIES[1],
      },
      {
        name: '执行 P95',
        data: rows.map((row) => Number(row.run_p95_ms || 0)),
        color: CHART_BRAND,
      },
    ],
  }
})

const agentChartHeight = computed(() => {
  const n = agentChartRows.value.length
  return `${Math.min(480, Math.max(220, n * 28 + 56))}px`
})

const jobColumns = [
  { title: 'Job', slotName: 'job_key' },
  { title: '次数', slotName: 'count', width: 72, align: 'right' },
  { title: '执行 P50', slotName: 'run_p50', width: 108, align: 'right' },
  { title: '执行 P95', slotName: 'run_p95', width: 108, align: 'right' },
  { title: '最长', slotName: 'run_max', width: 108, align: 'right' },
  { title: '排队 P95', slotName: 'queue_p95', width: 108, align: 'right' },
]

const agentColumns = [
  { title: 'Agent', slotName: 'agent_id' },
  { title: '次数', slotName: 'count', width: 72, align: 'right' },
  { title: '排队 P95', slotName: 'queue_p95', width: 108, align: 'right' },
  { title: '执行 P50', slotName: 'run_p50', width: 108, align: 'right' },
  { title: '执行 P95', slotName: 'run_p95', width: 108, align: 'right' },
  { title: '最长', slotName: 'run_max', width: 108, align: 'right' },
]

const taskColumns = [
  { title: '任务', slotName: 'name' },
  { title: '状态', slotName: 'status', width: 100, align: 'center' },
  { title: 'Agent', slotName: 'agent', width: 140 },
  { title: '执行耗时', slotName: 'duration', width: 120, align: 'right' },
  { title: '操作', slotName: 'actions', width: 96, align: 'center' },
]

const statusBadge = (status) => {
  if (status === '成功') return 'success'
  if (status === '失败') return 'danger'
  if (status === '运行中') return 'processing'
  if (status === '取消' || status === '忽略执行') return 'warning'
  return 'normal'
}

const persistWindow = () => {
  const next = { ...route.query }
  if (!windowKey.value || windowKey.value === '24h') delete next.window
  else next.window = windowKey.value
  router.replace({ query: next })
}

const loadAnalytics = async () => {
  try {
    loading.value = true
    analytics.value = await API.flow.TaskAnalytics({
      window: windowKey.value || '24h',
    })
  } finally {
    loading.value = false
  }
}

const handleWindowChange = () => {
  persistWindow()
  loadAnalytics()
}

const listQuery = (extra = {}) => {
  const query = { ...extra }
  if (windowKey.value) query.window = windowKey.value
  return query
}

const openJob = (jobKey) => {
  const name = String(jobKey || '').trim()
  if (!name || name === '（未命名）') {
    router.push({
      name: 'TaskList',
      query: listQuery({ order_by: 'run_ms' }),
    })
    return
  }
  router.push({
    name: 'TaskList',
    query: listQuery({ ref_job_name: name, order_by: 'run_ms' }),
  })
}

const openAgent = (agentId) => {
  const id = String(agentId || '').trim()
  if (!id) return
  router.push({
    name: 'TaskList',
    query: listQuery({ scheduled_agent_id: id, order_by: 'queue_ms' }),
  })
}

const openAgentByLabel = (label) => {
  const rows = analytics.value?.slow_agents || []
  const hit = rows.find(
    (row) => row.agent_id === label || shortAgentId(row.agent_id) === label,
  )
  openAgent(hit?.agent_id || '')
}

const openStatus = (label) => {
  const hit = (analytics.value?.statuses || []).find(
    (row) => taskStatusLabel(row.kind) === label || row.kind === label,
  )
  const status = hit?.kind || label
  if (!status) return
  router.push({ name: 'TaskList', query: listQuery({ status }) })
}

const goTask = (id) => {
  if (!id) return
  router.push({ name: 'TaskDetail', params: { id } })
}

onMounted(async () => {
  await ensureTaskCatalog(true)
  durationWindows.value = [...TASK_DURATION_WINDOW_OPTIONS]
  durationHistOptions.value = [...TASK_DURATION_HIST_OPTIONS]
  const qWin = String(route.query.window || '').trim()
  if (qWin && durationWindows.value.some((opt) => opt.value === qWin)) {
    windowKey.value = qWin
  } else if (durationWindows.value[0]?.value) {
    windowKey.value = durationWindows.value[0].value
  }
  await loadAnalytics()
})
</script>

<style scoped>
.detail-spin {
  display: block;
  width: 100%;
}

.sample-alert {
  margin-bottom: 16px;
}

.block-hint {
  margin: 0 0 12px;
  font-size: 12px;
  line-height: 1.5;
  color: var(--color-text-3);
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

.duration-cell {
  display: inline-flex;
  flex-direction: column;
  align-items: flex-end;
  gap: 2px;
}

.num-duration {
  font-variant-numeric: tabular-nums;
}

.chart-split {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 16px;
}

.chart-table {
  margin-top: 16px;
}

:deep(.dt-tab-overview) {
  margin-bottom: 0;
}

:deep(.dt-tab-metrics) {
  grid-template-columns: repeat(3, minmax(0, 1fr));
}

@media (max-width: 960px) {
  .chart-split,
  :deep(.dt-tab-metrics) {
    grid-template-columns: 1fr;
  }
}

@media (max-width: 560px) {
  :deep(.dt-tab-metrics) {
    grid-template-columns: 1fr;
  }
}
</style>
