<template>
  <div class="analytics-bar-chart" :style="{ height }">
    <VChart
      v-if="hasData"
      class="chart"
      :option="option"
      autoresize
      @click="onClick"
    />
    <div v-else class="chart-empty">{{ emptyText }}</div>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import VChart from 'vue-echarts'
import { CHART_BRAND, CHART_SERIES, ensureEcharts } from '@/charts/register'

ensureEcharts()

const props = defineProps({
  categories: { type: Array, default: () => [] },
  /** [{ name, data: number[], color? }] */
  series: { type: Array, default: () => [] },
  horizontal: { type: Boolean, default: false },
  height: { type: String, default: '240px' },
  emptyText: { type: String, default: '暂无数据' },
  valueFormatter: { type: Function, default: (v) => (v == null ? '-' : String(v)) },
  axisFormatter: { type: Function, default: undefined },
  clickable: { type: Boolean, default: false },
  showLabel: { type: Boolean, default: false },
  /** 柱旁数字；缺省时与 tooltip 共用 valueFormatter */
  labelFormatter: { type: Function, default: undefined },
})

const emit = defineEmits(['select'])

const hasData = computed(
  () =>
    props.categories.length > 0 &&
    props.series.some((s) => Array.isArray(s.data) && s.data.some((n) => Number(n) > 0)),
)

const option = computed(() => {
  const colors = props.series.map((s, i) => s.color || CHART_SERIES[i % CHART_SERIES.length] || CHART_BRAND)
  const categoryAxis = {
    type: 'category',
    data: props.categories,
    axisLine: { lineStyle: { color: '#e5e6eb' } },
    axisTick: { show: false },
    axisLabel: {
      color: '#86909c',
      fontSize: 11,
      interval: 0,
      hideOverlap: false,
      lineHeight: 14,
      formatter: (v) => {
        const s = String(v || '')
        if (s.length > 22) return `${s.slice(0, 20)}…`
        return s
      },
    },
  }
  const valueAxis = {
    type: 'value',
    splitLine: { lineStyle: { color: '#f2f3f5', type: 'dashed' } },
    axisLabel: {
      color: '#86909c',
      fontSize: 11,
      formatter: props.axisFormatter || ((v) => v),
    },
  }
  return {
    color: colors,
    animationDuration: 240,
    grid: {
      left: props.horizontal ? 8 : 40,
      right: props.showLabel && props.horizontal ? 72 : 12,
      top: props.series.length > 1 ? 28 : 12,
      bottom: props.horizontal ? 16 : 8,
      containLabel: true,
    },
    tooltip: {
      trigger: 'axis',
      confine: true,
      axisPointer: { type: 'shadow' },
      valueFormatter: (v) => props.valueFormatter(v),
    },
    legend: {
      show: props.series.length > 1,
      top: 0,
      right: 0,
      icon: 'rect',
      itemWidth: 10,
      itemHeight: 8,
      textStyle: { color: '#4e5969', fontSize: 12 },
    },
    xAxis: props.horizontal ? valueAxis : categoryAxis,
    yAxis: props.horizontal ? categoryAxis : valueAxis,
    series: props.series.map((s) => ({
      name: s.name,
      type: 'bar',
      barMaxWidth: 22,
      itemStyle: { borderRadius: 0 },
      label: props.showLabel
        ? {
            show: true,
            position: props.horizontal ? 'right' : 'top',
            color: '#4e5969',
            fontSize: 11,
            formatter: (params) => (props.labelFormatter || props.valueFormatter)(params?.value),
          }
        : { show: false },
      data: (s.data || []).map((v, i) => {
        const color = s.itemColors?.[i] || s.color
        return color ? { value: v, itemStyle: { color, borderRadius: 0 } } : v
      }),
    })),
  }
})

const onClick = (params) => {
  if (!props.clickable) return
  const name = params?.name
  if (!name) return
  emit('select', name)
}
</script>

<style scoped>
.analytics-bar-chart {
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
  color: var(--color-text-3);
}
</style>
