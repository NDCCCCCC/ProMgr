// Dict API 客户端封装。
//
// 两套独立字典（D-02：检验分类与 NCR 不良分类分离，不同 owner / 不同演化节奏）：
//   1. /dict/defect-categories —— NCR 不良分类（Phase 5 05-02 Task 1，[Fix 3.3]）
//   2. /dict/test-categories   —— 检验分类（Phase 3 03-04 Task 1，INSP-01 D-02/D-24）
//
// 调用方约定（CONTEXT §D-03 + RESEARCH §Pattern）：
//   - listDefectCategories() 失败时**退化显示裸 defect_code**，不阻塞开单
//   - listDictTestCategories() 返回**树形数组**（data 直接是 []DictTestCategoryNode，
//     不是 {items,total}），调用方按 children 递归渲染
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

// ============================================================
// 检验分类字典（dict_test_categories，INSP-01 D-02）
// ============================================================

/** 检验分类树节点（snake_case 对齐后端 dictTestCategoryNodeDTO）。
 *  后端 03-04 Rule-3 修正后 DTO 含 id + parent_code，admin UI 用 id 调 PUT/DELETE。 */
export interface DictTestCategoryNode {
  id: number
  code: string
  name: string
  parent_code: string
  sort_order: number
  enabled: boolean
  children: DictTestCategoryNode[]
}

/** POST /dict/test-categories 入参（与后端 createDictTestCategoryRequest 一致）。 */
export interface CreateDictTestCategoryPayload {
  code: string
  name: string
  /** 空 = 顶级；否则填父类 code。 */
  parent_code?: string
  sort_order?: number
  enabled?: boolean
}

/** PUT /dict/test-categories/:id 入参（与后端 updateDictTestCategoryRequest 一致；code 不可改）。 */
export interface UpdateDictTestCategoryPayload {
  name?: string
  parent_code?: string
  sort_order?: number
  enabled?: boolean
}

/** GET /dict/test-categories —— 树形列表（data 直接是节点数组，非 {items,total}）。 */
export function listDictTestCategories(): Promise<ApiEnvelope<DictTestCategoryNode[]>> {
  return http.get<ApiEnvelope<DictTestCategoryNode[]>>('/dict/test-categories').then((r) => r.data)
}

/** POST /dict/test-categories —— 新建分类（admin）。返回新建节点（无 children）。 */
export function createDictTestCategory(
  payload: CreateDictTestCategoryPayload
): Promise<ApiEnvelope<DictTestCategoryNode>> {
  return http
    .post<ApiEnvelope<DictTestCategoryNode>>('/dict/test-categories', payload)
    .then((r) => r.data)
}

/** PUT /dict/test-categories/:id —— 更新分类（admin）。 */
export function updateDictTestCategory(
  id: number,
  payload: UpdateDictTestCategoryPayload
): Promise<ApiEnvelope<DictTestCategoryNode>> {
  return http
    .put<ApiEnvelope<DictTestCategoryNode>>(`/dict/test-categories/${id}`, payload)
    .then((r) => r.data)
}

/** DELETE /dict/test-categories/:id —— 删除分类（admin）。 */
export function deleteDictTestCategory(id: number): Promise<ApiEnvelope<null>> {
  return http.delete<ApiEnvelope<null>>(`/dict/test-categories/${id}`).then((r) => r.data)
}
