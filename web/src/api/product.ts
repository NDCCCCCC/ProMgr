import http, { type ApiEnvelope, type PageData } from './http'

export interface Product {
  id: number
  code: string
  name: string
  category?: string
  status: 'active' | 'inactive'
  created_at: string
}

// 01-03 起实现；此处仅占位以便 router/store 引用不报错。
export function listProducts(_params?: { page?: number; page_size?: number }): Promise<ApiEnvelope<PageData<Product>>> {
  return http.get<ApiEnvelope<PageData<Product>>>('/products').then((r) => r.data)
}