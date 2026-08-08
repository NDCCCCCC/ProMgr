import http, { type ApiEnvelope, type PageData } from './http'

export interface Batch {
  id: number
  code: string
  name: string
  product_id: number
  product_code?: string
  stage: string
  status: string
  planned_start?: string
  planned_end?: string
  owner_id?: number
  plan_qty: number
  remark?: string
  created_at: string
  updated_at: string
}

export interface BatchDetailCounts {
  tasks: number
  records: number
  ncrs: number
}

export interface BatchDetailData {
  batch: Batch
  counts: BatchDetailCounts
}

export interface CreateBatchPayload {
  product_id: number
  code?: string
  name: string
  stage: string
  status?: string
  planned_start?: string
  planned_end?: string
  owner_id?: number
  plan_qty?: number
  remark?: string
}

export interface ListBatchesParams {
  product_id?: number
  stage?: string
  status?: string
  page?: number
  page_size?: number
}

export function listBatches(params?: ListBatchesParams): Promise<ApiEnvelope<PageData<Batch>>> {
  return http.get<ApiEnvelope<PageData<Batch>>>('/batches', { params }).then((r) => r.data)
}

export function getBatchDetail(id: number): Promise<ApiEnvelope<BatchDetailData>> {
  return http.get<ApiEnvelope<BatchDetailData>>(`/batches/${id}/detail`).then((r) => r.data)
}

export function createBatch(payload: CreateBatchPayload): Promise<ApiEnvelope<Batch>> {
  return http.post<ApiEnvelope<Batch>>('/batches', payload).then((r) => r.data)
}