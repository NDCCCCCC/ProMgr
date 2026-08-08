// TestParam Pinia store（03-04 Task 1，D-19 独立 store）。
//
// 服务 ProductDetailView「检验项」tab：合并拉取全局 + 产品级 TestParam，admin CRUD。
// 不复用 board/material/testRecord store —— 检验项字典域与 record 提交域解耦
// （testRecord store 在 03-03 已落地，专注提交链 / handoff；本 store 专注字典 CRUD）。
//
// 关键不变：
//   - items 始终是 ListMerged 结果（产品级在前，全局在后，按 code 去重已由后端完成）
//   - CRUD 后自动 loadMerged 刷新；失败不抛断 items（保留旧值供 UI 不白屏）
import { defineStore } from 'pinia'
import { ref } from 'vue'
import {
  listTestParams,
  createTestParam,
  updateTestParam,
  deleteTestParam,
  type TestParam,
  type CreateTestParamPayload,
  type UpdateTestParamPayload
} from '@/api/testparam'

export const useTestParamStore = defineStore('testParam', () => {
  const items = ref<TestParam[]>([])
  const loading = ref(false)
  const error = ref<string | null>(null)

  /** loadMerged —— 拉取合并后的检验项（全局 + 产品级）。productId 为 0 时后端按全局+产品0合并。 */
  async function loadMerged(productId: number): Promise<void> {
    loading.value = true
    error.value = null
    try {
      const env = await listTestParams({ product_id: productId })
      items.value = env.data.items ?? []
    } catch (e) {
      // axios 拦截器已弹 toast；记录 error 供 UI 显示 retry，不抹掉旧 items
      error.value = e instanceof Error ? e.message : '加载检验项失败'
    } finally {
      loading.value = false
    }
  }

  async function create(payload: CreateTestParamPayload): Promise<TestParam> {
    const env = await createTestParam(payload)
    return env.data
  }

  async function update(id: number, payload: UpdateTestParamPayload): Promise<TestParam> {
    const env = await updateTestParam(id, payload)
    return env.data
  }

  async function remove(id: number): Promise<void> {
    await deleteTestParam(id)
  }

  function reset(): void {
    items.value = []
    loading.value = false
    error.value = null
  }

  return { items, loading, error, loadMerged, create, update, remove, reset }
})
