// ReportInstance Pinia store（Phase 6 06-02b Task 1，RPT-02/03/04）。
//
// 核心模式（沿用 ncr store begin/commit/rollback 形态，但状态是单实例 + 缓存 HTML）：
//   - generate(templateId, batchId) 写 currentInstance + 触发 loadPreview 缓存 previewHtml
//   - loadPreview 失败时回滚 previewHtml 到 pre-snapshot（避免 UI 显示陈旧 HTML）
//
// 单实例视图，无 list 模式；每次 generate 覆盖 currentInstance + 重新拉 preview。
// 适合 ReportGenerateView 的 one-page picker + 预览 + 导出流。
//
// **不引** axios / Element Plus / vue-router —— 仅消费 api/report.ts。
import { defineStore } from 'pinia'
import { ref } from 'vue'
import * as reportApi from '@/api/report'
import type { ReportInstance, ReportFormat } from '@/api/report'

// ============================================================
// 模块作用域私有状态（沿用 Phase 5 ncr store preCauseSnapshot 模式）
// ============================================================
//
// 缓存的 HTML pre-snapshot —— begin/commit/rollback 模式应用于单值字符串状态：
// 新 preview 拉取失败时回滚到上一次成功的 HTML（避免用户看到「半生成的」陈旧 DOM）。
let previewSnapshot: string | null = null

export const useReportInstanceStore = defineStore('reportInstance', () => {
  // —— state ——
  const currentInstance = ref<ReportInstance | null>(null)
  const previewHtml = ref<string>('')
  const generating = ref(false)
  const loadingPreview = ref(false)

  // —— actions ——

  /**
   * beginPreviewMutation —— 拍当前 previewHtml 深拷贝作为 pre-snapshot。
   * 字符串本就不可变；JSON.parse(JSON.stringify) 仅做防御性深拷贝（万一以后换成对象）。
   */
  function beginPreviewMutation(): void {
    previewSnapshot = previewHtml.value
  }

  /**
   * rollbackPreview —— 把 previewHtml 恢复到 pre-snapshot；snapshot 清空。
   * 仅在 catch 分支调用。
   */
  function rollbackPreview(): void {
    if (previewSnapshot !== null) {
      previewHtml.value = previewSnapshot
    }
    previewSnapshot = null
  }

  /** commitPreview —— snapshot 已无用处，丢弃。仅在 try 成功分支末尾调用。 */
  function commitPreview(): void {
    previewSnapshot = null
  }

  /**
   * generate —— POST /reports/generate 生成实例。
   * 成功后立即调 loadPreview 缓存 HTML（ReportGenerateView 的预览 iframe 直接消费）。
   *
   * @returns 生成的 ReportInstance（caller 可拿 id 调 exportPdf/exportExcel）。
   */
  async function generate(
    templateId: number | undefined,
    batchId: number,
    opts?: { ncrId?: number; format?: ReportFormat }
  ): Promise<ReportInstance> {
    generating.value = true
    try {
      const payload: reportApi.GenerateReportPayload = {
        template_id: templateId,
        batch_id: batchId,
      }
      if (opts?.ncrId) payload.ncr_id = opts.ncrId
      if (opts?.format) payload.format = opts.format
      const env = await reportApi.generateReport(payload)
      currentInstance.value = env.data
      // 生成后立即拉预览（一次性，UI 拿到即可渲染 iframe）
      await loadPreview(env.data.id)
      return env.data
    } finally {
      generating.value = false
    }
  }

  /**
   * loadPreview —— GET /reports/:id/preview 拉 HTML 字符串。
   * 用 snapshot 模式：失败时回滚到上一次成功的 HTML（避免 UI 显示陈旧 / 半生成的预览）。
   */
  async function loadPreview(instanceId: number): Promise<void> {
    loadingPreview.value = true
    beginPreviewMutation()
    try {
      const env = await reportApi.getPreview(instanceId)
      previewHtml.value = env.data?.html || ''
      commitPreview()
    } catch (e) {
      rollbackPreview()
      throw e
    } finally {
      loadingPreview.value = false
    }
  }

  /** clearPreview —— 离开 ReportGenerateView 时调用，释放 iframe srcdoc 内存。 */
  function clearPreview(): void {
    currentInstance.value = null
    previewHtml.value = ''
    previewSnapshot = null
  }

  /**
   * exportPdf —— GET /reports/:id/pdf 返 blob（caller 触发浏览器下载）。
   * 不走 snapshot（下载不修改 store 状态；纯 side-effect）。
   */
  async function exportPdf(instanceId: number): Promise<{ blob: Blob; filename: string }> {
    return reportApi.exportPdf(instanceId)
  }

  /** exportExcel —— GET /reports/:id/excel 返 blob。 */
  async function exportExcel(instanceId: number): Promise<{ blob: Blob; filename: string }> {
    return reportApi.exportExcel(instanceId)
  }

  return {
    // state
    currentInstance,
    previewHtml,
    generating,
    loadingPreview,
    // actions
    generate,
    loadPreview,
    clearPreview,
    exportPdf,
    exportExcel,
    // snapshot helpers（导出便于单测验证 begin/commit/rollback 序列）
    beginPreviewMutation,
    rollbackPreview,
    commitPreview,
  }
})
