// Dict API 客户端封装（Phase 5 05-02 Task 1，[Fix 3.3]）。
//
// 对齐后端 internal/handler/ncr.go 的 GET /dict/defect-categories（05-01 Fix 3.3 已补）。
//
// 调用方约定（CONTEXT §D-03 + RESEARCH §Pattern）：
//   - listDefectCategories() 失败时**退化显示裸 defect_code**，不阻塞开单
//   - UI 推荐用法：dictApi.listDefectCategories().then(...).catch(() => (categories.value = []))
import http, { type ApiEnvelope } from './http'

/** DictDefectCategory —— 不良分类字典条目（snake_case 对齐后端 DictDefectCategoryDTO）。 */
export interface DictDefectCategory {
  id: number
  code: string
  name: string
  parent_code: string
  severity: string
  sort_order: number
}

export function listDefectCategories(): Promise<ApiEnvelope<{ items: DictDefectCategory[] }>> {
  return http.get('/dict/defect-categories').then((r) => r.data)
}
