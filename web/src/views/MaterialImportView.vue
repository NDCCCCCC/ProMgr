<script setup lang="ts">
// MaterialImportView —— 物料 Excel 导入 + SSE 实时进度 + 失败下载（Phase 6 06-03a Task 2）。
//
// 流程（DATA-01/02/03 端到端）：
//   1. el-upload :http-request customUpload → store.startUpload(file)
//      → POST /import/materials multipart 同步执行 → ImportJob
//   2. SSE 进度（若任务仍在 running）→ store.progress 实时更新 → ImportProgressBar 渲染
//   3. 完成（completed）+ 有失败行（failed>0）→ ImportFailureDownloader 显示
//   4. 用户下载失败报告 XLSX → store.downloadFailures → blob → 浏览器下载
//
// **EventSource 安全（T-06-03a-3 mitigation UI）**：
//   - SSE 路由把 JWT 放 ?token= query（EventSource 不支持 Authorization header）
//   - token 可能进 browser history；admin UI 显示一次性 clear-history 警告（ElMessageBox.confirm）
//   - 用户确认后才开 SSE 订阅；导入完成后建议清浏览器历史
//
// 复用 _tokens.css ANSI/copper 变量；不引新 token / 新依赖。
import { computed, onBeforeUnmount, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import type { UploadRequestOptions } from 'element-plus'
import { useImportJobStore } from '@/stores/importJob'
import { useAuthStore } from '@/stores/auth'
import ImportProgressBar from '@/components/import/ImportProgressBar.vue'
import ImportFailureDownloader from '@/components/import/ImportFailureDownloader.vue'

const store = useImportJobStore()
const auth = useAuthStore()

const canImport = computed(() => auth.hasPerm('import:material'))

// —— clear-history warning 是否已显示过（一次性，sessionStorage 持久化）——
const HISTORY_WARN_KEY = 'promgr.import.sse_history_warned'
const historyWarned = ref(sessionStorage.getItem(HISTORY_WARN_KEY) === 'true')

// —— 上传处理 ——
async function customUpload(options: UploadRequestOptions): Promise<void> {
  if (!canImport.value) {
    ElMessage.error('无物料导入权限')
    return
  }
  const file = options.file as File
  // 文件类型防御（el-upload accept 已限制，仍做兜底）
  const name = file.name.toLowerCase()
  if (!name.endsWith('.xlsx') && !name.endsWith('.xls')) {
    ElMessage.error('文件必须是 .xlsx / .xls 格式')
    return
  }
  // 文件大小防御（与后端 attachment.Upload MaxUploadBytes 对齐：20 MiB）
  const MAX_SIZE = 20 * 1024 * 1024
  if (file.size > MAX_SIZE) {
    ElMessage.error('文件超过 20 MiB 上限')
    return
  }

  // T-06-03a-3 UI mitigation：第一次开 SSE 前弹一次性 clear-history 警告
  if (!historyWarned.value) {
    try {
      await ElMessageBox.confirm(
        '为兼容 EventSource，进度订阅会把 JWT 放在 URL query 中（?token=...）。' +
        '导入完成后，建议清除浏览器历史记录避免 token 残留（15min 后自动失效）。',
        '安全提示',
        {
          confirmButtonText: '我已知晓，继续',
          cancelButtonText: '取消',
          type: 'warning',
        }
      )
      sessionStorage.setItem(HISTORY_WARN_KEY, 'true')
      historyWarned.value = true
    } catch {
      // 用户取消 —— 不继续上传
      return
    }
  }

  await store.startUpload(file)
  if (store.progress.status === 'completed') {
    const total = store.progress.total
    const ok = store.progress.processed
    const fail = store.progress.failed
    if (fail > 0) {
      ElMessage.warning(`导入完成：${ok}/${total} 行成功，${fail} 行失败（可下载报告查看）`)
    } else {
      ElMessage.success(`导入完成：${ok}/${total} 行全部成功`)
    }
  } else if (store.progress.status === 'failed') {
    ElMessage.error('导入失败：' + (store.streamError || '请查看任务状态'))
  }
}

// —— 离开页面时关闭 SSE，避免 goroutine 泄漏 ——
onBeforeUnmount(() => {
  store.closeStream()
})
</script>

<template>
  <div class="material-import-view">
    <div class="toolbar">
      <h2 class="page-title">物料 Excel 导入</h2>
    </div>

    <!-- 上传区 -->
    <div class="upload-section">
      <el-upload
        :http-request="customUpload"
        :show-file-list="false"
        :disable="!canImport"
        accept=".xlsx,.xls"
        :auto-upload="true"
      >
        <el-button type="primary" :loading="store.uploading" :disabled="!canImport">
          选择 Excel 文件上传
        </el-button>
        <template #tip>
          <div class="upload-tip">
            支持 .xlsx 格式；单次最多 10,000 行；列顺序：编码 / 名称 / 类别 / 规格 / 单位 / 制造商 / 生命周期 / RoHS。
          </div>
        </template>
      </el-upload>
    </div>

    <!-- 进度区（仅当有过上传 attempt 时显示） -->
    <div v-if="store.progress.status !== 'idle'" class="progress-section">
      <div class="section-title">导入进度</div>
      <ImportProgressBar :progress="store.progress" />
    </div>

    <!-- 失败下载区（仅完成且有失败行时显示） -->
    <div
      v-if="store.isCompleted && store.hasFailures"
      class="failure-section"
    >
      <div class="section-title">失败行报告</div>
      <ImportFailureDownloader :job-id="store.currentJob?.id ?? null" />
    </div>

    <!-- 任务错误详情（status=failed 时显示） -->
    <div v-if="store.currentJob?.err" class="error-section">
      <el-alert
        :title="store.currentJob.err"
        type="error"
        :closable="false"
        show-icon
      />
    </div>

    <!-- clear-history reminder（SSE 打开后持续显示，提醒用户清理） -->
    <div v-if="historyWarned && store.isRunning" class="history-reminder">
      <el-alert
        title="SSE 订阅进行中 —— 完成后建议清除浏览器历史记录"
        type="info"
        :closable="false"
        show-icon
      />
    </div>
  </div>
</template>

<style scoped>
.material-import-view {
  display: flex;
  flex-direction: column;
  gap: 16px;
}
.toolbar {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
.page-title {
  margin: 0;
  font-size: 18px;
  font-weight: 600;
  color: var(--ansi-grey-900, #111827);
}
.upload-section {
  padding: 16px;
  border: 1px dashed var(--hairline, #e5e7eb);
  border-radius: var(--border-radius, 2px);
  background: var(--ansi-grey-50, #fafafa);
}
.upload-tip {
  margin-top: 8px;
  font-size: 12px;
  color: var(--ansi-grey-700, #374151);
  line-height: 1.6;
}
.section-title {
  font-size: 14px;
  font-weight: 600;
  color: var(--ansi-grey-900, #111827);
  margin-bottom: 8px;
}
.progress-section,
.failure-section,
.error-section,
.history-reminder {
  padding: 0;
}
</style>
