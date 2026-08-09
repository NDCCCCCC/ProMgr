<script setup lang="ts">
// DStepFormD8Close —— D8 结案沉淀（Phase 5 05-03 Task 2，CONTEXT §D-11 D8 必填 Conclusion + §D-30 SinkToLibrary）。
//
// 设计要点：
//   - Conclusion textarea（必填，D-11）
//   - 「结案并沉淀到问题库」按钮 v-perm ncr:close（admin only）
//   - 提交 → POST /ncrs/:id/close（自动触发 service.SinkToLibrary，幂等）
//   - catch 10054/10051（前置校验失败）显示「请先完成 X」
//
// 依赖：Element Plus + ncrApi + ElMessage
import { onMounted, ref } from 'vue'
import { ElMessage } from 'element-plus'
import * as ncrApi from '@/api/ncr'
import { NCR_CODES, type NcrStep } from '@/api/ncr'

const props = defineProps<{
  ncrId: number
}>()

const emit = defineEmits<{
  (e: 'saved'): void
}>()

const conclusion = ref('')
const submitting = ref(false)
const loading = ref(false)

async function loadExisting(): Promise<void> {
  loading.value = true
  try {
    const env = await ncrApi.listSteps(props.ncrId)
    const d8 = (env.data || []).find((s: NcrStep) => s.step === 'D8')
    if (d8) {
      conclusion.value = d8.conclusion || ''
    }
  } catch (e) {
    // 失败回退
  } finally {
    loading.value = false
  }
}

const canSubmit = () => conclusion.value.trim().length > 0

async function onSubmit(): Promise<void> {
  if (!canSubmit()) {
    ElMessage.warning('请填写结案结论')
    return
  }
  submitting.value = true
  try {
    await ncrApi.closeNcr(props.ncrId, { conclusion: conclusion.value })
    ElMessage.success('已结案并沉淀到问题库')
    emit('saved')
  } catch (e: unknown) {
    const err = e as { code?: number; message?: string }
    // CR-04: NoRootCause = 10058 (was 10054 = NotFound); InvalidStatus = 10055
    // (was 10051 = TestParamCodeConflict). Match the real server messages
    // 'D4 必填：至少 1 个根本原因' and '状态机非法跳转'.
    if (err.code === NCR_CODES.NoRootCause || /root cause|根因/i.test(err.message || '')) {
      ElMessage.error('请先完成 D4 根本原因录入')
    } else if (err.code === NCR_CODES.InvalidStatus || /非法跳转|状态机|status/i.test(err.message || '')) {
      ElMessage.error('当前状态不允许结案，请先推进至 corrective')
    } else {
      // http interceptor 已弹通用 ElMessage
    }
  } finally {
    submitting.value = false
  }
}

onMounted(loadExisting)
</script>

<template>
  <div class="dstep-form-d8" v-loading="loading">
    <h3>D8 结案</h3>
    <p class="hint">结案后系统将自动沉淀该 NCR 至问题库（幂等，重复点击安全）。</p>

    <el-form label-width="100px" style="max-width: 720px">
      <el-form-item label="结案结论" required>
        <el-input
          v-model="conclusion"
          type="textarea"
          :rows="6"
          placeholder="如 问题已闭环，PCA 措施已落地，后续按 SOP v2.3 执行"
          maxlength="2000"
          show-word-limit
        />
      </el-form-item>

      <div class="form-footer">
        <el-button
          v-perm="'ncr:close'"
          type="primary"
          :disabled="!canSubmit()"
          :loading="submitting"
          @click="onSubmit"
        >
          结案并沉淀到问题库
        </el-button>
      </div>
    </el-form>
  </div>
</template>

<style scoped>
.dstep-form-d8 {
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.dstep-form-d8 h3 {
  margin: 0;
  font-size: 16px;
  font-weight: 600;
  color: var(--ink-900, #111827);
}
.hint {
  margin: 0 0 8px 0;
  font-size: 12px;
  color: var(--ansi-grey-500, #6B7280);
}
.form-footer {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
}
</style>