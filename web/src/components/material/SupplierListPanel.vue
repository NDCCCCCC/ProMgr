<script setup lang="ts">
// SupplierListPanel —— 物料供应商面板（04-03 Task 2a，UI-SPEC §5.3 + §7.5）。
// 消费 04-02 GET /materials/:id/suppliers（含 single-primary 不变量，后端 tx 保证）。
import { onMounted, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { listSuppliers, updateSupplier, type MaterialSupplier } from '@/api/material'
import { useAuthStore } from '@/stores/auth'

const props = defineProps<{ materialId: number }>()
const emit = defineEmits<{ 'add-supplier': [] }>()

const auth = useAuthStore()
const rows = ref<MaterialSupplier[]>([])
const loading = ref(false)

async function load() {
  loading.value = true
  try {
    const env = await listSuppliers(props.materialId)
    rows.value = env.data.items || []
  } finally {
    loading.value = false
  }
}

// 切换主供（后端 single-primary tx 内清旧+置新；前端乐观刷新）
async function setPrimary(row: MaterialSupplier) {
  try {
    await updateSupplier(props.materialId, row.supplier_id, { is_primary: true })
    ElMessage.success(`已将「${row.supplier_name}」设为主供`)
    await load()
  } catch {
    /* axios 拦截器已弹 toast */
  }
}

const canEdit = () => auth.hasPerm('material:supplier:write')

onMounted(load)
defineExpose({ load })
</script>

<template>
  <div v-loading="loading">
    <el-table :data="rows" size="small" border>
      <el-table-column prop="supplier_code" label="编码" width="120" />
      <el-table-column prop="supplier_name" label="名称" min-width="140" />
      <el-table-column label="AVL" width="70">
        <template #default="{ row }">
          <el-tag v-if="row.is_supplier_avl" size="small" type="success">AVL</el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="supplier_pn" label="供应商型号" width="140" />
      <el-table-column prop="lead_time" label="货期(天)" width="90" />
      <el-table-column prop="moq" label="MOQ" width="90" />
      <el-table-column label="单价" width="90">
        <template #default="{ row }">{{ row.price != null ? `¥${row.price}` : '-' }}</template>
      </el-table-column>
      <el-table-column label="主供" width="80">
        <template #default="{ row }">
          <el-tag v-if="row.is_primary" size="small" type="success">主供</el-tag>
        </template>
      </el-table-column>
      <el-table-column label="操作" width="120" fixed="right">
        <template #default="{ row }">
          <el-button
            v-if="!row.is_primary && canEdit()"
            size="small"
            type="primary"
            link
            @click="setPrimary(row)"
          >设为主供</el-button>
        </template>
      </el-table-column>
    </el-table>
    <div v-if="canEdit()" style="margin-top: 12px">
      <el-button type="primary" plain @click="emit('add-supplier')">+ 添加供应商</el-button>
    </div>
    <el-empty v-if="!loading && rows.length === 0" description="暂无供应商" />
  </div>
</template>
