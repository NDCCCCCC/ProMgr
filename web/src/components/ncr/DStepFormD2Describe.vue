<script setup lang="ts">
// DStepFormD2Describe —— D2 5W2H 描述问题（Phase 5 05-03 Task 1，CONTEXT §D-11 D2 必填 What/When/Where）。
//
// 设计要点：
//   - 7 字段 el-form：What / When / Where / Why / Who / How / How much
//   - 必填：What / When / Where 三项（D-11 硬约束）
//   - 提交 Content 序列化为多行字符串（service 层不解析 Content，按前缀渲染；本组件用 5W2H: 前缀）
//   - 已有 Content（D1 提交过）→ 解析回填到 form（容错：缺失则空）
//
// 依赖：Element Plus + ncrApi + ElMessage
import { onMounted, reactive, ref } from 'vue'
import { ElMessage } from 'element-plus'
import * as ncrApi from '@/api/ncr'
import type { NcrStep } from '@/api/ncr'

const props = defineProps<{
  ncrId: number
  ncrTitle?: string
}>()

const emit = defineEmits<{
  (e: 'saved'): void
}>()

const form = reactive({
  what: '',
  when: '',
  where: '',
  why: '',
  who: '',
  how: '',
  how_much: '',
})

const submitting = ref(false)
const loading = ref(false)

// 从 ncr_steps Content 字符串解析已有 5W2H（content 形如 "5W2H:\n What: ...\n When: ..."）
function parseExistingContent(content: string): void {
  if (!content || !content.startsWith('5W2H:')) return
  const lines = content.split('\n')
  for (const line of lines) {
    const m = /^[\s]*(What|When|Where|Why|Who|How|How much):[\s]*(.*)$/i.exec(line)
    if (!m) continue
    const key = m[1].toLowerCase().replace(' ', '_')
    const value = m[2] || ''
    if (key === 'what') form.what = value
    else if (key === 'when') form.when = value
    else if (key === 'where') form.where = value
    else if (key === 'why') form.why = value
    else if (key === 'who') form.who = value
    else if (key === 'how') form.how = value
    else if (key === 'how_much') form.how_much = value
  }
}

async function loadStep(): Promise<void> {
  loading.value = true
  try {
    const env = await ncrApi.listSteps(props.ncrId)
    const d2 = (env.data || []).find((s: NcrStep) => s.step === 'D2')
    if (d2?.content) parseExistingContent(d2.content)
  } catch (e) {
    // 失败回退到空表单
  } finally {
    loading.value = false
  }
}

async function onSubmit(): Promise<void> {
  if (!form.what.trim() || !form.when.trim() || !form.where.trim()) {
    ElMessage.warning('请完整填写 5W2H 的 What / When / Where')
    return
  }
  submitting.value = true
  try {
    const content = [
      '5W2H:',
      ` What: ${form.what}`,
      ` When: ${form.when}`,
      ` Where: ${form.where}`,
      ` Why: ${form.why}`,
      ` Who: ${form.who}`,
      ` How: ${form.how}`,
      ` How much: ${form.how_much}`,
    ].join('\n')
    await ncrApi.updateStep(props.ncrId, 'D2', { content })
    ElMessage.success('D2 已保存')
    emit('saved')
  } catch (e) {
    // http interceptor 已弹
  } finally {
    submitting.value = false
  }
}

onMounted(loadStep)
</script>

<template>
  <div class="dstep-form-d2" v-loading="loading">
    <h3>D2 描述问题（5W2H）</h3>

    <el-form label-width="100px" style="max-width: 720px">
      <el-form-item label="标题" v-if="ncrTitle">
        <el-input :model-value="ncrTitle" disabled />
      </el-form-item>

      <el-form-item label="What（何事）" required>
        <el-input v-model="form.what" placeholder="出了什么问题？" maxlength="200" show-word-limit />
      </el-form-item>

      <el-form-item label="When（何时）" required>
        <el-input v-model="form.when" placeholder="如 2026-08-08 上午" maxlength="200" show-word-limit />
      </el-form-item>

      <el-form-item label="Where（何地）" required>
        <el-input v-model="form.where" placeholder="如 SMT-3 线位 #5" maxlength="200" show-word-limit />
      </el-form-item>

      <el-form-item label="Why（为何）">
        <el-input v-model="form.why" type="textarea" :rows="2" placeholder="初步原因（可空）" maxlength="500" show-word-limit />
      </el-form-item>

      <el-form-item label="Who（何人）">
        <el-input v-model="form.who" placeholder="如 张三 / 工号 10086" maxlength="200" show-word-limit />
      </el-form-item>

      <el-form-item label="How（如何）">
        <el-input v-model="form.how" type="textarea" :rows="2" placeholder="如何发现 / 复现路径" maxlength="500" show-word-limit />
      </el-form-item>

      <el-form-item label="How much（多少）">
        <el-input v-model="form.how_much" placeholder="如 23/300 不良（占比 7.7%）" maxlength="200" show-word-limit />
      </el-form-item>

      <div class="form-footer">
        <el-button type="primary" :loading="submitting" @click="onSubmit">保存 D2</el-button>
      </div>
    </el-form>
  </div>
</template>

<style scoped>
.dstep-form-d2 {
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.dstep-form-d2 h3 {
  margin: 0;
  font-size: 16px;
  font-weight: 600;
  color: var(--ink-900, #111827);
}
.form-footer {
  margin-top: 8px;
  display: flex;
  justify-content: flex-end;
  gap: 8px;
}
</style>