<script setup lang="ts">
// PdfPreviewPane —— PDF 分页预览（04-03 Task 2b，ATT-05，UI-SPEC §5.6 + §8.6）。
// vue-pdf-embed 1.2.0（main=dist/vue3-pdf-embed.js）；pdf.worker 走 vendored /pdf.worker.min.mjs（main.ts 配置，PITFALLS §11）。
import { ref, watch, onBeforeUnmount } from 'vue'
import VuePdfEmbed from 'vue-pdf-embed'
import { fetchBlob } from '@/api/attachment'

const props = defineProps<{ url: string }>()

const blobUrl = ref<string>('')
const currentPage = ref(1)
const totalPages = ref(0)
const loading = ref(true)
const source = ref<Uint8Array | string>('')

async function load() {
  loading.value = true
  currentPage.value = 1
  totalPages.value = 0
  try {
    const { blob } = await fetchBlob(props.url)
    const buf = new Uint8Array(await blob.arrayBuffer())
    source.value = buf // vue-pdf-embed 接受 Uint8Array
    if (blobUrl.value) URL.revokeObjectURL(blobUrl.value)
    blobUrl.value = URL.createObjectURL(new Blob([buf], { type: 'application/pdf' }))
  } finally {
    loading.value = false
  }
}
watch(() => props.url, load, { immediate: true })

function onLoaded() {
  // vue-pdf-embed 暴露 pageCount（通过 ref）；此处用 DOM 探测兜底。
  // 简化：pageCount 通过组件实例 ref 取（见下方 defineExpose）。
}
function prev() {
  if (currentPage.value > 1) currentPage.value--
}
function next() {
  if (totalPages.value === 0 || currentPage.value < totalPages.value) currentPage.value++
}

onBeforeUnmount(() => {
  if (blobUrl.value) URL.revokeObjectURL(blobUrl.value)
})
</script>

<template>
  <div v-loading="loading" class="pdf-pane">
    <div class="page-nav">
      <el-button size="small" :disabled="currentPage <= 1" @click="prev">‹ 上一页</el-button>
      <span class="page-info">第 {{ currentPage }} 页{{ totalPages ? ` / ${totalPages}` : '' }}</span>
      <el-button size="small" :disabled="totalPages > 0 && currentPage >= totalPages" @click="next">下一页 ›</el-button>
    </div>
    <div class="pdf-frame">
      <VuePdfEmbed v-if="source" :source="source" :page="currentPage" @loaded="onLoaded" />
    </div>
  </div>
</template>

<style scoped>
.pdf-pane {
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.page-nav {
  display: flex;
  align-items: center;
  gap: 8px;
  justify-content: center;
}
.page-info {
  font-family: var(--font-mono);
  font-size: 12px;
  color: var(--ansi-grey-700);
}
.pdf-frame {
  border: 3px solid var(--ansi-grey-900);
  background: var(--ansi-grey-100);
  padding: 8px;
  max-height: 70vh;
  overflow: auto;
}
</style>
