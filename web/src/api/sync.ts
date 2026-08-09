// Sync API 客户端封装（Phase 6 06-03b Task 3，DATA-04/05）。
//
// 对齐后端 internal/handler/sync.go（06-03b 实装）的 7 个 endpoint：
//   - GET    /sync/configs           列表
//   - POST   /sync/configs           新建
//   - PATCH  /sync/configs/:id       更新（指针字段 partial update）
//   - DELETE /sync/configs/:id       删除
//   - POST   /sync/configs/:id/run   触发同步（返本次 SyncLog）
//   - GET    /sync/logs              日志列表（可按 config_id / result 过滤）
//   - POST   /sync/logs/:id/retry    重试一次失败的同步（返新 SyncLog）
//
// 复用 http.ts 的 axios envelope + Bearer interceptor；字段类型严格对齐
// syncConfigDTO / syncLogDTO（snake_case，handler 层定义）。
//
// 设计对齐 schedule.ts / import.ts（Phase 6 模式）：
//   - 集中 SYNC_CODES 常量块，组件禁止裸写数字错误码
//   - typed wrappers，REST 返回 Promise<ApiEnvelope<T>>
//   - 不引 Vue / router / Element Plus —— 纯 HTTP 边界
import http, { type ApiEnvelope } from './http'

// ============================================================
// 后端 sync 业务错误码（单一真相源，对齐 internal/service/errors.go + sync/errors.go）
// ============================================================
//
// 组件禁止裸写数字错误码——一律引用 SYNC_CODES.X（与 SCHEDULE_CODES / IMPORT_CODES
// 同款集中模式，避免 code 偏移后 off-by-N 静默错位）。
export const SYNC_CODES = {
  ConfigNotFound: 10086,
  ConfigDisabled: 10087,
  LogNotFound: 10088,
  /** 命名别名：通用 ErrValidation (10003) —— 请求体解析失败 / id 非法。 */
  Validation: 10003,
  /** 命名别名：通用 ErrCodeExists (10011) —— sync_config code 冲突。 */
  CodeExists: 10011,
} as const

// ============================================================
// 接口契约（snake_case 对齐后端 syncConfigDTO / syncLogDTO）
// ============================================================

/** 同步方向（对齐 model.SyncDirection）。 */
export type SyncDirection = 'inbound' | 'outbound'

/** 同步结果（对齐 model.SyncResult）。 */
export type SyncResult = 'success' | 'partial' | 'failed'

/** 外部系统类型（常用值；后端 system 字段是 varchar 自由值）。 */
export type SyncSystem = 'erp' | 'mes' | 'plm' | string

/** 同步配置视图（对齐 handler.syncConfigDTO）。 */
export interface SyncConfig {
  id: number
  code: string
  name: string
  system: SyncSystem
  direction: SyncDirection
  endpoint: string
  auth_type: string
  enabled: boolean
  /** RFC3339 或 null（从未同步过）。 */
  last_sync_at: string | null
  remark: string
}

/** 同步日志视图（对齐 handler.syncLogDTO）。 */
export interface SyncLog {
  id: number
  config_id: number
  result: SyncResult
  records_in: number
  records_out: number
  /** JSON payload 字符串（mock 含 summary + erp_records + batch_records + timestamp）。 */
  message: string
  started_at: string
  /** RFC3339 或 null。 */
  finished_at: string | null
}

// ============================================================
// Payload 类型
// ============================================================

export interface CreateConfigPayload {
  code: string
  name: string
  system: SyncSystem
  direction?: SyncDirection
  endpoint?: string
  auth_type?: string
  enabled?: boolean
  remark?: string
}

/**
 * PATCH /:id 入参（指针字段 partial update，对齐 handler.updateSyncConfigRequest）。
 * undefined = 不改；提供值 = 改成该值。
 */
export interface UpdateConfigPayload {
  name?: string
  endpoint?: string
  auth_type?: string
  enabled?: boolean
  remark?: string
}

export interface ListLogsParams {
  config_id?: number
  result?: SyncResult
  page?: number
  page_size?: number
}

// ============================================================
// 7 个 endpoint（对齐 internal/handler/sync.go）
// ============================================================

export function listConfigs(): Promise<ApiEnvelope<{ items: SyncConfig[]; total: number }>> {
  return http.get('/sync/configs').then((r) => r.data)
}

export function createConfig(payload: CreateConfigPayload): Promise<ApiEnvelope<SyncConfig>> {
  return http.post('/sync/configs', payload).then((r) => r.data)
}

export function updateConfig(id: number, payload: UpdateConfigPayload): Promise<ApiEnvelope<SyncConfig>> {
  return http.patch(`/sync/configs/${id}`, payload).then((r) => r.data)
}

export function deleteConfig(id: number): Promise<ApiEnvelope<null>> {
  return http.delete(`/sync/configs/${id}`).then((r) => r.data)
}

/** 触发同步；data 是本次执行写入的 SyncLog（含 mock payload JSON）。 */
export function runConfig(id: number): Promise<ApiEnvelope<SyncLog>> {
  return http.post(`/sync/configs/${id}/run`, {}).then((r) => r.data)
}

export function listLogs(
  params?: ListLogsParams
): Promise<ApiEnvelope<{ items: SyncLog[]; total: number; page: number; page_size: number }>> {
  return http.get('/sync/logs', { params }).then((r) => r.data)
}

/** 重试一次失败的同步；data 是新写入的 SyncLog（Message 含 "[retry of #X]" 前缀）。 */
export function retryLog(id: number): Promise<ApiEnvelope<SyncLog>> {
  return http.post(`/sync/logs/${id}/retry`, {}).then((r) => r.data)
}

// ============================================================
// 辅助：解析 mock payload 用于 UI 显示
// ============================================================

/**
 * Parsed mock payload shape（对齐 internal/service/sync/mock.go mockPayload）。
 */
export interface MockPayload {
  summary: string
  erp_records: Array<{
    id: number
    code: string
    status: string
    severity: string
  }>
  batch_records: Array<{
    id: number
    code: string
    stage: string
    product_id: number
  }>
  timestamp: string
}

/**
 * parseMockPayload 安全解析 syncLog.message 为 MockPayload；失败时返 null。
 *
 * Message 可能形如：
 *   - 完整 JSON（首次运行）
 *   - "[retry of #X] " 前缀 + JSON（retry 路径）
 * 解析时剥前缀。
 */
export function parseMockPayload(message: string): MockPayload | null {
  let raw = message
  // 剥 [retry of #X] 前缀
  const prefixMatch = message.match(/^\[retry of #\d+\]\s*/)
  if (prefixMatch) {
    raw = message.slice(prefixMatch[0].length)
  }
  try {
    return JSON.parse(raw) as MockPayload
  } catch {
    return null
  }
}
