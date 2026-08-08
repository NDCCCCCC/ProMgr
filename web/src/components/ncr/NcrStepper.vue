<script setup lang="ts">
// NcrStepper —— NCR 8 D 垂直 stepper 子组件（Phase 5 05-03 Task 1，CONTEXT §D-05 + §D-06）。
//
// 设计要点：
//   - 8 D 步骤按 D1→D8 顺序排列，每项含图标 + 标题 + 描述
//   - is_completed 绿勾（success）/ is_active 高亮（process）/ is_unlocked 灰禁用（wait/error）
//   - 点击 emit('change', d)；锁定步骤禁止点击（store 端 isStepUnlocked 判定）
//   - 不引 v-perm —— NcrStepper 是导航组件，不是写操作；D-step 子组件内各自管 perm
//
// 依赖：仅 Element Plus + @/api/ncr 的 DStep enum。无 store / router 耦合，父组件传入 currentStep
// 与 completedSteps 即可。
import { computed } from 'vue'
import type { DStep } from '@/api/ncr'

const props = defineProps<{
  currentStep: DStep
  completedSteps: DStep[]
}>()

const emit = defineEmits<{
  (e: 'change', d: DStep): void
}>()

// —— D-step 元数据（顺序锁）——
const STEP_ORDER: DStep[] = ['D1', 'D2', 'D3', 'D4', 'D5', 'D6', 'D7', 'D8']

const STEP_LABELS: Array<{ step: DStep; title: string; description: string }> = [
  { step: 'D1', title: 'D1 成立小组', description: '至少 1 成员 + 1 leader' },
  { step: 'D2', title: 'D2 描述问题', description: '5W2H：What / When / Where' },
  { step: 'D3', title: 'D3 临时对策 ICA', description: '库存/在制/已出货 三段' },
  { step: 'D4', title: 'D4 根本原因', description: '鱼骨图 + 根因勾选 + 5Why' },
  { step: 'D5', title: 'D5 永久对策 PCA', description: '内容 + 责任人 + 计划日' },
  { step: 'D6', title: 'D6 效果验证', description: '新检验记录 + 结论' },
  { step: 'D7', title: 'D7 预防再发', description: 'SOP / FMEA / 控制计划' },
  { step: 'D8', title: 'D8 结案', description: '结论 + 自动沉淀问题库' },
]

// —— 锁步判定：前序 D 全部完成 或 step === D1 → 解锁 ——
function isUnlocked(step: DStep): boolean {
  const idx = STEP_ORDER.indexOf(step)
  if (idx <= 0) return true
  const prev = STEP_ORDER[idx - 1]
  return props.completedSteps.includes(prev)
}

const steps = computed(() =>
  STEP_LABELS.map((s) => ({
    ...s,
    is_completed: props.completedSteps.includes(s.step),
    is_active: props.currentStep === s.step,
    is_unlocked: isUnlocked(s.step),
  }))
)

function onClick(step: DStep): void {
  if (!isUnlocked(step)) {
    const idx = STEP_ORDER.indexOf(step)
    const prev = STEP_ORDER[idx - 1]
    // eslint-disable-next-line no-alert
    alert(`请先完成 ${prev}`)
    return
  }
  emit('change', step)
}

function stepStatus(step: { is_completed: boolean; is_active: boolean; is_unlocked: boolean }): 'success' | 'process' | 'wait' | 'error' {
  if (step.is_completed) return 'success'
  if (step.is_active) return 'process'
  if (step.is_unlocked) return 'wait'
  return 'error'
}
</script>

<template>
  <div class="ncr-stepper">
    <el-steps direction="vertical" :active="steps.findIndex((s) => s.is_active) + 1" finish-status="success">
      <el-step
        v-for="s in steps"
        :key="s.step"
        :title="s.title"
        :description="s.is_completed ? '已完成' : s.description"
        :status="stepStatus(s)"
        @click="onClick(s.step)"
        style="cursor: pointer"
      />
    </el-steps>
  </div>
</template>

<style scoped>
.ncr-stepper {
  border-right: 1px solid var(--hairline, #e5e7eb);
  padding-right: 12px;
}
</style>