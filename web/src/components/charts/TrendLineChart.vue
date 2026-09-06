<template>
  <div class="trend-line-chart" :style="{ height }">
    <VChart v-if="hasData" class="chart" :option="option" autoresize />
    <div v-else class="chart-empty is-muted">暂无趋势数据</div>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import VChart from 'vue-echarts'
import { CHART_BRAND, CHART_SERIES, ensureEcharts } from '@/charts/register'

ensureEcharts()

const props = defineProps({
  /** [{ name, color?, data: number[] }] */
  series: { type: Array, default: () => [] },
  /** x 轴标签，通常为时间 */
  categories: { type: Array, default: () => [] },
  unit: { type: String, default: '' },
  height: { type: String, default: '220px' },
  yMax: { type: [Number, String], default: undefined },
  area: { type: Boolean, default: true },
})

const hasData = computed(
  () =>
    props.categories.length > 0 &&
    props.series.some((s) => Array.isArray(s.data) && s.data.length > 0),
)

const option = computed(() => {
  const colors = props.series.map((s, i) => s.color || CHART_SERIES[i % CHART_SERIES.length])
  return {
    color: colors.length ? colors : [CHART_BRAND],
    animationDuration: 280,
    grid: { left: 44, right: 16, top: 28, bottom: 28 },
    tooltip: {
      trigger: 'axis',
      valueFormatter: (v) => {
        if (v == null || Number.isNaN(Number(v))) return '-'
        const n = Number(v)
        const text = Number.isInteger(n) ? String(n) : n.toFixed(2)
        return props.unit ? `${text}${props.unit}` : text
      },
    },
    legend: {
      show: props.series.length > 1,
      top: 0,
      right: 0,
      icon: 'roundRect',
      itemWidth: 10,
      itemHeight: 4,
      textStyle: { color: '#4e5969', fontSize: 12 },
    },
    xAxis: {
      type: 'category',
      boundaryGap: false,
      data: props.categories,
      axisLine: { lineStyle: { color: '#e5e6eb' } },
      axisTick: { show: false },
      axisLabel: {
        color: '#86909c',
        fontSize: 11,
        hideOverlap: true,
      },
    },
    yAxis: {
      type: 'value',
      max: props.yMax,
      splitLine: { lineStyle: { color: '#f2f3f5', type: 'dashed' } },
      axisLabel: {
        color: '#86909c',
        fontSize: 11,
        formatter: (v) => (props.unit === '%' ? `${v}%` : v),
      },
    },
    series: props.series.map((s) => ({
      name: s.name,
      type: 'line',
      smooth: true,
      showSymbol: props.categories.length <= 24,
      symbolSize: 5,
      lineStyle: { width: 2 },
      areaStyle: props.area
        ? {
            color: {
              type: 'linear',
              x: 0,
              y: 0,
              x2: 0,
              y2: 1,
              colorStops: [
                { offset: 0, color: `${s.color || CHART_BRAND}33` },
                { offset: 1, color: `${s.color || CHART_BRAND}00` },
              ],
            },
          }
        : undefined,
      data: s.data,
    })),
  }
})
</script>

<style scoped>
.trend-line-chart {
  width: 100%;
  min-height: 160px;
}

.chart {
  width: 100%;
  height: 100%;
}

.chart-empty {
  display: flex;
  align-items: center;
  justify-content: center;
  height: 100%;
  font-size: 13px;
}
</style>
