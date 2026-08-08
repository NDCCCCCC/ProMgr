<!--
  NgNcrHandoffButton —— NG 行「生成 NCR」按钮 + ElPopover（03-03 Task 3，INSP-07 + D-13/14/16）。

  行为契约（D-13/D-14/D-16）：
    - 仅 NG row 显示
    - 点击：1× GET /test-record-items/:id/handoff → 取 12 字段 query
    - 然后 router.push({ name: 'ncr-new', query }) —— **不创建 NCR**
    - Phase 5 NCR 创建页读 query 后展开 banner 并由用户填写标题/严重度等

  Popover 列出 11 字段（from=test_record 算 1 字段 + 11 上下文 = 12 字段）；
  用户先看再点，避免误操作。
-->
<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { WarningFilled } from '@element-plus/icons-vue'
import { useTestRecordStore } from '@/stores/testRecord'

const props = defineProps<{
  itemId: number
  recordId: number
  disabled?: boolean
}>()

const router = useRouter()
const recordStore = useTestRecordStore()
const loading = ref(false)
const visible = ref(false)

const HANDOFF_FIELDS = [
  'from',
  'product_id',
  'batch_id',
  'task_id',
  'record_id',
  'item_id',
  'param_id',
  'defect_code',
  'measured_value',
  'lsl',
  'usl',
  'sample_no'
] as const

async function onClick() {
  if (loading.value) return
  loading.value = true
  try {
    const handoff = await recordStore.fetchHandoff(props.itemId)
    visible.value = false
    // Phase 5 NCR 创建页：route name 'ncr-new'；query = 12 字段 map
    router.push({ name: 'ncr-new', query: handoff as unknown as Record<string, string> })
  } catch (e) {
    const msg = e instanceof Error ? e.message : 'NCR 跳转失败'
    ElMessage.error(msg)
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <el-popover
    v-model:visible="visible"
    placement="left"
    :width="280"
    trigger="hover"
    class="handoff-popover"
  >
    <template #reference>
      <el-button
        type="warning"
        plain
        size="small"
        :icon="WarningFilled"
        :loading="loading"
        :disabled="disabled"
        @click="onClick"
      >生成 NCR</el-button>
    </template>
    <div class="popover-body">
      <div class="popover-title">跳转至 NCR 创建页</div>
      <div class="popover-sub">将携带 12 字段上下文：</div>
      <ul class="field-list">
        <li v-for="f in HANDOFF_FIELDS" :key="f"><code>{{ f }}</code></li>
      </ul>
      <div class="popover-foot">Phase 5 NCR 创建页读取（不直接创建）</div>
    </div>
  </el-popover>
</template>

<style scoped>
.popover-body {
  display: flex;
  flex-direction: column;
  gap: 6px;
  font-family: var(--font-sans);
}
.popover-title {
  font-size: 13px;
  font-weight: 600;
  color: var(--ansi-grey-900);
}
.popover-sub {
  font-size: 12px;
  color: var(--ansi-grey-700);
}
.field-list {
  list-style: none;
  margin: 0;
  padding: 0;
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 2px 8px;
  font-family: var(--font-mono);
  font-size: 12px;
}
.field-list code {
  background: var(--ansi-grey-100);
  padding: 1px 4px;
  border-radius: 2px;
  color: var(--ansi-grey-700);
}
.popover-foot {
  font-size: 12px;
  color: var(--ansi-grey-500);
}
</style>