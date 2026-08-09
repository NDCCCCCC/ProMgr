// Schedule API 客户端封装（Phase 6 06-01b Task 3，SCHED-01..04）。
//
// 对齐后端 internal/handler/schedule.go 的 5 个 endpoint：
//   - GET    /schedule/jobs           列表（status / code / page 过滤）
//   - GET    /schedule/jobs/:id       单个详情
//   - PATCH  /schedule/jobs/:id       启停 / cron 编辑 / 备注（指针字段 partial update）
//   - POST   /schedule/jobs/:id/trigger  手动触发（返本次执行的 ScheduleLog）
//   - GET    /schedule/jobs/:id/logs  日志列表（result / page 过滤）
//
// 复用 http.ts 的 axios envelope + Bearer interceptor；字段类型严格对齐
// scheduleJobDTO / scheduleLogDTO（snake_case，handler 层定义）。
//
// 设计对齐 ncr.ts（Phase 5 05-02 模式）：
//   - 集中 SCHEDULE_CODES 常量块，组件禁止裸写数字错误码
//   - typed wrappers，返回 Promise<ApiEnvelope<T>>
//   - 不引 Vue / router / Pinia —— 纯 HTTP 边界
import http, { type ApiEnvelope } from './http'

// ============================================================
// 后端 schedule 业务错误码（单一真相源，对齐 internal/service/errors.go）
// ============================================================
//
// 组件禁止裸写数字错误码——一律引用 SCHEDULE_CODES.X（与 NCR_CODES 同款集中模式，
// 避免 code 偏移后 off-by-N 静默错位）。
export const SCHEDULE_CODES = {
  JobNotFound: 10070,
  JobAlreadyRun: 10071,
  CronSpecInvalid: 10072,
  JobDisabled: 10073,
  LogNotFound: 10074,
  /** 命名别名：通用 ErrValidation (10003) —— status 非法 / 请求体解析失败。 */
  Validation: 10003,
  /** 命名别名：通用 ErrForbidden (无 code，HTTP 403) —— 非 admin 调写接口。 */
} as const

// ============================================================
// 接口契约（snake_case 对齐后端 scheduleJobDTO / scheduleLogDTO）
// ============================================================

/** 任务状态（对齐 model.JobStatus）。 */
export type ScheduleJobStatus = 'enabled' | 'disabled'

/** 执行结果（对齐 schedule_logs.result）。 */
export type ScheduleLogResult = 'success' | 'failed' | 'skipped'

/** 定时任务视图（对齐 handler.scheduleJobDTO）。 */
export interface ScheduleJob {
  id: number
  code: string
  name: string
  cron_spec: string
  handler: string
  payload: string
  status: ScheduleJobStatus
  /** RFC3339 或 null（未到下次执行时间 / 已禁用）。 */
  next_run_at: string | null
  /** RFC3339 或 null（从未执行过）。 */
  last_run_at: string | null
  fail_count: number
  remark: string
}

/** 执行日志视图（对齐 handler.scheduleLogDTO）。 */
export interface ScheduleLog {
  id: number
  job_id: number
  result: ScheduleLogResult
  message: string
  started_at: string
  /** RFC3339 或 null（执行中 / panic 未写 finished_at）。 */
  finished_at: string | null
  duration_ms: number
}

// ============================================================
// Payload 类型
// ============================================================

export interface ListJobsParams {
  status?: ScheduleJobStatus
  code?: string
  page?: number
  page_size?: number
}

export interface ListLogsParams {
  result?: ScheduleLogResult
  page?: number
  page_size?: number
}

/**
 * PATCH /:id 入参（指针字段 partial update，对齐 handler.updateScheduleJobPayload）。
 * undefined = 不改；提供值 = 改成该值。
 */
export interface UpdateJobPayload {
  name?: string
  cron_spec?: string
  payload?: string
  status?: ScheduleJobStatus
  remark?: string
}

// ============================================================
// 5 个 endpoint（对齐 internal/handler/schedule.go）
// ============================================================

export function listJobs(
  params?: ListJobsParams
): Promise<ApiEnvelope<{ items: ScheduleJob[]; total: number; page: number; page_size: number }>> {
  return http.get('/schedule/jobs', { params }).then((r) => r.data)
}

export function getJob(id: number): Promise<ApiEnvelope<ScheduleJob>> {
  return http.get(`/schedule/jobs/${id}`).then((r) => r.data)
}

export function updateJob(id: number, payload: UpdateJobPayload): Promise<ApiEnvelope<ScheduleJob>> {
  return http.patch(`/schedule/jobs/${id}`, payload).then((r) => r.data)
}

/** 手动触发；data 是本次执行写入的 ScheduleLog（失败也已落日志，result=failed）。 */
export function triggerJob(id: number): Promise<ApiEnvelope<ScheduleLog>> {
  return http.post(`/schedule/jobs/${id}/trigger`, {}).then((r) => r.data)
}

export function listLogs(
  id: number,
  params?: ListLogsParams
): Promise<ApiEnvelope<{ items: ScheduleLog[]; total: number; page: number; page_size: number }>> {
  return http.get(`/schedule/jobs/${id}/logs`, { params }).then((r) => r.data)
}
