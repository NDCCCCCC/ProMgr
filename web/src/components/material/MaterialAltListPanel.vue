<script setup lang="ts">
// MaterialAltListPanel —— 替代料面板（04-03 Task 2a，UI-SPEC §5.3 + §7.5 + §7.6）。
// 消费 04-02 GET /materials/:id/alts（返 downstream 正向 + upstream 反向，D-08）。
// condition 文本用 {{ }} 文本插值自动转义（T-04-XSS-CONDITION accept）。
import { onMounted, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { listAlts, deleteAlt, type MaterialAlt, type Material } from '@/api/material'
import { useAuthStore } from '@/stores/auth'
import MaterialAltTypeChip from './MaterialAltTypeChip.vue'

const props = defineProps<{ materialId: number }>()
const emit = defineEmits<{ 'add-alt': [] }>()

const auth = useAuthStore()
const downstream = ref<MaterialAlt[]>([])
const upstream = ref<Material[]>([])
const loading = ref(false)

async function load() {
  loading.value = true
  try {
    const env = await listAlts(props.materialId)
    downstream.value = env.data.downstream || []
    upstream.value = env.data.upstream || []
  } finally {
    loading.value = false
  }
}

async function removeAlt(altId: number) {
  try {
    await ElMessageBox.confirm('确认移除该替代关系？', '移除替代料', { type: 'warning' })
    await deleteAlt(altId)
    ElMessage.success('已移除替代关系')
    await load()
  } catch {
    /* 取消或拦截器已弹 toast */
  }
}

const canEdit = () => auth.hasPerm('material:alt:write')
const canDelete = () => auth.hasPerm('material:delete')

onMounted(load)
defineExpose({ load })
</script>

<template>
  <div v-loading="loading">
    <div class="section-title">下游替代（{{ downstream.length }} 个物料可替代本物料）</div>
    <el-table v-if="downstream.length" :data="downstream" size="small" border>
      <el-table-column prop="dst_code" label="替代物料编码" width="160" />
      <el-table-column prop="dst_name" label="名称" min-width="140" />
      <el-table-column label="类型" width="100">
        <template #default="{ row }"><MaterialAltTypeChip :alt-type="row.alt_type" /></template>
      </el-table-column>
      <el-table-column prop="condition" label="条件备注" min-width="160">
        <template #default="{ row }">{{ row.condition || '-' }}</template>
      </el-table-column>
      <el-table-column label="操作" width="140" fixed="right">
        <template #default="{ row }">
          <el-button v-if="canDelete()" size="small" type="danger" link @click="removeAlt(row.id)">
            移除替代关系
          </el-button>
        </template>
      </el-table-column>
    </el-table>
    <el-empty v-else description="暂无下游替代料" :image-size="60" />

    <div v-if="upstream.length" class="section-title" style="margin-top: 16px">
      上游替代（{{ upstream.length }} 个物料把本物料作为替代）
    </div>
    <el-table v-if="upstream.length" :data="upstream" size="small" border style="margin-top: 4px">
      <el-table-column prop="code" label="源物料编码" width="160" />
      <el-table-column prop="name" label="名称" min-width="140" />
      <el-table-column prop="lifecycle" label="生命周期" width="110" />
    </el-table>

    <div v-if="canEdit()" style="margin-top: 12px">
      <el-button type="primary" plain @click="emit('add-alt')">+ 添加替代</el-button>
    </div>
  </div>
</template>

<style scoped>
.section-title {
  font-weight: 600;
  color: var(--ansi-grey-700);
  font-size: 13px;
  margin-bottom: 4px;
}
</style>
