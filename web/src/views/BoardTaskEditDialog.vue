<!-- BoardTaskEditDialog — admin+tester 工单创建/编辑 modal（02-02 Task 2）。
  - props.task=null 创建模式（用 props.columnId）；非 null 编辑模式
  - form: title 必填 + product_model + priority (P1紧急/P2高/P3中/P4低) + assignee_id + description
  - submit 调 store.createTask 或 store.updateTask
  - v-perm='board:task:write' 守卫
-->
<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { useBoardStore } from '@/stores/board'
import type { Task, TaskPriority } from '@/api/board'

const props = defineProps<{
  modelValue: boolean
  task: Task | null
  columnId: number
}>()
const emit = defineEmits<{
  (e: 'update:modelValue', v: boolean): void
  (e: 'saved'): void
}>()

const board = useBoardStore()
const isEdit = computed(() => !!props.task)
const submitting = ref(false)
const formRef = ref()

const form = ref({
  title: '',
  product_model: '',
  description: '',
  priority: 'normal' as TaskPriority,
  assignee_id: null as number | null
})

const PRIORITY_OPTIONS: { value: TaskPriority; label: string }[] = [
  { value: 'urgent', label: 'P1 紧急' },
  { value: 'high', label: 'P2 高' },
  { value: 'normal', label: 'P3 中' },
  { value: 'low', label: 'P4 低' }
]

const rules = {
  title: [{ required: true, message: '工单标题必填', trigger: 'blur' }]
}

watch(
  () => props.modelValue,
  (open) => {
    if (open) {
      if (props.task) {
        form.value = {
          title: props.task.title,
          product_model: props.task.product_model,
          description: props.task.description,
          priority: props.task.priority,
          assignee_id: props.task.assignee_id
        }
      } else {
        form.value = {
          title: '',
          product_model: '',
          description: '',
          priority: 'normal',
          assignee_id: null
        }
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
      if (isEdit.value && props.task) {
        const r = await board.updateTask(props.task.id, {
          title: form.value.title,
          product_model: form.value.product_model,
          description: form.value.description,
          priority: form.value.priority,
          assignee_id: form.value.assignee_id
        })
        if (r.ok) {
          ElMessage.success('已更新工单')
          emit('saved')
          close()
        }
      } else {
        const r = await board.createTask(props.columnId, {
          title: form.value.title,
          product_model: form.value.product_model,
          description: form.value.description,
          priority: form.value.priority,
          assignee_id: form.value.assignee_id
        })
        if (r.ok) {
          ElMessage.success('已新建工单')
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
    :title="isEdit ? `编辑工单 ${task?.id ? 'WO-' + task.id : ''}` : '新建工单'"
    width="520px"
    class="pro-dialog"
    v-perm="'board:task:write'"
    @update:model-value="(v: boolean) => emit('update:modelValue', v)"
  >
    <el-form ref="formRef" :model="form" :rules="rules" label-width="100px">
      <el-form-item label="工单标题" prop="title">
        <el-input v-model="form.title" maxlength="128" placeholder="如：高温老化测试" />
      </el-form-item>
      <el-form-item label="产品型号">
        <el-input v-model="form.product_model" maxlength="64" placeholder="可选" />
      </el-form-item>
      <el-form-item label="优先级">
        <el-select v-model="form.priority">
          <el-option v-for="p in PRIORITY_OPTIONS" :key="p.value" :label="p.label" :value="p.value" />
        </el-select>
      </el-form-item>
      <el-form-item label="指派给">
        <el-input-number v-model="form.assignee_id" :min="0" :step="1" controls-position="right" />
        <span class="hint">用户 ID（0 或留空表示未指派）</span>
      </el-form-item>
      <el-form-item label="描述">
        <el-input v-model="form.description" type="textarea" :rows="3" />
      </el-form-item>
    </el-form>
    <template #footer>
      <el-button @click="close">放弃编辑</el-button>
      <el-button type="primary" :loading="submitting" @click="submit">
        {{ isEdit ? '更新工单' : '新建工单' }}
      </el-button>
    </template>
  </el-dialog>
</template>

<style scoped>
/* 02-03 — pro-dialog: form labels aligned, buttons respect --touch-target-min */
.pro-dialog :deep(.el-form-item__label) {
  min-width: 80px;
  font-family: var(--font-sans);
  color: var(--ansi-grey-700);
}
.pro-dialog :deep(.el-dialog__title) {
  font-weight: 600;
  color: var(--ansi-grey-900);
}
.pro-dialog :deep(.el-button) {
  min-height: var(--touch-target-min); /* WCAG 2.5.8 floor */
}
.hint {
  margin-left: 12px;
  font-size: 12px;
  color: var(--ansi-grey-500);
}
</style>
