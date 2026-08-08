import axios, { AxiosError, type AxiosInstance, type InternalAxiosRequestConfig } from 'axios'
import { ElMessage } from 'element-plus'
import { useAuthStore } from '@/stores/auth'
import router from '@/router'

// 后端信封（D-14）：
//   成功 { code: 0, message: 'ok', data: {...} }
//   失败 { code: <number>, message: '...', data?: {...} } 或 { code: 'STRING', ... }
export interface ApiEnvelope<T = unknown> {
  code: number | string
  message: string
  data: T
}

export interface PageData<T> {
  items: T[]
  total: number
  page: number
  page_size: number
}

const http: AxiosInstance = axios.create({
  baseURL: '/api/v1',
  timeout: 10000
})

// request 注入 Bearer
http.interceptors.request.use((config: InternalAxiosRequestConfig) => {
  const auth = useAuthStore()
  if (auth.token) {
    config.headers.Authorization = `Bearer ${auth.token}`
  }
  return config
})

// response：401 清态跳登录；非 0 code 弹 ElMessage
http.interceptors.response.use(
  (resp) => {
    const env = resp.data as ApiEnvelope
    if (env && (env.code === 0 || env.code === '0')) {
      return resp
    }
    // HTTP 200 但信封 code 非 0
    if (env && env.message) {
      ElMessage.error(env.message)
    }
    return Promise.reject(new Error(env?.message || 'business error'))
  },
  (err: AxiosError<ApiEnvelope>) => {
    const status = err.response?.status
    const env = err.response?.data
    if (status === 401) {
      const auth = useAuthStore()
      auth.logout()
      const returnUrl = router.currentRoute.value.fullPath
      router.push({ path: '/login', query: { returnUrl } })
      ElMessage.error(env?.message || '未登录或登录已过期')
    } else if (status === 403) {
      ElMessage.error(env?.message || '无权限')
    } else if (status && status >= 500) {
      ElMessage.error('服务器错误')
    } else if (env?.message) {
      ElMessage.error(env.message)
    }
    return Promise.reject(err)
  }
)

export default http