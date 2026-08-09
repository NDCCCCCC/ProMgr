<script setup lang="ts">
// StageChart —— Phase 7 07-03 Task 2，工单阶段分布柱图（按 board_columns.is_terminal 分桶）。
//
// 后端 always-return-2：进行中 (is_terminal=false) / 已完结 (is_terminal=true)。
// 单色 ansi-blue-700；复用 MaterialRelationshipGraph.vue 的生命周期模板。
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import echarts, { registerParchmentTheme, analyticsPalette as PAL } from '@/styles/_echarts-theme'
import type { StageBucket } from '@/types/analytics'

const props = defineProps<{ items: StageBucket[] }>()
const chartEl = ref<HTMLElement | null>(null)
let chart: echarts.ECharts | null = null

function buildOption(items: StageBucket[]) {
  const labels = items.map((i) => i.label)
  const counts = items.map((i) => i.count)
  return {
    tooltip: { trigger: 'axis', axisPointer: { type: 'shadow' } },
    grid: { left: 60, right: 30, bottom: 40, top: 40 },
    xAxis: { type: 'category', data: labels, axisLabel: { fontSize: 12 } },
    yAxis: { type: 'value', name: '工单数', min: 0 },
    series: [
      {
        name: '工单数',
        type: 'bar',
        data: counts,
        barWidth: '40%',
        // CR-01 fix：Canvas 渲染器无法解析 `var(--ansi-blue-700)` 字符串；用 readToken 解析后的 hex。
        itemStyle: { color: PAL.blue },
        label: { show: true, position: 'top', fontSize: 12 },
      },
    ],
  }
}

onMounted(() => {
  registerParchmentTheme()
  if (!chartEl.value) return
  chart = echarts.init(chartEl.value, 'parchment', { renderer: 'canvas', height: 300 })
  chart.setOption(buildOption(props.items), true)
})

watch(
  () => props.items,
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
    <h3 class="chart-title">工单阶段分布</h3>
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
