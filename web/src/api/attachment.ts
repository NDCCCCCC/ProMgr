// Attachment API 客户端封装（04-03 Task 2b，ATT-01/02/03/04/05/06/07）。
//
// 对齐后端 attachmentDTO + confirmAttachmentsRequest。上传用 multipart + axios onUploadProgress。
import http, { type ApiEnvelope } from './http'
import axios, { type AxiosProgressEvent } from 'axios'

export interface Attachment {
  id: number
  biz_type: string
  biz_id: number
  state: 'temp' | 'confirmed'
  file_name: string
  stored_path: string
  inline_url: string
  content_type: string
  size_bytes: number
  temp_until?: string
  created_at: string
}

// uploadFile 上传单文件（multipart）。onProgress 回调驱动进度条（D-17 串行队列用）。
export function uploadFile(
  file: File,
  onProgress?: (e: AxiosProgressEvent) => void
): Promise<ApiEnvelope<Attachment>> {
  const form = new FormData()
  form.append('file', file)
  // http.ts 已设 baseURL=/api/v1，复用其 axios 实例 + Bearer 拦截器。
  return http
    .post<ApiEnvelope<Attachment>>('/attachments', form, {
      headers: { 'Content-Type': 'multipart/form-data' },
      onUploadProgress: onProgress,
      timeout: 60000, // 上传大文件放宽超时
    })
    .then((r) => r.data)
}

export function confirmBatch(payload: {
  attachment_ids: number[]
  biz_type: string
  biz_id: number
}): Promise<ApiEnvelope<null>> {
  return http.post<ApiEnvelope<null>>('/attachments/confirm', payload).then((r) => r.data)
}

export function deleteAttachment(id: number): Promise<ApiEnvelope<null>> {
  return http.delete<ApiEnvelope<null>>(`/attachments/${id}`).then((r) => r.data)
}

export function getAttachment(id: number): Promise<ApiEnvelope<Attachment>> {
  return http.get<ApiEnvelope<Attachment>>(`/attachments/${id}`).then((r) => r.data)
}

export function listBizAttachments(bizType: string, bizId: number): Promise<ApiEnvelope<{ items: Attachment[]; total: number }>> {
  // 后端用具体路由 /materials/:id/attachments（biz_type 硬编码 material）
  if (bizType === 'material') {
    return http.get(`/materials/${bizId}/attachments`).then((r) => r.data)
  }
  // 其它 biz_type 预留（MVP 仅 material）
  return Promise.resolve({ code: 0, message: 'ok', data: { items: [], total: 0 } })
}

export function runGC(): Promise<ApiEnvelope<{ deleted: number; freed_bytes: number }>> {
  return http.post<ApiEnvelope<{ deleted: number; freed_bytes: number }>>('/attachments/gc').then((r) => r.data)
}

// fetchBlob 取附件二进制（用于预览：image/PDF/xlsx 需 raw bytes 或带 token 的 URL）。
// /uploads/* 已挂 JWT 守卫，直接 <img :src> 会被 401 拦；故预览统一用 axios 拉 blob + createObjectURL。
export async function fetchBlob(url: string): Promise<{ blob: Blob; url: string }> {
  const resp = await axios.get(url, { responseType: 'blob', baseURL: undefined })
  const blobUrl = URL.createObjectURL(resp.data)
  return { blob: resp.data, url: blobUrl }
}
