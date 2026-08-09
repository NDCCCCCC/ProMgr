<script setup lang="ts">
// TrendChart —— Phase 7 07-03 Task 2，NG 率按天趋势折线图。
//
// 单线 ansi-amber-600；xAxis 日期，yAxis ng_rate 0..100。
// 复用 MaterialRelationshipGraph.vue 的 onMounted/register/dispose 生命周期模板。
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import echarts, { registerParchmentTheme, analyticsPalette as PAL } from '@/styles/_echarts-theme'
import type { TrendPoint } from '@/types/analytics'

const props = defineProps<{ points: TrendPoint[] }>()
const chartEl = ref<HTMLElement | null>(null)
let chart: echarts.ECharts | null = null

// 颜色取自 analyticsPalette（CR-01 fix）：Canvas 渲染器无法解析 `var(--*)` CSS 变量字符串，
// 必须先经 readToken 解析为 hex 再传入。
function buildOption(points: TrendPoint[]) {
  const dates = points.map((p) => p.date)
  const rates = points.map((p) => Number(p.ng_rate.toFixed(2)))
  return {
    tooltip: {
      trigger: 'axis',
      formatter: (params: Array<{ dataIndex: number; axisValue: string }>) => {
        const idx = params[0]?.dataIndex
        if (idx == null || !points[idx]) return ''
        const p = points[idx]
        return `${p.date}<br/>NG: ${p.ng_count} / ${p.total_count}<br/>NG 率: ${p.ng_rate.toFixed(2)}%`
      },
    },
    grid: { left: 60, right: 30, bottom: 50, top: 40 },
    xAxis: { type: 'category', data: dates, axisLabel: { fontSize: 11 } },
    yAxis: { type: 'value', name: 'NG 率 %', min: 0, max: 100 },
    series: [
      {
        name: 'NG 率',
        type: 'line',
        data: rates,
        smooth: true,
        symbol: 'circle',
        symbolSize: 6,
        lineStyle: { color: PAL.amber, width: 2 },
        itemStyle: { color: PAL.amber },
        areaStyle: { color: PAL.amber, opacity: 0.1 },
      },
    ],
  }
}

onMounted(() => {
  registerParchmentTheme()
  if (!chartEl.value) return
  chart = echarts.init(chartEl.value, 'parchment', { renderer: 'canvas', height: 300 })
  chart.setOption(buildOption(props.points), true)
})

watch(
  () => props.points,
  (next) => {
    chart?.setOption(buildOption(next), true)
  },
  { deep: true }
)

onBeforeUnmount(() => {
  chart?.dispose()
  chart = null
})
</script>

<template>
  <div class="chart-card">
    <h3 class="chart-title">NG 率趋势</h3>
    <div ref="chartEl" class="chart-canvas"></div>
  </div>
</template>

<style scoped>
.chart-card {
  background: #fff;
  border: 1px solid var(--hairline);
  border-radius: var(--border-radius);
  padding: 12px;
}
.chart-title {
  margin: 0 0 8px 0;
  font-size: 14px;
  font-weight: 600;
  color: var(--ink-900, #111827);
}
.chart-canvas {
  width: 100%;
  height: 300px;
}
</style>
