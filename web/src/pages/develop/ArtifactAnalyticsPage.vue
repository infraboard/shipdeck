<template>
  <div class="detail-hero-page page-container">
    <a-spin :loading="loading" class="detail-spin">
      <section class="detail-hero">
        <a-button type="text" class="detail-hero-back" @click="goBack">
          <template #icon><icon-left /></template>
        </a-button>
        <div class="detail-hero-main">
          <div class="detail-hero-title-row">
            <h1 class="detail-hero-title">质量分析</h1>
            <a-tag v-if="windowLabel" color="arcoblue" size="medium">{{ windowLabel }}</a-tag>
            <a-tag v-if="analytics?.capped" color="orangered" size="medium">样本截断</a-tag>
          </div>
          <p class="detail-hero-desc">
            在库可发看最新版门禁与缺检；窗口内看新登记。点图或表可拉回制品列表。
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
          已达 {{ sampleCap }} 条样本上限，按当前空间 available 最近登记计算。
        </a-alert>

        <div class="detail-blocks">
          <section class="detail-block">
            <DetailTabOverviewShell title="空间概览" :subtitle="overviewSubtitle">
              <template #metrics>
                <DetailTabMetricChip
                  label="在库可发"
                  :value="analytics?.available_count ?? 0"
                  highlight
                  mono
                />
                <DetailTabMetricChip
                  label="最新可发"
                  :value="analytics?.latest_count ?? 0"
                  mono
                />
                <DetailTabMetricChip
                  label="门禁通过率"
                  :value="formatRate(analytics?.pass_rate)"
                />
                <DetailTabMetricChip
                  label="窗口新登记"
                  :value="analytics?.window_registered ?? 0"
                  mono
                />
                <DetailTabMetricChip
                  label="窗口严重"
                  :value="analytics?.window_critical ?? 0"
                  mono
                />
              </template>
            </DetailTabOverviewShell>
          </section>

          <div class="chart-split">
            <section class="detail-block">
              <h3 class="detail-block-title">在库可发 · 门禁构成</h3>
              <p class="block-hint">每个服务×环境取钉住优先的最新 available。点结论拉回列表。</p>
              <AnalyticsBarChart
                horizontal
                height="220px"
                :categories="evalChart.categories"
                :series="evalChart.series"
                :value-formatter="formatCount"
                clickable
                empty-text="当前空间暂无可用制品"
                @select="openEval"
              />
            </section>
            <section class="detail-block">
              <h3 class="detail-block-title">六项缺检</h3>
              <p class="block-hint">最新可发中尚未上报成功证据的数量。点类型拉出缺检列表。</p>
              <AnalyticsBarChart
                horizontal
                height="220px"
                :categories="missingChart.categories"
                :series="missingChart.series"
                :value-formatter="formatCount"
                clickable
                empty-text="当前空间暂无可用制品"
                @select="openMissing"
              />
            </section>
          </div>

          <section class="detail-block">
            <h3 class="detail-block-title">窗口内 · 严重漏洞分布</h3>
            <p class="block-hint">
              窗口内新上报的 SCA / 镜像扫描，按 digest 去重取较大严重数。点桶按严重下限拉回列表。
            </p>
            <AnalyticsBarChart
              horizontal
              height="220px"
              :categories="vulnHistChart.categories"
              :series="vulnHistChart.series"
              :value-formatter="formatCount"
              clickable
              empty-text="该时间窗暂无扫描证据"
              @select="openVulnHist"
            />
          </section>

          <section class="detail-block">
            <h3 class="detail-block-title">门禁未通过 / 告警服务</h3>
            <p class="block-hint">按最新可发中未通过、告警次数排序。点服务拉出该服务对应结论的制品。</p>
            <a-table
              :columns="failColumns"
              :data="analytics?.fail_services || []"
              :pagination="false"
              :table-layout-fixed="true"
              row-key="service_id"
            >
              <template #service="{ record }">
                <a
                  class="primary-link"
                  href="javascript:;"
                  @click.prevent="openFailService(record)"
                >
                  {{ record.service_name || record.service_id || '-' }}
                </a>
              </template>
              <template #fail_count="{ record }">
                <span class="num-duration">{{ record.fail_count ?? 0 }}</span>
              </template>
              <template #warn_count="{ record }">
                <span class="num-duration">{{ record.warn_count ?? 0 }}</span>
              </template>
              <template #total="{ record }">
                <span class="num-duration">{{ record.total ?? 0 }}</span>
              </template>
              <template #empty>
                <a-empty description="当前空间暂无未通过或告警的服务" />
              </template>
            </a-table>
          </section>

          <section class="detail-block">
            <h3 class="detail-block-title">严重漏洞服务</h3>
            <p class="block-hint">取 SCA / 镜像扫描文案中的严重、高危件数（取较大者）。点服务按严重数下限拉回列表。</p>
            <a-table
              :columns="vulnColumns"
              :data="analytics?.vuln_services || []"
              :pagination="false"
              :table-layout-fixed="true"
              row-key="service_id"
            >
              <template #service="{ record }">
                <a
                  class="primary-link"
                  href="javascript:;"
                  @click.prevent="openVulnService(record.service_id)"
                >
                  {{ record.service_name || record.service_id || '-' }}
                </a>
              </template>
              <template #critical="{ record }">
                <span class="num-duration">{{ record.critical ?? 0 }}</span>
              </template>
              <template #high="{ record }">
                <span class="num-duration">{{ record.high ?? 0 }}</span>
              </template>
              <template #empty>
                <a-empty description="当前空间暂无带严重/高危漏洞的服务" />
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
import { useFootprintBack } from '@/composables/useFootprintBack'
import {
  ARTIFACT_CORE_EVIDENCE_KIND_OPTIONS,
  ARTIFACT_DURATION_WINDOW_OPTIONS,
  ARTIFACT_EVAL_RESULT_OPTIONS,
  ARTIFACT_EVIDENCE_KIND_OPTIONS,
  ARTIFACT_VULN_HIST_OPTIONS,
  ensureArtifactCatalog,
  evidenceKindLabel,
  qualityEvalLabel,
} from '@/utils/artifact'

const sampleCap = 1500
const route = useRoute()
const router = useRouter()
const { goBack } = useFootprintBack({ name: 'AppArtifactList' })
const loading = ref(false)
const analytics = ref(null)
const windowKey = ref('24h')
const durationWindows = ref([])

const windowLabel = computed(() => {
  const hit = durationWindows.value.find((opt) => opt.value === windowKey.value)
  return hit?.label || ''
})

const overviewSubtitle = computed(() => {
  const latest = Number(analytics.value?.latest_count || 0)
  const win = windowLabel.value || '当前窗口'
  return `${win}：最新可发 ${latest} 个部署目标；通过率只算在库可发。窗口扫描 ${Number(analytics.value?.window_scans || 0)} 个 digest。`
})

const formatCount = (v) => {
  if (v == null || Number.isNaN(Number(v))) return '-'
  return `${Math.round(Number(v))} 个`
}

const formatRate = (rate) => {
  const n = Number(rate)
  if (!Number.isFinite(n) || n < 0) return '0%'
  return `${(n * 100).toFixed(1)}%`
}

const evalColor = (kind) =>
  ({
    pass: '#00B42A',
    warn: '#F77234',
    fail: '#F53F3F',
    off: '#86909c',
  }[kind] || '#86909c')

const evalChart = computed(() => {
  const opts = ARTIFACT_EVAL_RESULT_OPTIONS
  const rows = analytics.value?.eval_statuses || []
  const keys = opts.length ? opts.map((opt) => opt.value) : rows.map((row) => row.kind)
  const labels = opts.length
    ? opts.map((opt) => opt.label || opt.value)
    : rows.map((row) => qualityEvalLabel(row.kind))
  const countOf = (key) => Number(rows.find((row) => row.kind === key)?.count || 0)
  return {
    categories: [...labels].reverse(),
    series: [
      {
        name: '数量',
        data: keys.map(countOf).reverse(),
        itemColors: keys.map(evalColor).reverse(),
      },
    ],
  }
})

const missingKindLabel = (kind) => {
  const hit = ARTIFACT_CORE_EVIDENCE_KIND_OPTIONS.find((opt) => opt.value === kind)
  if (hit?.label) return hit.label
  return evidenceKindLabel(kind)
}

const missingChart = computed(() => {
  const opts = ARTIFACT_CORE_EVIDENCE_KIND_OPTIONS.length
    ? ARTIFACT_CORE_EVIDENCE_KIND_OPTIONS
    : ARTIFACT_EVIDENCE_KIND_OPTIONS
  const rows = analytics.value?.missing_kinds || []
  const keys = opts.length ? opts.map((opt) => opt.value) : rows.map((row) => row.kind)
  const labels = keys.map((key) => missingKindLabel(key))
  const countOf = (key) => Number(rows.find((row) => row.kind === key)?.missing || 0)
  return {
    categories: [...labels].reverse(),
    series: [
      {
        name: '缺检',
        data: keys.map(countOf).reverse(),
        color: '#F53F3F',
      },
    ],
  }
})

const vulnHistChart = computed(() => {
  const opts = ARTIFACT_VULN_HIST_OPTIONS
  const rows = analytics.value?.vuln_hist || []
  const keys = opts.length ? opts.map((opt) => opt.value) : rows.map((row) => row.kind)
  const labels = opts.length
    ? opts.map((opt) => opt.label || opt.value)
    : rows.map((row) => row.kind)
  const countOf = (key) => Number(rows.find((row) => row.kind === key)?.count || 0)
  return {
    categories: [...labels].reverse(),
    series: [
      {
        name: 'digest',
        data: keys.map(countOf).reverse(),
        color: '#F53F3F',
      },
    ],
  }
})

const failColumns = [
  { title: '服务', slotName: 'service' },
  { title: '未通过', slotName: 'fail_count', width: 88, align: 'right' },
  { title: '告警', slotName: 'warn_count', width: 88, align: 'right' },
  { title: '在库可发', slotName: 'total', width: 96, align: 'right' },
]

const vulnColumns = [
  { title: '服务', slotName: 'service' },
  { title: '严重', slotName: 'critical', width: 88, align: 'right' },
  { title: '高危', slotName: 'high', width: 88, align: 'right' },
]

const persistWindow = () => {
  const next = { ...route.query }
  if (!windowKey.value || windowKey.value === '24h') delete next.window
  else next.window = windowKey.value
  router.replace({ query: next })
}

const loadAnalytics = async () => {
  try {
    loading.value = true
    analytics.value = await API.flow.ArtifactAnalytics({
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
  return query
}

const openEval = (label) => {
  const hit = (analytics.value?.eval_statuses || []).find(
    (row) => qualityEvalLabel(row.kind) === label || row.kind === label,
  )
  const evalValue = hit?.kind || ARTIFACT_EVAL_RESULT_OPTIONS.find((opt) => opt.label === label)?.value
  if (!evalValue) return
  router.push({ name: 'AppArtifactList', query: listQuery({ eval: evalValue }) })
}

const openMissing = (label) => {
  const rows = analytics.value?.missing_kinds || []
  const hit = rows.find((row) => missingKindLabel(row.kind) === label || row.kind === label)
  const kind =
    hit?.kind ||
    ARTIFACT_CORE_EVIDENCE_KIND_OPTIONS.find((opt) => opt.label === label)?.value ||
    ARTIFACT_EVIDENCE_KIND_OPTIONS.find((opt) => opt.label === label)?.value
  if (!kind) return
  router.push({ name: 'AppArtifactList', query: listQuery({ missing: kind }) })
}

const openFailService = (record) => {
  const id = String(record?.service_id || '').trim()
  if (!id) return
  const evalValue = Number(record?.fail_count || 0) > 0 ? 'fail' : 'warn'
  router.push({ name: 'AppArtifactList', query: listQuery({ service_id: id, eval: evalValue }) })
}

const openVulnHist = (label) => {
  const opt = ARTIFACT_VULN_HIST_OPTIONS.find((item) => item.label === label || item.value === label)
  const kind = opt?.value || ''
  if (!kind || kind === '0') return
  router.push({ name: 'AppArtifactList', query: listQuery({ min_critical: kind }) })
}

const openVulnService = (serviceId) => {
  const id = String(serviceId || '').trim()
  if (!id) return
  router.push({ name: 'AppArtifactList', query: listQuery({ service_id: id, min_critical: '1' }) })
}

onMounted(async () => {
  await ensureArtifactCatalog(true)
  durationWindows.value = [...ARTIFACT_DURATION_WINDOW_OPTIONS]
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

.num-duration {
  font-variant-numeric: tabular-nums;
}

.chart-split {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 16px;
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
    grid-template-columns: 1fr 1fr;
  }
}

@media (max-width: 560px) {
  :deep(.dt-tab-metrics) {
    grid-template-columns: 1fr;
  }
}
</style>
