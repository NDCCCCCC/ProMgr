// ImportJob Pinia store（Phase 6 06-03a Task 2，DATA-01/02/03）。
//
// 设计抉择 —— 不用 snapshot/begin/commit/rollback（与 board/ncr/report store 不同）：
//   - 导入是「一次性写」操作（用户选文件 → 上传 → 等待完成 → 看结果）
//   - SSE 是事件驱动，progress state 由 backend ProgressEvent 推送覆盖本地
//   - W1 异常（plan acceptance criteria 明示）：SSE 是 event-driven，无需 snapshot
//     beginMutation/commit/rollback —— 进度状态是服务端真相的事件回放，前端不主动 mutate
//
// 消费 api/import.ts；不引 axios / Element Plus / vue-router。
import { defineStore } from 'pinia'
import { computed, ref } from 'vue'
import * as importApi from '@/api/import'
import type { ImportJob, ImportJobStatus, ProgressEvent } from '@/api/import'
import { useAuthStore } from '@/stores/auth'

/** Progress 是 SSE 事件累积出的进度状态（前端 reactive 显示用）。 */
export interface ImportProgress {
  status: ImportJobStatus | 'idle' | 'subscribed'
  processed: number
  total: number
  failed: number
}

const IDLE_PROGRESS: ImportProgress = {
  status: 'idle',
  processed: 0,
  total: 0,
  failed: 0,
}

export const useImportJobStore = defineStore('importJob', () => {
  // —— state ——
  const currentJob = ref<ImportJob | null>(null)
  const progress = ref<ImportProgress>({ ...IDLE_PROGRESS })
  const uploading = ref(false)
  const streamError = ref<string | null>(null)

  // 模块作用域私有：cancel 函数（openImportStream 返回的 closer）
  let cancelStream: (() => void) | null = null

  // —— getters ——
  const isRunning = computed(() => progress.value.status === 'running' || progress.value.status === 'subscribed')
  const isCompleted = computed(() => progress.value.status === 'completed')
  const percentage = computed(() => {
    if (progress.value.total <= 0) return 0
    return Math.min(100, Math.round((progress.value.processed / progress.value.total) * 100))
  })
  const hasFailures = computed(() => progress.value.failed > 0)

  // —— actions ——

  /**
   * startUpload —— 用户选文件后调用。
   *
   * 流程：
   *   1. POST /import/materials（multipart）→ ImportJob（同步等导入完成）
   *   2. 拿 job_id + auth token，开 EventSource 订阅
   *   3. onProgress: 更新 progress state（事件驱动，无 snapshot）
   *   4. onDone: progress.status 改 completed
   *   5. onError: progress.status 改 failed
   *
   * 注：本 plan 后端是同步执行（POST 阻塞直到导入完成）。这意味着 SSE 流可能错过
   * 大部分 progress 事件（POST 已完成 → 立即开 SSE → 服务端只剩最终 done event 推）。
   * 这是 MVP 简化；GREEN 后端若改为异步 goroutine，SSE 会捕获全程。
   */
  async function startUpload(file: File): Promise<void> {
    uploading.value = true
    streamError.value = null
    progress.value = { ...IDLE_PROGRESS, status: 'running' }
    try {
      const env = await importApi.uploadMaterials(file)
      currentJob.value = env.data
      progress.value = {
        status: env.data.status,
        processed: env.data.processed_rows,
        total: env.data.total_rows,
        failed: env.data.failed_rows,
      }
      // 如果任务还在运行（后端若改为异步会走到这里），开 SSE
      if (env.data.status === 'running') {
        openStream(env.data.id)
      }
    } catch (e: unknown) {
      // http interceptor 已弹错误；store 层重置 progress
      progress.value = { ...IDLE_PROGRESS, status: 'failed' }
      streamError.value = e instanceof Error ? e.message : String(e)
    } finally {
      uploading.value = false
    }
  }

  /**
   * openStream —— 打开 EventSource 订阅某 job 的进度。
   * 用 authStore.token 作 ?token= 参数（Q-locked option a）。
   */
  function openStream(jobId: number): void {
    const auth = useAuthStore()
    if (!auth.token) {
      streamError.value = '未登录'
      return
    }
    // 关闭之前的 stream（避免泄漏）
    closeStream()
    cancelStream = importApi.openImportStream(jobId, auth.token, {
      onProgress: (ev: ProgressEvent) => {
        progress.value = {
          status: ev.status as ImportProgress['status'],
          processed: ev.processed_rows,
          total: ev.total_rows,
          failed: ev.failed_rows,
        }
      },
      onDone: (ev: ProgressEvent) => {
        progress.value = {
          status: ev.status as ImportProgress['status'],
          processed: ev.processed_rows,
          total: ev.total_rows,
          failed: ev.failed_rows,
        }
      },
      onError: (err: Event) => {
        streamError.value = 'SSE 连接中断'
        progress.value = { ...progress.value, status: 'failed' }
        console.error('SSE error', err)
      },
    })
  }

  /** closeStream —— 关闭 EventSource（cancelStream 调用）。 */
  function closeStream(): void {
    if (cancelStream) {
      cancelStream()
      cancelStream = null
    }
  }

  /**
   * downloadFailures —— 触发浏览器下载失败报告 XLSX。
   * 走 importApi.downloadFailures（http 实例 + Bearer interceptor）。
   */
  async function downloadFailures(): Promise<void> {
    if (!currentJob.value) return
    try {
      const { blob, filename } = await importApi.downloadFailures(currentJob.value.id)
      triggerBrowserDownload(blob, filename)
    } catch {
      // http interceptor 已弹错误
    }
  }

  /** reset —— 清空状态供下一次上传用（关闭 SSE + 重置 progress）。 */
  function reset(): void {
    closeStream()
    currentJob.value = null
    progress.value = { ...IDLE_PROGRESS }
    streamError.value = null
  }

  return {
    // state
    currentJob,
    progress,
    uploading,
    streamError,
    // getters
    isRunning,
    isCompleted,
    percentage,
    hasFailures,
    // actions
    startUpload,
    openStream,
    closeStream,
    downloadFailures,
    reset,
  }
})

/** triggerBrowserDownload —— URL.createObjectURL + <a>.click() + revokeObjectURL。 */
function triggerBrowserDownload(blob: Blob, filename: string): void {
  const url = URL.createObjectURL(blob)
  try {
    const a = document.createElement('a')
    a.href = url
    a.download = filename
    a.rel = 'noopener'
    document.body.appendChild(a)
    a.click()
    document.body.removeChild(a)
  } finally {
    setTimeout(() => URL.revokeObjectURL(url), 100)
  }
}
