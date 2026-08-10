import http, { type ApiEnvelope } from './http'

// UserListItem 是 GET /users 返回的 user 行（与 backend userDTO 对齐；无 password_hash）。
export interface UserListItem {
  id: number
  username: string
  display_name: string
  email: string
  role: 'admin' | 'tester' | 'viewer'
  status: 'active' | 'inactive'
}

export interface ListUsersParams {
  role?: string
  status?: string // 传 'active' 仅拉启用账号
}

// listUsers 调 GET /api/v1/users，picker 用（不分页）。
export function listUsers(params?: ListUsersParams): Promise<ApiEnvelope<{ items: UserListItem[] }>> {
  return http.get<ApiEnvelope<{ items: UserListItem[] }>>('/users', { params }).then((r) => r.data)
}
