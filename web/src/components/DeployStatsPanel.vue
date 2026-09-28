<template>
  <div class="deploy-stats-panel">
    <DetailTabOverviewShell :title="title" :subtitle="subtitle">
      <template #actions>
        <a-space wrap>
          <a-select
            v-if="mode === 'space'"
            :model-value="environmentId || ''"
            placeholder="全部环境"
            allow-clear
            aria-label="按环境过滤"
            style="width: 180px"
            @change="onEnvFilter"
          >
            <a-option value="" label="全部环境" />
            <a-option
              v-for="env in envOptions"
              :key="env.id"
              :value="env.id"
              :label="env.display_name || env.name || env.id"
            />
          </a-select>
          <a-select
            :model-value="statsWindow"
            aria-label="统计窗口"
            style="width: 140px"
            @change="onWindow"
          >
            <a-option
              v-for="opt in DEPLOY_STATS_WINDOW_OPTIONS"
              :key="opt.value"
              :value="opt.value"
              :label="opt.label"
            />
          </a-select>
          <a-button aria-label="刷新部署统计" :loading="loading" @click="reload">
            <template #icon><icon-refresh /></template>
            刷新
          </a-button>
        </a-space>
      </template>
      <template #metrics>
        <DetailTabMetricChip
          label="本期部署"
          :value="formatCount(summary.forward_terminal)"
          highlight
          mono
        />
        <DetailTabMetricChip label="成功率" :value="formatRate(summary.success_rate)" />
        <DetailTabMetricChip label="回滚率" :value="formatRate(summary.rollback_rate)" />
        <DetailTabStatusPanel label="状态">
          <div class="status-stack">
            <a-tag :color="deployStatsHealthColor(health)" size="small">
              {{ deployStatsHealthLabel(health) }}
            </a-tag>
            <span class="is-muted health-hint">
              变更失败 {{ formatRate(summary.change_fail_rate) }}
              · 进行中 {{ formatCount(summary.in_flight) }}
            </span>
            <span v-if="healthHint" class="is-muted health-hint">{{ healthHint }}</span>
          </div>
        </DetailTabStatusPanel>
      </template>
    </DetailTabOverviewShell>

    <a-alert v-if="loadError" type="warning" class="stats-alert">{{ loadError }}</a-alert>
    <a-alert v-if="rankError" type="warning" class="stats-alert">{{ rankError }}</a-alert>

    <div class="detail-blocks stats-blocks">
      <section v-if="mode === 'env'" class="detail-block">
        <h3 class="detail-block-title">环境占用</h3>
        <p class="block-hint is-muted">现在谁在用这个环境（活库存，不是窗口内历史）。</p>
        <div class="occ-grid">
          <div
            v-for="item in occupancyChips"
            :key="item.label"
            class="occ-chip"
            :class="{ 'is-alert': item.alert }"
          >
            <div class="occ-value tabular-nums">{{ item.value }}</div>
            <div class="occ-label is-muted">{{ item.label }}</div>
          </div>
        </div>
      </section>

      <div class="stats-split">
    <section v-if="mode === 'env' && !rankDenied" class="detail-block">
      <div class="rank-head">
        <div class="rank-head-main">
          <h3 class="detail-block-title">空间排行</h3>
          <p class="block-hint is-muted">勾选最多 {{ compareLimit }} 个，下方日趋势叠加部署次数。</p>
        </div>
        <a-space wrap>
          <a-select
            :model-value="sort"
            size="small"
            aria-label="空间排行排序"
            style="width: 160px"
            @change="onSort"
          >
            <a-option
              v-for="opt in DEPLOY_STATS_SORT_OPTIONS"
              :key="opt.value"
              :value="opt.value"
              :label="opt.label"
            />
          </a-select>
          <a-button
            v-if="compareKeys.length"
            size="small"
            aria-label="清空趋势对比"
            @click="clearCompare"
          >
            清空对比
          </a-button>
        </a-space>
      </div>
      <a-spin :loading="rankLoading" class="table-spin">
        <div class="list-table-wrap">
          <a-table
            class="table-scroll-x"
            :data="spaces"
            :columns="spaceColumns"
            :pagination="false"
            :bordered="false"
            :scroll="{ x: 780 }"
            size="small"
            row-key="key"
            :expandable="rankExpandable"
          >
            <template #empty>
              <div id="empty">{{ rankEmptyText }}</div>
            </template>
            <template #compare="{ record }">
              <a-tooltip v-if="compareBlocked(record.key)" :content="compareBlockReason">
                <span class="disabled-btn-wrap">
                  <a-checkbox :model-value="false" disabled aria-label="对比趋势" />
                </span>
              </a-tooltip>
              <a-checkbox
                v-else
                :model-value="isCompared(record.key)"
                aria-label="对比趋势"
                @change="(v) => toggleCompare(record.key, v)"
              />
            </template>
            <template #space="{ record }">
              <div class="name-cell">
                <router-link
                  v-if="record.namespace_id"
                  class="primary-link"
                  :to="{
                    name: 'ProjectDetail',
                    params: { id: String(record.namespace_id) },
                    query: { tab: 'deploy-stats' },
                  }"
                >
                  {{ record.name || record.namespace || record.key }}
                </router-link>
                <span v-else class="name-plain">{{ record.name || record.namespace || record.key }}</span>
                <span class="muted-text tabular-nums">{{ record.unit_count || 0 }} 个单元</span>
              </div>
            </template>
            <template #deploys="{ record }">
              <span class="tabular-nums">{{ formatCount(record.forward_terminal) }}</span>
            </template>
            <template #successRate="{ record }">{{ formatRate(record.success_rate) }}</template>
            <template #rollbacks="{ record }">
              <span class="tabular-nums">{{ formatCount(record.rollback_success) }}</span>
            </template>
            <template #rollbackRate="{ record }">{{ formatRate(record.rollback_rate) }}</template>
            <template #lastDeploy="{ record }">
              <span class="tabular-nums">{{ formatRelativeTime(record.last_deploy_at) }}</span>
            </template>
            <template #expand-row="{ record }">
              <a-table
                :data="record.apps || []"
                :columns="nestedAppColumns"
                :pagination="false"
                :bordered="false"
                size="small"
                row-key="key"
              >
                <template #empty>
                  <div id="empty">该空间没有应用占用</div>
                </template>
                <template #app="{ record: app }">
                  <div class="name-cell">
                    <span class="name-plain">{{ app.name || app.app_id || app.key }}</span>
                    <span class="muted-text">{{ app.service_count || 0 }} 个服务</span>
                  </div>
                </template>
                <template #deploys="{ record: app }">
                  <span class="tabular-nums">{{ formatCount(app.forward_terminal) }}</span>
                </template>
                <template #failed="{ record: app }">
                  <span class="tabular-nums">{{ formatCount(app.failed) }}</span>
                </template>
                <template #rollbacks="{ record: app }">
                  <span class="tabular-nums">{{ formatCount(app.rollback_success) }}</span>
                </template>
                <template #lastDeploy="{ record: app }">
                  <span class="tabular-nums">{{ formatRelativeTime(app.last_deploy_at) }}</span>
                </template>
              </a-table>
            </template>
          </a-table>
        </div>
      </a-spin>
    </section>

    <section v-else-if="mode === 'env' && selfSpace" class="detail-block">
      <h3 class="detail-block-title">本空间在此环境</h3>
      <p class="is-muted">
        {{ selfSpace.unit_count || 0 }} 个单元 · 本期部署 {{ formatCount(selfSpace.forward_terminal) }} · 成功率
        {{ formatRate(selfSpace.success_rate) }} · 回滚率
        {{ formatRate(selfSpace.rollback_rate) }} · 最近部署
        {{ formatRelativeTime(selfSpace.last_deploy_at) }}
      </p>
    </section>

    <section v-if="mode === 'space'" class="detail-block">
      <div class="rank-head">
        <div class="rank-head-main">
          <h3 class="detail-block-title">应用排行</h3>
          <p class="block-hint is-muted">勾选最多 {{ compareLimit }} 个应用，下方日趋势叠加部署次数。</p>
        </div>
        <a-button
          v-if="compareKeys.length"
          size="small"
          aria-label="清空趋势对比"
          @click="clearCompare"
        >
          清空对比
        </a-button>
      </div>
      <a-spin :loading="loading" class="table-spin">
        <div class="list-table-wrap">
          <a-table
            class="table-scroll-x"
            :data="apps"
            :columns="appColumns"
            :pagination="false"
            :bordered="false"
            :scroll="{ x: 780 }"
            size="small"
            row-key="key"
            :expandable="rankExpandable"
          >
            <template #empty>
              <div id="empty">该空间还没有应用占用或部署记录</div>
            </template>
            <template #compare="{ record }">
              <a-tooltip v-if="compareBlocked(record.key)" :content="compareBlockReason">
                <span class="disabled-btn-wrap">
                  <a-checkbox :model-value="false" disabled aria-label="对比趋势" />
                </span>
              </a-tooltip>
              <a-checkbox
                v-else
                :model-value="isCompared(record.key)"
                aria-label="对比趋势"
                @change="(v) => toggleCompare(record.key, v)"
              />
            </template>
            <template #app="{ record }">
              <div class="name-cell">
                <span class="name-plain">{{ record.name || record.app_id || record.key }}</span>
                <span class="muted-text">{{ record.service_count || 0 }} 个服务</span>
              </div>
            </template>
            <template #deploys="{ record }">
              <span class="tabular-nums">{{ formatCount(record.forward_terminal) }}</span>
            </template>
            <template #failed="{ record }">
              <span class="tabular-nums">{{ formatCount(record.failed) }}</span>
            </template>
            <template #rollbacks="{ record }">
              <span class="tabular-nums">{{ formatCount(record.rollback_success) }}</span>
            </template>
            <template #rollbackRate="{ record }">{{ formatRate(record.rollback_rate) }}</template>
            <template #lastDeploy="{ record }">
              <span class="tabular-nums">{{ formatRelativeTime(record.last_deploy_at) }}</span>
            </template>
            <template #expand-row="{ record }">
              <a-table
                :data="record.services || []"
                :columns="nestedSvcColumns"
                :pagination="false"
                :bordered="false"
                size="small"
                row-key="key"
              >
                <template #empty>
                  <div id="empty">没有服务明细</div>
                </template>
                <template #svc="{ record: svc }">
                  <div class="name-cell">
                    <span class="name-plain">{{ svc.name || svc.service_id || svc.key }}</span>
                  </div>
                </template>
                <template #deploys="{ record: svc }">
                  <span class="tabular-nums">{{ formatCount(svc.forward_terminal) }}</span>
                </template>
                <template #failed="{ record: svc }">
                  <span class="tabular-nums">{{ formatCount(svc.failed) }}</span>
                </template>
                <template #rollbacks="{ record: svc }">
                  <span class="tabular-nums">{{ formatCount(svc.rollback_success) }}</span>
                </template>
              </a-table>
            </template>
          </a-table>
        </div>
      </a-spin>
    </section>

    <section class="detail-block trend-block">
      <div class="rank-head">
        <div class="rank-head-main">
          <h3 class="detail-block-title">日趋势</h3>
          <p class="block-hint is-muted">
            {{
              compareKeys.length
                ? `对比部署次数 · 已选 ${compareKeys.length}/${compareLimit}`
                : '默认看合计部署 / 失败 / 回滚成功；勾选排行后改为对比部署次数。'
            }}
          </p>
        </div>
      </div>
      <a-spin :loading="compareLoading" class="table-spin">
        <TrendLineChart
          :categories="trendCats"
          :series="trendSeries"
          :area="!compareKeys.length"
          height="280px"
        />
      </a-spin>
    </section>
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { IconRefresh } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import TrendLineChart from '@/components/charts/TrendLineChart.vue'
import DetailTabOverviewShell from '@/components/shared/DetailTabOverviewShell.vue'
import DetailTabMetricChip from '@/components/shared/DetailTabMetricChip.vue'
import DetailTabStatusPanel from '@/components/shared/DetailTabStatusPanel.vue'
import { CHART_SERIES } from '@/charts/register'
import {
  DEPLOY_STATS_SORT_OPTIONS,
  DEPLOY_STATS_WINDOW_OPTIONS,
  deployStatsCatalogMeta,
  deployStatsHealthColor,
  deployStatsHealthLabel,
  ensureDeployStatsCatalog,
  formatCount,
  formatRate,
  formatRelativeTime,
} from '@/utils/deployStats'

const props = defineProps({
  mode: { type: String, required: true },
  environmentId: { type: String, default: '' },
})

const emit = defineEmits(['update:environmentId'])

const route = useRoute()
const router = useRouter()
const loading = ref(false)
const rankLoading = ref(false)
const compareLoading = ref(false)
const loadError = ref('')
const rankError = ref('')
const rankDenied = ref(false)
const statsWindow = ref('30d')
const sort = ref('deploys')
const summary = ref({})
const health = ref('steady')
const healthHint = ref('')
const occupancy = ref({})
const selfSpace = ref(null)
const trend = ref([])
const spaces = ref([])
const apps = ref([])
const envOptions = ref([])
const compareKeys = ref([])
const compareSeries = ref([])

const title = computed(() => '部署统计')
const subtitle = computed(() =>
  props.mode === 'env'
    ? '看这个环境忙不忙、稳不稳、哪个空间用得多'
    : '看这个空间哪些应用在高频部署、哪些在回滚',
)

const occupancyChips = computed(() => [
  { label: '使用中的空间', value: formatCount(occupancy.value.namespace_count) },
  { label: '应用', value: formatCount(occupancy.value.app_count) },
  { label: '服务', value: formatCount(occupancy.value.service_count) },
  { label: '单元', value: formatCount(occupancy.value.unit_count) },
  { label: '不健康单元', value: formatCount(occupancy.value.unhealthy_count) },
  { label: '闲置单元', value: formatCount(occupancy.value.idle_count) },
])

const rankEmptyText = computed(() =>
  Number(occupancy.value.namespace_count) > 0
    ? '没有可展示的空间排行'
    : '该环境还没有部署单元',
)

const rankExpandable = { title: '', width: 36 }
const compareLimit = computed(() => Number(deployStatsCatalogMeta.compare_trend_limit) || 5)
const compareBlockReason = computed(() => `最多对比 ${compareLimit.value} 条`)
const spaceColumns = [
  { title: '', slotName: 'compare', width: 44 },
  { title: '空间', slotName: 'space', minWidth: 180 },
  { title: '本期部署', slotName: 'deploys', width: 96, align: 'right' },
  { title: '成功率', slotName: 'successRate', width: 88, align: 'right' },
  { title: '回滚次数', slotName: 'rollbacks', width: 88, align: 'right' },
  { title: '回滚率', slotName: 'rollbackRate', width: 88, align: 'right' },
  { title: '最近部署', slotName: 'lastDeploy', width: 120, align: 'right' },
]
const nestedAppColumns = [
  { title: '应用', slotName: 'app', minWidth: 160 },
  { title: '部署', slotName: 'deploys', width: 80, align: 'right' },
  { title: '失败', slotName: 'failed', width: 80, align: 'right' },
  { title: '回滚', slotName: 'rollbacks', width: 80, align: 'right' },
  { title: '最近部署', slotName: 'lastDeploy', width: 120, align: 'right' },
]
const appColumns = [
  { title: '', slotName: 'compare', width: 44 },
  { title: '应用', slotName: 'app', minWidth: 180 },
  { title: '本期部署', slotName: 'deploys', width: 96, align: 'right' },
  { title: '失败', slotName: 'failed', width: 80, align: 'right' },
  { title: '回滚', slotName: 'rollbacks', width: 80, align: 'right' },
  { title: '回滚率', slotName: 'rollbackRate', width: 88, align: 'right' },
  { title: '最近部署', slotName: 'lastDeploy', width: 120, align: 'right' },
]
const nestedSvcColumns = [
  { title: '服务', slotName: 'svc', minWidth: 160 },
  { title: '部署', slotName: 'deploys', width: 80, align: 'right' },
  { title: '失败', slotName: 'failed', width: 80, align: 'right' },
  { title: '回滚', slotName: 'rollbacks', width: 80, align: 'right' },
]

const trendCats = computed(() => (trend.value || []).map((d) => d.date))
const trendSeries = computed(() => {
  if (compareKeys.value.length && compareSeries.value.length) {
    const total = {
      name: '合计',
      color: '#C9CDD4',
      data: (trend.value || []).map((d) => Number(d.forward_terminal) || 0),
    }
    const picked = compareSeries.value.map((s, i) => ({
      name: s.name || s.key,
      color: CHART_SERIES[(i + 1) % CHART_SERIES.length],
      data: (s.points || []).map((d) => Number(d.forward_terminal) || 0),
    }))
    return [total, ...picked]
  }
  return [
    { name: '部署', color: CHART_SERIES[0], data: (trend.value || []).map((d) => Number(d.forward_terminal) || 0) },
    { name: '失败', color: CHART_SERIES[4] || '#F5319D', data: (trend.value || []).map((d) => Number(d.failed) || 0) },
    { name: '回滚成功', color: CHART_SERIES[3], data: (trend.value || []).map((d) => Number(d.rollback_success) || 0) },
  ]
})

function isCompared(key) {
  return compareKeys.value.includes(String(key || ''))
}

function compareBlocked(key) {
  const k = String(key || '')
  if (!k) return true
  if (isCompared(k)) return false
  return compareKeys.value.length >= compareLimit.value
}

function toggleCompare(key, checked) {
  const k = String(key || '')
  if (!k) return
  const on = checked === true || checked?.target?.checked === true
  let next = [...compareKeys.value]
  if (on) {
    if (next.includes(k)) return
    if (next.length >= compareLimit.value) return
    next.push(k)
  } else {
    next = next.filter((x) => x !== k)
  }
  compareKeys.value = next
  syncCompareQuery(next)
  loadCompareTrend()
}

function clearCompare() {
  compareKeys.value = []
  compareSeries.value = []
  syncCompareQuery([])
}

function syncCompareQuery(keys) {
  const desired = keys.length ? keys.join(',') : undefined
  const current = route.query.compare ? String(route.query.compare) : undefined
  if (desired === current) return
  const query = { ...route.query }
  if (desired) query.compare = desired
  else delete query.compare
  router.replace({ query })
}

function parseCompareQuery(raw) {
  const parts = String(raw || '')
    .split(',')
    .map((s) => s.trim())
    .filter(Boolean)
  const seen = new Set()
  const out = []
  for (const p of parts) {
    if (seen.has(p)) continue
    seen.add(p)
    out.push(p)
    if (out.length >= compareLimit.value) break
  }
  return out
}

function unwrap(resp) {
  if (!resp || typeof resp !== 'object') return {}
  if (resp.summary || resp.items || resp.apps || resp.windows) return resp
  if (resp.data && typeof resp.data === 'object') return resp.data
  return resp
}

function resolveWindow(raw) {
  const v = String(raw || '').trim()
  if (!v) return deployStatsCatalogMeta.default_window || '30d'
  if (!DEPLOY_STATS_WINDOW_OPTIONS.length) return v
  if (DEPLOY_STATS_WINDOW_OPTIONS.some((opt) => opt.value === v)) return v
  return deployStatsCatalogMeta.default_window || '30d'
}

function syncWindowQuery(next) {
  const desired = next && next !== deployStatsCatalogMeta.default_window ? next : undefined
  const current = route.query.window ? String(route.query.window) : undefined
  if (desired === current) return
  const query = { ...route.query }
  if (desired) query.window = desired
  else delete query.window
  router.replace({ query })
}

function onWindow(v) {
  statsWindow.value = resolveWindow(v)
  syncWindowQuery(statsWindow.value)
  reload()
}

function onSort(v) {
  sort.value = v || deployStatsCatalogMeta.default_sort
  if (props.mode === 'env' && !rankDenied.value) loadSpaces()
}

function onEnvFilter(v) {
  emit('update:environmentId', v || '')
}

async function loadEnvs() {
  try {
    const resp = unwrap(await API.cmdb.EnvironmentList({ page_size: 100 }))
    envOptions.value = resp.items || []
  } catch {
    envOptions.value = []
  }
}

async function loadSpaces() {
  if (props.mode !== 'env' || !props.environmentId) {
    spaces.value = []
    rankDenied.value = false
    rankError.value = ''
    return
  }
  rankLoading.value = true
  rankError.value = ''
  try {
    const resp = unwrap(
      await API.mdeploy.DeployStatsEnvSpaces(
        props.environmentId,
        { window: statsWindow.value, sort: sort.value },
        { skipErrorMessage: true },
      ),
    )
    spaces.value = resp.items || []
    rankDenied.value = false
  } catch (err) {
    const status = err?.response?.status
    spaces.value = []
    if (status === 403) {
      rankDenied.value = true
      rankError.value = ''
      clearCompare()
    } else {
      rankDenied.value = false
      rankError.value = err?.response?.data?.message || err?.message || '空间排行加载失败'
    }
  } finally {
    rankLoading.value = false
  }
}

async function loadCompareTrend() {
  if (!compareKeys.value.length) {
    compareSeries.value = []
    return
  }
  compareLoading.value = true
  try {
    const keys = compareKeys.value.join(',')
    let resp
    if (props.mode === 'env') {
      if (!props.environmentId || rankDenied.value) {
        compareSeries.value = []
        return
      }
      resp = unwrap(
        await API.mdeploy.DeployStatsEnvCompareTrend(
          props.environmentId,
          { window: statsWindow.value, keys },
          { skipErrorMessage: true },
        ),
      )
    } else {
      const params = { window: statsWindow.value, keys }
      if (props.environmentId) params.environment_id = props.environmentId
      resp = unwrap(
        await API.mdeploy.DeployStatsSpaceCompareTrend(params, { skipErrorMessage: true }),
      )
    }
    compareSeries.value = resp.series || []
  } catch {
    compareSeries.value = []
  } finally {
    compareLoading.value = false
  }
}

async function reload() {
  loading.value = true
  loadError.value = ''
  try {
    if (props.mode === 'env') {
      const resp = unwrap(
        await API.mdeploy.DeployStatsEnv(props.environmentId, { window: statsWindow.value }),
      )
      summary.value = resp.summary || {}
      health.value = resp.health || 'steady'
      healthHint.value = resp.health_hint || ''
      occupancy.value = resp.occupancy || {}
      selfSpace.value = resp.self_space || null
      trend.value = resp.trend || []
      await loadSpaces()
    } else {
      const params = { window: statsWindow.value }
      if (props.environmentId) params.environment_id = props.environmentId
      const resp = unwrap(await API.mdeploy.DeployStatsSpace(params))
      summary.value = resp.summary || {}
      health.value = resp.health || 'steady'
      healthHint.value = resp.health_hint || ''
      trend.value = resp.trend || []
      apps.value = resp.apps || []
    }
    await loadCompareTrend()
  } catch (err) {
    loadError.value = err?.response?.data?.message || err?.message || '统计加载失败'
    summary.value = {}
    occupancy.value = {}
    selfSpace.value = null
    trend.value = []
    apps.value = []
    spaces.value = []
    compareSeries.value = []
  } finally {
    loading.value = false
  }
}

watch(
  () => [props.environmentId, props.mode],
  () => {
    if (props.mode === 'env' && !props.environmentId) return
    reload()
  },
)

watch(
  () => route.query.window,
  (raw) => {
    const next = resolveWindow(raw)
    if (next === statsWindow.value) return
    statsWindow.value = next
    reload()
  },
)

watch(
  () => route.query.compare,
  (raw) => {
    const next = parseCompareQuery(raw)
    if (next.join(',') === compareKeys.value.join(',')) return
    compareKeys.value = next
    loadCompareTrend()
  },
)

onMounted(async () => {
  await ensureDeployStatsCatalog()
  statsWindow.value = resolveWindow(route.query.window)
  sort.value = deployStatsCatalogMeta.default_sort
  compareKeys.value = parseCompareQuery(route.query.compare)
  if (props.mode === 'space') await loadEnvs()
  if (props.mode === 'env' && !props.environmentId) return
  await reload()
})
</script>

<style scoped>
.deploy-stats-panel {
  display: flex;
  flex-direction: column;
  gap: 20px;
  min-width: 0;
}

.stats-alert {
  margin-bottom: 0;
}

.status-stack {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 6px;
  min-width: 0;
}

.health-hint {
  font-size: 12px;
  line-height: 1.4;
}

.stats-blocks {
  margin: 0;
  gap: 20px;
}

.stats-split {
  display: grid;
  grid-template-columns: 1fr;
  gap: 20px;
  min-width: 0;
  align-items: stretch;
}

.block-hint {
  margin: 0 0 12px;
  font-size: 12px;
  line-height: 1.5;
}

.rank-head-main .block-hint {
  margin: 4px 0 0;
}

.self-space-line {
  margin: 0;
  line-height: 1.6;
}

.disabled-btn-wrap {
  display: inline-flex;
}

.occ-grid {
  display: grid;
  grid-template-columns: repeat(6, minmax(0, 1fr));
  gap: 12px;
}

.occ-chip {
  display: flex;
  flex-direction: column;
  justify-content: center;
  gap: 4px;
  border: 1px solid var(--color-border-2);
  background: var(--color-bg-1);
  padding: 12px 14px;
  min-width: 0;
}

.occ-chip.is-alert .occ-value {
  color: rgb(var(--orange-6));
}

.occ-value {
  font-size: 20px;
  font-weight: 600;
  line-height: 1.2;
  color: var(--color-text-1);
}

.occ-label {
  font-size: 12px;
  line-height: 1.4;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.rank-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 12px;
}

.rank-head-main {
  flex: 1;
  min-width: 0;
}

.rank-head .detail-block-title {
  margin: 0;
}

.name-cell {
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 0;
  text-align: left;
}

.name-plain {
  font-weight: 500;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.muted-text {
  font-size: 12px;
  color: var(--color-text-3);
}

.table-spin {
  width: 100%;
  min-width: 0;
}

.list-table-wrap {
  min-width: 0;
}

.trend-block {
  min-width: 0;
}

/* 排行末列是数字时间，不要走全局「操作列居中」 */
.deploy-stats-panel :deep(.arco-table-th:last-child),
.deploy-stats-panel :deep(.arco-table-td:last-child) {
  text-align: right;
}

.deploy-stats-panel :deep(.arco-table-td:last-child .name-cell),
.deploy-stats-panel :deep(.arco-table-th:first-child),
.deploy-stats-panel :deep(.arco-table-td:first-child) {
  text-align: left;
}

@media (max-width: 1200px) {
  .occ-grid {
    grid-template-columns: repeat(3, minmax(0, 1fr));
  }
}

@media (max-width: 960px) {
  .rank-head {
    flex-direction: column;
    align-items: stretch;
  }
}

@media (max-width: 720px) {
  .occ-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}
</style>
