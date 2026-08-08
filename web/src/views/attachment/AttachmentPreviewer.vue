<script setup lang="ts">
// AttachmentPreviewer —— 附件预览弹窗（04-03 Task 2b，ATT-04/05/06/07，UI-SPEC §5.6 + RESEARCH §Pattern 7）。
// 按 Content-Type 路由 4 路：image/* / application/pdf / xlsx|xls|csv / 兜底下载。
import { computed } from 'vue'
import type { Attachment } from '@/api/attachment'
import ImagePreviewPane from '@/components/attachment/previewers/ImagePreviewPane.vue'
import PdfPreviewPane from '@/components/attachment/previewers/PdfPreviewPane.vue'
import SpreadsheetPreviewPane from '@/components/attachment/previewers/SpreadsheetPreviewPane.vue'
import GenericDownloadFallback from '@/components/attachment/previewers/GenericDownloadFallback.vue'

const props = defineProps<{
  attachment: Attachment
  visible: boolean
}>()
const emit = defineEmits<{ 'update:visible': [v: boolean] }>()

// Content-Type 路由（D-16 4 路预览）
type PreviewKind = 'image' | 'pdf' | 'xlsx' | 'fallback'
const kind = computed<PreviewKind>(() => {
  const ct = props.attachment.content_type || ''
  const fn = props.attachment.file_name || ''
  if (ct.startsWith('image/')) return 'image'
  if (ct === 'application/pdf') return 'pdf'
  if (/\.(xlsx|xls|csv)$/i.test(fn) || ct.includes('spreadsheet') || ct.includes('excel') || ct === 'text/csv') {
    return 'xlsx'
  }
  return 'fallback'
})

// /uploads/* 已挂 JWT 守卫；inline_url 形如 /uploads/<uuid>.ext（需带 Bearer，故各 pane 用 fetchBlob 拉 blob）
const previewUrl = computed(() => props.attachment.inline_url || `/uploads/${props.attachment.file_name}`)
</script>

<template>
  <el-dialog
    :model-value="visible"
    :title="`预览 · ${attachment.file_name}`"
    :width="kind === 'pdf' ? '60vw' : '80vw'"
    @update:model-value="emit('update:visible', $event)"
  >
    <div class="preview-frame">
      <ImagePreviewPane v-if="kind === 'image'" :url="previewUrl" :filename="attachment.file_name" />
      <PdfPreviewPane v-else-if="kind === 'pdf'" :url="previewUrl" />
      <SpreadsheetPreviewPane v-else-if="kind === 'xlsx'" :url="previewUrl" />
      <GenericDownloadFallback v-else :url="previewUrl" :filename="attachment.file_name" />
    </div>
  </el-dialog>
</template>

<style scoped>
.preview-frame {
  /* UI-SPEC §0.1：3px solid steel-900 bezel frame */
  border: 3px solid var(--ansi-grey-900);
  background: var(--ansi-grey-100);
  padding: 8px;
  min-height: 200px;
}
</style>
