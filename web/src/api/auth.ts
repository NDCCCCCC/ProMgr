import http, { type ApiEnvelope } from './http'

export interface LoginResp {
  token: string
  expires_in: number
  user_id: number
  role: string
}

export interface MeResp {
  user_id: number
  username: string
  display_name: string
  role: string
  perms: string[]
}

export function login(username: string, password: string): Promise<ApiEnvelope<LoginResp>> {
  return http.post<ApiEnvelope<LoginResp>>('/auth/login', { username, password }).then((r) => r.data)
}

export function me(): Promise<ApiEnvelope<MeResp>> {
  return http.get<ApiEnvelope<MeResp>>('/me').then((r) => r.data)
}