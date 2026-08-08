<script setup lang="ts">
// GenericDownloadFallback —— 不支持预览格式的下载兜底（04-03 Task 2b，ATT-07，UI-SPEC §5.6 + §7.9）。
import { ref, watch, onBeforeUnmount } from 'vue'
import { fetchBlob } from '@/api/attachment'

const props = defineProps<{ url: string; filename: string }>()

const blobUrl = ref<string>('')

async function load() {
  try {
    const { url } = await fetchBlob(props.url)
    blobUrl.value = url
  } catch {
    /* 忽略，下载链接 fallback 到原 URL（JWT 守卫下可能 401，由浏览器处理） */
  }
}
watch(() => props.url, load, { immediate: true })
onBeforeUnmount(() => {
  if (blobUrl.value) URL.revokeObjectURL(blobUrl.value)
})
</script>

<template>
  <div class="fallback-pane">
    <el-empty description="此格式不支持在线预览，请下载原件查看">
      <a v-if="blobUrl" :href="blobUrl" :download="filename">
        <el-button type="primary">下载原件</el-button>
      </a>
    </el-empty>
  </div>
</template>

<style scoped>
.fallback-pane {
  padding: 24px;
}
</style>
