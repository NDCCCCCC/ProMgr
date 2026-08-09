<!--
  TestRecordFormView —— 动态检验表单 + 提交（03-03 Task 2，INSP-02..07）。

  核心要点：
    - <el-form :prop="`items.${index}.param_id`"> 模板字面量下标路径（PITFALLS §8 + D-07）
    - :key="row.uid" 稳定行 key（D-07）
    - numeric = 闭区间 [LSL, USL] 自判；text/enum/bool = 人工 radio OK/NG/NA
    - NG 行：3px 红边 + 不良分类弹窗（D-15 阻塞但可放弃）
    - 提交链 = create主单 → confirm 附件（attachment store.done）→ 失败保留 rows
    - 成功 → toast「检验记录 {record_id} 已保存并锁定」+ 跳详情

  D-07: dynamic :prop + stable :key —— 不可用 :key="index"
-->
<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, type FormInstance, type FormRules } from 'element-plus'
import { CircleCheckFilled, CircleCloseFilled, QuestionFilled, Close, Plus, WarningFilled } from '@element-plus/icons-vue'
import { useTestRecordStore } from '@/stores/testRecord'
import { useAttachmentStore } from '@/stores/attachment'
import { listTestParams, type TestParam } from '@/api/testparam'
import { getBatchDetail } from '@/api/batch'
import type { Judgement, SubmitRecordPayload } from '@/api/testrecord'
import DefectCodeDialog from '@/components/test/DefectCodeDialog.vue'
import AttachmentUploader from '@/components/attachment/AttachmentUploader.vue'

const route = useRoute()
const router = useRouter()
const recordStore = useTestRecordStore()
const attachmentStore = useAttachmentStore()

// —— 路由入参 ——
const taskId = computed(() => Number(route.query.task_id ?? route.params.task_id ?? 0))
const batchId = computed(() => Number(route.query.batch_id ?? 0))

// —— form state ——
const formRef = ref<FormInstance>()
const submitting = ref(false)
const form = reactive({
  sample_no: '',
  remark: '',
  items: [] as ItemRow[]
})

// 检验行 —— stable uid + 各项字段
interface ItemRow {
  uid: string
  param_id: number | null
  param: TestParam | null
  value_num: number | null
  value_text: string
  manual_judgement: Judgement | null
  judgement: Judgement
  defect_code: string
  defect_note: string
  showDefectDialog: boolean
}

function uid() {
  return 'r_' + Math.random().toString(36).slice(2, 10)
}

function newRow(): ItemRow {
  return {
    uid: uid(),
    param_id: null,
    param: null,
    value_num: null,
    value_text: '',
    manual_judgement: null,
    judgement: 'TBD',
    defect_code: '',
    defect_note: '',
    showDefectDialog: false
  }
}

// —— param 列表（双层合并）——
// 注意：listTestParams 需要的是 product_id（产品级参数覆盖全局），
// 表单只有 batchId，必须先反查批次拿到 product_id 再加载参数。
// 早期版本错把 batchId 当 product_id 传，导致产品级参数全部丢失（WR-01）。
const paramOptions = ref<TestParam[]>([])
async function loadParams() {
  try {
    if (!batchId.value) {
      paramOptions.value = []
      return
    }
    const batchEnv = await getBatchDetail(batchId.value)
    const productId = batchEnv.data.batch.product_id
    const env = await listTestParams({ product_id: productId })
    paramOptions.value = env.data.items ?? []
  } catch (e) {
    paramOptions.value = []
  }
}

// —— 增删行 ——
function addRow() {
  form.items.push(newRow())
  recordStore.setDirty(true)
}
function removeRow(idx: number) {
  form.items.splice(idx, 1)
  recordStore.setDirty(true)
}

// —— param 选择变化 ——
function onParamChange(row: ItemRow) {
  const p = paramOptions.value.find((x) => x.id === row.param_id) || null
  row.param = p
  // D-15：参数类型切换时清空另一字段（D-06/07）
  if (p && p.param_type !== 'number') {
    row.value_num = null
  } else if (p && p.param_type === 'number') {
    row.value_text = ''
  }
  rejudgeRow(row)
}

// —— 判定（client-side judge；后端 JudgeItem 是权威）——
function rejudgeRow(row: ItemRow) {
  if (!row.param) {
    row.judgement = 'TBD'
    return
  }
  const p = row.param
  if (p.param_type === 'number') {
    if (row.value_num === null || Number.isNaN(row.value_num) || !Number.isFinite(row.value_num)) {
      row.judgement = p.required ? 'TBD' : 'TBD'
    } else {
      const v = row.value_num
      const lowerOK = p.lsl === null || v >= p.lsl
      const upperOK = p.usl === null || v <= p.usl
      row.judgement = lowerOK && upperOK ? 'OK' : 'NG'
    }
  } else {
    // text / enum / bool → 人工判定
    if (row.manual_judgement) {
      row.judgement = row.manual_judgement
    } else if (row.value_text && row.value_text.trim() !== '') {
      // 有值无 manual → TBD（前端不自动判，后端会拒；UI 提示用户选 manual）
      row.judgement = 'TBD'
    } else {
      row.judgement = 'NA'
    }
  }
  recordStore.setDirty(true)
}

// —— 监听：value 变化触发重判 ——
function onValueChange(row: ItemRow) {
  rejudgeRow(row)
}

// —— 不良分类弹窗 ——
function openDefect(row: ItemRow) {
  row.showDefectDialog = true
}
function onDefectSubmit(row: ItemRow, payload: { defect_code: string; defect_note: string }) {
  row.defect_code = payload.defect_code
  row.defect_note = payload.defect_note
  recordStore.setDirty(true)
}
function onDefectCancel(row: ItemRow) {
  // D-15 允许放弃；保持现有 defect_code 不变
}

// —— enum 选项拆分（param.options 用 | 分隔）——
function enumOptions(p: TestParam): string[] {
  if (!p.options) return []
  return p.options
    .split('|')
    .map((s) => s.trim())
    .filter((s) => s.length > 0)
}

// —— 校验规则 ——
const rules: FormRules = {
  sample_no: [{ required: true, message: '必填：样品编号 不能为空', trigger: 'blur' }],
  // items 校验通过 formRef.validate() 全表校验；el-form-item 动态 prop 路径
}

// —— spec 范围提示 ——
function specRangeText(p: TestParam | null): string {
  if (!p) return ''
  if (p.param_type !== 'number') return '-'
  if (p.lsl === null && p.usl === null) return '-'
  const lsl = p.lsl !== null ? p.lsl : '-∞'
  const usl = p.usl !== null ? p.usl : '+∞'
  return `[${lsl}, ${usl}]`
}

// —— 提交 ——
async function onSubmit() {
  if (!formRef.value) return
  // formRef.validate 全表校验（el-form 自动走 items.{index}.* 路径）
  const valid = await formRef.value.validate().catch(() => false)
  if (!valid) return
  if (form.items.length === 0) {
    ElMessage.warning('请至少添加一条检验项')
    return
  }
  if (taskId.value === 0 || batchId.value === 0) {
    ElMessage.error('路由参数缺失（task_id / batch_id）')
    return
  }

  // 收 done 附件 ID
  const attachmentIds = attachmentStore.done
    .map((q) => q.attachmentId)
    .filter((id): id is number => typeof id === 'number')

  const payload: SubmitRecordPayload = {
    batch_id: batchId.value,
    sample_no: form.sample_no,
    remark: form.remark,
    items: form.items.map((row) => ({
      param_id: row.param_id ?? 0,
      value_num: row.param?.param_type === 'number' ? row.value_num : null,
      value_text: row.param?.param_type !== 'number' ? row.value_text : '',
      manual_judgement:
        row.param && row.param.param_type !== 'number' ? row.manual_judgement : null,
      defect_code: row.defect_code,
      defect_note: row.defect_note
    })),
    attachment_ids: attachmentIds
  }

  submitting.value = true
  try {
    const result = await recordStore.submitRecord(taskId.value, payload)
    ElMessage.success(`检验记录 ${result.record_id} 已保存并锁定`)
    // 跳详情（详情路由由 03-03 Task 3 挂上）
    router.push(`/test-records/${result.record_id}`)
  } catch (e) {
    // 失败保留 rows（用户可调整后重提）；事务已整体回滚，附件物理文件不删（D-10）
    // 留 temp 态等 24h cron 清。toast 走 UI-SPEC §7.1 精确文案。
    const msg = e instanceof Error ? e.message : '提交失败'
    ElMessage.error(`保存失败：${msg}；附件已保留为临时态，请重试或联系管理员`)
  } finally {
    submitting.value = false
  }
}

function onCancel() {
  router.back()
}

onMounted(async () => {
  attachmentStore.reset()
  recordStore.reset()
  await loadParams()
  // 默认给一行
  form.items.push(newRow())
})

// —— 视觉辅助 ——
function judgementClass(j: Judgement) {
  return `judge judge--${j.toLowerCase()}`
}

const JudgementIcons = { OK: CircleCheckFilled, NG: CircleCloseFilled, NA: CircleCloseFilled, TBD: QuestionFilled }
</script>

<template>
  <div class="testrecord-form-view" v-loading="submitting">
    <div class="form-header">
      <div>
        <h2>新建检验记录</h2>
        <div class="subline">
          <span v-if="batchId">批次 ID: {{ batchId }}</span>
          <span v-if="taskId"> · 工单 ID: {{ taskId }}</span>
        </div>
      </div>
      <div class="actions">
        <el-button @click="onCancel">放弃编辑</el-button>
        <el-button type="primary" :loading="submitting" @click="onSubmit">保存检验记录</el-button>
      </div>
    </div>

    <el-form ref="formRef" :model="form" :rules="rules" label-width="120px" class="meta-form">
      <el-form-item label="样品编号" prop="sample_no">
        <el-input v-model="form.sample_no" placeholder="如 03" maxlength="64" />
      </el-form-item>
      <el-form-item label="备注">
        <el-input v-model="form.remark" type="textarea" :rows="2" placeholder="可选：检验环境 / 备注" />
      </el-form-item>
    </el-form>

    <div class="items-card">
      <div class="items-header">
        <span>检验项</span>
        <el-button type="primary" plain :icon="Plus" @click="addRow">添加检验项</el-button>
      </div>

      <div v-if="form.items.length === 0" class="empty-hint">尚无检验项，点击右上「添加检验项」开始</div>

      <div v-for="(row, index) in form.items" :key="row.uid" :class="['item-row', `item-row--${row.judgement.toLowerCase()}`]">
        <el-form
          :model="row"
          label-width="0"
          class="item-form"
          :inline="false"
        >
          <el-form-item
            label="检验项"
            :prop="`items.${index}.param_id`"
            :rules="[{ required: true, message: '必填：检验项 不能为空', trigger: 'change' }]"
            class="item-form__param"
          >
            <el-select
              v-model="row.param_id"
              placeholder="选择检验项"
              filterable
              @change="onParamChange(row)"
            >
              <el-option
                v-for="p in paramOptions"
                :key="p.id"
                :value="p.id"
                :label="`[${p.code}] ${p.name}`"
              />
            </el-select>
          </el-form-item>

          <el-form-item label="实测值" class="item-form__value">
            <!-- number -->
            <template v-if="row.param && row.param.param_type === 'number'">
              <el-input-number
                v-model="row.value_num"
                :precision="2"
                :step="0.01"
                :placeholder="`LSL=${row.param.lsl ?? '-∞'}, USL=${row.param.usl ?? '+∞'}`"
                @change="onValueChange(row)"
              />
            </template>
            <!-- enum -->
            <template v-else-if="row.param && row.param.param_type === 'enum'">
              <el-select v-model="row.value_text" placeholder="选择候选值" @change="onValueChange(row)">
                <el-option v-for="opt in enumOptions(row.param)" :key="opt" :value="opt" :label="opt" />
              </el-select>
            </template>
            <!-- bool -->
            <template v-else-if="row.param && row.param.param_type === 'bool'">
              <el-radio-group v-model="row.value_text" @change="onValueChange(row)">
                <el-radio-button value="true">是</el-radio-button>
                <el-radio-button value="false">否</el-radio-button>
              </el-radio-group>
            </template>
            <!-- text -->
            <template v-else>
              <el-input v-model="row.value_text" placeholder="文本输入" @input="onValueChange(row)" />
            </template>
          </el-form-item>

          <div class="item-form__manual" v-if="row.param && row.param.param_type !== 'number'">
            <span class="manual-label">人工判定</span>
            <el-radio-group v-model="row.manual_judgement" @change="onValueChange(row)">
              <el-radio value="OK">OK</el-radio>
              <el-radio value="NG">NG</el-radio>
              <el-radio value="NA">NA</el-radio>
            </el-radio-group>
          </div>

          <div class="item-form__meta">
            <span class="unit">{{ row.param?.unit || '-' }}</span>
            <span class="spec">规格范围：{{ specRangeText(row.param) }}</span>
          </div>

          <div class="item-form__judge">
            <el-tag :class="judgementClass(row.judgement)" size="small">
              <el-icon><component :is="JudgementIcons[row.judgement]" /></el-icon>
              {{ row.judgement }}
            </el-tag>
            <el-button
              v-if="row.judgement === 'NG'"
              size="small"
              type="danger"
              plain
              :icon="WarningFilled"
              @click="openDefect(row)"
            >不良分类</el-button>
            <span v-if="row.defect_code" class="defect-chip">{{ row.defect_code }}</span>
          </div>

          <div class="item-form__remove">
            <el-button text :icon="Close" @click="removeRow(index)" />
          </div>
        </el-form>

        <DefectCodeDialog
          v-model="row.showDefectDialog"
          :param-name="row.param?.name"
          :sample-no="form.sample_no"
          :initial-defect-code="row.defect_code"
          :initial-defect-note="row.defect_note"
          @submit="(p) => onDefectSubmit(row, p)"
          @cancel="onDefectCancel(row)"
        />
      </div>
    </div>

    <div class="att-section">
      <div class="att-hint">上传后附件为「临时」态；保存检验记录时自动绑定为「已确认」附件。</div>
      <AttachmentUploader biz-type="test_record" />
    </div>
  </div>
</template>

<style scoped>
.testrecord-form-view {
  max-width: 1000px;
  display: flex;
  flex-direction: column;
  gap: 16px;
}
.form-header {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
}
.form-header h2 {
  margin: 0 0 4px 0;
  font-family: var(--font-sans);
}
.subline {
  font-size: 12px;
  color: var(--ansi-grey-500);
}
.meta-form {
  background: var(--ansi-grey-100);
  padding: 12px;
  border-radius: 2px;
  border: 1px solid var(--hairline);
}
.items-card {
  border: 1px solid var(--hairline);
  border-radius: 2px;
}
.items-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 8px 12px;
  border-bottom: 1px solid var(--hairline);
  font-weight: 600;
  font-family: var(--font-sans);
}
.empty-hint {
  padding: 24px;
  text-align: center;
  color: var(--ansi-grey-500);
  font-size: 13px;
}
.item-row {
  display: flex;
  padding: 8px 12px;
  border-bottom: 1px solid var(--hairline);
  border-left: 1px dashed var(--hairline);
}
.item-row:last-child {
  border-bottom: none;
}
.item-row--ok {
  background: rgba(197, 216, 198, 0.15);
  border-left: 1px solid var(--ansi-green-300);
}
.item-row--ng {
  background: rgba(238, 195, 191, 0.2);
  border-left: 3px solid var(--ansi-red-300);
}
.item-row--na {
  background: rgba(196, 212, 226, 0.12);
  border-left: 1px solid var(--ansi-blue-300);
}
.item-row--tbd {
  background: transparent;
  border-left: 1px dashed var(--ansi-grey-300);
}
.item-form {
  flex: 1;
  display: grid;
  grid-template-columns: 220px 1fr 200px;
  grid-template-areas:
    'param value meta'
    'manual manual judge';
  gap: 8px 12px;
  align-items: center;
}
.item-form__param {
  grid-area: param;
  margin-bottom: 0;
}
.item-form__value {
  grid-area: value;
  margin-bottom: 0;
}
.item-form__manual {
  grid-area: manual;
  display: flex;
  gap: 8px;
  align-items: center;
}
.manual-label {
  font-size: 12px;
  color: var(--ansi-grey-700);
}
.item-form__meta {
  grid-area: meta;
  display: flex;
  flex-direction: column;
  gap: 2px;
  font-size: 12px;
  color: var(--ansi-grey-700);
}
.item-form__judge {
  display: flex;
  align-items: center;
  gap: 8px;
  grid-column: 1 / -1;
}
.item-form__remove {
  grid-column: 3;
  grid-row: 1;
  justify-self: end;
}
.judge {
  font-weight: 600;
  font-family: var(--font-sans);
}
.judge--ok {
  color: var(--ansi-green-700);
  background: var(--ansi-green-300);
  border-color: var(--ansi-green-300);
}
.judge--ng {
  color: var(--ansi-red-700);
  background: var(--ansi-red-300);
  border-color: var(--ansi-red-300);
}
.judge--na {
  color: var(--ansi-blue-700);
  background: var(--ansi-blue-300);
  border-color: var(--ansi-blue-300);
}
.judge--tbd {
  color: var(--ansi-grey-500);
  background: transparent;
  border-color: var(--ansi-grey-500);
  border-style: dashed;
}
.defect-chip {
  font-size: 12px;
  font-family: var(--font-mono);
  background: var(--ansi-red-300);
  color: var(--ansi-red-700);
  padding: 2px 6px;
  border-radius: 2px;
}
.att-section {
  border: 1px solid var(--hairline);
  border-radius: 2px;
  padding: 12px;
  background: var(--ansi-grey-100);
}
.att-hint {
  font-size: 12px;
  color: var(--ansi-grey-500);
  margin-bottom: 8px;
}
</style>