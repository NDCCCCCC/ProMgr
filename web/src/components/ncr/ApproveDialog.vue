<script setup lang="ts">
// ApproveDialog —— 处置会签 dialog（Phase 5 05-03 Task 2，CONTEXT §D-22 + §D-24）。
//
// 设计要点：
//   - props {modelValue: boolean, ncrId: number}
//   - emit update:modelValue + signed
//   - form: disposition 6 选 1（rework/repair/use_as_is/scrap/return/undecided）+ sign_note textarea
//   - 提交 → ncrApi.approveNcr → status pending_disposition → corrective + signed_by/signed_at 写入
//   - catch 10059 (ErrNcrAlreadySigned) → ElMessage「已签核，不可重复签」
//
// 依赖：Element Plus + ncrApi + ElMessage
import { ref } from 'vue'
import { ElMessage } from 'element-plus'
import * as ncrApi from '@/api/ncr'
import { NCR_CODES, type NcrDisposition } from '@/api/ncr'

const props = defineProps<{
  modelValue: boolean
  ncrId: number
}>()

const emit = defineEmits<{
  (e: 'update:modelValue', v: boolean): void
  (e: 'signed'): void
}>()

const DISPOSITION_OPTIONS: Array<{ value: NcrDisposition; label: string }> = [
  { value: 'rework', label: '返工 rework' },
  { value: 'repair', label: '返修 repair' },
  { value: 'use_as_is', label: '让步使用 use_as_is' },
  { value: 'scrap', label: '报废 scrap' },
  { value: 'return', label: '退货 return' },
  { value: 'undecided', label: '待决议 undecided' },
]

const form = ref<{ disposition: NcrDisposition; sign_note: string }>({
  disposition: 'rework',
  sign_note: '',
})
const submitting = ref(false)

function resetForm(): void {
  form.value = { disposition: 'rework', sign_note: '' }
}

async function onSubmit(): Promise<void> {
  submitting.value = true
  try {
    await ncrApi.approveNcr(props.ncrId, {
      disposition: form.value.disposition,
      sign_note: form.value.sign_note || undefined,
    })
    ElMessage.success('签核完成，状态推进至 corrective')
    emit('signed')
    emit('update:modelValue', false)
    resetForm()
  } catch (e: unknown) {
    const err = e as { code?: number; message?: string }
    // CR-04: AlreadySigned = 10063 (was hardcoded 10059 = NoWhy5). Match the
    // actual server message '处置会签已签核，不可重复签'.
    if (err.code === NCR_CODES.AlreadySigned || /已签|签核|signed/i.test(err.message || '')) {
      ElMessage.error('已签核，不可重复签')
    } else {
      // http interceptor 已弹通用 ElMessage
    }
  } finally {
    submitting.value = false
  }
}

function onCancel(): void {
  emit('update:modelValue', false)
  resetForm()
}
</script>

<template>
  <el-dialog
    :model-value="modelValue"
    title="处置会签"
    width="560px"
    :close-on-click-modal="false"
    @update:model-value="emit('update:modelValue', $event)"
  >
    <el-form label-width="100px">
      <el-form-item label="处置决议" required>
        <el-radio-group v-model="form.disposition">
          <el-radio
            v-for="o in DISPOSITION_OPTIONS"
            :key="o.value"
            :label="o.value"
            style="display: block; margin-bottom: 8px"
          >
            {{ o.label }}
          </el-radio>
        </el-radio-group>
      </el-form-item>

      <el-form-item label="签核意见">
        <el-input
          v-model="form.sign_note"
          type="textarea"
          :rows="3"
          placeholder="选填：处置依据 / 后续行动"
          maxlength="500"
          show-word-limit
        />
      </el-form-item>

      <el-alert
        type="info"
        :closable="false"
        title="签核后状态：pending_disposition → corrective"
        description="签核记录（signed_by_id / signed_at）将写入 NCR；v1 单人签核即可推进，签核后不可撤销。"
        style="margin-top: 8px"
      />
    </el-form>

    <template #footer>
      <el-button @click="onCancel">取消</el-button>
      <el-button type="primary" :loading="submitting" @click="onSubmit">确认签核</el-button>
    </template>
  </el-dialog>
</template>

<style scoped>
.el-radio {
  margin-right: 0;
}
</style>