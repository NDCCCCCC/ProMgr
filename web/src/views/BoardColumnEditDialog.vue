<!-- BoardColumnEditDialog — admin 列创建/编辑 modal（02-02 Task 2）。
  - props.modelValue 控制显隐；props.column=null 创建模式，非 null 编辑模式
  - submit 调 store.createColumn 或 store.updateColumn；成功 emit('saved') + 关闭
  - 整 dialog 受 v-perm='board:column:write' 守卫（入口已 v-perm，此处防御性）
  - 02-02 阶段用 EP 默认配色；02-03 用 ANSI tokens 收敛
-->
<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { useBoardStore } from '@/stores/board'
import type { Column } from '@/api/board'

const props = defineProps<{
  modelValue: boolean
  column: Column | null
  batchId: number
}>()
const emit = defineEmits<{
  (e: 'update:modelValue', v: boolean): void
  (e: 'saved'): void
}>()

const board = useBoardStore()
const isEdit = computed(() => !!props.column)

// 表单本地态
const form = ref({
  name: '',
  color: '',
  is_terminal: false,
  wip_limit: 0
})
const submitting = ref(false)
const formRef = ref()

const COLOR_PRESETS = [
  { value: '', label: '默认' },
  { value: '#409EFF', label: '蓝' },
  { value: '#67C23A', label: '绿' },
  { value: '#E6A23C', label: '橙' },
  { value: '#F56C6C', label: '红' },
  { value: '#909399', label: '灰' }
]

const rules = {
  name: [{ required: true, message: '列名称必填', trigger: 'blur' }]
}

// 打开时同步表单
watch(
  () => props.modelValue,
  (open) => {
    if (open) {
      if (props.column) {
        form.value = {
          name: props.column.name,
          color: props.column.color,
          is_terminal: props.column.is_terminal,
          wip_limit: props.column.wip_limit
        }
      } else {
        form.value = { name: '', color: '', is_terminal: false, wip_limit: 0 }
      }
    }
  }
)

function close() {
  emit('update:modelValue', false)
}

async function submit() {
  if (!formRef.value) return
  await formRef.value.validate(async (valid: boolean) => {
    if (!valid) return
    submitting.value = true
    try {
      if (isEdit.value && props.column) {
        const r = await board.updateColumn(props.column.id, {
          name: form.value.name,
          color: form.value.color,
          is_terminal: form.value.is_terminal,
          wip_limit: form.value.wip_limit
        })
        if (r.ok) {
          ElMessage.success('已更新看板列')
          emit('saved')
          close()
        }
      } else {
        const r = await board.createColumn(props.batchId, {
          name: form.value.name,
          color: form.value.color,
          is_terminal: form.value.is_terminal,
          wip_limit: form.value.wip_limit
        })
        if (r.ok) {
          ElMessage.success('已创建看板列')
          emit('saved')
          close()
        }
      }
    } finally {
      submitting.value = false
    }
  })
}
</script>

<template>
  <el-dialog
    :model-value="modelValue"
    :title="isEdit ? `更新看板列「${column?.name ?? ''}」` : '创建看板列'"
    width="460px"
    class="pro-dialog"
    v-perm="'board:column:write'"
    @update:model-value="(v: boolean) => emit('update:modelValue', v)"
  >
    <el-form ref="formRef" :model="form" :rules="rules" label-width="120px">
      <el-form-item label="列名称" prop="name">
        <el-input v-model="form.name" maxlength="32" placeholder="如：待测 / 测试中 / 已完结" />
      </el-form-item>
      <el-form-item label="WIP 上限">
        <el-input-number v-model="form.wip_limit" :min="0" :step="1" />
        <span class="hint">0 表示不限</span>
      </el-form-item>
      <el-form-item label="标记为终态列">
        <el-switch v-model="form.is_terminal" />
        <span class="hint">终态列用于报表「已完结」统计口径</span>
      </el-form-item>
      <el-form-item label="列标识色">
        <el-select v-model="form.color" placeholder="选择颜色">
          <el-option v-for="p in COLOR_PRESETS" :key="p.value" :label="p.label" :value="p.value" />
        </el-select>
      </el-form-item>
    </el-form>
    <template #footer>
      <el-button @click="close">放弃编辑</el-button>
      <el-button type="primary" :loading="submitting" @click="submit">
        {{ isEdit ? '更新看板列' : '创建看板列' }}
      </el-button>
    </template>
  </el-dialog>
</template>

<style scoped>
/* 02-03 — pro-dialog: form labels get a min-width floor for alignment */
.pro-dialog :deep(.el-form-item__label) {
  min-width: 80px;
  font-family: var(--font-sans);
  color: var(--ansi-grey-700);
}
.pro-dialog :deep(.el-dialog__title) {
  font-weight: 600;
  color: var(--ansi-grey-900);
}
.pro-dialog :deep(.el-dialog__body) {
  color: var(--ansi-grey-900);
}
.hint {
  margin-left: 12px;
  font-size: 12px;
  color: var(--ansi-grey-500);
}
</style>
