<template>
  <div class="list-hero-page page-container">
    <section class="detail-hero">
      <div class="detail-hero-main">
        <div class="detail-hero-title-row">
          <h1 class="detail-hero-title">数据保留</h1>
          <a-tag color="arcoblue" size="medium">系统</a-tag>
        </div>
        <p class="detail-hero-desc">
          按存储等级统一配置 Task / 流水线 / 事件 / 定时触发记录的保留天数；后台异步分批清理
        </p>
      </div>
      <div class="detail-hero-actions">
        <a-button :loading="purging" @click="handlePurge">立即清理</a-button>
        <a-button v-if="activeTab === 'config'" type="primary" :loading="saving" @click="handleSave">
          保存
        </a-button>
      </div>
    </section>

    <div class="list-body">
      <div class="list-panel page-panel detail-tabs-card">
        <a-tabs v-model:active-key="activeTab" type="line">
          <a-tab-pane key="stock" title="数据存量">
            <div class="detail-tab-panel">
              <DetailTabOverviewShell
                title="当前存量"
                subtitle="按当前保留天数统计现存和已过期。已过期与清理规则一致：任务和流水线只计已结束的，定时记录不计仍在执行的，Permanent 不删。"
              >
                <template #actions>
                  <a-button :loading="stockLoading" @click="loadStock">刷新</a-button>
                </template>
                <template #metrics>
                  <DetailTabMetricChip label="现存" :value="formatCount(stock.total)" highlight mono />
                  <DetailTabMetricChip label="已过期" :value="formatCount(stock.expired)" mono />
                  <DetailTabMetricChip label="数据种类" :value="stockKindCount" mono />
                  <DetailTabStatusPanel label="统计时间">
                    <span class="stock-time">{{ formatCountedAt(stock.counted_at) }}</span>
                  </DetailTabStatusPanel>
                </template>
              </DetailTabOverviewShell>
              <p class="stock-caption stock-caption-block">按数据种类</p>
              <AnalyticsBarChart
                horizontal
                show-label
                height="220px"
                :categories="kindChart.categories"
                :series="kindChart.series"
                :value-formatter="kindChart.tooltipFormatter"
                :label-formatter="formatCount"
                :axis-formatter="formatAxis"
                empty-text="还没有存量"
              />
              <div class="stock-section-head">
                <p class="stock-caption">按等级</p>
                <a-radio-group v-model="gradeView" type="button">
                  <a-radio value="chart">图表</a-radio>
                  <a-radio value="table">表格</a-radio>
                </a-radio-group>
              </div>
              <div v-if="gradeView === 'chart'" class="grade-charts">
                <div v-for="group in kindGradeCharts" :key="group.kind" class="grade-panel">
                  <div class="grade-panel-head">
                    <span class="grade-panel-title">{{ group.label }}</span>
                    <span class="num">{{ formatCount(group.total) }}</span>
                  </div>
                  <p class="grade-panel-meta">
                    已过期
                    <span class="num" :class="{ 'is-due': group.expired > 0 }">{{ formatCount(group.expired) }}</span>
                  </p>
                  <AnalyticsBarChart
                    horizontal
                    show-label
                    height="180px"
                    :categories="group.categories"
                    :series="group.series"
                    :value-formatter="group.tooltipFormatter"
                    :label-formatter="formatCount"
                    :axis-formatter="formatAxis"
                    empty-text="这一类没有存量"
                  />
                </div>
              </div>
              <a-table
                v-else
                :data="stock.items"
                :loading="stockLoading"
                :pagination="false"
                row-key="rowKey"
                size="small"
              >
                <template #empty>
                  <a-empty description="还没有统计结果" />
                </template>
                <template #columns>
                  <a-table-column title="数据" data-index="kind_label" />
                  <a-table-column title="等级" data-index="priority_label" :width="120" />
                  <a-table-column title="保留" :width="110">
                    <template #cell="{ record }">
                      {{ formatRetention(record.retention_days) }}
                    </template>
                  </a-table-column>
                  <a-table-column title="现存" align="right" :width="140">
                    <template #cell="{ record }">
                      <span class="num">{{ formatCount(record.total) }}</span>
                    </template>
                  </a-table-column>
                  <a-table-column title="已过期" align="right" :width="140">
                    <template #cell="{ record }">
                      <span class="num" :class="{ 'is-due': Number(record.expired) > 0 }">
                        {{ formatCount(record.expired) }}
                      </span>
                    </template>
                  </a-table-column>
                </template>
              </a-table>
            </div>
          </a-tab-pane>

          <a-tab-pane key="config" title="保留策略">
            <a-spin :loading="loading">
              <a-form :model="form" layout="vertical" class="retention-form">
                <a-divider orientation="left">各等级保留天数</a-divider>
                <a-row :gutter="16">
                  <a-col :span="12">
                    <a-form-item label="Low" extra="-1 表示不按时间清理">
                      <a-input-number v-model="form.low.retention_days" :min="-1" style="width: 100%" />
                    </a-form-item>
                  </a-col>
                  <a-col :span="12">
                    <a-form-item label="Medium">
                      <a-input-number v-model="form.medium.retention_days" :min="-1" style="width: 100%" />
                    </a-form-item>
                  </a-col>
                  <a-col :span="12">
                    <a-form-item label="High">
                      <a-input-number v-model="form.high.retention_days" :min="-1" style="width: 100%" />
                    </a-form-item>
                  </a-col>
                  <a-col :span="12">
                    <a-form-item label="Permanent" extra="固定为 -1（永不按时间清理）">
                      <a-input-number
                        v-model="form.permanent.retention_days"
                        :min="-1"
                        disabled
                        style="width: 100%"
                      />
                    </a-form-item>
                  </a-col>
                </a-row>
                <a-divider orientation="left">清理任务</a-divider>
                <a-row :gutter="16">
                  <a-col :span="12">
                    <a-form-item label="清理 Cron">
                      <a-input v-model="form.purge_cron" placeholder="@every 6h" allow-clear />
                    </a-form-item>
                  </a-col>
                  <a-col :span="12">
                    <a-form-item label="单批上限">
                      <a-input-number v-model="form.purge_batch" :min="100" :max="50000" style="width: 100%" />
                    </a-form-item>
                  </a-col>
                </a-row>
                <p class="hint">
                  任务执行时可选择存储等级；Permanent 与有字段变更的审计事件不会被本策略删除。每次定时或手动清理都会写入「清理记录」。
                </p>
              </a-form>
            </a-spin>
          </a-tab-pane>

          <a-tab-pane key="events" title="清理记录">
            <div class="detail-tab-panel">
              <p class="hint events-hint">
                展示定时 / 手动触发的清理执行结果；无删除也会记一条，便于确认任务是否跑过。
              </p>
              <OperationLogPanel
                ref="eventsPanelRef"
                resource-kind="storage_retention"
                :show-toolbar="true"
                :page-size="20"
              />
            </div>
          </a-tab-pane>
        </a-tabs>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, watch, onMounted } from 'vue'
import { Message } from '@arco-design/web-vue'
import API from '@/api'
import OperationLogPanel from '@/components/OperationLogPanel.vue'
import DetailTabOverviewShell from '@/components/shared/DetailTabOverviewShell.vue'
import DetailTabMetricChip from '@/components/shared/DetailTabMetricChip.vue'
import DetailTabStatusPanel from '@/components/shared/DetailTabStatusPanel.vue'
import AnalyticsBarChart from '@/components/charts/AnalyticsBarChart.vue'
import { useTabAnchor } from '@/composables/useTabAnchor'
import { defaultRetentionForm } from '@/utils/storagegrade'

const loading = ref(false)
const saving = ref(false)
const purging = ref(false)
const stockLoading = ref(false)
const { activeTab } = useTabAnchor(['stock', 'config', 'events'], { defaultTab: 'stock' })
const form = ref(defaultRetentionForm())
const eventsPanelRef = ref(null)
const stock = ref({ counted_at: '', total: 0, expired: 0, items: [] })
const gradeView = ref('chart')

const PRIORITY_COLOR = {
  low: '#86909C',
  medium: '#722ED1',
  high: '#F77234',
  permanent: '#0FC6C2',
}

const stockKindCount = computed(() => {
  const kinds = new Set((stock.value.items || []).map((row) => row.kind).filter(Boolean))
  return kinds.size || 0
})

const formatCount = (n) => Number(n || 0).toLocaleString('zh-CN')

const formatAxis = (n) => {
  const value = Number(n) || 0
  if (value >= 10000) {
    const wan = value / 10000
    const digits = wan >= 10 ? 0 : 1
    return `${wan.toFixed(digits)}万`
  }
  return formatCount(value)
}

const formatRetention = (days) => {
  const n = Number(days)
  if (!Number.isFinite(n) || n < 0) return '不清理'
  return `${n} 天`
}

const formatShare = (n, total) => {
  const value = Number(n) || 0
  const sum = Number(total) || 0
  const count = formatCount(value)
  if (sum <= 0) return count
  const pct = (value / sum) * 100
  const digits = pct >= 10 || pct === 0 ? 0 : pct >= 1 ? 1 : 2
  return `${count}（${pct.toFixed(digits)}%）`
}

const kindGradeCharts = computed(() => {
  const groups = []
  const index = new Map()
  for (const row of stock.value.items || []) {
    const kind = row.kind || row.kind_label
    if (!kind) continue
    if (!index.has(kind)) {
      const group = { kind, label: row.kind_label || kind, total: 0, expired: 0, rows: [] }
      index.set(kind, group)
      groups.push(group)
    }
    const group = index.get(kind)
    group.rows.push(row)
    group.total += Number(row.total || 0)
    group.expired += Number(row.expired || 0)
  }
  return groups.map((group) => {
    const rows = group.rows.slice().reverse()
    return {
      kind: group.kind,
      label: group.label,
      total: group.total,
      expired: group.expired,
      categories: rows.map(
        (row) => `${row.priority_label || row.priority} · ${formatRetention(row.retention_days)}`,
      ),
      series: [
        {
          name: '现存',
          data: rows.map((row) => Number(row.total || 0)),
          itemColors: rows.map((row) => PRIORITY_COLOR[row.priority] || PRIORITY_COLOR.medium),
        },
      ],
      tooltipFormatter: (n) => formatShare(n, group.total),
    }
  })
})

const kindChart = computed(() => {
  const groups = kindGradeCharts.value.slice().reverse()
  const total = groups.reduce((sum, group) => sum + group.total, 0)
  return {
    categories: groups.map((group) => group.label),
    series: [{ name: '现存', data: groups.map((group) => group.total) }],
    tooltipFormatter: (n) => formatShare(n, total),
  }
})

const formatCountedAt = (raw) => {
  if (!raw) return '尚未统计'
  const d = new Date(raw)
  if (Number.isNaN(d.getTime())) return '尚未统计'
  const p = (n) => String(n).padStart(2, '0')
  return `${p(d.getMonth() + 1)}-${p(d.getDate())} ${p(d.getHours())}:${p(d.getMinutes())}`
}

const loadStock = async () => {
  try {
    stockLoading.value = true
    const report = await API.mcenter.GetStorageStock()
    const items = Array.isArray(report?.items) ? report.items : []
    stock.value = {
      counted_at: report?.counted_at || '',
      total: Number(report?.total || 0),
      expired: Number(report?.expired || 0),
      items: items.map((row) => ({
        ...row,
        rowKey: `${row.kind || ''}:${row.priority || ''}`,
      })),
    }
  } catch (e) {
    Message.error(e?.message || '存量统计失败')
  } finally {
    stockLoading.value = false
  }
}

const load = async () => {
  try {
    loading.value = true
    const cfg = await API.mcenter.GetStorageRetention()
    form.value = {
      ...defaultRetentionForm(),
      ...cfg,
      low: { ...defaultRetentionForm().low, ...(cfg?.low || {}) },
      medium: { ...defaultRetentionForm().medium, ...(cfg?.medium || {}) },
      high: { ...defaultRetentionForm().high, ...(cfg?.high || {}) },
      permanent: { retention_days: -1 },
    }
  } catch (e) {
    Message.error(e?.message || '加载失败')
  } finally {
    loading.value = false
  }
}

const handleSave = async () => {
  try {
    saving.value = true
    const payload = {
      ...form.value,
      permanent: { retention_days: -1 },
    }
    await API.mcenter.UpdateStorageRetention(payload)
    Message.success('已保存')
    await load()
  } catch (e) {
    Message.error(e?.message || '保存失败')
  } finally {
    saving.value = false
  }
}

const handlePurge = async () => {
  try {
    purging.value = true
    let total = 0
    for (let i = 0; i < 400; i += 1) {
      const res = await API.mcenter.RunStoragePurge()
      if (res?.accepted) {
        Message.success(res.message || '已开始清理，完成后可在数据存量里刷新确认')
        showStock()
        return
      }
      const n = Number(res?.total_deleted || 0)
      total += n
      if (n <= 0) break
    }
    Message.success(total > 0 ? `清理完成，共删除 ${total} 条` : '清理已执行，本轮无删除')
    showStock()
  } catch (e) {
    Message.error(e?.message || '清理失败')
  } finally {
    purging.value = false
  }
}

const showStock = () => {
  if (activeTab.value === 'stock') {
    loadStock()
    return
  }
  activeTab.value = 'stock'
}

watch(activeTab, (tab, prev) => {
  if (tab === 'stock' && prev !== 'stock') loadStock()
})

onMounted(() => {
  load()
  if (activeTab.value === 'stock') loadStock()
})
</script>

<style scoped>
.hint {
  color: var(--color-text-3);
  font-size: 13px;
  line-height: 1.6;
  margin: 0;
}

.events-hint {
  margin-bottom: 12px;
}

.detail-tab-panel {
  padding-top: 4px;
}

.detail-hero-actions {
  display: flex;
  gap: 8px;
}

.num {
  font-variant-numeric: tabular-nums;
}

.num.is-due {
  color: rgb(var(--warning-6));
}

.stock-time {
  font-variant-numeric: tabular-nums;
  color: var(--color-text-1);
}

.stock-section-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin: 8px 0;
}

.stock-caption {
  margin: 0;
  font-size: 13px;
  font-weight: 600;
  color: var(--color-text-1);
}

.stock-caption-block {
  margin: 8px 0;
}

.grade-charts {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 12px;
}

.grade-panel {
  min-width: 0;
  border: 1px solid var(--color-border-2);
  padding: 12px 12px 4px;
  background: #fff;
}

.grade-panel-head {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 8px;
}

.grade-panel-title {
  font-size: 13px;
  font-weight: 600;
  color: var(--color-text-1);
}

.grade-panel-meta {
  margin: 2px 0 0;
  font-size: 12px;
  color: var(--color-text-3);
}

@media (max-width: 960px) {
  .grade-charts {
    grid-template-columns: 1fr;
  }
}
</style>
