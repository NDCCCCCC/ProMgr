// Material API 客户端封装（04-03 Task 2a）。
//
// 与后端 internal/handler/material.go 的 11 个 endpoint 一一对应；字段类型严格对齐
// materialDTO（snake_case）。复用 http.ts 的 axios envelope + Bearer interceptor。
import http, { type ApiEnvelope, type PageData } from './http'

export type Lifecycle = 'mass_production' | 'nrnd' | 'ltb' | 'eol'

// Material 对应后端 materialDTO（04-01 handler/material.go）。
export interface Material {
  id: number
  code: string
  name: string
  category: string
  spec: string
  unit: string
  manufacturer: string
  lifecycle: Lifecycle
  ltb_deadline?: string
  eol_date?: string
  rohs_compliant: boolean
  remark?: string
  created_at: string
  updated_at: string
}

export interface CreateMaterialPayload {
  code: string
  name: string
  category?: string
  spec?: string
  unit?: string
  manufacturer?: string
  lifecycle?: Lifecycle
  rohs_compliant?: boolean
  remark?: string
}

export interface UpdateMaterialPayload {
  name?: string
  category?: string
  spec?: string
  unit?: string
  manufacturer?: string
  lifecycle?: Lifecycle
  rohs_compliant?: boolean
  remark?: string
}

export interface ListMaterialsParams {
  expr?: string
  page?: number
  page_size?: number
}

// —— 物料主表 CRUD（04-01）——
export function listMaterials(params?: ListMaterialsParams): Promise<ApiEnvelope<PageData<Material>>> {
  return http.get<ApiEnvelope<PageData<Material>>>('/materials', { params }).then((r) => r.data)
}

export function getMaterial(id: number): Promise<ApiEnvelope<Material>> {
  return http.get<ApiEnvelope<Material>>(`/materials/${id}`).then((r) => r.data)
}

export function createMaterial(payload: CreateMaterialPayload): Promise<ApiEnvelope<Material>> {
  return http.post<ApiEnvelope<Material>>('/materials', payload).then((r) => r.data)
}

export function updateMaterial(id: number, payload: UpdateMaterialPayload): Promise<ApiEnvelope<Material>> {
  return http.put<ApiEnvelope<Material>>(`/materials/${id}`, payload).then((r) => r.data)
}

export function deleteMaterial(id: number): Promise<ApiEnvelope<null>> {
  return http.delete<ApiEnvelope<null>>(`/materials/${id}`).then((r) => r.data)
}

// —— 物料关系（04-02 后端，04-03 前端消费）——

// SupplierDTO 对应后端 supplierDTO（含关联 Supplier 聚合字段）。
export interface MaterialSupplier {
  id: number
  material_id: number
  supplier_id: number
  supplier_code: string
  supplier_name: string
  is_supplier_avl: boolean
  supplier_pn: string
  lead_time: number
  moq: number
  price?: number
  is_primary: boolean
}

export type AltType = 'full' | 'condition' | 'one_way'

export interface MaterialAlt {
  id: number
  src_id: number
  dst_id: number
  dst_code: string
  dst_name: string
  dst_lifecycle: string
  alt_type: AltType
  condition?: string
  verified: boolean
}

export interface GraphNode {
  id: number
  code: string
  name: string
  lifecycle?: string
  is_avl: boolean
  is_center: boolean
  node_type: string
}

export interface GraphEdge {
  source: number
  target: number
  type: string
  label?: string
}

export interface MaterialGraph {
  nodes: GraphNode[]
  edges: GraphEdge[]
}

export function listSuppliers(materialId: number): Promise<ApiEnvelope<{ items: MaterialSupplier[]; total: number }>> {
  return http.get(`/materials/${materialId}/suppliers`).then((r) => r.data)
}

export function updateSupplier(
  materialId: number,
  supplierId: number,
  payload: Partial<Pick<MaterialSupplier, 'supplier_pn' | 'lead_time' | 'moq' | 'price' | 'is_primary'>>
): Promise<ApiEnvelope<MaterialSupplier>> {
  return http.put(`/materials/${materialId}/suppliers/${supplierId}`, payload).then((r) => r.data)
}

export function listAlts(materialId: number): Promise<ApiEnvelope<{ downstream: MaterialAlt[]; upstream: Material[] }>> {
  return http.get(`/materials/${materialId}/alts`).then((r) => r.data)
}

export function addAlt(
  materialId: number,
  payload: { alt_material_id: number; alt_type: AltType; condition?: string }
): Promise<ApiEnvelope<MaterialAlt>> {
  return http.post(`/materials/${materialId}/alts`, payload).then((r) => r.data)
}

export function deleteAlt(altId: number): Promise<ApiEnvelope<null>> {
  return http.delete(`/alts/${altId}`).then((r) => r.data)
}

export function getMaterialGraph(materialId: number, depth = 2): Promise<ApiEnvelope<MaterialGraph>> {
  return http.get(`/materials/${materialId}/graph`, { params: { depth } }).then((r) => r.data)
}
