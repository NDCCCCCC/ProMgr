<!-- BoardColumnDeleteDialog — admin 删列迁移确认 modal（02-02 Task 2）。
  - **空列分支**（column.tasks.length === 0）：body 显示「此列为空，将直接删除」，
    隐藏目标列下拉，提交 body={migrate_to_column_id:0}（后端 service 走快速路径，
    跳过 dst lookup 直接 DELETE，HTTP 200；RESEARCH Open Q #4 RESOLVED + UI-SPEC § 7）
  - **非空分支**：body 显示待迁移数 + 目标列下拉（排除自身 + is_terminal=true；
    default = sort_order 最小的可接受列，D-08），提交 body={migrate_to_column_id:N}
  - 主按钮文案固定「删除看板列」（red danger）；取消「取消删除」
-->
<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { useBoardStore } from '@/stores/board'
import type { Column } from '@/api/board'

const props = defineProps<{
  modelValue: boolean
  column: Column | null
}>()
const emit = defineEmits<{
  (e: 'update:modelValue', v: boolean): void
  (e: 'deleted'): void
}>()

const board = useBoardStore()
const submitting = ref(false)
const migrateTo = ref<number>(0)

// 空列判定（驱动分支渲染）
const isEmpty = computed(() => {
  return !props.column || props.column.tasks.length === 0
})

// 可接受目标列：非自身 + 非终态（D-08），从 store 实时全量列过滤
const candidateColumns = computed<Column[]>(() => {
  if (!props.column) return []
  return board.columns.filter((c) => c.id !== props.column!.id && !c.is_terminal)
})

// 打开时初始化目标列下拉默认值（sort_order 最小的可接受列）
watch(
  () => props.modelValue,
  (open) => {
    if (open && props.column) {
      const sorted = [...candidateColumns.value].sort((a, b) => a.sort_order - b.sort_order)
      migrateTo.value = sorted[0]?.id ?? 0
    }
  }
)

function close() {
  emit('update:modelValue', false)
}

async function submit() {
  if (!props.column) return
  submitting.value = true
  try {
    // 空列 → migrate_to_column_id=0（后端快速路径）；非空 → 选中的目标列
    const targetId = isEmpty.value ? 0 : migrateTo.value
    if (!isEmpty.value && (!migrateTo.value || migrateTo.value === 0)) {
      ElMessage.error('请选择迁移目标列')
      submitting.value = false
      return
    }
    const r = await board.deleteColumnWithMigrate(props.column.id, targetId)
    if (r.ok) {
      ElMessage.success(isEmpty.value ? '已删除空列' : '已迁移并删除列')
      emit('deleted')
      close()
    }
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <el-dialog
    :model-value="modelValue"
    :title="`删除列「${column?.name ?? ''}」`"
    width="460px"
    class="pro-dialog"
    v-perm="'board:column:delete'"
    @update:model-value="(v: boolean) => emit('update:modelValue', v)"
  >
    <!-- 空列分支 -->
    <div v-if="isEmpty" class="body-text">
      <p>此列为空，将直接删除。</p>
      <p class="warn-text">删除后无法撤销，请谨慎操作。</p>
    </div>
    <!-- 非空分支 -->
    <div v-else class="body-text">
      <p>
        此列含 <strong>{{ column?.tasks.length }}</strong> 张工单，将一并迁移到目标列。
      </p>
      <el-form label-width="100px" style="margin-top: 12px">
        <el-form-item label="迁移目标列">
          <el-select v-model="migrateTo" placeholder="选择目标列" style="width: 100%">
            <el-option
              v-for="c in candidateColumns"
              :key="c.id"
              :label="`${c.name}（当前 ${c.tasks.length} 张）`"
              :value="c.id"
            />
          </el-select>
        </el-form-item>
      </el-form>
      <p class="warn-text">删除后无法撤销，请谨慎操作。</p>
    </div>
    <template #footer>
      <el-button @click="close">取消删除</el-button>
      <el-button type="danger" :loading="submitting" @click="submit">删除看板列</el-button>
    </template>
  </el-dialog>
</template>

<style scoped>
/* 02-03 — pro-dialog: destructive flow uses --ansi-red-700 for danger copy */
.pro-dialog :deep(.el-dialog__title) {
  font-weight: 600;
  color: var(--ansi-grey-900);
}
.pro-dialog :deep(.el-form-item__label) {
  min-width: 80px;
  font-family: var(--font-sans);
  color: var(--ansi-grey-700);
}
.body-text {
  font-size: 13px;
  line-height: 1.6;
  color: var(--ansi-grey-700);
}
.body-text p {
  margin: 0 0 8px;
}
.body-text strong {
  color: var(--ansi-grey-900);
  font-family: var(--font-mono);
}
.warn-text {
  color: var(--ansi-red-700); /* UI-SPEC §3.4 — replaces banned #F56C6C */
  font-size: 12px;
  font-weight: 600;
}
</style>
