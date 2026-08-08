<script setup lang="ts">
// ImagePreviewPane —— 图片预览（04-03 Task 2b，ATT-04，UI-SPEC §5.6 + §8.6）。
// el-image viewer 支持缩放旋转。
import { ref, watch, onBeforeUnmount } from 'vue'
import { fetchBlob } from '@/api/attachment'

const props = defineProps<{ url: string; filename: string }>()

const blobUrl = ref<string>('')
const loading = ref(true)

async function load() {
  loading.value = true
  try {
    const { url } = await fetchBlob(props.url)
    blobUrl.value = url
  } finally {
    loading.value = false
  }
}
watch(() => props.url, load, { immediate: true })

onBeforeUnmount(() => {
  if (blobUrl.value) URL.revokeObjectURL(blobUrl.value)
})
</script>

<template>
  <div v-loading="loading" class="image-pane">
    <el-image
      v-if="blobUrl"
      :src="blobUrl"
      :preview-src-list="[blobUrl]"
      :zoom-rate="1.5"
      fit="contain"
      :preview-teleported="true"
      class="image-body"
    />
    <div class="toolbar">
      <span class="hint">支持滚轮缩放、点击全屏、旋转（全屏模式工具栏）</span>
    </div>
  </div>
</template>

<style scoped>
.image-pane {
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.image-body {
  width: 100%;
  max-height: 60vh;
  background: var(--ansi-grey-100);
}
.toolbar {
  font-size: 12px;
  color: var(--ansi-grey-500);
}
</style>
