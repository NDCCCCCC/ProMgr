<script setup lang="ts">
// ReportExportButtons —— PDF/Excel 导出按钮组（Phase 6 06-02b Task 2，RPT-04/05）。
//
// T-06-02b blob 下载链：调 reportInstance store 的 exportPdf / exportExcel，
// 拿到 { blob, filename }，URL.createObjectURL 生成临时 URL，构造 <a> 触发浏览器下载，
// 最后 URL.revokeObjectURL 释放内存（与 Phase 4 GenericDownloadFallback 同款 pattern）。
//
// instanceId 缺失（currentInstance 未生成）时按钮禁用。
// 复用 _tokens.css ANSI/copper 变量；不引新色族。
import { ref } from 'vue'
import { ElMessage } from 'element-plus'
import { REPORT_CODES } from '@/api/report'

const props = defineProps<{
  /** 当前报告实例 ID；为空时按钮禁用。 */
  instanceId: number | null | undefined
  /** 是否禁用（perm 缺失 / 生成中等）。 */
  disabled?: boolean
}>()

// 用 emit 暴露导出回调给父组件（可选）；store 实例由父组件传入更利于测试，
// 但本 MVP 简化：直接通过 defineProps 接两个回调。
const emit = defineEmits<{
  (e: 'export-pdf'): void
  (e: 'export-excel'): void
}>()

const pdfLoading = ref(false)
const excelLoading = ref(false)

async function onPdf(): Promise<void> {
  if (!props.instanceId || props.disabled) return
  pdfLoading.value = true
  try {
    emit('export-pdf')
  } finally {
    pdfLoading.value = false
  }
}

async function onExcel(): Promise<void> {
  if (!props.instanceId || props.disabled) return
  excelLoading.value = true
  try {
    emit('export-excel')
  } finally {
    excelLoading.value = false
  }
}

/**
 * triggerDownload —— 公开方法，供父组件实际执行 blob → 浏览器下载。
 * 父组件在 @export-pdf / @export-excel 监听器里调 reportInstance.exportPdf / .exportExcel，
 * 拿到 { blob, filename } 后调本方法触发下载。
 */
function triggerDownload(blob: Blob, filename: string): void {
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
    // 异步释放（浏览器下载串行启动，立即 revoke 可能截断）；100ms 安全余量
    setTimeout(() => URL.revokeObjectURL(url), 100)
  }
}

/** showExportError —— 把后端业务码映射到中文 toast（非 0 envelope.code 已被 http interceptor 弹过；本方法用于 blob 路径额外错误）。 */
function showExportError(code: number | string): void {
  const num = typeof code === 'number' ? code : parseInt(code, 10)
  switch (num) {
    case REPORT_CODES.InstanceNotFound:
      ElMessage.error('报告实例不存在，请重新生成')
      break
    case REPORT_CODES.InstanceFileMissing:
      ElMessage.error('报告文件丢失，请重新生成')
      break
    case REPORT_CODES.RenderFailed:
      ElMessage.error('报告渲染失败，请检查模板')
      break
    case REPORT_CODES.PdfFontMissing:
      ElMessage.error('PDF 字体缺失，请联系管理员')
      break
    case REPORT_CODES.UnsupportedFormat:
      ElMessage.error('不支持的导出格式')
      break
    default:
      ElMessage.error('导出失败')
  }
}

defineExpose({ triggerDownload, showExportError })
</script>

<template>
  <div class="export-buttons">
    <el-button-group>
      <el-button
        type="primary"
        :loading="pdfLoading"
        :disabled="!instanceId || disabled"
        @click="onPdf"
      >
        导出 PDF
      </el-button>
      <el-button
        type="success"
        :loading="excelLoading"
        :disabled="!instanceId || disabled"
        @click="onExcel"
      >
        导出 Excel
      </el-button>
    </el-button-group>
    <span v-if="!instanceId" class="hint">请先生成预览</span>
  </div>
</template>

<style scoped>
.export-buttons {
  display: flex;
  align-items: center;
  gap: 12px;
}
.hint {
  font-size: 12px;
  color: var(--ansi-grey-500, #6B7280);
}
</style>
