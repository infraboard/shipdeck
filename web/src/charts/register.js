/**
 * ECharts 按需注册（后续 Dashboard 复用本入口，避免全量打包）。
 */
import { use } from 'echarts/core'
import { CanvasRenderer } from 'echarts/renderers'
import { LineChart, BarChart } from 'echarts/charts'
import {
  GridComponent,
  TooltipComponent,
  LegendComponent,
  DataZoomComponent,
} from 'echarts/components'

let registered = false

export function ensureEcharts() {
  if (registered) return
  use([
    CanvasRenderer,
    LineChart,
    BarChart,
    GridComponent,
    TooltipComponent,
    LegendComponent,
    DataZoomComponent,
  ])
  registered = true
}

/** 产品主色（与 theme --brand-primary / Arco purple-6 对齐） */
export const CHART_BRAND = '#722ED1'
export const CHART_SERIES = ['#722ED1', '#3491FA', '#0FC6C2', '#F77234', '#F5319D']
