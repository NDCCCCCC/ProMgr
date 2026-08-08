<script setup lang="ts">
// DStepFormD4Fishbone —— D4 鱼骨录入（Phase 5 05-03 Task 1，CONTEXT §D-12 + §D-13 + §D-15 + §D-11 D4 必填）。
//
// 设计要点：
//   - 嵌入 FishboneDiagram（05-02）+ NcrCauseDialog（弹大骨 dialog）
//   - 大骨端点 click → dialogVisible=true + dialogCategory=cat
//   - cause 列表来自 props.causes（ncrStore.currentNcr.causes）
//   - 「✓ D4 必填已满足」计算属性：causes.length >= 1 AND causes.some(c => c.is_root) AND causes.some(c => c.level >= 2)
//   - 保存 D4 step → PUT /ncrs/:id/steps/D4（Content = '5M1E 根因已录入'，Conclusion = '已勾选 N 项根本原因'）
//
// 依赖：Element Plus + ncrApi + ncrStore + FishboneDiagram + NcrCauseDialog
import { computed, ref } from 'vue'
import { ElMessage } from 'element-plus'
import * as ncrApi from '@/api/ncr'
import { useNcrStore } from '@/stores/ncr'
import FishboneDiagram from './FishboneDiagram.vue'
import NcrCauseDialog from './NcrCauseDialog.vue'
import type { NcrCause, NcrCauseCategory } from '@/api/ncr'

const props = defineProps<{
  ncrId: number
  causes?: NcrCause[]
}>()

const emit = defineEmits<{
  (e: 'saved'): void
}>()

const ncr = useNcrStore()

const dialogVisible = ref(false)
const dialogCategory = ref<NcrCauseCategory>('man')
const submitting = ref(false)

// cause 数据：优先 ncr.currentNcr.causes，props 兜底
const causes = computed<NcrCause[]>(() => props.causes || ncr.currentNcr?.causes || [])

// D4 必填已满足（D-11）：≥1 cause + ≥1 is_root + ≥1 level≥2
const d4Satisfied = computed(() => {
  const list = causes.value
  return list.length >= 1 && list.some((c) => c.is_root) && list.some((c) => c.level >= 2)
})

const rootCauseCount = computed(() => causes.value.filter((c) => c.is_root).length)

// —— FishboneDiagram 事件 ——
function onAddCause(payload: { category: NcrCauseCategory; content: string }): void {
  dialogCategory.value = payload.category
  dialogVisible.value = true
}

async function onToggleRoot(causeId: number): Promise<void> {
  try {
    await ncr.toggleRoot(causeId)
  } catch (e) {
    // http interceptor 已弹
  }
}

async function onDeleteCause(causeId: number): Promise<void> {
  try {
    await ncr.deleteCause(causeId)
    ElMessage.success('已删除')
  } catch (e) {
    // http interceptor 已弹
  }
}

function onDialogSubmitted(): void {
  // NcrCauseDialog 内部已串行 addCause + toggleRoot；emit submitted 后我们刷新一次
  dialogVisible.value = false
  // 触发父级 reload 让 causes 重新拉（ncrStore 内部 snapshot 模式自动 reload）
  emit('saved')
}

async function onSaveD4Step(): Promise<void> {
  if (!d4Satisfied.value) {
    ElMessage.warning('D4 必填项未满足（需 ≥1 cause + ≥1 is_root + ≥1 level≥2）')
    return
  }
  submitting.value = true
  try {
    await ncrApi.updateStep(props.ncrId, 'D4', {
      content: '5M1E 根因已录入',
      conclusion: `已勾选 ${rootCauseCount.value} 项根本原因`,
    })
    ElMessage.success('D4 已保存')
    emit('saved')
  } catch (e) {
    // http interceptor 已弹
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <div class="dstep-form-d4">
    <h3>D4 根本原因（鱼骨图 + 5Why + 根因勾选）</h3>

    <FishboneDiagram
      :causes="causes"
      @add-cause="onAddCause"
      @toggle-root="onToggleRoot"
      @delete-cause="onDeleteCause"
    />

    <div class="d4-status" :class="{ satisfied: d4Satisfied }">
      <el-tag v-if="d4Satisfied" type="success">✓ D4 必填已满足</el-tag>
      <el-tag v-else type="warning">⚠ D4 必填未满足</el-tag>
      <span class="hint">
        需要 ≥1 个原因 + ≥1 个 ROOT CAUSE + ≥1 个 5Why 子项（level≥2）
        （当前：{{ causes.length }} 个原因 / {{ rootCauseCount }} 个根因 /
        {{ causes.filter(c => c.level >= 2).length }} 个 5Why 子项）
      </span>
    </div>

    <div class="form-footer">
      <el-button type="primary" :disabled="!d4Satisfied" :loading="submitting" @click="onSaveD4Step">
        保存 D4 步骤
      </el-button>
    </div>

    <NcrCauseDialog
      v-model="dialogVisible"
      :category="dialogCategory"
      :ncr-id="ncrId"
      @submitted="onDialogSubmitted"
    />
  </div>
</template>

<style scoped>
.dstep-form-d4 {
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.dstep-form-d4 h3 {
  margin: 0;
  font-size: 16px;
  font-weight: 600;
  color: var(--ink-900, #111827);
}
.d4-status {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 12px;
  background: var(--ansi-grey-100, #F3F4F6);
  border-radius: 2px;
}
.d4-status.satisfied {
  background: var(--ansi-green-100, #d1fae5);
}
.d4-status .hint {
  font-size: 12px;
  color: var(--ansi-grey-700, #374151);
}
.form-footer {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
}
</style>