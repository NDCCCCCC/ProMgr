<script setup lang="ts">
// SupplierEditDialog —— 供应商关系编辑（04-03 Task 2a，UI-SPEC §5.3 + §7.5）。
// 04-02 后端仅提供 PUT /materials/:id/suppliers/:sid（更新供货属性 + single-primary 切换），
// 无 POST 新建关系端点 —— 故本 dialog 为编辑模式（编辑既有 material_supplier 行）。
import { ref, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { updateSupplier, type MaterialSupplier } from '@/api/material'

const props = defineProps<{
  visible: boolean
  materialId: number
  supplier?: MaterialSupplier | null
}>()
const emit = defineEmits<{ 'update:visible': [v: boolean]; saved: [] }>()

const form = ref({ supplier_pn: '', lead_time: 0, moq: 0, price: 0, is_primary: false })

watch(
  () => props.supplier,
  (s) => {
    if (s) {
      form.value = {
        supplier_pn: s.supplier_pn || '',
        lead_time: s.lead_time || 0,
        moq: s.moq || 0,
        price: s.price ?? 0,
        is_primary: s.is_primary,
      }
    }
  },
  { immediate: true }
)

async function onSubmit() {
  if (!props.supplier) return
  try {
    await updateSupplier(props.materialId, props.supplier.supplier_id, {
      supplier_pn: form.value.supplier_pn,
      lead_time: form.value.lead_time,
      moq: form.value.moq,
      price: form.value.price,
      is_primary: form.value.is_primary,
    })
    ElMessage.success('已更新供应商信息')
    emit('saved')
    emit('update:visible', false)
  } catch {
    /* axios 拦截器已弹 toast */
  }
}
</script>

<template>
  <el-dialog
    :model-value="visible"
    :title="`编辑供应商 · ${supplier?.supplier_name || ''}`"
    width="440px"
    @update:model-value="emit('update:visible', $event)"
  >
    <el-form label-width="100px">
      <el-form-item label="供应商型号">
        <el-input v-model="form.supplier_pn" placeholder="供应商产品型号" />
      </el-form-item>
      <el-form-item label="货期(天)">
        <el-input-number v-model="form.lead_time" :min="0" />
      </el-form-item>
      <el-form-item label="MOQ">
        <el-input-number v-model="form.moq" :min="0" />
      </el-form-item>
      <el-form-item label="单价">
        <el-input-number v-model="form.price" :min="0" :precision="2" />
      </el-form-item>
      <el-form-item label="设为主供">
        <el-switch v-model="form.is_primary" />
      </el-form-item>
    </el-form>
    <template #footer>
      <el-button @click="emit('update:visible', false)">取消</el-button>
      <el-button type="primary" @click="onSubmit">保存</el-button>
    </template>
  </el-dialog>
</template>
