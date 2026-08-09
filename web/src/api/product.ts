import http, { type ApiEnvelope, type PageData } from './http'

export interface Product {
  id: number
  code: string
  name: string
  category: string
  description: string
  status: 'active' | 'inactive'
  created_at: string
  updated_at: string
}

export interface CreateProductPayload {
  code: string
  name: string
  category?: string
  description?: string
}

export interface UpdateProductPayload {
  name?: string
  category?: string
  description?: string
}

export interface ListProductsParams {
  status?: string
  category?: string
  page?: number
  page_size?: number
}

export function listProducts(params?: ListProductsParams): Promise<ApiEnvelope<PageData<Product>>> {
  return http.get<ApiEnvelope<PageData<Product>>>('/products', { params }).then((r) => r.data)
}

export function getProduct(id: number): Promise<ApiEnvelope<Product>> {
  return http.get<ApiEnvelope<Product>>(`/products/${id}`).then((r) => r.data)
}

export function createProduct(payload: CreateProductPayload): Promise<ApiEnvelope<Product>> {
  return http.post<ApiEnvelope<Product>>('/products', payload).then((r) => r.data)
}

export function updateProduct(id: number, payload: UpdateProductPayload): Promise<ApiEnvelope<Product>> {
  return http.put<ApiEnvelope<Product>>(`/products/${id}`, payload).then((r) => r.data)
}

export function deactivateProduct(id: number): Promise<ApiEnvelope<Product>> {
  return http.post<ApiEnvelope<Product>>(`/products/${id}/deactivate`).then((r) => r.data)
}

export function activateProduct(id: number): Promise<ApiEnvelope<Product>> {
  return http.post<ApiEnvelope<Product>>(`/products/${id}/activate`).then((r) => r.data)
}