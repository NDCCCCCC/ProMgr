import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import * as authApi from '@/api/auth'

const TOKEN_KEY = 'promgr.token'

export const useAuthStore = defineStore('auth', () => {
  // token 持久化到 localStorage（D-18）；me / perms 不持久化（每次启动从服务端拉最新）
  const token = ref<string | null>(localStorage.getItem(TOKEN_KEY))
  const me = ref<authApi.MeResp | null>(null)
  const perms = ref<string[]>([])

  const isAuthed = computed(() => !!token.value)
  const role = computed(() => me.value?.role || '')

  function hasPerm(code: string): boolean {
    return perms.value.includes(code)
  }

  function setToken(t: string) {
    token.value = t
    localStorage.setItem(TOKEN_KEY, t)
  }

  async function login(username: string, password: string) {
    const env = await authApi.login(username, password)
    setToken(env.data.token)
    await fetchMe()
  }

  async function fetchMe() {
    if (!token.value) return
    try {
      const env = await authApi.me()
      me.value = env.data
      perms.value = env.data.perms
    } catch (e) {
      // 401 已被 http interceptor 拦下，这里只需清态。
      logout()
    }
  }

  function logout() {
    token.value = null
    me.value = null
    perms.value = []
    localStorage.removeItem(TOKEN_KEY)
  }

  // 启动时若有 token，先尝试拉一次 /me 刷新 perms
  if (token.value) {
    fetchMe()
  }

  return { token, me, perms, isAuthed, role, hasPerm, login, logout, fetchMe }
})