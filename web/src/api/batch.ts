import http, { type ApiEnvelope, type PageData } from './http'

export interface Batch {
  id: number
  code: string
  product_id: number
  product_code: string
  stage: string
  status: string
  planned_qty: number
  created_at: string
}

// 01-03 起实现；此处占位。
export function listBatches(_params?: { page?: number; page_size?: number }): Promise<ApiEnvelope<PageData<Batch>>> {
  return http.get<ApiEnvelope<PageData<Batch>>>('/batches').then((r) => r.data)
}