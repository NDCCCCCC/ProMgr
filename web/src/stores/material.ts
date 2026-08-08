// Material store（04-03 Task 2a，Pinia setup syntax）。
//
// 管理 MaterialListView 的列表数据 + DSL expr + parseError + lifecycle KPI 计数 + 分页游标。
import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import {
  listMaterials,
  type Material,
  type Lifecycle,
} from '@/api/material'

export const useMaterialStore = defineStore('material', () => {
  const items = ref<Material[]>([])
  const total = ref(0)
  const expr = ref('')
  const parseError = ref<string | null>(null)
  const page = ref(1)
  const pageSize = ref(50)
  const loading = ref(false)

  // 按 lifecycle 分组计数（供 MaterialKpiStrip 用）
  const lifecycleCounts = computed<Record<Lifecycle, number>>(() => {
    const counts: Record<Lifecycle, number> = {
      mass_production: 0,
      nrnd: 0,
      ltb: 0,
      eol: 0,
    }
    for (const m of items.value) {
      counts[m.lifecycle] = (counts[m.lifecycle] || 0) + 1
    }
    return counts
  })

  async function fetchList() {
    loading.value = true
    parseError.value = null
    try {
      const env = await listMaterials({
        expr: expr.value || undefined,
        page: page.value,
        page_size: pageSize.value,
      })
      items.value = env.data.items || []
      total.value = env.data.total
    } catch (e) {
      // DSL 语法错（code=10030）或其它业务错误信封由 axios 拦截器弹 toast；
      // 这里记录 parseError 供 DslInput 区域显示行号 + top-3 建议。
      const msg = (e as Error)?.message || ''
      parseError.value = msg
      // DSL 错时清空列表，避免显示陈旧数据误导
      items.value = []
      total.value = 0
    } finally {
      loading.value = false
    }
  }

  function setExpr(e: string) {
    expr.value = e
  }

  function clearFilter() {
    expr.value = ''
    parseError.value = null
    page.value = 1
  }

  return {
    items,
    total,
    expr,
    parseError,
    page,
    pageSize,
    loading,
    lifecycleCounts,
    fetchList,
    setExpr,
    clearFilter,
  }
})
