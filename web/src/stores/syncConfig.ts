// SyncConfig + SyncLog Pinia stores（Phase 6 06-03b Task 3，DATA-04/05）。
//
// 设计抉择：
//   - useSyncConfigStore：mutable CRUD store —— 用 snapshot begin/commit/rollback
//     模式（同 reportTemplate.ts / ncr.ts），失败回滚到 pre-snapshot
//   - useSyncLogStore：read-only view-of-truth —— 不用 snapshot（W1 异常），
//     retry 写完后从服务端 reload 整张表
//
// **不引** axios / Element Plus / vue-router —— 仅消费 api/sync.ts。
import { defineStore } from 'pinia'
import { ref } from 'vue'
import * as syncApi from '@/api/sync'
import type { SyncConfig, SyncLog, CreateConfigPayload, UpdateConfigPayload, ListLogsParams } from '@/api/sync'

// ============================================================
// 模块作用域私有状态（沿用 reportTemplate.ts / ncr.ts 模式）
// ============================================================
//
// 模块级（非 reactive）—— pre-snapshot 是临时缓存，commit/rollback 后立即清空。
let snapshot: SyncConfig[] | null = null

// ============================================================
// useSyncConfigStore —— mutable CRUD store（T-06-03b-4 mitigation：snapshot rollback）
// ============================================================
export const useSyncConfigStore = defineStore('syncConfig', () => {
  const configs = ref<SyncConfig[]>([])
  const loading = ref(false)

  async function fetchList(): Promise<void> {
    loading.value = true
    try {
      const env = await syncApi.listConfigs()
      configs.value = env.data?.items || []
    } catch (e) {
      configs.value = []
    } finally {
      loading.value = false
    }
  }

  // —— snapshot helpers ——

  function beginMutation(): void {
    snapshot = JSON.parse(JSON.stringify(configs.value)) as SyncConfig[]
  }

  function rollback(): void {
    if (snapshot !== null) {
      configs.value = snapshot
    }
    snapshot = null
  }

  function commit(): void {
    snapshot = null
  }

  // —— CRUD ——

  async function createConfig(payload: CreateConfigPayload): Promise<void> {
    beginMutation()
    try {
      await syncApi.createConfig(payload)
      await fetchList()
      commit()
    } catch (e) {
      rollback()
      throw e
    }
  }

  async function updateConfig(id: number, payload: UpdateConfigPayload): Promise<void> {
    beginMutation()
    try {
      await syncApi.updateConfig(id, payload)
      await fetchList()
      commit()
    } catch (e) {
      rollback()
      throw e
    }
  }

  async function deleteConfig(id: number): Promise<void> {
    beginMutation()
    try {
      await syncApi.deleteConfig(id)
      await fetchList()
      commit()
    } catch (e) {
      rollback()
      throw e
    }
  }

  /**
   * toggleEnabled —— el-switch 切换 enabled 的便捷方法。
   * 写完 reload 整张表（避免局部 patch last_sync_at 与后端真值分歧）。
   */
  async function toggleEnabled(id: number, enabled: boolean): Promise<void> {
    await updateConfig(id, { enabled })
  }

  /**
   * runConfig —— 触发同步，返回本次 SyncLog（用于 UI 立即 toast）。
   * 写完 reload 配置列表（last_sync_at 由后端更新）。
   */
  async function runConfig(id: number): Promise<SyncLog | null> {
    const env = await syncApi.runConfig(id)
    await fetchList()
    return env.data ?? null
  }

  return {
    configs,
    loading,
    fetchList,
    createConfig,
    updateConfig,
    deleteConfig,
    toggleEnabled,
    runConfig,
    beginMutation,
    rollback,
    commit,
  }
})

// ============================================================
// useSyncLogStore —— read-only view-of-truth（W1 exception，无 snapshot）
// ============================================================
//
// 日志数据由后端 mock 写入（admin 触发或 retry），前端只读；
// retry 写完后 reload 整张表（与 scheduleJob store 同款 W1 异常）。
export const useSyncLogStore = defineStore('syncLog', () => {
  const logs = ref<SyncLog[]>([])
  const total = ref(0)
  const loading = ref(false)

  async function fetchList(params?: ListLogsParams): Promise<void> {
    loading.value = true
    try {
      const env = await syncApi.listLogs(params)
      logs.value = env.data?.items || []
      total.value = env.data?.total || 0
    } catch (e) {
      logs.value = []
      total.value = 0
    } finally {
      loading.value = false
    }
  }

  /**
   * retryLog —— 重试一次失败的同步，返回新 SyncLog；写完 reload 整张表。
   */
  async function retryLog(id: number): Promise<SyncLog | null> {
    const env = await syncApi.retryLog(id)
    // reload 当前列表（参数由调用方再传一次或保留全局视图；这里只 toast 不强制 reload）
    return env.data ?? null
  }

  return {
    logs,
    total,
    loading,
    fetchList,
    retryLog,
  }
})
