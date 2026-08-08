// TestRecord API 客户端封装（03-03 Task 1，INSP-02..07 + NCR handoff D-13/D-14/D-16）。
//
// 对齐后端 internal/handler/testrecord.go 的 6 个 endpoint：
//   - POST  /tasks/:task_id/test-records      提交（单事务；items + attachment_ids + lock）
//   - GET   /tasks/:task_id/test-records      按工单列出
//   - GET   /batches/:batch_id/test-records   按批次列出
//   - GET   /test-records/:id                 详情（record + items + attachments）
//   - PATCH /test-records/:id                 修改未锁定 record（admin/tester）
//   - GET   /test-record-items/:id/handoff    NCR 跳转 12 字段 query（D-13/14/16 锁定）
//
// 字段类型严格对齐 testRecordDTO / testRecordItemDTO（snake_case）。
// 复用 http.ts 的 axios envelope + Bearer interceptor。
import http, { type ApiEnvelope, type PageData } from './http'

// ============================================================
// 枚举（严格对齐 internal/model/test.go）
// ============================================================

/** 检验参数类型（D-04/D-05/D-06）。 */
export type ParamType = 'number' | 'text' | 'enum' | 'bool'

/** 判定结果（OK / NG / NA / TBD）。 */
export type Judgement = 'OK' | 'NG' | 'NA' | 'TBD'

// ============================================================
// 接口契约（snake_case 对齐后端 DTO）
// ============================================================

/** 检验参数元数据。 */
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
}

/** 检验项提交条目（与后端 submitTestRecordItemRequest 一致）。 */
export interface SubmitItemPayload {
  param_id: number
  value_num: number | null
  value_text: string
  manual_judgement: Judgement | null
  defect_code: string
  defect_note: string
}

/** 主单提交入参（与后端 submitTestRecordRequest 一致）。 */
export interface SubmitRecordPayload {
  batch_id: number
  sample_no: string
  remark: string
  items: SubmitItemPayload[]
  attachment_ids: number[]
  tested_at?: string
}

/** 服务端返回的 submit envelope data 形态。 */
export interface SubmitRecordResult {
  record_id: number
  items_created: number
  result: Judgement
  locked_at: string | null
}

/** TestRecord 主单 DTO。 */
export interface TestRecord {
  id: number
  task_id: number
  batch_id: number
  sample_no: string
  result: Judgement
  remark: string
  tested_by_id: number | null
  tested_at: string
  locked_at: string | null
  created_at: string
  updated_at: string
}

/** TestRecordItem DTO（含 snapshot bounds 与服务端权威判定）。 */
export interface TestRecordItem {
  id: number
  record_id: number
  param_id: number
  value_num: number | null
  value_text: string
  judgement: Judgement
  defect_code: string
  defect_note: string
  snapshot_usl: number | null
  snapshot_lsl: number | null
}

/** 已确认附件 DTO（详情视图用）。 */
export interface TestRecordAttachment {
  id: number
  biz_type: string
  biz_id: number
  state: string
  file_name: string
  content_type: string
  size_bytes: number
  uploaded_by_id: number | null
  created_at: string
}

/** 详情视图聚合 data。 */
export interface TestRecordDetailData {
  record: TestRecord
  items: TestRecordItem[]
  attachments: TestRecordAttachment[]
}

// ============================================================
// NCR Handoff 字段（D-13/D-14/D-16 锁定 12 字段 snake_case 集合）
// ============================================================

/** NCR Handoff 12 字段（from + 11 上下文）。 */
export interface NcrHandoffFields {
  from: string
  product_id: string
  batch_id: string
  task_id: string
  record_id: string
  item_id: string
  param_id: string
  defect_code: string
  measured_value: string
  lsl: string
  usl: string
  sample_no: string
}

/** Handoff 12 字段 key 集合（编译时 + 运行时共用；与后端 expectedHandoffKeys 锁定）。 */
export const NCR_HANDOFF_KEYS: readonly (keyof NcrHandoffFields)[] = [
  'from',
  'product_id',
  'batch_id',
  'task_id',
  'record_id',
  'item_id',
  'param_id',
  'defect_code',
  'measured_value',
  'lsl',
  'usl',
  'sample_no'
] as const

// ============================================================
// Endpoint 封装
// ============================================================

/** POST /tasks/:task_id/test-records —— 提交（单事务；items + attachments + lock）。 */
export function submitTestRecord(
  taskId: number,
  payload: SubmitRecordPayload
): Promise<ApiEnvelope<SubmitRecordResult>> {
  return http.post<ApiEnvelope<SubmitRecordResult>>(`/tasks/${taskId}/test-records`, payload).then((r) => r.data)
}

/** GET /tasks/:task_id/test-records —— 按工单列出。 */
export function listTestRecordsByTask(taskId: number): Promise<ApiEnvelope<PageData<TestRecord>>> {
  return http.get<ApiEnvelope<PageData<TestRecord>>>(`/tasks/${taskId}/test-records`).then((r) => r.data)
}

/** GET /batches/:batch_id/test-records —— 按批次列出（跨工单）。 */
export function listTestRecordsByBatch(batchId: number): Promise<ApiEnvelope<PageData<TestRecord>>> {
  return http.get<ApiEnvelope<PageData<TestRecord>>>(`/batches/${batchId}/test-records`).then((r) => r.data)
}

/** GET /test-records/:id —— 详情（record + items + attachments）。 */
export function getTestRecordDetail(id: number): Promise<ApiEnvelope<TestRecordDetailData>> {
  return http.get<ApiEnvelope<TestRecordDetailData>>(`/test-records/${id}`).then((r) => r.data)
}

/** GET /test-record-items/:id/handoff —— NCR 跳转 12 字段（D-13/14/16）。
 *  后端不再嵌套 { route, query }，直接返回 12 字段 map。 */
export function getNcrHandoffURL(itemId: number): Promise<ApiEnvelope<NcrHandoffFields>> {
  return http.get<ApiEnvelope<NcrHandoffFields>>(`/test-record-items/${itemId}/handoff`).then((r) => r.data)
}