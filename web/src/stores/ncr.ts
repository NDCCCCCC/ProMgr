// NCR Pinia store（Phase 5 05-02 Task 1，CONTEXT §D-15 + §D-39）。
//
// 核心模式（沿用 Phase 2 board store snapshot begin/commit/rollback）：
//   - causes CRUD 走 snapshot beginCauseMutation → API → reload；失败回滚到 preCauseSnapshot
//   - transition / approve / close 是顶层流转（status 改变整个 NCR），直接 reload
//   - updateStep 写完 reload（避免 store 局部更新与后端真值分歧）
//
// **不引** axios / Element Plus / vue-router —— 仅消费 api/ncr.ts + router 注入（loadDetail 时
// 读 route.query 同步 currentDStep）。
import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import router from '@/router'
import * as ncrApi from '@/api/ncr'
import type {
  NcrDetail,
  NcrStatus,
  NcrCause,
  NcrCauseCategory,
  DStep,
  AddCausePayload,
} from '@/api/ncr'

// ============================================================
// 模块作用域私有状态（沿用 Phase 2 board store 模式）
// ============================================================
let preCauseSnapshot: NcrCause[] | null = null

// ============================================================
// 锁步 UX（D-06 + D-07）
// ============================================================
const STEP_ORDER: DStep[] = ['D1', 'D2', 'D3', 'D4', 'D5', 'D6', 'D7', 'D8']

/** D-step → 推荐推进状态（CONTEXT §D-07）。 */
const STEP_TO_RECOMMENDED_STATUS: Record<DStep, NcrStatus> = {
  D1: 'containment',
  D2: 'containment',
  D3: 'pending_disposition',
  D4: 'corrective',
  D5: 'corrective',
  D6: 'corrective',
  D7: 'closed',
  D8: 'closed',
}

export const useNcrStore = defineStore('ncr', () => {
  // —— state ——
  const currentNcr = ref<NcrDetail | null>(null)
  const availableTransitions = ref<NcrStatus[]>([])
  const completedSteps = ref<DStep[]>([])
  const currentDStep = ref<DStep>('D1')

  // —— actions: load ——
  async function loadDetail(id: number): Promise<void> {
    const env = await ncrApi.getNcr(id)
    currentNcr.value = env.data
    availableTransitions.value = env.data.available_transitions || []
    completedSteps.value = env.data.completed_steps || []
    // URL query ?d=D4 → 同步 currentDStep（深链接 D-05/06）
    const d = router.currentRoute.value.query.d as DStep | undefined
    if (d && STEP_ORDER.includes(d)) {
      currentDStep.value = d
    }
  }

  function updateCurrentDStep(d: DStep): void {
    currentDStep.value = d
  }

  // —— causes CRUD: snapshot begin/commit/rollback 模式（D-15）——

  function beginCauseMutation(): void {
    preCauseSnapshot = currentNcr.value
      ? JSON.parse(JSON.stringify(currentNcr.value.causes)) as NcrCause[]
      : []
  }

  async function addCause(
    category: NcrCauseCategory,
    content: string,
    parentId?: number | null
  ): Promise<void> {
    if (!currentNcr.value) throw new Error('NCR 未加载')
    beginCauseMutation()
    try {
      const payload: AddCausePayload = { category, content }
      if (parentId !== undefined && parentId !== null) {
        payload.parent_id = parentId
      }
      await ncrApi.addCause(currentNcr.value.id, payload)
      // 成功 → 重新拉详情刷新 causes + completedSteps（避免局部数组错位）
      await reloadLight()
    } catch (e: unknown) {
      if (preCauseSnapshot && currentNcr.value) {
        currentNcr.value.causes = preCauseSnapshot
      }
      throw e
    } finally {
      preCauseSnapshot = null
    }
  }

  async function toggleRoot(causeId: number): Promise<void> {
    if (!currentNcr.value) throw new Error('NCR 未加载')
    beginCauseMutation()
    try {
      await ncrApi.toggleCauseRoot(currentNcr.value.id, causeId)
      await reloadLight()
    } catch (e: unknown) {
      if (preCauseSnapshot && currentNcr.value) {
        currentNcr.value.causes = preCauseSnapshot
      }
      throw e
    } finally {
      preCauseSnapshot = null
    }
  }

  async function deleteCause(causeId: number): Promise<void> {
    if (!currentNcr.value) throw new Error('NCR 未加载')
    beginCauseSnapshot()
    try {
      await ncrApi.deleteCause(currentNcr.value.id, causeId)
      await reloadLight()
    } catch (e: unknown) {
      if (preCauseSnapshot && currentNcr.value) {
        currentNcr.value.causes = preCauseSnapshot
      }
      throw e
    } finally {
      preCauseSnapshot = null
    }
  }

  // 同 deleteCause 的私有封装（保持函数命名一致性）
  function beginCauseSnapshot(): void {
    preCauseSnapshot = currentNcr.value
      ? JSON.parse(JSON.stringify(currentNcr.value.causes)) as NcrCause[]
      : []
  }

  async function updateCause(
    causeId: number,
    payload: { content?: string; is_root?: boolean; sort_order?: number }
  ): Promise<void> {
    if (!currentNcr.value) throw new Error('NCR 未加载')
    beginCauseMutation()
    try {
      await ncrApi.updateCause(currentNcr.value.id, causeId, payload)
      await reloadLight()
    } catch (e: unknown) {
      if (preCauseSnapshot && currentNcr.value) {
        currentNcr.value.causes = preCauseSnapshot
      }
      throw e
    } finally {
      preCauseSnapshot = null
    }
  }

  // —— 顶层流转：transition / approve / close ——
  // 这些是整个 NCR 的状态变更（status / disposition / signed_at），
  // 走「reloadLight」整体刷新，避免局部更新漏字段。

  async function transition(toStatus: NcrStatus, reason?: string): Promise<void> {
    if (!currentNcr.value) throw new Error('NCR 未加载')
    await ncrApi.transitionNcr(currentNcr.value.id, { to_status: toStatus, reason })
    await reloadLight()
  }

  async function approve(disposition: ncrApi.NcrDisposition, signNote?: string): Promise<void> {
    if (!currentNcr.value) throw new Error('NCR 未加载')
    await ncrApi.approveNcr(currentNcr.value.id, {
      disposition,
      sign_note: signNote,
    })
    await reloadLight()
  }

  async function close(conclusion: string): Promise<void> {
    if (!currentNcr.value) throw new Error('NCR 未加载')
    await ncrApi.closeNcr(currentNcr.value.id, { conclusion })
    await reloadLight()
  }

  async function updateStep(
    step: DStep,
    payload: { content: string; conclusion?: string; due_at?: string; owner_id?: number }
  ): Promise<void> {
    if (!currentNcr.value) throw new Error('NCR 未加载')
    await ncrApi.updateStep(currentNcr.value.id, step, payload)
    await reloadLight()
  }

  async function updateVerificationRecord(recordId: number): Promise<void> {
    if (!currentNcr.value) throw new Error('NCR 未加载')
    await ncrApi.updateVerificationRecord(currentNcr.value.id, { record_id: recordId })
    await reloadLight()
  }

  async function sinkToLibrary(): Promise<void> {
    if (!currentNcr.value) throw new Error('NCR 未加载')
    await ncrApi.sinkToLibrary(currentNcr.value.id)
    await reloadLight()
  }

  /** reloadLight —— 轻量 reload，只刷新 currentNcr 的核心字段，不重建整个 store 状态。 */
  async function reloadLight(): Promise<void> {
    if (!currentNcr.value) return
    await loadDetail(currentNcr.value.id)
  }

  // —— getters / helpers ——

  /** isStepCompleted —— 该 D-step 是否已完成。 */
  function isStepCompleted(step: DStep): boolean {
    return completedSteps.value.includes(step)
  }

  /** isStepUnlocked —— 该 D-step 是否解锁（前序 D 全部完成；D1 总是解锁）。 */
  function isStepUnlocked(step: DStep): boolean {
    const idx = STEP_ORDER.indexOf(step)
    if (idx <= 0) return true
    const prev = STEP_ORDER[idx - 1]
    return isStepCompleted(prev)
  }

  /** nextRecommendedStatus —— 最近完成的 D-step 对应的推荐状态推进（D-07）。 */
  const nextRecommendedStatus = computed<NcrStatus | null>(() => {
    const last = completedSteps.value[completedSteps.value.length - 1]
    if (!last) return null
    return STEP_TO_RECOMMENDED_STATUS[last] ?? null
  })

  return {
    // state
    currentNcr,
    availableTransitions,
    completedSteps,
    currentDStep,
    // actions
    loadDetail,
    updateCurrentDStep,
    addCause,
    updateCause,
    deleteCause,
    toggleRoot,
    beginCauseMutation,
    transition,
    approve,
    close,
    updateStep,
    updateVerificationRecord,
    sinkToLibrary,
    reloadLight,
    // helpers
    isStepCompleted,
    isStepUnlocked,
    nextRecommendedStatus,
  }
})
