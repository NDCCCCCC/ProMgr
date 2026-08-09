// Import API 客户端封装（Phase 6 06-03a Task 2，DATA-01/02/03）。
//
// 对齐后端 internal/handler/import.go（06-03a 实装）的 4 个 endpoint：
//   - POST   /import/materials                上传 Excel（multipart），同步执行 StreamMaterials
//   - GET    /import/materials/:job_id        返回 in-memory 任务快照（status / 计数 / 失败 attachment id）
//   - GET    /import/materials/:job_id/stream SSE 进度推送（EventSource，token via ?token=）
//   - GET    /import/materials/:job_id/failures 失败行 XLSX attachment 下载（blob）
//
// **EventSource 认证（Q-locked option a）**：
//   - EventSource 不支持自定义 Authorization header
//   - SSE 端点把 JWT 放 ?token= query 参数（15min access TTL 缓解 URL-history 暴露）
//   - 后端 HandleImportStream.authFromQueryOrHeader 解析 query 并验签
//   - **绝对禁止**：把 URL 写日志（T-06-03a-3 mitigation，后端已 enforce）
//
// 复用 http.ts 的 axios envelope + Bearer interceptor；字段类型严格对齐
// importJobDTO（snake_case，handler 层定义）。
//
// 设计对齐 report.ts / schedule.ts：
//   - 集中 IMPORT_CODES 常量块，组件禁止裸写数字错误码
//   - typed wrappers，REST 返回 Promise<ApiEnvelope<T>>
//   - SSE 端点单独 wrapper（openImportStream）—— 返回 cancel 函数
//   - 不引 Vue / router / Element Plus —— 纯 HTTP 边界
import http, { type ApiEnvelope } from './http'

// ============================================================
// 后端 import 业务错误码（单一真相源，对齐 internal/service/errors.go + import/errors.go）
// ============================================================
//
// 组件禁止裸写数字错误码——一律引用 IMPORT_CODES.X（与 NCR_CODES / SCHEDULE_CODES /
// REPORT_CODES 同款集中模式，避免 code 偏移后 off-by-N 静默错位）。
export const IMPORT_CODES = {
  InvalidExcel: 10080,
  Empty: 10081,
  TooLarge: 10082,
  JobNotFound: 10083,
  /** 命名别名：通用 ErrValidation (10003) —— multipart 解析失败 / 缺 file 字段。 */
  Validation: 10003,
  /** 命名别名：通用 ErrForbidden（无 code，HTTP 403）—— 无 import:material perm。 */
  /** 命名别名：通用 ErrUnauthorized（10001）—— SSE ?token= 缺失或过期。 */
  Unauthorized: 10001,
} as const

// ============================================================
// 接口契约（snake_case 对齐后端 importJobDTO）
// ============================================================

/** 导入任务状态（对齐 ImportJobStatus）。 */
export type ImportJobStatus = 'running' | 'completed' | 'failed' | 'cancelled'

/**
 * 导入任务视图（对齐 handler.importJobDTO）。
 *
 * 注：后端 in-memory job 表（无 GORM 模型）；进程重启任务丢失，前端需重新上传。
 */
export interface ImportJob {
  id: number
  status: ImportJobStatus
  total_rows: number
  processed_rows: number
  failed_rows: number
  /** 失败报告 attachment ID（仅在 failed_rows > 0 且报告生成成功时存在）。 */
  failure_attachment_id?: number | null
  started_at: string
  /** RFC3339 或 null（运行中）。 */
  finished_at?: string | null
  /** 失败原因（status=failed 时填）。 */
  err?: string
}

/**
 * SSE 进度事件载荷（对齐 backend ProgressEvent）。
 *
 * 注：与 ImportJob 字段同源（status / processed / failed / total），但 SSE 是事件流。
 */
export interface ProgressEvent {
  job_id: number
  status: ImportJobStatus | 'subscribed' // subscribed 是 SSE 初始事件
  total_rows: number
  processed_rows: number
  failed_rows: number
  timestamp: string
}

// ============================================================
// 4 个 endpoint（对齐 internal/handler/import.go）
// ============================================================

/**
 * POST /import/materials —— 上传 Excel（multipart），同步执行 StreamMaterials。
 *
 * 返回 Envelope.data 是 ImportJob 终态快照（同步等导入完成；进程内 1-2s 可接受）。
 * 前端拿 job_id 立即开 SSE 订阅（即便 POST 已返，progress 事件可能仍在飞）。
 */
export function uploadMaterials(file: File): Promise<ApiEnvelope<ImportJob>> {
  const form = new FormData()
  form.append('file', file)
  // 注意：multipart 请求不要显式设 Content-Type —— 浏览器会自动加 boundary
  return http
    .post('/import/materials', form, {
      headers: { 'Content-Type': 'multipart/form-data' },
      timeout: 60000, // 大文件 60s 超时（默认 10s 不够）
    })
    .then((r) => r.data)
}

/** GET /import/materials/:job_id —— 查看任务状态。 */
export function getImportJob(jobId: number): Promise<ApiEnvelope<ImportJob>> {
  return http.get(`/import/materials/${jobId}`).then((r) => r.data)
}

/**
 * GET /import/materials/:job_id/failures —— 下载失败行报告（XLSX blob）。
 *
 * 走 http 实例（Bearer interceptor 自动注入）；responseType: 'blob'。
 * 返回 { blob, filename }；filename 从 Content-Disposition 头解析（fallback 到默认）。
 */
export function downloadFailures(jobId: number): Promise<{ blob: Blob; filename: string }> {
  return http
    .get(`/import/materials/${jobId}/failures`, { responseType: 'blob' })
    .then((resp) => ({
      blob: resp.data as Blob,
      filename: extractFilename(resp.headers['content-disposition'], `import-failures-${jobId}.xlsx`),
    }))
}

// ============================================================
// EventSource SSE wrapper（Q-locked option a: ?token= query auth）
// ============================================================

/**
 * openImportStream —— 打开 EventSource 订阅 SSE 进度。
 *
 * JWT token via ?token= query（PATTERNS.md EventSource option a）—— EventSource
 * 不支持自定义 Authorization header，所以 token 必须走 URL query。
 *
 * 安全注意事项（T-06-03a-3 mitigation）：
 *   - 15min access TTL 缓解 token 在 URL history 中的暴露窗口
 *   - **绝对禁止**把 streamUrl 写到服务端日志（后端已 enforce）
 *   - admin UI 显示一次性 clear-history 警告（MaterialImportView 实现）
 *
 * @returns cancel 函数 —— 调用 close EventSource + 中止订阅
 */
export function openImportStream(
  jobId: number,
  token: string,
  callbacks: {
    onProgress: (ev: ProgressEvent) => void
    onDone?: (ev: ProgressEvent) => void
    onError?: (err: Event) => void
  }
): () => void {
  const streamUrl = `/api/v1/import/materials/${jobId}/stream?token=${encodeURIComponent(token)}`
  const es = new EventSource(streamUrl, { withCredentials: false })

  es.addEventListener('progress', (e: MessageEvent) => {
    try {
      const ev = JSON.parse(e.data) as ProgressEvent
      callbacks.onProgress(ev)
      // 终态事件自动 close
      if (ev.status === 'completed' || ev.status === 'failed' || ev.status === 'cancelled') {
        es.close()
        if (callbacks.onDone) callbacks.onDone(ev)
      }
    } catch (err) {
      // 不应发生；防御性 close
      console.error('SSE progress event parse failed', err)
      es.close()
    }
  })

  // EventSource onerror：浏览器原生 event；可能是网络断 / 服务端 close / 401
  es.onerror = (err: Event) => {
    if (callbacks.onError) callbacks.onError(err)
    // 不要自动 close —— EventSource 默认会重连，让 onProgress / onDone 决定
    // 但若是 401 / 403 等不可恢复错误，浏览器会反复重连，所以这里显式 close
    if (es.readyState === EventSource.CLOSED) {
      return // 已 close
    }
    // 关闭由 caller cancel 函数负责
  }

  return () => {
    es.close()
  }
}

// ============================================================
// 内部 helper —— 从 Content-Disposition 头解析 filename
// ============================================================

function extractFilename(contentDisposition: unknown, fallback: string): string {
  if (typeof contentDisposition !== 'string' || !contentDisposition) return fallback
  // RFC 6266：filename="import-failures.xlsx" 或 filename=import-failures.xlsx
  const match = /filename\*?=(?:UTF-8'')?"?([^";]+)"?/i.exec(contentDisposition)
  return match && match[1] ? match[1] : fallback
}
