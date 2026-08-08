// Attachment store（04-03 Task 2b，Pinia setup syntax）。
//
// 串行上传队列（D-17/PITFALLS §4）：addFiles 追加 pending → nextUpload 逐个上传（禁并发）。
// confirmBatch 由 MaterialFormView.submit 在建主单后调（D-13 同事务语义前端版）。
import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { uploadFile, confirmBatch as apiConfirmBatch, deleteAttachment, type Attachment } from '@/api/attachment'

export type UploadStatus = 'pending' | 'uploading' | 'done' | 'failed'

export interface UploadItem {
  file: File
  attachmentId?: number
  state: 'temp' | 'confirmed' | 'expired'
  percent: number
  errorMessage?: string
  status: UploadStatus
}

export const useAttachmentStore = defineStore('attachment', () => {
  const queue = ref<UploadItem[]>([])
  const isUploading = ref(false)

  const pending = computed(() => queue.value.filter((q) => q.status === 'pending'))
  const done = computed(() => queue.value.filter((q) => q.status === 'done' && q.attachmentId))

  function addFiles(files: File[]) {
    for (const f of files) {
      queue.value.push({ file: f, state: 'temp', percent: 0, status: 'pending' })
    }
    // 触发串行调度（若未在传）
    if (!isUploading.value) nextUpload()
  }

  // 串行调度：取第一个 pending → 上传 → on done 递归取下一个（禁并发，D-17）。
  async function nextUpload() {
    const item = queue.value.find((q) => q.status === 'pending')
    if (!item) {
      isUploading.value = false
      return
    }
    isUploading.value = true
    item.status = 'uploading'
    item.percent = 0
    try {
      const env = await uploadFile(item.file, (e) => {
        if (e.total) item.percent = Math.round((e.loaded / e.total) * 100)
      })
      item.attachmentId = env.data.id
      item.state = env.data.state as UploadItem['state']
      item.status = 'done'
      item.percent = 100
    } catch (err) {
      item.status = 'failed'
      item.errorMessage = (err as Error)?.message || '上传失败'
    } finally {
      // 递归取下一个 pending（串行核心）
      await nextUpload()
    }
  }

  function removeAttachment(id: number) {
    const idx = queue.value.findIndex((q) => q.attachmentId === id)
    if (idx >= 0) queue.value.splice(idx, 1)
  }

  async function removeAttachmentRemote(id: number) {
    await deleteAttachment(id)
    removeAttachment(id)
  }

  // confirmBatch 把已上传（done）的 temp 附件绑定到业务主单（temp→confirmed）。
  async function confirmBatch(bizType: string, bizId: number) {
    const ids = done.value.map((q) => q.attachmentId!).filter((id): id is number => typeof id === 'number')
    if (ids.length === 0) return
    await apiConfirmBatch({ attachment_ids: ids, biz_type: bizType, biz_id: bizId })
    // 本地态更新
    for (const q of queue.value) {
      if (q.attachmentId && ids.includes(q.attachmentId)) q.state = 'confirmed'
    }
  }

  function reset() {
    queue.value = []
    isUploading.value = false
  }

  return { queue, isUploading, pending, done, addFiles, nextUpload, removeAttachment, removeAttachmentRemote, confirmBatch, reset }
})
