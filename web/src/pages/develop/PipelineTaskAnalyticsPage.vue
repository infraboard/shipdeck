<template>
  <div class="detail-hero-page page-container">
    <a-spin :loading="loading" class="detail-spin">
      <section class="detail-hero">
        <a-button type="text" class="detail-hero-back" @click="goBack">
          <template #icon><icon-left /></template>
        </a-button>
        <div class="detail-hero-main">
          <div class="detail-hero-title-row">
            <h1 class="detail-hero-title">流水线运行分析</h1>
            <a-tag v-if="windowLabel" color="arcoblue" size="medium">{{ windowLabel }}</a-tag>
            <a-tag v-if="analytics?.capped" color="orangered" size="medium">样本截断</a-tag>
          </div>
          <p class="detail-hero-desc">
            用分布图对照墙钟长尾，把失败、超时、等资源组和步骤驻留拉出来优化。
          </p>
        </div>
        <div class="detail-hero-actions">
          <a-select
            v-model="windowKey"
            style="width: 160px"
            placeholder="时间窗"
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
        <a-alert v-if="analytics?.capped" type="warning" class="sample-alert">
          已达 {{ sampleCap }} 条样本上限，百分位按窗口内最近运行计算。
        </a-alert>

        <div class="detail-blocks">
          <section class="detail-block">
            <DetailTabOverviewShell title="窗口概览" :subtitle="overviewSubtitle">
              <template #metrics>
                <DetailTabMetricChip
                  label="已完成"
                  :value="analytics?.completed ?? 0"
                  highlight
                  mono
                />
                <DetailTabMetricChip label="失败率" :value="formatFailRate(analytics?.fail_rate)" />
                <DetailTabMetricChip
                  label="取消率"
                  :value="formatFailRate(analytics?.cancel_rate)"
                />
                <DetailTabMetricChip
                  label="墙钟 P50"
                  :value="formatDurationMs(analytics?.run_p50_ms)"
                  mono
                />
                <DetailTabMetricChip
                  label="墙钟 P95"
                  :value="formatDurationMs(analytics?.run_p95_ms)"
                  mono
                />
                <DetailTabMetricChip label="进行中" :value="analytics?.live ?? 0" mono />
              </template>
            </DetailTabOverviewShell>
          </section>

          <section class="detail-block">
            <h3 class="detail-block-title">墙钟耗时分布</h3>
            <p class="block-hint">已完成运行从入队到结束的墙钟（含准入等待）。从短到长，长尾在下方。</p>
            <AnalyticsBarChart
              horizontal
              height="260px"
              :categories="runHist.categories"
              :series="runHist.series"
              :value-formatter="formatCount"
              empty-text="该时间窗暂无已完成运行"
            />
          </section>

          <div class="chart-split">
            <section class="detail-block">
              <h3 class="detail-block-title">结果构成</h3>
              <p class="block-hint">窗口内各状态条数。点状态拉回运行列表。</p>
              <AnalyticsBarChart
                horizontal
                height="220px"
                :categories="statusChart.categories"
                :series="statusChart.series"
                :value-formatter="formatCount"
                clickable
                empty-text="该时间窗暂无运行"
                @select="openStatus"
              />
            </section>
            <section class="detail-block">
              <h3 class="detail-block-title">异常分布</h3>
              <p class="block-hint">点条形拉回列表，对照失败、超时、资源组等待和步骤驻留。</p>
              <AnalyticsBarChart
                horizontal
                :height="anomalyChartHeight"
                :categories="anomalyChart.categories"
                :series="anomalyChart.series"
                :value-formatter="formatCount"
                clickable
                empty-text="该时间窗暂无异常运行"
                @select="openAnomalyByLabel"
              />
            </section>
          </div>

          <section class="detail-block">
            <h3 class="detail-block-title">慢模板排行</h3>
            <p class="block-hint">
              按已完成运行的墙钟 P95 排序。条形对照 P95 与最长；点模板名或图拉出该模板记录。
            </p>
            <AnalyticsBarChart
              horizontal
              :height="tplChartHeight"
              :categories="tplChart.categories"
              :series="tplChart.series"
              :value-formatter="formatDurationMs"
              :axis-formatter="formatAxisMs"
              clickable
              empty-text="该时间窗暂无已完成运行"
              @select="openTemplateByLabel"
            />
            <a-table
              class="chart-table"
              :columns="tplColumns"
              :data="analytics?.slow_templates || []"
              :pagination="false"
              :table-layout-fixed="true"
              row-key="template_id"
            >
              <template #name="{ record }">
                <a class="primary-link" href="javascript:;" @click.prevent="openTemplate(record.template_id)">
                  {{ record.template_name || record.template_id }}
                </a>
              </template>
              <template #count="{ record }">
                <span class="num-duration">{{ record.count }}</span>
              </template>
              <template #fail="{ record }">
                <span class="num-duration">{{ record.fail_count }}</span>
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
                <a-empty description="该时间窗暂无已完成运行" />
              </template>
            </a-table>
          </section>

          <section class="detail-block">
            <h3 class="detail-block-title">最慢运行</h3>
            <p class="block-hint">含进行中。点运行 ID 进详情看 DAG 与步骤；「拉出同类」按模板对照。</p>
            <a-table
              :columns="runColumns"
              :data="analytics?.slowest || []"
              :pagination="false"
              :table-layout-fixed="true"
              row-key="id"
            >
              <template #id="{ record }">
                <div class="name-cell">
                  <a class="primary-link" href="javascript:;" @click.prevent="goRun(record.id)">
                    {{ shortPipelineId(record.id) }}
                  </a>
                  <span class="muted-text">{{ record.template_name || record.template_id }}</span>
                </div>
              </template>
              <template #status="{ record }">
                <a-badge :status="statusBadge(record)" :text="statusText(record)" />
              </template>
              <template #duration="{ record }">
                <span class="duration-cell">
                  <span class="num-duration">{{ formatDurationMs(record.duration?.run_ms) }}</span>
                  <span v-if="record.duration?.live" class="muted-text">进行中</span>
                </span>
              </template>
              <template #actions="{ record }">
                <a-button type="text" size="small" @click="openTemplate(record.template_id)">
                  拉出同类
                </a-button>
              </template>
              <template #empty>
                <a-empty description="该时间窗暂无运行" />
              </template>
            </a-table>
          </section>

          <section class="detail-block">
            <h3 class="detail-block-title">异常运行</h3>
            <p class="block-hint">失败、超时、取消、等资源组、待审核、步骤等待、即将超时、进行中过久。</p>
            <a-table
              :columns="abnormalColumns"
              :data="analytics?.abnormal || []"
              :pagination="false"
              :table-layout-fixed="true"
              row-key="id"
            >
              <template #id="{ record }">
                <div class="name-cell">
                  <a class="primary-link" href="javascript:;" @click.prevent="goRun(record.id)">
                    {{ shortPipelineId(record.id) }}
                  </a>
                  <span class="muted-text">{{ record.template_name || record.template_id }}</span>
                </div>
              </template>
              <template #status="{ record }">
                <a-badge :status="statusBadge(record)" :text="statusText(record)" />
              </template>
              <template #kinds="{ record }">
                <span class="muted-text">{{ (record.anomalies || []).map(anomalyLabel).join(' · ') || '-' }}</span>
              </template>
              <template #duration="{ record }">
                <span class="num-duration">{{ formatDurationMs(record.duration?.run_ms) }}</span>
              </template>
              <template #empty>
                <a-empty description="该时间窗暂无异常运行" />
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
import { formatAxisMs, formatDurationMs, formatFailRate } from '@/utils/task'
import { ensurePipelineTaskCatalog, shortPipelineId } from '@/utils/pipelineTask'
import { pipelineRunStatusBadge, pipelineRunStatusLabel } from '@/utils/pipelineRun'

const sampleCap = 3000
const route = useRoute()
const router = useRouter()
const { goBack } = useFootprintBack({ name: 'PipelineTaskList' })
const loading = ref(false)
const analytics = ref(null)
const windowKey = ref('24h')
const durationWindows = ref([])
const durationHistOptions = ref([])
const anomalyMap = ref({})
const statusMap = ref({})
const admissionStateMap = ref({})

const windowLabel = computed(() => {
  const hit = durationWindows.value.find((o) => o.value === windowKey.value)
  return hit?.label || ''
})

const overviewSubtitle = computed(() => {
  const n = Number(analytics.value?.sampled || 0)
  const win = windowLabel.value || '当前窗口'
  return `${win} 共采样 ${n} 条。墙钟含准入等待；P95 与失败率是优化优先级。`
})

const formatCount = (v) => {
  if (v == null || Number.isNaN(Number(v))) return '-'
  return `${Math.round(Number(v))} 次`
}

const histLabel = (kind) => {
  const hit = durationHistOptions.value.find((opt) => opt.value === kind)
  return hit?.label || kind || '-'
}

const runHist = computed(() => {
  const list = analytics.value?.run_hist || []
  const opts = durationHistOptions.value
  const cats = (opts.length
    ? opts.map((opt) => opt.label || opt.value)
    : list.map((row) => histLabel(row.kind))
  ).slice()
  const keys = opts.length ? opts.map((opt) => opt.value) : list.map((row) => row.kind)
  const countOf = (key) => Number(list.find((row) => row.kind === key)?.count || 0)
  cats.reverse()
  return {
    categories: cats,
    series: [{ name: '次数', data: keys.map(countOf).reverse(), color: CHART_BRAND }],
  }
})

const statusColor = (status) => {
  const k = String(status || '').toLowerCase()
  if (k === 'success') return '#00B42A'
  if (k === 'failed') return '#F53F3F'
  if (k === 'canceled') return '#F77234'
  if (k === 'running') return CHART_BRAND
  return '#86909c'
}

const statusChart = computed(() => {
  const rows = [...(analytics.value?.statuses || [])].sort(
    (a, b) => Number(a.count || 0) - Number(b.count || 0),
  )
  return {
    categories: rows.map((row) => statusMap.value[row.kind] || row.kind),
    series: [
      {
        name: '次数',
        data: rows.map((row) => Number(row.count || 0)),
        itemColors: rows.map((row) => statusColor(row.kind)),
      },
    ],
  }
})

const anomalyColor = (kind) => {
  if (kind === 'failed') return '#F53F3F'
  if (kind === 'timeout') return '#CB272D'
  if (kind === 'canceled') return '#F77234'
  if (kind === 'admission_wait') return '#3491FA'
  if (kind === 'audit') return CHART_BRAND
  if (kind === 'escalation') return '#F7BA1E'
  if (kind === 'live_slow') return '#3491FA'
  return '#86909c'
}

const anomalyRows = computed(() =>
  [...(analytics.value?.anomalies || [])].sort(
    (a, b) => Number(a.count || 0) - Number(b.count || 0),
  ),
)

const anomalyChart = computed(() => {
  const rows = anomalyRows.value
  return {
    categories: rows.map((row) => anomalyLabel(row.kind)),
    series: [
      {
        name: '次数',
        data: rows.map((row) => Number(row.count || 0)),
        itemColors: rows.map((row) => anomalyColor(row.kind)),
      },
    ],
  }
})

const anomalyChartHeight = computed(() => {
  const n = anomalyRows.value.length
  return `${Math.min(360, Math.max(180, n * 28 + 56))}px`
})

const tplChartRows = computed(() => [...(analytics.value?.slow_templates || [])].slice(0, 12).reverse())

const tplChart = computed(() => {
  const rows = tplChartRows.value
  return {
    categories: rows.map((row) => row.template_name || row.template_id),
    series: [
      {
        name: '墙钟 P95',
        data: rows.map((row) => Number(row.run_p95_ms || 0)),
        color: CHART_BRAND,
      },
      {
        name: '最长',
        data: rows.map((row) => Number(row.run_max_ms || 0)),
        color: CHART_SERIES[1],
      },
    ],
  }
})

const tplChartHeight = computed(() => {
  const n = tplChartRows.value.length
  return `${Math.min(480, Math.max(220, n * 28 + 56))}px`
})

const tplColumns = [
  { title: '模板', slotName: 'name' },
  { title: '次数', slotName: 'count', width: 72, align: 'right' },
  { title: '失败', slotName: 'fail', width: 72, align: 'right' },
  { title: '墙钟 P50', slotName: 'run_p50', width: 108, align: 'right' },
  { title: '墙钟 P95', slotName: 'run_p95', width: 108, align: 'right' },
  { title: '最长', slotName: 'run_max', width: 108, align: 'right' },
]

const runColumns = [
  { title: '运行', slotName: 'id' },
  { title: '状态', slotName: 'status', width: 120, align: 'center' },
  { title: '墙钟', slotName: 'duration', width: 120, align: 'right' },
  { title: '操作', slotName: 'actions', width: 96, align: 'center' },
]

const abnormalColumns = [
  { title: '运行', slotName: 'id' },
  { title: '状态', slotName: 'status', width: 120, align: 'center' },
  { title: '异常', slotName: 'kinds' },
  { title: '墙钟', slotName: 'duration', width: 108, align: 'right' },
]

const anomalyLabel = (kind) => anomalyMap.value[kind] || kind || '-'

const statusText = (record) =>
  pipelineRunStatusLabel(record, statusMap.value, admissionStateMap.value)

const statusBadge = (record) => pipelineRunStatusBadge(record)

const persistWindow = () => {
  const next = { ...route.query }
  if (!windowKey.value || windowKey.value === '24h') delete next.window
  else next.window = windowKey.value
  router.replace({ query: next })
}

const loadAnalytics = async () => {
  try {
    loading.value = true
    analytics.value = await API.flow.PipelineTaskAnalytics({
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

const openTemplate = (templateId) => {
  const id = String(templateId || '').trim()
  const query = listQuery({ order_by: 'run_ms' })
  if (id && id !== '（未命名）') query.template_id = id
  router.push({ name: 'PipelineTaskList', query })
}

const openTemplateByLabel = (label) => {
  const rows = analytics.value?.slow_templates || []
  const hit = rows.find(
    (row) => row.template_name === label || row.template_id === label,
  )
  openTemplate(hit?.template_id || '')
}

const openAnomaly = (kind) => {
  const k = String(kind || '').trim()
  const query = listQuery({})
  if (k) query.anomaly = k
  if (k === 'live_slow' || k === 'escalation' || k === 'timeout') {
    query.order_by = 'run_ms'
  }
  router.push({ name: 'PipelineTaskList', query })
}

const openAnomalyByLabel = (label) => {
  const hit = (analytics.value?.anomalies || []).find(
    (row) => anomalyLabel(row.kind) === label || row.kind === label,
  )
  openAnomaly(hit?.kind || '')
}

const openStatus = (label) => {
  const hit = (analytics.value?.statuses || []).find(
    (row) => (statusMap.value[row.kind] || row.kind) === label || row.kind === label,
  )
  const status = hit?.kind || ''
  if (!status) return
  router.push({ name: 'PipelineTaskList', query: listQuery({ status }) })
}

const goRun = (id) => {
  if (!id) return
  router.push({ name: 'PipelineTaskDetail', params: { id } })
}

onMounted(async () => {
  const cat = await ensurePipelineTaskCatalog(true)
  durationWindows.value = cat.durationWindows || []
  durationHistOptions.value = cat.durationHist || []
  anomalyMap.value = cat.anomalyMap || {}
  statusMap.value = cat.statusMap || {}
  admissionStateMap.value = cat.admissionStateMap || {}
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
