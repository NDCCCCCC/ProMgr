// ColumnScheme API 客户端封装（04-03 Task 2a）。
//
// 对齐后端 columnSchemeDTO + saveColumnSchemeRequest。path-level 仅 JWT，
// ownership（scheme.UserID == actor.UserID）由 service 校，admin 不豁免。
import http, { type ApiEnvelope } from './http'

export interface ColumnScheme {
  id: number
  user_id: number
  scope: string
  name: string
  // columns_json 是 JSON 字符串：有序列 key 数组（'[]' 表示全列可见，Default 兜底）
  columns_json: string
  is_default: boolean
  created_at: string
  updated_at: string
}

export interface SaveSchemePayload {
  scope?: string
  name: string
  columns_json: string
  is_default?: boolean
}

export function listSchemes(scope = 'material'): Promise<ApiEnvelope<ColumnScheme[]>> {
  return http.get<ApiEnvelope<ColumnScheme[]>>('/users/me/column-schemes', { params: { scope } }).then((r) => r.data)
}

export function saveScheme(payload: SaveSchemePayload): Promise<ApiEnvelope<ColumnScheme>> {
  return http
    .post<ApiEnvelope<ColumnScheme>>('/users/me/column-schemes', { scope: 'material', ...payload }).then((r) => r.data)
}

export function deleteScheme(id: number): Promise<ApiEnvelope<null>> {
  return http.delete<ApiEnvelope<null>>(`/users/me/column-schemes/${id}`).then((r) => r.data)
}
