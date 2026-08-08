// TestParam API 客户端封装（INSP-01 字典消费 + admin CRUD）。
//
// 对齐后端 internal/handler/testparam.go 的 5 个 endpoint：
//   - GET    /test-params         列出合并后的检验项（global + product-scoped）
//   - GET    /test-params/:id     查看单项
//   - POST   /test-params         新建（admin）
//   - PUT    /test-params/:id     更新（admin）
//   - DELETE /test-params/:id     删除（admin）
//
// 03-03 只需要 listMerged（动态表单下拉）；03-04 补齐 admin CRUD 供
// ProductDetailView「检验项」tab + TestParamEditorDialog 消费。
import http, { type ApiEnvelope } from './http'

/** 检验参数类型（与 internal/model/test.go 的 ParamType 同步）。 */
export type ParamType = 'number' | 'text' | 'enum' | 'bool'

/** TestParam DTO（snake_case 对齐后端 testParamDTO）。 */
export interface TestParam {
  id: number
  product_id: number | null
  code: string
  name: string
  param_type: ParamType
  unit: string
  usl: number | null
  lsl: number | null
  options: string
  required: boolean
  sort_order: number
  scope_badge: string
  created_at?: string
  updated_at?: string
}

/** GET /test-params 的可选过滤参数。 */
export interface ListTestParamsParams {
  product_id?: number
  /** "global" | "product" | "" (merged) */
  scope?: 'global' | 'product' | ''
}

/** 列出合并后的检验项（global + product-scoped）。 */
export function listTestParams(
  params?: ListTestParamsParams
): Promise<ApiEnvelope<{ items: TestParam[]; total: number }>> {
  return http
    .get<ApiEnvelope<{ items: TestParam[]; total: number }>>('/test-params', { params })
    .then((r) => r.data)
}

/** GET /test-params/:id —— 查看单项。 */
export function getTestParam(id: number): Promise<ApiEnvelope<TestParam>> {
  return http.get<ApiEnvelope<TestParam>>(`/test-params/${id}`).then((r) => r.data)
}

/** POST /test-params 入参（与后端 createTestParamRequest 一致）。 */
export interface CreateTestParamPayload {
  /** null = 全局；数字 = 产品级。后端用 *uint 接收。 */
  product_id?: number | null
  code: string
  name: string
  param_type: ParamType
  unit?: string
  usl?: number | null
  lsl?: number | null
  /** enum 用 `|` 分隔候选值，如 `红|绿|蓝`。 */
  options?: string
  required?: boolean
  sort_order?: number
}

/** POST /test-params —— 新建检验项（admin）。 */
export function createTestParam(payload: CreateTestParamPayload): Promise<ApiEnvelope<TestParam>> {
  return http.post<ApiEnvelope<TestParam>>('/test-params', payload).then((r) => r.data)
}

/** PUT /test-params/:id 入参（与后端 updateTestParamRequest 一致；code 不可改）。 */
export interface UpdateTestParamPayload {
  name?: string
  unit?: string
  usl?: number | null
  lsl?: number | null
  options?: string
  required?: boolean
  sort_order?: number
}

/** PUT /test-params/:id —— 更新检验项（admin）。 */
export function updateTestParam(
  id: number,
  payload: UpdateTestParamPayload
): Promise<ApiEnvelope<TestParam>> {
  return http.put<ApiEnvelope<TestParam>>(`/test-params/${id}`, payload).then((r) => r.data)
}

/** DELETE /test-params/:id —— 删除检验项（admin）。 */
export function deleteTestParam(id: number): Promise<ApiEnvelope<null>> {
  return http.delete<ApiEnvelope<null>>(`/test-params/${id}`).then((r) => r.data)
}
