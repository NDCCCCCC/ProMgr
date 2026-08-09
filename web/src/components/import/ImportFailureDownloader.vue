<script setup lang="ts">
// ImportFailureDownloader —— 失败行报告下载链接（Phase 6 06-03a Task 2，DATA-03）。
//
// 触发 store.downloadFailures() → importApi.downloadFailures(jobId) → blob → 浏览器下载。
// 与 GenericDownloadFallback（04-03 attachment download 模式）同款：
//   - http 实例自动注入 Bearer（/api/v1/* 全部 JWT 守卫，interceptor 必须 trigger）
//   - URL.createObjectURL + <a>.click() + setTimeout revoke
//
// 显示规则：仅当 progress.status==='completed' AND progress.failed > 0 时渲染。
// MaterialImportView 父组件用 v-if 控制可见性。
import { ref } from 'vue'
import { ElMessage } from 'element-plus'
import { useImportJobStore } from '@/stores/importJob'

const props = defineProps<{
  jobId: number | null
}>()

const store = useImportJobStore()
const downloading = ref(false)

async function onDownload(): Promise<void> {
  if (!props.jobId) {
    ElMessage.warning('任务 ID 缺失')
    return
  }
  downloading.value = true
  try {
    await store.downloadFailures()
    ElMessage.success('失败报告已开始下载')
  } catch {
    // http interceptor 已弹错误
  } finally {
    downloading.value = false
  }
}
</script>

<template>
  <div class="import-failure-downloader">
    <el-button
      type="warning"
      size="default"
      :loading="downloading"
      @click="onDownload"
    >
      下载失败行报告（XLSX）
    </el-button>
    <span class="hint">
      报告含每条失败行的行号、列、原始值、失败原因。
    </span>
  </div>
</template>

<style scoped>
.import-failure-downloader {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 12px 0;
}
.hint {
  font-size: 12px;
  color: var(--ansi-grey-700, #374151);
}
</style>
