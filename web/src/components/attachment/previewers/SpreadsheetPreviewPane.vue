<script setup lang="ts">
// SpreadsheetPreviewPane —— Excel/CSV 表格预览（04-03 Task 2b，ATT-06，UI-SPEC §5.6 + §8.6 + RESEARCH §Pitfalls #11）。
// SheetJS xlsx 0.18.5：XLSX.read({type:'array', cellDates:true}) + sheet_to_json，cap 200 行 × 50 列。
import { ref, watch } from 'vue'
import * as XLSX from 'xlsx'
import { fetchBlob } from '@/api/attachment'

const props = defineProps<{ url: string }>()

const rows = ref<Record<string, unknown>[]>([])
const headers = ref<string[]>([])
const loading = ref(true)
const truncated = ref(false)

async function load() {
  loading.value = true
  truncated.value = false
  try {
    const { blob } = await fetchBlob(props.url)
    const buf = new Uint8Array(await blob.arrayBuffer())
    const wb = XLSX.read(buf, { type: 'array', cellDates: true })
    const firstSheet = wb.Sheets[wb.SheetNames[0]]
    if (!firstSheet) {
      rows.value = []
      headers.value = []
      return
    }
    const json = XLSX.utils.sheet_to_json<Record<string, unknown>>(firstSheet, { defval: '' })
    // cap 200 行 × 50 列（防超大表卡死浏览器）
    const ROW_CAP = 200
    const COL_CAP = 50
    const allHeaders = json.length > 0 ? Object.keys(json[0]) : []
    truncated.value = json.length > ROW_CAP || allHeaders.length > COL_CAP
    const cappedHeaders = allHeaders.slice(0, COL_CAP)
    headers.value = cappedHeaders
    rows.value = json.slice(0, ROW_CAP).map((r) => {
      const trimmed: Record<string, unknown> = {}
      for (const h of cappedHeaders) trimmed[h] = r[h]
      return trimmed
    })
  } finally {
    loading.value = false
  }
}
watch(() => props.url, load, { immediate: true })
</script>

<template>
  <div v-loading="loading" class="xlsx-pane">
    <el-alert v-if="truncated" type="warning" :closable="false" show-icon>
      此表格超过 200 行 / 50 列，仅预览前 200 行 × 50 列。
    </el-alert>
    <el-table v-if="rows.length" :data="rows" size="small" border max-height="500">
      <el-table-column
        v-for="h in headers"
        :key="h"
        :prop="h"
        :label="h"
        min-width="100"
        show-overflow-tooltip
      />
    </el-table>
    <el-empty v-else-if="!loading" description="空表格" />
  </div>
</template>

<style scoped>
.xlsx-pane {
  display: flex;
  flex-direction: column;
  gap: 8px;
}
</style>
