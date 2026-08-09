<script setup lang="ts">
// DStepFormD6Verify —— D6 效果验证（Phase 5 05-03 Task 2，CONTEXT §D-20 + §D-11 D6 必填）。
//
// 设计要点：
//   - Conclusion textarea + VerificationRecord el-select 远程搜索
//   - 远程搜索调 testrecordApi.listTestRecordsByBatch（强 batch 限定，服务层兜底）
//   - 自定义 filter：sample_no / id / result 三字段命中（filterTestRecords 纯函数）
//   - catch 40057（ErrNcrNoVerificationRecord）禁用 submit
//   - 保存：先 updateVerificationRecord 再 updateStep D6
//
// 依赖：Element Plus + ncrApi + testrecordApi + ElMessage + filterTestRecords helper
import { computed, onMounted, ref, watch } from 'vue'
import { ElMessage } from 'element-plus'
import * as ncrApi from '@/api/ncr'
import { NCR_CODES } from '@/api/ncr'
import * as testrecordApi from '@/api/testrecord'
import { useNcrStore } from '@/stores/ncr'
import { filterTestRecords, type TestRecordLite } from './_dstep-helpers'
import type { NcrDetail } from '@/api/ncr'

const props = defineProps<{
  ncrId: number
  ncr?: NcrDetail | null
}>()

const emit = defineEmits<{
  (e: 'saved'): void
}>()

const ncr = useNcrStore()

const form = ref<{ conclusion: string; verification_record_id: number | null }>({
  conclusion: '',
  verification_record_id: null,
})

const remoteOptions = ref<TestRecordLite[]>([])
const loading = ref(false)
const loaded = ref(false)
const submitting = ref(false)

async function remoteSearch(keyword: string): Promise<void> {
  const batchId = props.ncr?.batch_id ?? ncr.currentNcr?.batch_id
  if (!batchId) {
    ElMessage.warning('该 NCR 未关联批次，无法远程搜索 TestRecord')
    return
  }
  loading.value = true
  try {
    const env = await testrecordApi.listTestRecordsByBatch(batchId)
    const items = (env.data?.items || []).map((r) => ({
      id: r.id,
      sample_no: r.sample_no,
      result: r.result,
      batch_id: r.batch_id,
    }))
    remoteOptions.value = filterTestRecords(items, keyword)
    loaded.value = true
  } catch (e) {
    remoteOptions.value = []
  } finally {
    loading.value = false
  }
}

async function loadExisting(): Promise<void> {
  // 加载已有 D6 step（Conclusion）
  try {
    const env = await ncrApi.listSteps(props.ncrId)
    const d6 = (env.data || []).find((s) => s.step === 'D6')
    if (d6) {
      form.value.conclusion = d6.conclusion || ''
    }
  } catch (e) {
    // 失败忽略
  }
  // 已有 verification_record_id
  if (props.ncr?.verification_record_id) {
    form.value.verification_record_id = props.ncr.verification_record_id
  } else if (ncr.currentNcr?.verification_record_id) {
    form.value.verification_record_id = ncr.currentNcr.verification_record_id
  }
  // 预加载远程选项（展示在 dropdown 列表）
  await remoteSearch('')
}

const canSubmit = computed(
  () => form.value.conclusion.trim().length > 0 && form.value.verification_record_id !== null
)

async function onSubmit(): Promise<void> {
  if (!canSubmit.value) {
    ElMessage.warning('请填写结论 + 选择验证记录')
    return
  }
  submitting.value = true
  try {
    await ncrApi.updateVerificationRecord(props.ncrId, {
      record_id: form.value.verification_record_id!,
    })
    await ncrApi.updateStep(props.ncrId, 'D6', {
      content: '',
      conclusion: form.value.conclusion,
    })
    ElMessage.success('D6 已保存')
    emit('saved')
  } catch (e: unknown) {
    const err = e as { code?: number; message?: string }
    // CR-04: NoVerificationRecord = 10061 (was 10057 = NoLeader).
    if (err.code === NCR_CODES.NoVerificationRecord || /verification|验证/i.test(err.message || '')) {
      ElMessage.error('请选择同批次的有效检验记录')
    }
    // 其他错误由 http interceptor 弹
  } finally {
    submitting.value = false
  }
}

watch(
  () => props.ncr,
  () => loadExisting(),
  { deep: true }
)

onMounted(loadExisting)
</script>

<template>
  <div class="dstep-form-d6">
    <h3>D6 效果验证</h3>

    <el-form label-width="120px" style="max-width: 720px">
      <el-form-item label="验证记录" required>
        <el-select
          v-model="form.verification_record_id"
          filterable
          :remote="true"
          :remote-method="remoteSearch"
          :loading="loading"
          placeholder="输入关键字过滤（sample_no / id / result）"
          style="width: 100%"
        >
          <el-option
            v-for="r in remoteOptions"
            :key="r.id"
            :label="`REC-${r.id} · ${r.sample_no}${r.result ? ' · ' + r.result : ''}`"
            :value="r.id"
          />
          <template #empty>
            <span v-if="loaded">暂无同批次检验记录</span>
            <span v-else>加载中…</span>
          </template>
        </el-select>
        <div class="hint">仅显示同批次（batch_id）TestRecord；服务层强校验存在性 + 同 batch（Pitfall #9）</div>
      </el-form-item>

      <el-form-item label="结论" required>
        <el-input
          v-model="form.conclusion"
          type="textarea"
          :rows="4"
          placeholder="如 新检验记录全部 OK / 不良率从 7.7% 降至 0.3%"
          maxlength="2000"
          show-word-limit
        />
      </el-form-item>

      <div class="form-footer">
        <el-button type="primary" :disabled="!canSubmit" :loading="submitting" @click="onSubmit">
          保存 D6
        </el-button>
      </div>
    </el-form>
  </div>
</template>

<style scoped>
.dstep-form-d6 {
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.dstep-form-d6 h3 {
  margin: 0;
  font-size: 16px;
  font-weight: 600;
  color: var(--ink-900, #111827);
}
.hint {
  font-size: 12px;
  color: var(--ansi-grey-500, #6B7280);
  margin-top: 4px;
}
.form-footer {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
}
</style>