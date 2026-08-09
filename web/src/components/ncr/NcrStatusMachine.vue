<script setup lang="ts">
// NcrStatusMachine —— NCR 状态机条组件（Phase 5 05-03 Task 2，CONTEXT §D-07 + §D-08 + §D-22）。
//
// 设计要点：
//   - props {ncr, availableTransitions, completedSteps}
//   - emit transition / approve / close
//   - 横向 6 态 el-steps（open → containment → investigation → pending_disposition → corrective → closed）
//   - 「推荐推进至 [status]」按钮（v-perm ncr:approve）→ emit('transition', recommended, '')
//   - 「处置会签」按钮（v-perm ncr:approve + status=='pending_disposition' 时高亮 primary）→ emit('approve')
//   - 「结案」按钮（v-perm ncr:close + status=='corrective'）→ emit('close')
//   - Audit log 区（ncr.steps 中 Content startsWith [AUDIT] 的行）
//
// 依赖：Element Plus + 类型（来自 @/api/ncr）
import { computed } from 'vue'
import type { Ncr, NcrDetail, NcrStatus, DStep } from '@/api/ncr'

const props = defineProps<{
  ncr: Ncr | NcrDetail | null
  availableTransitions?: NcrStatus[]
  completedSteps?: DStep[]
}>()

const emit = defineEmits<{
  (e: 'transition', to: NcrStatus, reason?: string): void
  (e: 'approve'): void
  (e: 'close', conclusion: string): void
}>()

const STATUS_ORDER: NcrStatus[] = [
  'open',
  'containment',
  'investigation',
  'pending_disposition',
  'corrective',
  'closed',
]

const STATUS_LABELS: Record<NcrStatus, string> = {
  open: '待处理',
  containment: '围堵中',
  investigation: '调查分析',
  pending_disposition: '待会签',
  corrective: '执行 PCA',
  closed: '已结案',
}

// D-step → 推荐推进状态（D-07 映射，与 store 同步）
const STEP_TO_RECOMMENDED: Record<DStep, NcrStatus> = {
  D1: 'containment',
  D2: 'containment',
  D3: 'pending_disposition',
  D4: 'corrective',
  D5: 'corrective',
  D6: 'corrective',
  D7: 'closed',
  D8: 'closed',
}

const activeStatusIdx = computed(() =>
  props.ncr ? STATUS_ORDER.indexOf(props.ncr.status) : 0
)

const canTransition = computed(() => {
  if (!props.ncr) return false
  return !props.ncr.signed_at && props.ncr.status !== 'closed'
})

const canApproveNow = computed(() => {
  if (!props.ncr) return false
  return props.ncr.status === 'pending_disposition' && !props.ncr.signed_at
})

// CR-06: the previous ternary `status==='corrective' && !signed_at === false ? false : ...`
// parsed as `(status==='corrective') && ((!signed_at)===false)` — `!` binds tighter than
// `===`, so on the normal signed→corrective path the close button was always disabled.
// Close is allowed iff status is corrective (signing already advanced us here).
const canCloseNow = computed(() => !!props.ncr && props.ncr.status === 'corrective')

// 推荐推进状态（最近完成的 D-step 对应的推荐态）
const recommendedNext = computed<NcrStatus | null>(() => {
  if (!props.completedSteps || props.completedSteps.length === 0) return null
  const last = props.completedSteps[props.completedSteps.length - 1]
  return STEP_TO_RECOMMENDED[last] ?? null
})

const availableTransitions = computed<NcrStatus[]>(() => props.availableTransitions || [])

// —— Audit log（ncr.steps 中 [AUDIT] 前缀行）——
const auditLogs = computed(() => {
  if (!props.ncr || !('steps' in props.ncr)) return []
  const steps = (props.ncr as NcrDetail).steps || []
  return steps.filter((s) => s.content?.startsWith('[AUDIT]'))
})

function onAdvance(): void {
  if (!recommendedNext.value) return
  if (!availableTransitions.value.includes(recommendedNext.value)) {
    // 不可推进（service 层会拒收），仍 emit 让父组件 toast 提示
    emit('transition', recommendedNext.value, '')
    return
  }
  emit('transition', recommendedNext.value, '')
}

function onApprove(): void {
  emit('approve')
}

function onClose(): void {
  emit('close', '')
}
</script>

<template>
  <div class="ncr-status-machine" v-if="ncr">
    <div class="status-bar">
      <span class="label">状态机：</span>
      <el-steps :active="activeStatusIdx + 1" finish-status="success" simple>
        <el-step v-for="s in STATUS_ORDER" :key="s" :title="STATUS_LABELS[s]" />
      </el-steps>
    </div>

    <div class="action-bar">
      <!-- 推荐推进至 [status] 按钮 -->
      <el-button
        v-perm="'ncr:approve'"
        :disabled="!recommendedNext || !canTransition"
        type="primary"
        plain
        @click="onAdvance"
      >
        推荐推进至{{ recommendedNext ? ' ' + STATUS_LABELS[recommendedNext] : '' }}
      </el-button>

      <!-- 处置会签按钮 -->
      <el-button
        v-perm="'ncr:approve'"
        :type="canApproveNow ? 'warning' : 'default'"
        :disabled="!canApproveNow"
        @click="onApprove"
      >
        处置会签
      </el-button>

      <!-- 结案按钮 -->
      <el-button
        v-perm="'ncr:close'"
        :disabled="!canCloseNow"
        type="success"
        plain
        @click="onClose"
      >
        结案
      </el-button>
    </div>

    <!-- Audit log 区 -->
    <div v-if="auditLogs.length > 0" class="audit-log">
      <div class="audit-title">审计日志（[AUDIT] 前缀）</div>
      <ul class="audit-list">
        <li v-for="s in auditLogs" :key="s.id">
          <span class="time">{{ s.completed_at ? s.completed_at.slice(0, 19) : '-' }}</span>
          <span class="content">{{ s.content }}</span>
        </li>
      </ul>
    </div>
  </div>
</template>

<style scoped>
.ncr-status-machine {
  display: flex;
  flex-direction: column;
  gap: 12px;
  padding: 12px;
  border: 1px solid var(--hairline, #e5e7eb);
  border-radius: var(--border-radius, 2px);
  background: #fafafa;
}
.status-bar {
  display: flex;
  align-items: center;
  gap: 12px;
}
.status-bar .label {
  font-weight: 600;
  color: var(--ink-900, #111827);
  flex-shrink: 0;
}
.status-bar :deep(.el-steps) {
  flex: 1;
}
.action-bar {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}
.audit-log {
  border-top: 1px dashed var(--hairline, #e5e7eb);
  padding-top: 8px;
}
.audit-title {
  font-size: 12px;
  font-weight: 600;
  color: var(--ansi-grey-700, #374151);
  margin-bottom: 4px;
}
.audit-list {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 4px;
  max-height: 160px;
  overflow-y: auto;
}
.audit-list li {
  display: flex;
  gap: 8px;
  padding: 4px 8px;
  background: var(--ansi-grey-100, #F3F4F6);
  font-size: 12px;
  font-family: var(--font-mono, 'IBM Plex Mono', monospace);
  border-radius: 2px;
}
.audit-list .time {
  color: var(--ansi-grey-500, #6B7280);
  flex-shrink: 0;
  min-width: 130px;
}
.audit-list .content {
  color: var(--ink-900, #111827);
  word-break: break-all;
}
</style>