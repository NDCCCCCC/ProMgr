<script setup lang="ts">
// FiveMOneEChart —— Phase 7 07-03 Task 2，5M1E 根因分布饼图（仅 is_root=true，always-return-6）。
//
// 6 类颜色取 _tokens.css ANSI 变量（与 Phase 2 02-03 视觉语言一致）。
// 即便某类 count=0 仍渲染（后端永远返 6 类，D-05：根因集中在哪里，而非调查投入）。
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import echarts, { registerParchmentTheme, analyticsPalette as PAL } from '@/styles/_echarts-theme'
import type { CauseBucket } from '@/types/analytics'

const props = defineProps<{ items: CauseBucket[] }>()
const chartEl = ref<HTMLElement | null>(null)
let chart: echarts.ECharts | null = null

// 6 类 5M1E 中文标签（与 model.AllCauseCategories 顺序对齐）。
const CATEGORY_LABEL: Record<string, string> = {
  man: '人 (Man)',
  machine: '机 (Machine)',
  material: '料 (Material)',
  method: '法 (Method)',
  measurement: '测 (Measurement)',
  environment: '环 (Environment)',
}

// 6 色 hex（D-05：与 _tokens.css Z535 安全色对齐）。
// CR-01 fix：从 analyticsPalette.fiveMOneE 取已解析的 hex 数组 —— Canvas 渲染器无法解析
// `var(--ansi-*)` CSS 变量字符串，必须先经 readToken 解析为 hex 再传入。
const PALETTE = PAL.fiveMOneE

function buildOption(items: CauseBucket[]) {
  return {
    tooltip: {
      trigger: 'item',
      formatter: (p: { name: string; value: number; percent: number }) =>
        `${p.name}<br/>根因数: ${p.value} (${p.percent}%)`,
    },
    legend: {
      orient: 'horizontal',
      bottom: 0,
      textStyle: { fontSize: 11 },
    },
    series: [
      {
        name: '5M1E 根因',
        type: 'pie',
        radius: ['40%', '70%'],
        center: ['50%', '45%'],
        avoidLabelOverlap: true,
        label: { show: true, formatter: '{b}: {c}', fontSize: 11 },
        data: items.map((it, idx) => ({
          name: CATEGORY_LABEL[it.category] || it.category,
          value: it.count,
          itemStyle: { color: PALETTE[idx % PALETTE.length] },
        })),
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
    <h3 class="chart-title">5M1E 根因分布（仅 is_root=true）</h3>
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
