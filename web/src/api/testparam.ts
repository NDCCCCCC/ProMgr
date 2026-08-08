// TestParam API 客户端封装（03-03 Task 2 配套，INSP-01 字典消费）。
//
// 与 internal/handler/testparam.go 的 GET /api/v1/test-params 对齐。
// 仅消费侧需要 listMerged（动态表单下拉）；write 路径 admin 用，但不在本 plan UI 范围。
import http, { type ApiEnvelope } from './http'

/** 检验参数类型（与 internal/model/test.go 的 ParamType 同步）。 */
export type ParamType = 'number' | 'text' | 'enum' | 'bool'

/** TestParam DTO（snake_case 对齐后端 testParamDTO；本视图只读列表所需字段）。 */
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
}

/** 列出合并后的检验项（global + product-scoped）。 */
export function listTestParams(params?: { product_id?: number; scope?: 'global' | 'product' | '' }): Promise<ApiEnvelope<{ items: TestParam[]; total: number }>> {
  return http.get('/test-params', { params }).then((r) => r.data)
}