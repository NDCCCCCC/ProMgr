// Board API 客户端封装（02-02 Task 1）。
//
// 与后端 internal/handler/board.go 的 11 个 endpoint 一一对应；字段类型严格对齐
// internal/model/board.go 的 GORM JSON 标签（snake_case + 可空语义）。
//
// 关键合约：
//   - GetBoard 返 {columns: Column[]}，每列含 tasks（直接序列化 model.TestTask，
//     非 taskDTO —— 所以 product_model/description/block_reason/block_note 是 string
//     而非可选，assignee_id 是 number | null）。
//   - reorderColumns 后端 handler 期望 {items: [{column_id, sort_order}]}（不是裸数组）。
//   - deleteColumn body.migrate_to_column_id === 0 表示删空列（service 走快速路径）。
import http, { type ApiEnvelope } from './http'

// TaskPriority 与 model.TaskPriority 对齐。
export type TaskPriority = 'low' | 'normal' | 'high' | 'urgent'

// Task 对应 model.TestTask 的 JSON 序列化形态（GetBoard 聚合接口直接序列化 model）。
//
// 注：product_model / description / block_reason / block_note 在后端是 string
// （空串而非 null），assignee_id 是 *uint（JSON 渲染为 number | null）。
export interface Task {
  id: number
  batch_id: number
  column_id: number
  sort_order: number
  title: string
  product_model: string
  description: string
  priority: TaskPriority
  assignee_id: number | null
  is_blocked: boolean
  block_reason: string
  block_note: string
  created_at: string
  updated_at: string
}

// Column 对应 board.ColumnWithTasks（GetBoard 聚合返）。
export interface Column {
  id: number
  batch_id: number
  name: string
  sort_order: number
  color: string
  is_terminal: boolean
  wip_limit: number
  tasks: Task[]
}

// BlockReasonLabels 与 internal/service/board/block_reasons.go 的 const + 中文映射对齐。
// D-04~D-06：6 项固定 reason + 「其他」（走 block_note free text，提交强制非空）。
export const BlockReasonLabels = {
  equipment_borrowed: '设备借出',
  calibration: '校准',
  awaiting_sample: '等待样品',
  material: '物料',
  supplier: '供应商',
  customer: '客户',
  other: '其他（备注原因）'
} as const

export type BlockReason = keyof typeof BlockReasonLabels

// —— 11 个 endpoint 封装 ——

// GET /api/v1/batches/:batch_id/board → 聚合 columns + tasks_by_column
export function getBoard(batchId: number): Promise<ApiEnvelope<{ columns: Column[] }>> {
  return http.get<ApiEnvelope<{ columns: Column[] }>>(`/batches/${batchId}/board`).then((r) => r.data)
}

export interface CreateColumnPayload {
  name: string
  color?: string
  is_terminal?: boolean
  wip_limit?: number
}

// POST /api/v1/batches/:batch_id/columns
export function createColumn(batchId: number, payload: CreateColumnPayload): Promise<ApiEnvelope<Column>> {
  return http.post<ApiEnvelope<Column>>(`/batches/${batchId}/columns`, payload).then((r) => r.data)
}

export interface UpdateColumnPayload {
  name?: string
  color?: string
  is_terminal?: boolean
  wip_limit?: number
}

// PATCH /api/v1/columns/:column_id
export function updateColumn(columnId: number, payload: UpdateColumnPayload): Promise<ApiEnvelope<Column>> {
  return http.patch<ApiEnvelope<Column>>(`/columns/${columnId}`, payload).then((r) => r.data)
}

export interface ReorderEntry {
  column_id: number
  sort_order: number
}

// PATCH /api/v1/batches/:batch_id/columns/reorder
//
// 后端 handler 期望 body = {items: ReorderEntry[]}（见 reorderColumnsRequest），
// 不是裸数组。本封装接收数组，内部包成 {items} 发送。
export function reorderColumns(batchId: number, payload: ReorderEntry[]): Promise<ApiEnvelope<{ ok: boolean }>> {
  return http
    .patch<ApiEnvelope<{ ok: boolean }>>(`/batches/${batchId}/columns/reorder`, { items: payload })
    .then((r) => r.data)
}

// DELETE /api/v1/columns/:column_id
//
// migrate_to_column_id === 0 → 删空列快速路径（service 跳过 dst lookup 直接 DELETE，HTTP 200）。
// migrate_to_column_id > 0 → 非空列事务迁移（D-09）。
export function deleteColumn(
  columnId: number,
  payload: { migrate_to_column_id: number }
): Promise<ApiEnvelope<{ ok: boolean }>> {
  return http
    .delete<ApiEnvelope<{ ok: boolean }>>(`/columns/${columnId}`, { data: payload })
    .then((r) => r.data)
}

export interface CreateTaskPayload {
  title: string
  product_model?: string
  description?: string
  priority?: TaskPriority
  assignee_id?: number | null
}

// POST /api/v1/columns/:column_id/tasks
export function createTask(columnId: number, payload: CreateTaskPayload): Promise<ApiEnvelope<Task>> {
  return http.post<ApiEnvelope<Task>>(`/columns/${columnId}/tasks`, payload).then((r) => r.data)
}

export interface UpdateTaskPayload {
  title?: string
  product_model?: string
  description?: string
  priority?: TaskPriority
  assignee_id?: number | null
}

// PATCH /api/v1/tasks/:task_id
export function updateTask(taskId: number, payload: UpdateTaskPayload): Promise<ApiEnvelope<Task>> {
  return http.patch<ApiEnvelope<Task>>(`/tasks/${taskId}`, payload).then((r) => r.data)
}

// PATCH /api/v1/tasks/:task_id/move（D-13 幂等 + D-16 阻塞拒收 + D-18 ownership）
export function moveTask(
  taskId: number,
  payload: { column_id: number; sort_order: number }
): Promise<ApiEnvelope<Task>> {
  return http.patch<ApiEnvelope<Task>>(`/tasks/${taskId}/move`, payload).then((r) => r.data)
}

// POST /api/v1/tasks/:task_id/block（reason=other 时 note 强制非空）
export function blockTask(
  taskId: number,
  payload: { reason: BlockReason; note?: string }
): Promise<ApiEnvelope<Task>> {
  return http.post<ApiEnvelope<Task>>(`/tasks/${taskId}/block`, payload).then((r) => r.data)
}

// DELETE /api/v1/tasks/:task_id/block
export function unblockTask(taskId: number): Promise<ApiEnvelope<Task>> {
  return http.delete<ApiEnvelope<Task>>(`/tasks/${taskId}/block`).then((r) => r.data)
}

// DELETE /api/v1/tasks/:task_id
export function deleteTask(taskId: number): Promise<ApiEnvelope<{ ok: boolean }>> {
  return http.delete<ApiEnvelope<{ ok: boolean }>>(`/tasks/${taskId}`).then((r) => r.data)
}
