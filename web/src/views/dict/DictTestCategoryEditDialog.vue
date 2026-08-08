<script setup lang="ts">
// DictTestCategoryEditDialog —— 检验分类增/改弹窗（03-04 Task 1，UI-SPEC §5.9 + D-02）。
//
// 字段：code (新建必填，编辑禁改) / name / parent_code (顶级=空，子类选现有顶级) /
//       sort_order / enabled。
// 父类下拉只列现有顶级节点（parent_code=""）；不允许选自身为父（后端兜底）。
import { computed, ref, watch } from 'vue'
import { ElMessage, type FormInstance, type FormRules } from 'element-plus'
import {
  createDictTestCategory,
  updateDictTestCategory,
  type CreateDictTestCategoryPayload,
  type DictTestCategoryNode,
  type UpdateDictTestCategoryPayload
} from '@/api/dict'

const props = defineProps<{
  visible: boolean
  /** null = 新建；节点 = 编辑。编辑模式 code 不可改。 */
  node?: DictTestCategoryNode | null
  /** 供父类下拉的顶级节点列表（parent_code="" 的根）。 */
  topLevelOptions: DictTestCategoryNode[]
  /** 编辑时若该节点自身是顶级，应从父类下拉候选中排除自身。 */
  excludeCode?: string
}>()
const emit = defineEmits<{ 'update:visible': [v: boolean]; saved: [] }>()

const isEdit = computed(() => !!props.node)

interface FormState {
  code: string
  name: string
  parent_code: string
  sort_order: number
  enabled: boolean
}

function blank(): FormState {
  return { code: '', name: '', parent_code: '', sort_order: 10, enabled: true }
}

const form = ref<FormState>(blank())
const formRef = ref<FormInstance>()
const saving = ref(false)

watch(
  () => props.visible,
  (v) => {
    if (!v) return
    if (props.node) {
      form.value = {
        code: props.node.code,
        name: props.node.name,
        parent_code: props.node.parent_code,
        sort_order: props.node.sort_order,
        enabled: props.node.enabled
      }
    } else {
      form.value = blank()
    }
  },
  { immediate: true }
)

const parentOptions = computed(() =>
  (props.topLevelOptions || []).filter((n) => n.code !== props.excludeCode)
)

const rules = computed<FormRules>(() => ({
  code: [
    { required: !isEdit.value, message: '必填：编码 不能为空', trigger: 'blur' },
    { pattern: /^[A-Za-z0-9_-]+$/, message: '编码仅允许字母/数字/_/-', trigger: 'blur' }
  ],
  name: [{ required: true, message: '必填：名称 不能为空', trigger: 'blur' }]
}))

async function onSubmit() {
  if (!formRef.value) return
  const valid = await formRef.value.validate().catch(() => false)
  if (!valid) return
  saving.value = true
  try {
    if (isEdit.value && props.node) {
      const payload: UpdateDictTestCategoryPayload = {
        name: form.value.name,
        parent_code: form.value.parent_code,
        sort_order: form.value.sort_order,
        enabled: form.value.enabled
      }
      await updateDictTestCategory(props.node.id, payload)
      ElMessage.success(`分类「${form.value.code}」已保存`)
    } else {
      const payload: CreateDictTestCategoryPayload = {
        code: form.value.code,
        name: form.value.name,
        parent_code: form.value.parent_code,
        sort_order: form.value.sort_order,
        enabled: form.value.enabled
      }
      await createDictTestCategory(payload)
      ElMessage.success(`分类「${form.value.code}」已保存`)
    }
    emit('saved')
    emit('update:visible', false)
  } catch {
    /* axios 拦截器已弹 toast */
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <el-dialog
    :model-value="visible"
    :title="isEdit ? `编辑分类「${form.code}」` : '添加检验分类'"
    width="480px"
    @update:model-value="emit('update:visible', $event)"
  >
    <el-form ref="formRef" :model="form" :rules="rules" label-width="100px" label-position="right">
      <el-form-item label="编码" prop="code">
        <el-input v-model="form.code" :disabled="isEdit" placeholder="例如：SIZE / SIZE-LEN" />
      </el-form-item>
      <el-form-item label="名称" prop="name">
        <el-input v-model="form.name" placeholder="例如：尺寸 / 长度" />
      </el-form-item>
      <el-form-item label="父类">
        <el-select v-model="form.parent_code" clearable placeholder="留空 = 顶级分类">
          <el-option
            v-for="opt in parentOptions"
            :key="opt.code"
            :value="opt.code"
            :label="`${opt.code} ${opt.name}`"
          />
        </el-select>
        <span class="field-help">子类需选现有顶级；顶级留空</span>
      </el-form-item>
      <el-form-item label="排序">
        <el-input-number v-model="form.sort_order" :min="0" :step="1" controls-position="right" />
      </el-form-item>
      <el-form-item label="启用">
        <el-switch v-model="form.enabled" />
      </el-form-item>
    </el-form>

    <template #footer>
      <el-button @click="emit('update:visible', false)">放弃编辑</el-button>
      <el-button type="primary" :loading="saving" @click="onSubmit">保存分类</el-button>
    </template>
  </el-dialog>
</template>

<style scoped>
.field-help {
  display: inline-block;
  margin-left: 12px;
  font-size: 12px;
  color: var(--ansi-grey-500);
  font-family: var(--font-sans);
}
</style>
