<script setup lang="ts">
// TestParamEditorDialog —— admin 维护检验项（03-04 Task 1，UI-SPEC §5.6 + D-04）。
//
// 类型单选：全局 (product_id=null) / 产品级 (product_id=当前产品)。
// 必填：code/name/unit/param_type；number 至少填 LSL 或 USL；enum 至少 1 个候选。
// param_type 切换时清空不兼容字段（D-04 + Claude's Discretion）。
//
// 注：UI-SPEC §5.6 提到的「类别」下拉绑定 dict_test_categories —— 但后端 TestParam
// 模型当前**无 category 列**（03-01 schema 未含），无法持久化。本 dialog 暂不渲染类别
// 字段，避免误导用户；待 TestParam 增列后（未来 backend plan）再补。详见 SUMMARY 偏差记录。
import { computed, ref, watch } from 'vue'
import { ElMessage, type FormInstance, type FormRules } from 'element-plus'
import {
  createTestParam,
  updateTestParam,
  type ParamType,
  type TestParam
} from '@/api/testparam'

const props = defineProps<{
  visible: boolean
  /** 当前产品 ID；用于「产品级」radio 时写入 product_id。 */
  productId: number
  /** null = 新建；TestParam = 编辑。编辑模式 code 不可改。 */
  param?: TestParam | null
}>()
const emit = defineEmits<{ 'update:visible': [v: boolean]; saved: [] }>()

const isEdit = computed(() => !!props.param)

interface FormState {
  scope: 'global' | 'product'
  code: string
  name: string
  unit: string
  param_type: ParamType
  usl: number | null
  lsl: number | null
  options: string
  required: boolean
  sort_order: number
}

function blank(): FormState {
  return {
    scope: 'product',
    code: '',
    name: '',
    unit: '',
    param_type: 'number',
    usl: null,
    lsl: null,
    options: '',
    required: true,
    sort_order: 10
  }
}

const form = ref<FormState>(blank())
const formRef = ref<FormInstance>()
const saving = ref(false)

watch(
  () => props.visible,
  (v) => {
    if (!v) return
    if (props.param) {
      form.value = {
        scope: props.param.product_id === null ? 'global' : 'product',
        code: props.param.code,
        name: props.param.name,
        unit: props.param.unit,
        param_type: props.param.param_type,
        usl: props.param.usl,
        lsl: props.param.lsl,
        options: props.param.options,
        required: props.param.required,
        sort_order: props.param.sort_order
      }
    } else {
      form.value = blank()
    }
  },
  { immediate: true }
)

// param_type 切换：清空不兼容字段（D-04）。
watch(
  () => form.value.param_type,
  (next, prev) => {
    if (!prev || next === prev) return
    if (next !== 'number') {
      form.value.usl = null
      form.value.lsl = null
    }
    if (next !== 'enum') {
      form.value.options = ''
    }
  }
)

const rules = computed<FormRules>(() => ({
  code: [
    { required: true, message: '必填：编码 不能为空', trigger: 'blur' },
    { pattern: /^[A-Za-z0-9_-]+$/, message: '编码仅允许字母/数字/_/-', trigger: 'blur' }
  ],
  name: [{ required: true, message: '必填：名称 不能为空', trigger: 'blur' }],
  unit: [{ required: true, message: '必填：单位 不能为空', trigger: 'blur' }]
}))

function validateBusiness(): string | null {
  if (form.value.param_type === 'number') {
    if (form.value.usl === null && form.value.lsl === null) {
      return '规格下限 LSL 与规格上限 USL 至少填一个'
    }
  }
  if (form.value.param_type === 'enum') {
    const segs = form.value.options
      .split('|')
      .map((s) => s.trim())
      .filter((s) => s.length > 0)
    if (segs.length === 0) {
      return '候选值不能为空（至少 1 项）'
    }
    if (segs.length !== form.value.options.split('|').map((s) => s.trim()).length) {
      return '候选值存在空段（竖线分隔，禁止连续 || 或首尾竖线）'
    }
  }
  return null
}

async function onSubmit() {
  if (!formRef.value) return
  const valid = await formRef.value.validate().catch(() => false)
  if (!valid) return
  const bizErr = validateBusiness()
  if (bizErr) {
    ElMessage.error(bizErr)
    return
  }

  const productId = form.value.scope === 'global' ? null : props.productId
  saving.value = true
  try {
    if (isEdit.value && props.param) {
      await updateTestParam(props.param.id, {
        name: form.value.name,
        unit: form.value.unit,
        usl: form.value.usl,
        lsl: form.value.lsl,
        options: form.value.param_type === 'enum' ? form.value.options : '',
        required: form.value.required,
        sort_order: form.value.sort_order
      })
      ElMessage.success(`检验项「${form.value.code}」已保存`)
    } else {
      await createTestParam({
        product_id: productId,
        code: form.value.code,
        name: form.value.name,
        param_type: form.value.param_type,
        unit: form.value.unit,
        usl: form.value.param_type === 'number' ? form.value.usl : null,
        lsl: form.value.param_type === 'number' ? form.value.lsl : null,
        options: form.value.param_type === 'enum' ? form.value.options : '',
        required: form.value.required,
        sort_order: form.value.sort_order
      })
      ElMessage.success(`检验项「${form.value.code}」已保存`)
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
    :title="isEdit ? `编辑检验项「${form.code}」` : '添加检验项'"
    width="600px"
    @update:model-value="emit('update:visible', $event)"
  >
    <el-form ref="formRef" :model="form" :rules="rules" label-width="140px" label-position="right">
      <el-form-item label="类型" required>
        <el-radio-group v-model="form.scope">
          <el-radio value="global">全局 (ProductID=NULL)</el-radio>
          <el-radio value="product">产品级 (ProductID=当前产品)</el-radio>
        </el-radio-group>
      </el-form-item>

      <el-form-item label="编码" prop="code">
        <el-input
          v-model="form.code"
          :disabled="isEdit"
          placeholder="例如：VOLT-001"
        />
      </el-form-item>

      <el-form-item label="名称" prop="name">
        <el-input v-model="form.name" placeholder="例如：电压" />
      </el-form-item>

      <el-form-item label="单位" prop="unit">
        <el-input v-model="form.unit" placeholder="例如：V / Ω / mm" />
      </el-form-item>

      <el-form-item label="数据类型" required>
        <el-radio-group v-model="form.param_type">
          <el-radio value="number">number</el-radio>
          <el-radio value="text">text</el-radio>
          <el-radio value="enum">enum</el-radio>
          <el-radio value="bool">bool</el-radio>
        </el-radio-group>
      </el-form-item>

      <template v-if="form.param_type === 'number'">
        <el-form-item label="规格下限 LSL">
          <el-input-number v-model="form.lsl" :step="0.01" :precision="4" controls-position="right" />
          <span class="field-help">闭区间 [LSL, USL]；边界值自身 OK</span>
        </el-form-item>
        <el-form-item label="规格上限 USL">
          <el-input-number v-model="form.usl" :step="0.01" :precision="4" controls-position="right" />
        </el-form-item>
      </template>

      <el-form-item v-if="form.param_type === 'enum'" label="候选值" prop="options">
        <el-input v-model="form.options" placeholder="竖线分隔，如：红|绿|蓝" />
        <span class="field-help">竖线分隔；禁止空段（|| 或首尾竖线会被拒绝）</span>
      </el-form-item>

      <el-form-item label="必填">
        <el-switch v-model="form.required" />
        <span class="field-help">默认 true；如选 false 则空值允许（判定 TBD）</span>
      </el-form-item>

      <el-form-item label="排序">
        <el-input-number v-model="form.sort_order" :min="0" :step="1" controls-position="right" />
        <span class="field-help">10-based gap；调序在列表内生效</span>
      </el-form-item>
    </el-form>

    <template #footer>
      <el-button @click="emit('update:visible', false)">放弃编辑</el-button>
      <el-button type="primary" :loading="saving" @click="onSubmit">保存检验项</el-button>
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
