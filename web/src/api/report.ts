// Report API 客户端封装（Phase 6 06-02b Task 1，RPT-01..05）。
//
// 对齐后端 internal/handler/report.go（06-02a 实装）的 9 个 endpoint：
//   模板 CRUD（5）：
//   - GET    /report-templates             列表（type / include_disabled / page 过滤）
//   - POST   /report-templates             创建（code + name + type + format + content）
//   - GET    /report-templates/:id         单个详情
//   - PUT    /report-templates/:id         更新（指针字段 partial update；06-02a 走 PUT 非 PATCH）
//   - DELETE /report-templates/:id         软删（enabled=false，保留版本链）
//   报告生成 + 预览 + 导出（4）：
//   - POST   /reports/generate             生成实例（template_id + batch_id → ReportInstance）
//   - GET    /reports/:id/preview          返 HTML 字符串（iframe srcdoc 直接消费）
//   - GET    /reports/:id/pdf              返 application/pdf blob
//   - GET    /reports/:id/excel            返 xlsx blob
//
// 复用 http.ts 的 axios envelope + Bearer interceptor；字段类型严格对齐
// reportTemplateDTO / reportInstanceDTO（snake_case，handler 层定义）。
//
// 设计对齐 ncr.ts / schedule.ts：
//   - 集中 REPORT_CODES 常量块，组件禁止裸写数字错误码
//   - typed wrappers，REST 返回 Promise<ApiEnvelope<T>>
//   - 不引 Vue / router / Element Plus —— 纯 HTTP 边界
//
// 二进制下载（PDF/Excel）：用同一个 http 实例（Bearer interceptor 自动注入），
// responseType: 'blob'，与 Phase 4 fetchBlob 模式同款；但 fetchBlob 走的是 bare
// axios（/uploads 路径 token 不可加 header），report 路径是标准 /api/v1/* 走
// 完整 Bearer interceptor。
import http, { type ApiEnvelope } from './http'

// ============================================================
// 后端 report 业务错误码（单一真相源，对齐 internal/service/errors.go + report/errors.go）
// ============================================================
//
// 组件禁止裸写数字错误码——一律引用 REPORT_CODES.X（与 NCR_CODES / SCHEDULE_CODES
// 同款集中模式，避免 code 偏移后 off-by-N 静默错位）。10021-10029 由 06-02a 落地。
export const REPORT_CODES = {
  TemplateNotFound: 10021,
  TemplateHashMismatch: 10022,
  TemplateContentInvalid: 10023,
  TemplateTooLarge: 10024,
  InstanceNotFound: 10025,
  InstanceFileMissing: 10026,
  RenderFailed: 10027,
  PdfFontMissing: 10028,
  UnsupportedFormat: 10029,
  /** 命名别名：模板 code 重复 / version chain 异常映射到通用 ErrConflict (10005)。 */
  Conflict: 10005,
  /** 命名别名：模板内容/请求体非法映射到通用 ErrValidation (10003)。 */
  Validation: 10003,
} as const

// ============================================================
// 接口契约（snake_case 对齐后端 reportTemplateDTO / reportInstanceDTO）
// ============================================================

/** 模板类型（对齐 model.ReportType）。 */
export type ReportType = 'test' | 'ncr' | 'gate'

/** 导出格式（对齐 model.ReportFormat）。 */
export type ReportFormat = 'pdf' | 'xlsx' | 'html'

/**
 * 报告模板视图（对齐 handler.reportTemplateDTO）。
 *
 * 注：后端 SHA-256 版本链（D-08）保证改 content → 旧 enabled=false + 新建
 * Version=old+1 ParentID=&old.ID；前端只读，不直接修改 version/parent_id/hash。
 */
export interface ReportTemplate {
  id: number
  code: string
  name: string
  type: ReportType
  format: ReportFormat
  content: string
  enabled: boolean
  version: number
  parent_id?: number | null
  template_hash: string
  created_at: string
  updated_at: string
}

/** 报告实例视图（对齐 handler.reportInstanceDTO）。 */
export interface ReportInstance {
  id: number
  template_id: number
  batch_id?: number | null
  ncr_id?: number | null
  title: string
  format: ReportFormat
  file_path?: string
  generated_by_id?: number | null
  generated_at: string
}

/** 预览响应体（{ html: string } 包在 Envelope 里）。 */
export interface ReportPreviewData {
  html: string
}

// ============================================================
// Payload 类型
// ============================================================

export interface ListTemplatesParams {
  type?: ReportType
  include_disabled?: boolean
  page?: number
  page_size?: number
}

export interface CreateTemplatePayload {
  code: string
  name: string
  type?: ReportType
  format?: ReportFormat
  content: string
}

/**
 * PUT /:id 入参（指针字段 partial update，对齐 handler.updateReportTemplatePayload）。
 * undefined = 不改；提供值 = 改成该值。
 */
export interface UpdateTemplatePayload {
  name?: string
  type?: ReportType
  format?: ReportFormat
  content?: string
}

export interface GenerateReportPayload {
  template_id?: number
  batch_id: number
  ncr_id?: number
  format?: ReportFormat
}

// ============================================================
// 模板 CRUD（5 endpoints）
// ============================================================

export function listTemplates(
  params?: ListTemplatesParams
): Promise<ApiEnvelope<{ items: ReportTemplate[]; total: number; page: number; page_size: number }>> {
  return http.get('/report-templates', { params }).then((r) => r.data)
}

export function getTemplate(id: number): Promise<ApiEnvelope<ReportTemplate>> {
  return http.get(`/report-templates/${id}`).then((r) => r.data)
}

export function createTemplate(payload: CreateTemplatePayload): Promise<ApiEnvelope<ReportTemplate>> {
  return http.post('/report-templates', payload).then((r) => r.data)
}

export function updateTemplate(id: number, payload: UpdateTemplatePayload): Promise<ApiEnvelope<ReportTemplate>> {
  return http.put(`/report-templates/${id}`, payload).then((r) => r.data)
}

export function deleteTemplate(id: number): Promise<ApiEnvelope<null>> {
  return http.delete(`/report-templates/${id}`).then((r) => r.data)
}

// ============================================================
// 报告生成 + 预览 + 导出（4 endpoints）
// ============================================================

/** POST /reports/generate —— 生成实例（不预渲染二进制；bytes 按需在 export 拉）。 */
export function generateReport(payload: GenerateReportPayload): Promise<ApiEnvelope<ReportInstance>> {
  return http.post('/reports/generate', payload).then((r) => r.data)
}

/** GET /reports/:id/preview —— 返 HTML 字符串包在 Envelope.data.html 里（iframe srcdoc 消费）。 */
export function getPreview(id: number): Promise<ApiEnvelope<ReportPreviewData>> {
  return http.get(`/reports/${id}/preview`).then((r) => r.data)
}

/**
 * GET /reports/:id/pdf —— 返 application/pdf blob。
 * 走 http 实例（Bearer interceptor 自动注入）；Content-Disposition: attachment 头里的
 * filename 透传给浏览器 download。
 */
export function exportPdf(id: number): Promise<{ blob: Blob; filename: string }> {
  return http
    .get(`/reports/${id}/pdf`, { responseType: 'blob' })
    .then((resp) => ({ blob: resp.data as Blob, filename: extractFilename(resp.headers['content-disposition'], `report-${id}.pdf`) }))
}

/** GET /reports/:id/excel —— 返 xlsx blob。 */
export function exportExcel(id: number): Promise<{ blob: Blob; filename: string }> {
  return http
    .get(`/reports/${id}/excel`, { responseType: 'blob' })
    .then((resp) => ({ blob: resp.data as Blob, filename: extractFilename(resp.headers['content-disposition'], `report-${id}.xlsx`) }))
}

// ============================================================
// 内部 helper —— 从 Content-Disposition 头解析 filename（兼容 filename="..." 与 filename=...）
// ============================================================

function extractFilename(contentDisposition: unknown, fallback: string): string {
  if (typeof contentDisposition !== 'string' || !contentDisposition) return fallback
  // RFC 6266：filename="report-1.pdf" 或 filename=report-1.pdf
  const match = /filename\*?=(?:UTF-8'')?"?([^";]+)"?/i.exec(contentDisposition)
  return match && match[1] ? match[1] : fallback
}
