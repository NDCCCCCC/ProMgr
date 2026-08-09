// ScheduleJob Pinia store（Phase 6 06-01b Task 3，SCHED-01..04）。
//
// 设计抉择 —— 不用 snapshot/begin/commit/rollback（与 board/ncr store 不同）：
//   - admin 操作触发/toggle 是「一次性写」，写完直接从服务端 reload 整张表
//   - schedule_jobs 是 admin 只读视图的真相表（next_run_at / last_run_at / fail_count
//     都由后端 cron dispatcher 周期更新），前端局部 patch 容易与后端真值分歧
//   - W1 异常（plan acceptance criteria 明示）：admin clicks trigger/toggle → auto-refresh
//     from server；data is read-only view-of-truth
//
// 消费 api/schedule.ts；不引 axios / Element Plus / vue-router。
import { defineStore } from 'pinia'
import { ref } from 'vue'
import * as scheduleApi from '@/api/schedule'
import type { ScheduleJob, ScheduleLog, ScheduleJobStatus } from '@/api/schedule'

export const useScheduleJobStore = defineStore('scheduleJob', () => {
  // —— state ——
  const jobs = ref<ScheduleJob[]>([])
  const logs = ref<ScheduleLog[]>([])
  const loading = ref(false)
  const logsLoading = ref(false)

  // —— actions: 列表 ——
  async function fetchJobs(): Promise<void> {
    loading.value = true
    try {
      const env = await scheduleApi.listJobs({ page: 1, page_size: 100 })
      jobs.value = env.data?.items || []
    } catch (e) {
      // http interceptor 已弹 ElMessage；store 层清空避免脏数据
      jobs.value = []
    } finally {
      loading.value = false
    }
  }

  // —— actions: 启停（PATCH status）——
  /**
   * toggleJob —— 切换任务启停状态。
   * 写完 reload 整张表（避免局部 patch next_run_at 与后端真值分歧）。
   */
  async function toggleJob(jobId: number, nextStatus: ScheduleJobStatus): Promise<void> {
    await scheduleApi.updateJob(jobId, { status: nextStatus })
    await fetchJobs()
  }

  // —— actions: 手动触发 ——
  /**
   * triggerJob —— 手动触发任务执行。
   * 写完 reload 整张表（last_run_at / fail_count 由后端更新）。
   * 返回本次执行的 ScheduleLog 供 UI 立即展示（不等 logs drawer reload）。
   */
  async function triggerJob(jobId: number): Promise<ScheduleLog | null> {
    const env = await scheduleApi.triggerJob(jobId)
    await fetchJobs()
    return env.data ?? null
  }

  // —— actions: 日志 ——
  /**
   * fetchLogs —— 拉取某任务的执行日志（logs drawer 打开时调）。
   * 覆盖 logs ref（drawer 关闭时不主动清空，避免闪烁）。
   */
  async function fetchLogs(jobId: number): Promise<void> {
    logsLoading.value = true
    try {
      const env = await scheduleApi.listLogs(jobId, { page: 1, page_size: 50 })
      logs.value = env.data?.items || []
    } catch (e) {
      logs.value = []
    } finally {
      logsLoading.value = false
    }
  }

  /** clearLogs —— drawer 关闭时调用，释放内存。 */
  function clearLogs(): void {
    logs.value = []
  }

  return {
    // state
    jobs,
    logs,
    loading,
    logsLoading,
    // actions
    fetchJobs,
    toggleJob,
    triggerJob,
    fetchLogs,
    clearLogs,
  }
})
