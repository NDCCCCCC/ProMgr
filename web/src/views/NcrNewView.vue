<script setup lang="ts">
// NcrNewView —— NCR 创建页（Phase 5 05-02 Task 2，CONTEXT §D-01 + §D-03 + §D-04 + §D-38）。
//
// 单入口（CR-03：手动开单入口 B 已移除——后端 HandleCreateNcr 强制 record_id+item_id，
// 入口 B 永远 422，与 UI 自相矛盾）：
//   - 唯一路径：URL /ncrs/new?record=R&item=I（从 TestRecord 详情页 NG 行「生成异常单」
//     跳入）。onMounted 用 parseHandoffFromQuery(route.query) 纯函数解析 URL，
//     预填并 disabled 5 项自动携带字段（D-03：batch/task/record/item/defect 不可改）。
//   - 缺 record/item 时给明确提示「请从检验记录 NG 行进入」，提交按钮禁用。
//
// **不引** `@/api/testrecord` —— Phase 3 资产，本 plan v1 不依赖（[Fix 2.2]）。
import { computed, onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { parseHandoffFromQuery, createNcr } from '@/api/ncr'
import { listDefectCategories, type DictDefectCategory } from '@/api/dict'
import type { HandoffFields, NcrSeverity } from '@/api/ncr'

const route = useRoute()
const router = useRouter()

// —— 表单字段 ——
const form = reactive({
  // 自动携带 5 项（入口 A 下预填并 disabled；入口 B 下可编辑）
  batch_id: undefined as number | undefined,
  task_id: undefined as number | undefined,
  record_id: undefined as number | undefined,
  item_id: undefined as number | undefined,
  defect_code: '',
  severity: 'major' as NcrSeverity,
  // 手动补 5 项
  title: '',
  description: '',
  owner_id: undefined as number | undefined,
  due_at: '',
  reported_by_id: undefined as number | undefined,
})

// 入口 A 判定（[Fix 2.2]：纯函数解析 + 双 ID 都拿到）
const fromNg = ref(false)
const handoffSource = ref<HandoffFields | null>(null)

const defectCategories = ref<DictDefectCategory[]>([])

const submitting = ref(false)

const defectName = computed(() => {
  if (!form.defect_code) return ''
  const found = defectCategories.value.find((c) => c.code === form.defect_code)
  return found ? found.name : ''
})

const SEVERITY_OPTIONS = [
  { value: 'critical', label: '严重' },
  { value: 'major', label: '主要' },
  { value: 'minor', label: '次要' },
] as const

onMounted(async () => {
  // 入口 A：URL query 纯函数解析（**无网络请求**，Phase 3 资产不依赖）
  const handoff = parseHandoffFromQuery(route.query as Record<string, unknown>)
  handoffSource.value = handoff
  fromNg.value = handoff.record_id != null && handoff.item_id != null

  if (handoff.batch_id !== undefined) form.batch_id = handoff.batch_id
  if (handoff.task_id !== undefined) form.task_id = handoff.task_id
  if (handoff.record_id !== undefined) form.record_id = handoff.record_id
  if (handoff.item_id !== undefined) form.item_id = handoff.item_id
  if (handoff.defect_code) form.defect_code = handoff.defect_code

  // 字典加载（失败退化显示裸 defect_code，不阻塞开单）
  try {
    const env = await listDefectCategories()
    defectCategories.value = env.data?.items || []
  } catch (e) {
    // eslint-disable-next-line no-console
    console.warn('listDefectCategories failed, fall back to raw code:', e)
    defectCategories.value = []
  }
})

async function onSubmit(): Promise<void> {
  if (!fromNg.value || !form.record_id || !form.item_id) {
    // CR-03: NCR 必须派生自 NG 检验项（D-03）。入口 B 移除后这是唯一前置条件。
    ElMessage.warning('请从检验记录 NG 行进入（NCR 必须派生自一条 NG 检验项）')
    return
  }
  if (!form.title.trim()) {
    ElMessage.warning('标题为必填')
    return
  }
  submitting.value = true
  try {
    const env = await createNcr({
      title: form.title.trim(),
      description: form.description.trim() || undefined,
      severity: form.severity,
      record_id: form.record_id ?? null,
      item_id: form.item_id ?? null,
      batch_id: form.batch_id ?? null,
      task_id: form.task_id ?? null,
      defect_code: form.defect_code || undefined,
      owner_id: form.owner_id ?? null,
      reported_by_id: form.reported_by_id ?? null,
      due_at: form.due_at || null,
    })
    ElMessage.success(`NCR ${env.data.code} 已创建`)
    // [D-04] 跳详情页，默认 D-step = D1
    router.push(`/ncrs/${env.data.id}?d=D1`)
  } catch (e) {
    // http interceptor 已弹 ElMessage
  } finally {
    submitting.value = false
  }
}

function onCancel(): void {
  router.push('/ncrs')
}
</script>

<template>
  <div class="ncr-new-view">
    <h2 class="title">新建异常单</h2>

    <!-- 无 handoff 提示（CR-03：D-03 要求 NCR 必须从检验记录派生） -->
    <el-alert
      v-if="!fromNg"
      type="warning"
      :closable="false"
      title="请从检验记录 NG 行进入"
      description="NCR 必须从一条 NG 检验项一键派生（D-03：batch/task/record/item/defect 自动携带且不可改）。请到 TestRecord 详情页对 NG 行点「生成异常单」，再从跳转链接进入本页。"
      style="margin-bottom: 16px"
    />

    <!-- 入口 A 提示（从 NG 跳转时显示） -->
    <el-alert
      v-if="fromNg"
      type="success"
      :closable="false"
      :title="`已携带 NG 上下文：TestRecord#${form.record_id} / Item#${form.item_id}`"
      description="以下 5 项已自动带（不可改）；请手动补 title（必填）/ description / owner_id / due_at / reported_by_id。"
      style="margin-bottom: 16px"
    />

    <el-form label-width="120px" style="max-width: 720px">
      <!-- 5 项自动携带（CR-03/D-03：始终 disabled，由检验记录派生不可改） -->
      <el-form-item label="所属批次">
        <el-input-number v-model="form.batch_id" disabled :min="0" />
      </el-form-item>
      <el-form-item label="所属工单">
        <el-input-number v-model="form.task_id" disabled :min="0" />
      </el-form-item>
      <el-form-item label="关联检验记录">
        <el-input-number v-model="form.record_id" disabled :min="0" />
      </el-form-item>
      <el-form-item label="关联检验项">
        <el-input-number v-model="form.item_id" disabled :min="0" />
      </el-form-item>
      <el-form-item label="不良分类">
        <el-input
          v-model="form.defect_code"
          disabled
          placeholder="如 ELECTRICAL-VOLT"
        >
          <template #append v-if="defectName">{{ defectName }}</template>
        </el-input>
        <div v-if="defectName" class="defect-hint">字典：{{ defectName }}</div>
      </el-form-item>
      <el-form-item label="严重度">
        <el-select v-model="form.severity" style="width: 200px">
          <el-option v-for="o in SEVERITY_OPTIONS" :key="o.value" :value="o.value" :label="o.label" />
        </el-select>
      </el-form-item>

      <el-divider />

      <!-- 5 项手动补 -->
      <el-form-item label="标题" required>
        <el-input v-model="form.title" placeholder="如 主板电压偏高" maxlength="200" show-word-limit />
      </el-form-item>
      <el-form-item label="问题描述">
        <el-input v-model="form.description" type="textarea" :rows="3" placeholder="5W2H 描述：What / When / Where / Who / Why / How / How many" />
      </el-form-item>
      <el-form-item label="负责人 ID">
        <el-input-number v-model="form.owner_id" :min="0" />
      </el-form-item>
      <el-form-item label="上报人 ID">
        <el-input-number v-model="form.reported_by_id" :min="0" />
      </el-form-item>
      <el-form-item label="截止日期">
        <el-input v-model="form.due_at" placeholder="如 2026-08-30（可选）" />
      </el-form-item>

      <div class="form-footer">
        <el-button @click="onCancel">放弃编辑</el-button>
        <el-button type="primary" :disabled="!fromNg" :loading="submitting" @click="onSubmit">
          提交创建
        </el-button>
      </div>
    </el-form>
  </div>
</template>

<style scoped>
.ncr-new-view {
  max-width: 900px;
}
.title {
  margin: 0 0 16px 0;
  font-size: 18px;
  font-weight: 600;
  color: var(--ink-900, #111827);
}
.defect-hint {
  font-size: 12px;
  color: var(--ansi-grey-500, #6B7280);
  margin-top: 4px;
}
.form-footer {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
  margin-top: 16px;
}
</style>
