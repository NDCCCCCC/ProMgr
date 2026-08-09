<script setup lang="ts">
// ReportGenerateView —— 生成报告 one-page flow（Phase 6 06-02b Task 2，RPT-02/03/04/05）。
//
// 布局（自上而下）：
//   1. picker bar：模板选择（reportTemplateStore.templates）+ 批次选择（listBatches）+ 生成按钮
//   2. preview：ReportPreviewPane iframe srcdoc（reportInstance.previewHtml）
//   3. export：ReportExportButtons PDF / Excel 下载（绑 reportInstance.currentInstance.id）
//
// 生成链：
//   - 选模板（默认 enabled test template 第一项）+ 选批次 → 点「生成预览」
//   - reportInstance.generate(templateId, batchId) → POST /reports/generate → ReportInstance
//   - 自动接着 loadPreview(instance.id) → GET /reports/:id/preview → 缓存 previewHtml
//   - iframe 立即渲染（sandbox="allow-same-origin" 不允许脚本，T-06-02b-1 mitigation）
//
// 导出链：
//   - 点 PDF / Excel → reportInstance.exportPdf/exportExcel → blob → triggerDownload
//   - report:generate perm 守卫（06-01b router 已挂 RequirePerm）
//
// 复用 _tokens.css ANSI/copper 变量；不引新色族。
import { computed, onMounted, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { useReportInstanceStore } from '@/stores/reportInstance'
import { useReportTemplateStore } from '@/stores/reportTemplate'
import { useAuthStore } from '@/stores/auth'
import { listBatches, type Batch } from '@/api/batch'
import ReportPreviewPane from '@/components/report/ReportPreviewPane.vue'
import ReportExportButtons from '@/components/report/ReportExportButtons.vue'

const instanceStore = useReportInstanceStore()
const templateStore = useReportTemplateStore()
const auth = useAuthStore()

const canGenerate = computed(() => auth.hasPerm('report:generate'))

// —— picker state ——
const selectedTemplateId = ref<number | null>(null)
const selectedBatchId = ref<number | null>(null)
const batches = ref<Batch[]>([])
const batchesLoading = ref(false)

// —— 当前实例（reactive alias 给 template）——
const currentInstance = computed(() => instanceStore.currentInstance)
const previewHtml = computed(() => instanceStore.previewHtml)
const generating = computed(() => instanceStore.generating)
const loadingPreview = computed(() => instanceStore.loadingPreview)

// 仅展示启用的模板作为可选项（disabled 是历史版本，不能选来生成）
const enabledTemplates = computed(() => templateStore.templates.filter((t) => t.enabled))

// —— actions ——
async function fetchBatches(): Promise<void> {
  batchesLoading.value = true
  try {
    const env = await listBatches({ page: 1, page_size: 100 })
    batches.value = env.data?.items || []
    // 默认选第一条
    if (batches.value.length > 0 && selectedBatchId.value === null) {
      selectedBatchId.value = batches.value[0].id
    }
  } catch {
    batches.value = []
  } finally {
    batchesLoading.value = false
  }
}

async function onGenerate(): Promise<void> {
  if (!selectedBatchId.value) {
    ElMessage.warning('请选择批次')
    return
  }
  if (!canGenerate.value) {
    ElMessage.error('无生成报告权限')
    return
  }
  // 模板未选时传 undefined —— 后端 resolveTemplate 默认取启用 test 模板
  try {
    const inst = await instanceStore.generate(selectedTemplateId.value ?? undefined, selectedBatchId.value)
    ElMessage.success(`已生成报告实例 #${inst.id}`)
  } catch {
    // http interceptor 已弹错误；store.rollbackPreview() 已恢复 previewHtml
  }
}

async function onExportPdf(): Promise<void> {
  if (!currentInstance.value) return
  try {
    const { blob, filename } = await instanceStore.exportPdf(currentInstance.value.id)
    triggerBrowserDownload(blob, filename)
    ElMessage.success('PDF 已开始下载')
  } catch {
    // http interceptor 已弹错误
  }
}

async function onExportExcel(): Promise<void> {
  if (!currentInstance.value) return
  try {
    const { blob, filename } = await instanceStore.exportExcel(currentInstance.value.id)
    triggerBrowserDownload(blob, filename)
    ElMessage.success('Excel 已开始下载')
  } catch {
    // http interceptor 已弹错误
  }
}

/** triggerBrowserDownload —— URL.createObjectURL + <a>.click() + revokeObjectURL。 */
function triggerBrowserDownload(blob: Blob, filename: string): void {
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
    setTimeout(() => URL.revokeObjectURL(url), 100)
  }
}

onMounted(async () => {
  // 拉启用模板列表（include_disabled=false 只看启用项作为可选项）
  await templateStore.fetchList({ include_disabled: false })
  // 默认选第一条启用模板
  if (enabledTemplates.value.length > 0) {
    selectedTemplateId.value = enabledTemplates.value[0].id
  }
  await fetchBatches()
})
</script>

<template>
  <div class="report-generate-view">
    <div class="toolbar">
      <h2 class="page-title">生成测试报告</h2>
    </div>

    <!-- picker bar -->
    <div class="picker-bar">
      <div class="picker-item">
        <label class="picker-label">报告模板</label>
        <el-select
          v-model="selectedTemplateId"
          placeholder="选择模板（留空用默认）"
          clearable
          style="width: 280px"
          :loading="templateStore.loading"
        >
          <el-option
            v-for="t in enabledTemplates"
            :key="t.id"
            :value="t.id"
            :label="`${t.name} (v${t.version})`"
          />
        </el-select>
      </div>
      <div class="picker-item">
        <label class="picker-label">试制批次</label>
        <el-select
          v-model="selectedBatchId"
          placeholder="选择批次"
          filterable
          style="width: 320px"
          :loading="batchesLoading"
        >
          <el-option
            v-for="b in batches"
            :key="b.id"
            :value="b.id"
            :label="`${b.code} — ${b.name}`"
          />
        </el-select>
      </div>
      <el-button
        type="primary"
        size="default"
        :loading="generating"
        :disabled="!selectedBatchId || !canGenerate"
        @click="onGenerate"
      >
        生成预览
      </el-button>
    </div>

    <!-- preview pane -->
    <div class="preview-section">
      <div class="section-title">HTML 预览</div>
      <ReportPreviewPane :html="previewHtml" :loading="loadingPreview || generating" />
    </div>

    <!-- export buttons -->
    <div class="export-section">
      <div class="section-title">导出二进制</div>
      <div class="export-row">
        <ReportExportButtons
          :instance-id="currentInstance?.id"
          :disabled="!canGenerate"
          @export-pdf="onExportPdf"
          @export-excel="onExportExcel"
        />
        <span v-if="currentInstance" class="instance-meta">
          当前实例：#{{ currentInstance.id }} · {{ currentInstance.title }} · {{ currentInstance.generated_at }}
        </span>
      </div>
    </div>
  </div>
</template>

<style scoped>
.report-generate-view {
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
.picker-bar {
  display: flex;
  align-items: flex-end;
  gap: 16px;
  flex-wrap: wrap;
  padding: 12px 16px;
  background: var(--ansi-grey-100, #F3F4F6);
  border: 1px solid var(--hairline, #e5e7eb);
  border-radius: var(--border-radius, 2px);
}
.picker-item {
  display: flex;
  flex-direction: column;
  gap: 4px;
}
.picker-label {
  font-size: 12px;
  font-weight: 600;
  color: var(--ansi-grey-700, #374151);
}
.preview-section {
  display: flex;
  flex-direction: column;
  gap: 6px;
}
.section-title {
  font-size: 13px;
  font-weight: 600;
  color: var(--ansi-grey-700, #374151);
}
.export-section {
  display: flex;
  flex-direction: column;
  gap: 6px;
  padding-top: 12px;
  border-top: 1px solid var(--hairline, #e5e7eb);
}
.export-row {
  display: flex;
  align-items: center;
  gap: 12px;
  flex-wrap: wrap;
}
.instance-meta {
  font-size: 12px;
  color: var(--ansi-grey-500, #6B7280);
}
</style>
