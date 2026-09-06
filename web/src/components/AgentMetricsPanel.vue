<template>
  <div class="agent-metrics-panel">
    <div class="detail-blocks">
      <section class="detail-block">
        <div class="trend-head">
          <div>
            <h3 class="detail-block-title">
              当前画像
              <HelpTip :text="AGENT_TIPS.metrics" />
            </h3>
            <p class="is-muted section-sub">
              Agent 运行实例的机器使用情况，只供观察，不决定派给谁
              <template v-if="latest?.report_time">
                · 上报 {{ formatTime(latest.report_time) }}
                <a-tag v-if="staleHint" size="small" color="orangered" style="margin-left: 6px">
                  {{ staleHint }}
                </a-tag>
              </template>
            </p>
          </div>
          <a-button :loading="loading" @click="emit('refresh')">
            <template #icon><icon-refresh /></template>
            刷新
          </a-button>
        </div>
        <div v-if="latest" class="metric-icon-grid">
          <AgentMetricIconCard
            label="CPU"
            :value-text="cpuValue"
            :percent="num(latest.cpu_usage_percent)"
            :hint="latest.cpu_cores ? `${latest.cpu_cores} 核` : ''"
          >
            <template #icon><icon-dashboard /></template>
          </AgentMetricIconCard>
          <AgentMetricIconCard
            label="内存"
            :value-text="pct(latest.memory_usage_percent)"
            :percent="num(latest.memory_usage_percent)"
            :hint="memHint"
          >
            <template #icon><icon-storage /></template>
          </AgentMetricIconCard>
          <AgentMetricIconCard
            label="磁盘"
            :value-text="pct(latest.disk_usage_percent)"
            :percent="num(latest.disk_usage_percent)"
            :hint="diskHint"
          >
            <template #icon><icon-apps /></template>
          </AgentMetricIconCard>
          <AgentMetricIconCard
            label="Load 1"
            :value-text="fmtNum(latest.load_average_1)"
            :hint="`5m ${fmtNum(latest.load_average_5)} · 15m ${fmtNum(latest.load_average_15)}`"
          >
            <template #icon><icon-thunderbolt /></template>
          </AgentMetricIconCard>
          <AgentMetricIconCard
            label="Inode"
            :value-text="pct(latest.inode_usage_percent)"
            :percent="num(latest.inode_usage_percent)"
          >
            <template #icon><icon-file /></template>
          </AgentMetricIconCard>
          <AgentMetricIconCard
            label="文件句柄"
            :value-text="pct(latest.file_handle_usage_percent)"
            :percent="num(latest.file_handle_usage_percent)"
          >
            <template #icon><icon-branch /></template>
          </AgentMetricIconCard>
          <AgentMetricIconCard
            label="进程数"
            :value-text="String(latest.process_count ?? '-')"
          >
            <template #icon><icon-list /></template>
          </AgentMetricIconCard>
          <AgentMetricIconCard
            label="Goroutine"
            :value-text="String(latest.goroutine_count ?? '-')"
            :hint="
              occupyingRunning != null
                ? `系统占用 ${occupyingRunning}（派任务看这个）`
                : ''
            "
          >
            <template #icon><icon-code /></template>
          </AgentMetricIconCard>
        </div>
        <a-empty v-else description="尚无指标上报（Agent 需在线并约 60s 上报一次）" />
      </section>

      <section class="detail-block">
        <div class="trend-head">
          <div>
            <h3 class="detail-block-title">性能趋势</h3>
            <p class="is-muted section-sub">库默认大约保留近 24 小时；约每分钟一个点</p>
          </div>
          <a-radio-group
            :model-value="rangeHours"
            type="button"
            @change="onRangeChange"
          >
            <a-radio :value="1">近 1 小时</a-radio>
            <a-radio :value="6">近 6 小时</a-radio>
            <a-radio :value="12">近 12 小时</a-radio>
            <a-radio :value="24">近 24 小时</a-radio>
          </a-radio-group>
        </div>
        <a-spin :loading="loading" style="display: block; width: 100%">
          <div v-if="chrono.length" class="trend-grid">
            <div class="trend-card">
              <div class="trend-card-title">CPU 使用率</div>
              <TrendLineChart
                :categories="timeLabels"
                :series="[{ name: 'CPU', data: seriesCpu }]"
                unit="%"
                y-max="100"
              />
            </div>
            <div class="trend-card">
              <div class="trend-card-title">内存使用率</div>
              <TrendLineChart
                :categories="timeLabels"
                :series="[{ name: '内存', data: seriesMem, color: '#3491FA' }]"
                unit="%"
                y-max="100"
              />
            </div>
            <div class="trend-card">
              <div class="trend-card-title">磁盘使用率</div>
              <TrendLineChart
                :categories="timeLabels"
                :series="[{ name: '磁盘', data: seriesDisk, color: '#0FC6C2' }]"
                unit="%"
                y-max="100"
              />
            </div>
            <div class="trend-card">
              <div class="trend-card-title">负载 Load</div>
              <TrendLineChart
                :categories="timeLabels"
                :series="[
                  { name: '1m', data: seriesLoad1, color: '#722ED1' },
                  { name: '5m', data: seriesLoad5, color: '#F77234' },
                  { name: '15m', data: seriesLoad15, color: '#86909c' },
                ]"
                :area="false"
              />
            </div>
          </div>
          <a-empty v-else description="该时间段暂无历史样本" />
        </a-spin>
      </section>

      <section class="detail-block">
        <div class="trend-head">
          <h3 class="detail-block-title">样本明细</h3>
          <a-button type="text" size="small" @click="showTable = !showTable">
            {{ showTable ? '收起表格' : '展开表格' }}
          </a-button>
        </div>
        <a-table
          v-if="showTable && history.length"
          :columns="columns"
          :data="history"
          :pagination="false"
          row-key="report_time"
          size="small"
          :table-layout-fixed="true"
        >
          <template #time="{ record }">{{ formatTime(record.report_time) }}</template>
          <template #cpu="{ record }">{{ pct(record.cpu_usage_percent) }}</template>
          <template #mem="{ record }">{{ pct(record.memory_usage_percent) }}</template>
          <template #disk="{ record }">{{ pct(record.disk_usage_percent) }}</template>
          <template #load="{ record }">{{ fmtNum(record.load_average_1) }}</template>
        </a-table>
        <p v-else-if="!showTable" class="is-muted sample-tip">
          共 {{ history.length }} 条样本；默认看趋势图，需要精确数值时再展开。
        </p>
      </section>
    </div>
  </div>
</template>

<script setup>
import { computed, ref } from 'vue'
import {
  IconApps,
  IconBranch,
  IconCode,
  IconDashboard,
  IconFile,
  IconList,
  IconRefresh,
  IconStorage,
  IconThunderbolt,
} from '@arco-design/web-vue/es/icon'
import AgentMetricIconCard from '@/components/AgentMetricIconCard.vue'
import HelpTip from '@/components/HelpTip.vue'
import TrendLineChart from '@/components/charts/TrendLineChart.vue'
import { AGENT_TIPS } from '@/utils/agentTips'

const props = defineProps({
  history: { type: Array, default: () => [] },
  latest: { type: Object, default: null },
  occupyingRunning: { type: [Number, String], default: null },
  loading: { type: Boolean, default: false },
  /** 趋势回溯小时：1 / 6 / 12 / 24 */
  rangeHours: { type: Number, default: 6 },
})

const emit = defineEmits(['refresh', 'range-change'])
const showTable = ref(false)

const onRangeChange = (hours) => {
  emit('range-change', Number(hours))
}

const num = (v) => {
  if (v == null || Number.isNaN(Number(v))) return null
  return Number(v)
}

const pct = (v) => {
  const n = num(v)
  return n == null ? '-' : `${n.toFixed(1)}%`
}

const fmtNum = (v) => {
  const n = num(v)
  return n == null ? '-' : n.toFixed(2)
}

const formatTime = (time) => {
  if (!time) return '-'
  return new Date(time).toLocaleString('zh-CN')
}

const staleHint = computed(() => {
  if (!props.latest?.report_time) return ''
  const ageSec = (Date.now() - new Date(props.latest.report_time).getTime()) / 1000
  if (Number.isNaN(ageSec) || ageSec < 180) return ''
  if (ageSec < 600) return '偏旧'
  return '过期'
})

const cpuValue = computed(() => pct(props.latest?.cpu_usage_percent))

const memHint = computed(() => {
  const m = props.latest
  if (!m || m.memory_used_mb == null || m.memory_total_mb == null) return ''
  return `${m.memory_used_mb} / ${m.memory_total_mb} MB`
})

const diskHint = computed(() => {
  const m = props.latest
  if (!m || m.disk_used_gb == null || m.disk_total_gb == null) return ''
  return `${m.disk_used_gb} / ${m.disk_total_gb} GB`
})

/** 历史接口倒序；图表需要时间正序 */
const chrono = computed(() => [...(props.history || [])].reverse())

const timeLabels = computed(() =>
  chrono.value.map((row) => {
    const d = new Date(row.report_time)
    if (Number.isNaN(d.getTime())) return '-'
    if (props.rangeHours >= 12) {
      return d.toLocaleString('zh-CN', {
        month: 'numeric',
        day: 'numeric',
        hour: '2-digit',
        minute: '2-digit',
      })
    }
    return d.toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit' })
  }),
)

const pick = (key) => chrono.value.map((row) => num(row[key]) ?? null)

const seriesCpu = computed(() => pick('cpu_usage_percent'))
const seriesMem = computed(() => pick('memory_usage_percent'))
const seriesDisk = computed(() => pick('disk_usage_percent'))
const seriesLoad1 = computed(() => pick('load_average_1'))
const seriesLoad5 = computed(() => pick('load_average_5'))
const seriesLoad15 = computed(() => pick('load_average_15'))

const columns = [
  { title: '时间', slotName: 'time', width: 170 },
  { title: 'CPU%', slotName: 'cpu', width: 90 },
  { title: '内存%', slotName: 'mem', width: 90 },
  { title: '磁盘%', slotName: 'disk', width: 90 },
  { title: 'Load1', slotName: 'load', width: 80 },
  { title: '进程', dataIndex: 'process_count', width: 70 },
  { title: 'Goroutine', dataIndex: 'goroutine_count', width: 100 },
]
</script>

<style scoped>
.metric-icon-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 12px;
}

.trend-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 12px;
}

.trend-head .detail-block-title {
  margin: 0;
  display: inline-flex;
  align-items: center;
}

.section-sub {
  margin: 4px 0 0;
  font-size: 12px;
  line-height: 1.4;
}

.trend-hint {
  font-size: 12px;
}

.trend-head :deep(.arco-radio-group-button) {
  flex-shrink: 0;
}

.trend-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px;
}

.trend-card {
  padding: 12px 14px 8px;
  border: 1px solid var(--color-border-2);
  background: var(--color-bg-1);
}

.trend-card-title {
  font-size: 13px;
  font-weight: 600;
  color: var(--color-text-1);
  margin-bottom: 4px;
}

.sample-tip {
  margin: 0;
  font-size: 12px;
}

@media (max-width: 1100px) {
  .metric-icon-grid,
  .trend-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

@media (max-width: 640px) {
  .metric-icon-grid,
  .trend-grid {
    grid-template-columns: 1fr;
  }

  .trend-head {
    flex-direction: column;
    align-items: flex-start;
  }
}
</style>
