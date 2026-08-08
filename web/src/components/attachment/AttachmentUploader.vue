<script setup lang="ts">
// AttachmentUploader —— 附件上传区（04-03 Task 2b，UI-SPEC §5.5 + §8.5 + RESEARCH §Pattern 8）。
//
// D-17 串行队列：el-upload :http-request override → store.addFiles → nextUpload 逐个传（禁并发）。
// axios onUploadProgress 驱动进度条。chip 列表显示 queue 状态。
import { computed } from 'vue'
import { useAttachmentStore } from '@/stores/attachment'
import AttachmentChip from './AttachmentChip.vue'

const props = withDefaults(defineProps<{ bizType?: string; bizId?: number }>(), {
  bizType: 'material',
  bizId: 0,
})
const emit = defineEmits<{ preview: [attId: number] }>()

const store = useAttachmentStore()

// el-upload :http-request override —— 不用 EP 默认上传，触发 store.addFiles（串行队列）。
function customRequest(options: { file: File }) {
  store.addFiles([options.file])
}

const pendingCount = computed(() => store.pending.length)

function onRemove(item: typeof store.queue[number]) {
  if (item.attachmentId) {
    store.removeAttachmentRemote(item.attachmentId).catch(() => {
      store.removeAttachment(item.attachmentId!)
    })
  } else {
    // 未上传完的直接从 queue 移除
    const idx = store.queue.indexOf(item)
    if (idx >= 0) store.queue.splice(idx, 1)
  }
}
</script>

<template>
  <div class="uploader">
    <el-upload
      :http-request="customRequest"
      :show-file-list="false"
      multiple
      drag
      :accept="'.pdf,.jpg,.jpeg,.png,.gif,.webp,.xlsx,.xls,.csv'"
    >
      <div class="drop-zone">
        <el-icon class="drop-icon"><UploadFilled /></el-icon>
        <div class="drop-text">将文件拖到此处，或<em>点击上传</em></div>
        <div class="drop-hint">支持 PDF / 图片 / Excel / CSV，单文件 ≤ 20 MB</div>
      </div>
    </el-upload>

    <div v-if="pendingCount || store.isUploading" class="queue-hint">
      <span v-if="store.isUploading">正在上传（串行队列）…</span>
      <span v-if="pendingCount">排队上传：{{ pendingCount }} 个文件</span>
    </div>

    <div class="chip-list">
      <div v-for="(item, idx) in store.queue" :key="idx" class="chip-row">
        <AttachmentChip
          :item="item"
          @remove="onRemove(item)"
          @preview="item.attachmentId ? emit('preview', item.attachmentId) : undefined"
        />
      </div>
    </div>
  </div>
</template>

<script lang="ts">
import { UploadFilled } from '@element-plus/icons-vue'
export default { components: { UploadFilled } }
</script>

<style scoped>
.uploader {
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.drop-zone {
  padding: 16px;
  text-align: center;
}
.drop-icon {
  font-size: 28px;
  color: var(--copper-500);
}
.drop-text {
  font-size: 13px;
  color: var(--ansi-grey-700);
  margin-top: 4px;
}
.drop-text em {
  color: var(--copper-700);
  font-style: normal;
  font-weight: 600;
}
.drop-hint {
  font-size: 11px;
  color: var(--ansi-grey-500);
  margin-top: 2px;
}
.queue-hint {
  font-size: 12px;
  color: var(--copper-700);
  font-weight: 600;
}
.chip-list {
  display: flex;
  flex-direction: column;
  gap: 4px;
}
.chip-row {
  width: 100%;
}
</style>
