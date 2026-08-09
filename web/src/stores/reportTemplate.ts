// ReportTemplate Pinia store（Phase 6 06-02b Task 1，RPT-01..04）。
//
// 核心模式（沿用 Phase 2 board store + Phase 5 ncr store snapshot begin/commit/rollback）：
//   - templates CRUD 走 beginMutation → API → reload；失败回滚到 preSnapshot
//   - 写完 always reload from server（避免局部 patch 与服务端版本链 / SHA-256 hash 真值分歧）
//
// T-06-02b-2 mitigation：snapshot rollback on failure —— 后端创建/更新/删除失败时，
// 前端列表恢复到 pre-mutation 状态，避免 UI 显示与服务端真值不一致。
//
// **不引** axios / Element Plus / vue-router —— 仅消费 api/report.ts。
import { defineStore } from 'pinia'
import { ref } from 'vue'
import * as reportApi from '@/api/report'
import type { ReportTemplate, CreateTemplatePayload, UpdateTemplatePayload, ListTemplatesParams } from '@/api/report'

// ============================================================
// 模块作用域私有状态（沿用 Phase 2 board store + Phase 5 ncr store 模式）
// ============================================================
//
// 模块级（非 reactive）—— pre-snapshot 是临时缓存，commit/rollback 后立即清空，
// 不需要触发响应式更新（rollback 时直接赋值给 ref，ref 的赋值才触发响应式）。
let snapshot: ReportTemplate[] | null = null

export const useReportTemplateStore = defineStore('reportTemplate', () => {
  // —— state ——
  const templates = ref<ReportTemplate[]>([])
  const currentTemplate = ref<ReportTemplate | null>(null)
  const loading = ref(false)
  const total = ref(0)

  // —— actions: list / detail ——

  /**
   * fetchList —— 拉模板列表（admin 默认 include_disabled=true 看到全部版本链；
   * user 默认 include_disabled=false 只看启用项）。
   */
  async function fetchList(params?: ListTemplatesParams): Promise<void> {
    loading.value = true
    try {
      const env = await reportApi.listTemplates(params)
      templates.value = env.data?.items || []
      total.value = env.data?.total || 0
    } catch (e) {
      // http interceptor 已弹 ElMessage；store 层清空避免脏数据
      templates.value = []
      total.value = 0
    } finally {
      loading.value = false
    }
  }

  /** fetchOne —— 拉单个模板详情（编辑表单 onMounted 时用）。 */
  async function fetchOne(id: number): Promise<void> {
    loading.value = true
    try {
      const env = await reportApi.getTemplate(id)
      currentTemplate.value = env.data
    } catch (e) {
      currentTemplate.value = null
    } finally {
      loading.value = false
    }
  }

  // —— CRUD: snapshot begin/commit/rollback 模式（T-06-02b-2 mitigation）——

  /**
   * beginMutation —— 拍 templates 数组的 deep clone 作为 pre-snapshot。
   * 后续 API 调用失败时由 rollback() 恢复。
   */
  function beginMutation(): void {
    snapshot = JSON.parse(JSON.stringify(templates.value)) as ReportTemplate[]
  }

  /**
   * rollback —— 把 templates 恢复到 pre-snapshot；snapshot 清空。
   * 仅在 catch 分支调用。
   */
  function rollback(): void {
    if (snapshot !== null) {
      templates.value = snapshot
    }
    snapshot = null
  }

  /** commit —— snapshot 已无用处，丢弃。仅在 try 成功分支末尾调用。 */
  function commit(): void {
    snapshot = null
  }

  /**
   * createTemplate —— 创建模板；写完 reload 整张表（避免版本链与 hash 真值分歧）。
   * 失败回滚 pre-snapshot。
   */
  async function createTemplate(payload: CreateTemplatePayload): Promise<void> {
    beginMutation()
    try {
      await reportApi.createTemplate(payload)
      await fetchList()
      commit()
    } catch (e) {
      rollback()
      throw e
    }
  }

  /**
   * updateTemplate —— 更新模板；后端走 PUT（指针字段 partial update）+ SHA-256 版本链。
   * 写完 reload 整张表（避免 version + parent_id 真值分歧）。
   * 失败回滚 pre-snapshot。
   */
  async function updateTemplate(id: number, payload: UpdateTemplatePayload): Promise<void> {
    beginMutation()
    try {
      await reportApi.updateTemplate(id, payload)
      await fetchList()
      commit()
    } catch (e) {
      rollback()
      throw e
    }
  }

  /**
   * deleteTemplate —— 软删模板（enabled=false）；写完 reload。
   * 失败回滚 pre-snapshot。
   */
  async function deleteTemplate(id: number): Promise<void> {
    beginMutation()
    try {
      await reportApi.deleteTemplate(id)
      await fetchList()
      commit()
    } catch (e) {
      rollback()
      throw e
    }
  }

  return {
    // state
    templates,
    currentTemplate,
    loading,
    total,
    // actions
    fetchList,
    fetchOne,
    createTemplate,
    updateTemplate,
    deleteTemplate,
    // snapshot helpers（导出便于单测验证 begin/commit/rollback 序列）
    beginMutation,
    rollback,
    commit,
  }
})
