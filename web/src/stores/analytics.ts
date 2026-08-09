// Analytics store（Phase 7 07-03 Task 1，Pinia setup syntax）。
//
// 持有顶部全局筛选 filter + 4 图数据（Pareto / Trend / 5M1E / Stage）+ 问题库检索结果。
// watch(filter, deep) 触发 fetchAll（D-01：filter 变更驱动全部 4 图重发）。
// Promise.allSettled 保证一图失败不阻塞其它（D-01：独立 loading + fault isolation）。
//
// 与 ncr.ts / material.ts 同 setup 模式；不同点：
//   - 无 snapshot begin/commit/rollback（analytics 是只读，无乐观更新）；
//   - 各图独立 loading flag（避免单图慢拖累整页 spinner）。
import { defineStore } from 'pinia'
import { ref, watch } from 'vue'
import * as api from '@/api/analytics'
import type {
  AnalyticsFilter,
  ParetoPoint,
  TrendPoint,
  CauseBucket,
  StageBucket,
  LibraryEntry,
} from '@/types/analytics'

export const useAnalyticsStore = defineStore('analytics', () => {
  // —— 顶部全局筛选（D-01 三档：产品 / 批次 / 时间范围）——
  // 默认 time_range='30d'（D-02：近 30 天是仪表盘最自然的初始窗口）。
  const filter = ref<AnalyticsFilter>({
    product_id: null,
    batch_id: null,
    time_range: '30d',
  })

  // —— 4 图数据 ——
  const paretoData = ref<ParetoPoint[]>([])
  const trendData = ref<TrendPoint[]>([])
  const fiveMOneEData = ref<CauseBucket[]>([])
  const stageData = ref<StageBucket[]>([])

  // —— 问题库检索结果 ——
  const libraryResults = ref<LibraryEntry[]>([])

  // —— 独立 loading flags（D-01：一图失败 / 慢不阻塞其它）——
  const loadingPareto = ref(false)
  const loadingTrend = ref(false)
  const loadingFiveMOneE = ref(false)
  const loadingStage = ref(false)
  const loadingLibrary = ref(false)

  // —— 4 图 fetch actions ——
  // 出错时 reset 本图数据为 [] + rethrow（axios 拦截器已弹 toast，不在此重复 toast）。
  async function fetchPareto(): Promise<void> {
    loadingPareto.value = true
    try {
      const env = await api.getPareto(filter.value)
      paretoData.value = env.data.points || []
    } catch (e) {
      paretoData.value = []
      throw e
    } finally {
      loadingPareto.value = false
    }
  }

  async function fetchTrend(): Promise<void> {
    loadingTrend.value = true
    try {
      const env = await api.getTrend(filter.value)
      trendData.value = env.data.points || []
    } catch (e) {
      trendData.value = []
      throw e
    } finally {
      loadingTrend.value = false
    }
  }

  async function fetchFiveMOneE(): Promise<void> {
    loadingFiveMOneE.value = true
    try {
      const env = await api.getFiveMOneE(filter.value)
      fiveMOneEData.value = env.data.items || []
    } catch (e) {
      fiveMOneEData.value = []
      throw e
    } finally {
      loadingFiveMOneE.value = false
    }
  }

  async function fetchStage(): Promise<void> {
    loadingStage.value = true
    try {
      const env = await api.getStage(filter.value)
      stageData.value = env.data.items || []
    } catch (e) {
      stageData.value = []
      throw e
    } finally {
      loadingStage.value = false
    }
  }

  /** searchLibrary —— 问题库 LIKE 检索（ANLY-05）。kw 空串时后端返全集（Limit 50）。 */
  async function searchLibrary(kw: string): Promise<void> {
    loadingLibrary.value = true
    try {
      const env = await api.searchLibrary(kw, filter.value)
      libraryResults.value = env.data.items || []
    } catch (e) {
      libraryResults.value = []
      throw e
    } finally {
      loadingLibrary.value = false
    }
  }

  /**
   * fetchAll —— 并发拉取全部 4 图（D-01：filter 变更触发）。
   *
   * 用 Promise.allSettled（非 Promise.all）：一图失败不阻塞其它图渲染。
   * 失败的 fetch 内部已 reset 本图数据 + 由 axios 拦截器弹 toast，这里不再处理。
   */
  async function fetchAll(): Promise<void> {
    await Promise.allSettled([fetchPareto(), fetchTrend(), fetchFiveMOneE(), fetchStage()])
  }

  /**
   * watch(filter, deep) —— D-01 核心：任意筛选维度变更触发 4 图全部重发。
   *
   * deep:true 因为 product_id/batch_id/time_range 是嵌套字段；浅 watch 不会捕获字段赋值。
   */
  watch(filter, () => { fetchAll() }, { deep: true })

  return {
    // state
    filter,
    paretoData,
    trendData,
    fiveMOneEData,
    stageData,
    libraryResults,
    loadingPareto,
    loadingTrend,
    loadingFiveMOneE,
    loadingStage,
    loadingLibrary,
    // actions
    fetchPareto,
    fetchTrend,
    fetchFiveMOneE,
    fetchStage,
    searchLibrary,
    fetchAll,
  }
})
