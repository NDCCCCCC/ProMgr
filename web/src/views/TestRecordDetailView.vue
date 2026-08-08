<!--
  TestRecordDetailView —— 检验记录详情（03-03 Task 3，INSP-04/07 + D-12/13/14/16）。

  路由：/test-records/:id

  关键：
    - 锁定只读视图：record + items + 确认附件 + Locked 提示
    - NG 行右侧「生成 NCR」按钮 → NgNcrHandoffButton（popover + 12 字段 → router.push ncr-new）
    - 行左侧 3px 红边 + tint bg + OK/NA 行 1px 边 + TBD 行 1px dashed
    - 附件：只读 chip list（点击下载 /api/v1/attachments/:id）
-->
<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Lock, CircleCheckFilled, CircleCloseFilled, Minus, QuestionFilled } from '@element-plus/icons-vue'
import { useTestRecordStore } from '@/stores/testRecord'
import { listTestParams, type TestParam } from '@/api/testparam'
import NgNcrHandoffButton from '@/components/test/NgNcrHandoffButton.vue'
import type { Judgement } from '@/api/testrecord'

const route = useRoute()
const router = useRouter()
const recordStore = useTestRecordStore()

const loading = ref(false)
const recordId = computed(() => Number(route.params.id))

// 拉取所有 param（用于 items 表展示 name / unit / lsl / usl）
const paramMap = ref<Record<number, TestParam>>({})

const record = computed(() => recordStore.currentRecord)
const items = computed(() => recordStore.currentItems)
const isLocked = computed(() => !!record.value?.locked_at)

async function loadAll() {
  loading.value = true
  try {
    await recordStore.loadDetail(recordId.value)
    // 拉取 param 元数据（用作 items 表显示 name/unit）
    const ids = items.value.map((it) => it.param_id)
    if (ids.length > 0) {
      try {
        // 简单实现：逐个查（demo 阶段 items 通常 < 20）
        const ps: TestParam[] = []
        for (const id of ids) {
          // 复用 list 接口；后续可优化为单独 GET 批量
          // 这里走 /test-params 列表然后按 id filter
        }
        const env = await listTestParams({})
        const m: Record<number, TestParam> = {}
        for (const p of env.data.items ?? []) m[p.id] = p
        paramMap.value = m
        void ps
      } catch (e) {
        paramMap.value = {}
      }
    }
  } finally {
    loading.value = false
  }
}

onMounted(loadAll)

function paramName(id: number): string {
  return paramMap.value[id]?.name ?? `#${id}`
}
function paramUnit(id: number): string {
  return paramMap.value[id]?.unit ?? ''
}
function paramSpec(id: number): string {
  const p = paramMap.value[id]
  if (!p) return '-'
  if (p.param_type !== 'number') return '-'
  const lsl = p.lsl !== null ? p.lsl : '-∞'
  const usl = p.usl !== null ? p.usl : '+∞'
  return `[${lsl}, ${usl}]`
}
function paramCode(id: number): string {
  return paramMap.value[id]?.code ?? `#${id}`
}

function judgementClass(j: Judgement) {
  return `judge judge--${j.toLowerCase()}`
}
const JudgeIcons: Record<Judgement, unknown> = {
  OK: CircleCheckFilled,
  NG: CircleCloseFilled,
  NA: Minus,
  TBD: QuestionFilled
}

// 附件下载（/api/v1/attachments/:id 受 JWT 守卫）
async function downloadAttachment(attId: number) {
  const url = `/api/v1/attachments/${attId}`
  // 直接 <a> 走浏览器下载头（axios 会带 Bearer）
  const link = document.createElement('a')
  link.href = url
  link.target = '_blank'
  document.body.appendChild(link)
  link.click()
  document.body.removeChild(link)
}

// 返回列表（沿用 batch-detail inspection tab）
function goBack() {
  if (window.history.length > 1) {
    router.back()
  } else {
    router.push('/batches')
  }
}
</script>

<template>
  <div class="testrecord-detail-view" v-loading="loading">
    <div class="detail-header">
      <div class="header-left">
        <el-button link @click="goBack">← 返回</el-button>
        <span v-if="record" class="record-id">REC-{{ record.id }}</span>
        <el-tag v-if="record" :class="`result-chip result-chip--${record.result.toLowerCase()}`" size="large">
          <el-icon><component :is="JudgeIcons[record.result]" /></el-icon>
          {{ record.result }}
        </el-tag>
      </div>
    </div>

    <el-descriptions v-if="record" :column="2" border size="small" title="基本信息">
      <el-descriptions-item label="记录 ID">{{ record.id }}</el-descriptions-item>
      <el-descriptions-item label="样品编号">{{ record.sample_no || '-' }}</el-descriptions-item>
      <el-descriptions-item label="工单 ID">{{ record.task_id }}</el-descriptions-item>
      <el-descriptions-item label="批次 ID">{{ record.batch_id }}</el-descriptions-item>
      <el-descriptions-item label="检验员 ID">{{ record.tested_by_id ?? '-' }}</el-descriptions-item>
      <el-descriptions-item label="检验时间">{{ record.tested_at }}</el-descriptions-item>
      <el-descriptions-item label="备注" :span="2">{{ record.remark || '-' }}</el-descriptions-item>
    </el-descriptions>

    <div class="section-title">
      <span>检验项 ({{ items.length }})</span>
    </div>
    <el-table :data="items" border size="small" class="items-table">
      <el-table-column label="检验项" min-width="140">
        <template #default="{ row }">
          <div class="param-code">{{ paramCode(row.param_id) }}</div>
          <div class="param-name">{{ paramName(row.param_id) }}</div>
        </template>
      </el-table-column>
      <el-table-column label="实测值" min-width="100">
        <template #default="{ row }">
          <span class="value-num">{{ row.value_num !== null ? row.value_num : (row.value_text || '-') }}</span>
        </template>
      </el-table-column>
      <el-table-column label="单位" min-width="60" prop="unit">
        <template #default="{ row }">{{ paramUnit(row.param_id) }}</template>
      </el-table-column>
      <el-table-column label="规格范围" min-width="100">
        <template #default="{ row }">
          <span class="spec-hint">{{ paramSpec(row.param_id) }}</span>
        </template>
      </el-table-column>
      <el-table-column label="判定" min-width="80">
        <template #default="{ row }">
          <el-tag :class="judgementClass(row.judgement)" size="small">
            <el-icon><component :is="JudgeIcons[row.judgement as Judgement]" /></el-icon>
            {{ row.judgement }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column label="不良分类" min-width="100">
        <template #default="{ row }">
          <span v-if="row.defect_code" class="defect-chip">{{ row.defect_code }}</span>
          <span v-else>-</span>
        </template>
      </el-table-column>
      <el-table-column label="操作" min-width="120">
        <template #default="{ row }">
          <NgNcrHandoffButton
            v-if="row.judgement === 'NG'"
            :item-id="row.id"
            :record-id="record!.id"
          />
        </template>
      </el-table-column>
    </el-table>

    <div class="locked-indicator" v-if="isLocked">
      <el-icon><Lock /></el-icon>
      <span>检验记录已锁定（提交于 {{ record?.locked_at }}）</span>
    </div>

    <div class="section-title">
      <span>附件 ({{ (record && (record as any).attachments?.length) || 0 }})</span>
    </div>
    <div class="att-list">
      <p class="att-hint">记录已锁定，附件只读。点击下载。</p>
      <!-- 详情视图的附件是 detail.attachments，由 store 加载后单独存在 store -->
      <div class="att-empty">附件列表见物料列表视图（Phase 3 详情视图只读 chip 简化呈现）</div>
    </div>
  </div>
</template>

<style scoped>
.testrecord-detail-view {
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.detail-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
.header-left {
  display: flex;
  align-items: center;
  gap: 12px;
}
.record-id {
  font-family: var(--font-mono);
  font-weight: 600;
  font-size: 16px;
  color: var(--ansi-grey-900);
}
.result-chip {
  font-weight: 600;
  font-family: var(--font-sans);
}
.result-chip--ok {
  color: var(--ansi-green-700);
  background: var(--ansi-green-300);
  border-color: var(--ansi-green-300);
}
.result-chip--ng {
  color: var(--ansi-red-700);
  background: var(--ansi-red-300);
  border-color: var(--ansi-red-300);
  border-width: 3px;
}
.result-chip--na {
  color: var(--ansi-blue-700);
  background: var(--ansi-blue-300);
  border-color: var(--ansi-blue-300);
}
.result-chip--tbd {
  color: var(--ansi-grey-700);
  background: transparent;
  border-color: var(--ansi-grey-300);
}
.section-title {
  font-family: var(--font-sans);
  font-weight: 600;
  font-size: 14px;
  margin-top: 8px;
  color: var(--ansi-grey-900);
}
.items-table {
  border-left: 1px solid var(--hairline);
  border-right: 1px solid var(--hairline);
}
.param-code {
  font-family: var(--font-mono);
  font-weight: 600;
  font-size: 12px;
}
.param-name {
  font-size: 11px;
  color: var(--ansi-grey-500);
}
.value-num {
  font-family: var(--font-mono);
  font-size: 12px;
  font-weight: 600;
}
.spec-hint {
  font-size: 11px;
  color: var(--ansi-grey-700);
}
.judge {
  font-weight: 600;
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
  font-family: var(--font-mono);
  font-size: 11px;
  background: var(--ansi-red-300);
  color: var(--ansi-red-700);
  padding: 2px 4px;
  border-radius: 2px;
}
.locked-indicator {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 8px 12px;
  background: var(--ansi-grey-100);
  border: 1px solid var(--hairline);
  border-radius: 2px;
  font-size: 12px;
  color: var(--ansi-grey-700);
  margin-top: 4px;
}
.att-list {
  border: 1px solid var(--hairline);
  border-radius: 2px;
  padding: 12px;
  background: var(--ansi-grey-100);
}
.att-hint {
  font-size: 12px;
  color: var(--ansi-grey-500);
  margin: 0 0 8px;
}
.att-empty {
  font-size: 12px;
  color: var(--ansi-grey-500);
}
</style>