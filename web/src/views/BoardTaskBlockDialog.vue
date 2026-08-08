<!-- BoardTaskBlockDialog — admin+tester 阻塞原因选择 modal（02-02 Task 2）。
  - el-select 7 项（6 固定 reason + 「其他」）；reason==='other' 时显示 note textarea，
    强制非空（< 4 字符报错；D-06 + RESEARCH Open Q #3 双重校验）
  - submit 调 store.blockTask(task.id, reason, note)
  - 主按钮「确认阻塞」（danger）；取消「取消阻塞」
-->
<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { ElMessage } from 'element-plus'
import type { FormInstance, FormRules } from 'element-plus'
import { useBoardStore } from '@/stores/board'
import { useBlockReasons } from '@/composables/useBlockReasons'
import type { Task, BlockReason } from '@/api/board'

const props = defineProps<{
  modelValue: boolean
  task: Task | null
}>()
const emit = defineEmits<{
  (e: 'update:modelValue', v: boolean): void
  (e: 'blocked'): void
}>()

const board = useBoardStore()
const { options, labels } = useBlockReasons()
const submitting = ref(false)
const formRef = ref<FormInstance>()

const reason = ref<BlockReason>('material')
const note = ref('')

const isOther = computed(() => reason.value === 'other')

const rules = computed<FormRules>(() => ({
  reason: [{ required: true, message: '请选择阻塞原因', trigger: 'change' }],
  note: isOther.value
    ? [
        { required: true, message: '选择「其他」时备注必填', trigger: 'blur' },
        { min: 4, message: '备注至少 4 个字符', trigger: 'blur' }
      ]
    : []
}))

watch(
  () => props.modelValue,
  (open) => {
    if (open) {
      reason.value = 'material'
      note.value = ''
    }
  }
)

function close() {
  emit('update:modelValue', false)
}

async function submit() {
  if (!formRef.value || !props.task) return
  await formRef.value.validate(async (valid: boolean) => {
    if (!valid) return
    submitting.value = true
    try {
      const r = await board.blockTask(
        props.task!.id,
        reason.value,
        isOther.value ? note.value : undefined
      )
      if (r.ok) {
        ElMessage.success('已标记阻塞')
        emit('blocked')
        close()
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
    :title="`阻塞工单 ${task ? 'WO-' + task.id : ''}？`"
    width="460px"
    v-perm="'board:task:write'"
    @update:model-value="(v: boolean) => emit('update:modelValue', v)"
  >
    <p class="body-text">选择阻塞原因，必要时备注细节。</p>
    <el-form ref="formRef" :model="{ reason, note }" :rules="rules" label-width="80px">
      <el-form-item label="原因" prop="reason">
        <el-select v-model="reason" placeholder="选择阻塞原因" style="width: 100%">
          <el-option v-for="o in options" :key="o.value" :label="o.label" :value="o.value" />
        </el-select>
      </el-form-item>
      <el-form-item v-if="isOther" label="备注" prop="note">
        <el-input
          v-model="note"
          type="textarea"
          :rows="3"
          :placeholder="labels.other"
        />
      </el-form-item>
    </el-form>
    <template #footer>
      <el-button @click="close">取消阻塞</el-button>
      <el-button type="danger" :loading="submitting" @click="submit">确认阻塞</el-button>
    </template>
  </el-dialog>
</template>

<style scoped>
.body-text {
  font-size: 13px;
  color: #606266;
  margin: 0 0 12px;
}
</style>
