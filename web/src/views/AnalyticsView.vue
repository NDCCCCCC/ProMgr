<script setup lang="ts">
// AnalyticsView —— Phase 7 07-03 Task 3，质量分析仪表盘页面入口（D-01）。
//
// 单页 /analytics：顶部全局筛选 + 2×2 ECharts 图网格（帕累托 / NG 趋势 / 5M1E / 工单阶段）
// + 底部问题库 LIKE 检索栏（ANLY-05）。复用 useAnalyticsStore.watch(filter) 触发全部重发。
import { onMounted } from 'vue'
import { useAnalyticsStore } from '@/stores/analytics'
import AnalyticsFilterBar from '@/components/analytics/AnalyticsFilterBar.vue'
import ParetoChart from '@/components/analytics/ParetoChart.vue'
import TrendChart from '@/components/analytics/TrendChart.vue'
import FiveMOneEChart from '@/components/analytics/FiveMOneEChart.vue'
import StageChart from '@/components/analytics/StageChart.vue'
import LibrarySearch from '@/components/analytics/LibrarySearch.vue'

const store = useAnalyticsStore()

onMounted(() => {
  // 首屏拉 4 图；filter 默认 {null, null, '30d'}，watch(filter) 不会在初始化时触发
  // （Pinia ref 初始化不算变更），故显式 fetchAll。
  store.fetchAll()
})
</script>

<template>
  <div class="analytics-view">
    <h2 class="title">质量分析</h2>

    <AnalyticsFilterBar v-model:filter="store.filter" />

    <div class="grid">
      <ParetoChart :points="store.paretoData" />
      <TrendChart :points="store.trendData" />
      <FiveMOneEChart :items="store.fiveMOneEData" />
      <StageChart :items="store.stageData" />
    </div>

    <LibrarySearch
      :results="store.libraryResults"
      :loading="store.loadingLibrary"
      @search="(kw) => store.searchLibrary(kw)"
    />
  </div>
</template>

<style scoped>
.analytics-view {
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.title {
  margin: 0;
  font-size: 18px;
  font-weight: 600;
  color: var(--ink-900, #111827);
}
.grid {
  display: grid;
  grid-template-columns: repeat(2, 1fr);
  gap: 12px;
}
@media (max-width: 1280px) {
  /* 窄屏单列堆叠，避免 2×2 挤压 */
  .grid {
    grid-template-columns: 1fr;
  }
}
</style>
