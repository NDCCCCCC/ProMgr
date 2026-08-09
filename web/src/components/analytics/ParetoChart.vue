<script setup lang="ts">
// ParetoChart —— Phase 7 07-03 Task 2，不良原因帕累托图（柱状 + 累计 % 双轴 + 80% 参考线 + 点击下钻）。
//
// ECharts tree-shake 入口（echarts/core via _echarts-theme.ts，禁 import * from 'echarts'）。
// 复用 MaterialRelationshipGraph.vue 的 onMounted/register/dispose 生命周期模板。
// 点击柱子 → router.push('/ncrs?defect=&from=analytics') 完成 D-04 下钻闭环。
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import echarts, { registerParchmentTheme, analyticsPalette as PAL } from '@/styles/_echarts-theme'
import type { ParetoPoint } from '@/types/analytics'

const props = defineProps<{ points: ParetoPoint[] }>()
const router = useRouter()
const chartEl = ref<HTMLElement | null>(null)
let chart: echarts.ECharts | null = null

/**
 * buildOption —— 构造 bar+line 双轴 option。
 *
 * - 柱状 itemStyle.color 按 cum_fill_eighty 切色：关键少数（>80%）→ copper 高亮，
 *   其余 → red 普通不良；
 * - 折线 yAxisIndex:1 累计 % + markLine 80% 参考线（D-04：80% 关键少数视觉锚点）。
 *
 * 颜色取自 analyticsPalette（CR-01 fix）：Canvas 渲染器无法解析 `var(--*)` CSS 变量字符串，
 * 必须先经 readToken 解析为 hex 再传入。
 */
function buildOption(points: ParetoPoint[]) {
  const codes = points.map((p) => p.code)
  const counts = points.map((p) => p.count)
  const cumPcts = points.map((p) => Number(p.cum_pct.toFixed(2)))

  return {
    tooltip: { trigger: 'axis', axisPointer: { type: 'cross' } },
    legend: { data: ['NCR 数', '累计 %'] },
    grid: { left: 60, right: 60, bottom: 80, top: 40 },
    xAxis: {
      type: 'category',
      data: codes,
      axisLabel: { rotate: 30, interval: 0, fontSize: 11 },
    },
    yAxis: [
      { type: 'value', name: 'NCR 数', position: 'left' },
      { type: 'value', name: '累计 %', position: 'right', max: 100, min: 0 },
    ],
    series: [
      {
        name: 'NCR 数',
        type: 'bar',
        data: counts,
        itemStyle: {
          // 关键少数（cum_fill_eighty=true）→ copper 高亮；其余 → red。
          color: (p: { dataIndex: number }) =>
            points[p.dataIndex]?.cum_fill_eighty ? PAL.copper : PAL.red,
        },
      },
      {
        name: '累计 %',
        type: 'line',
        yAxisIndex: 1,
        data: cumPcts,
        smooth: false,
        symbol: 'circle',
        symbolSize: 6,
        lineStyle: { color: PAL.grey, width: 2 },
        markLine: {
          symbol: 'none',
          lineStyle: { color: PAL.copper, type: 'dashed' },
          data: [{ yAxis: 80, label: { formatter: '80% 参考线' } }],
        },
      },
    ],
  }
}

/** onClick —— D-04 下钻：点柱子跳 /ncrs?defect=&from=analytics。 */
function onClick(params: { dataIndex?: number; seriesType?: string }): void {
  if (params.seriesType !== 'bar' || params.dataIndex == null) return
  const code = props.points[params.dataIndex]?.code
  if (!code) return
  router.push({ path: '/ncrs', query: { defect: code, from: 'analytics' } })
}

onMounted(() => {
  registerParchmentTheme()
  if (!chartEl.value) return
  chart = echarts.init(chartEl.value, 'parchment', { renderer: 'canvas', height: 360 })
  chart.on('click', onClick)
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
  // PITFALLS §6：chart.dispose 防内存泄漏
  chart?.dispose()
  chart = null
})
</script>

<template>
  <div class="chart-card">
    <h3 class="chart-title">不良原因帕累托（点击柱子下钻 NCR）</h3>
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
  height: 360px;
}
</style>
