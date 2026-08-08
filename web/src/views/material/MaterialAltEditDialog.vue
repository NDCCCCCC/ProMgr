<script setup lang="ts">
// MaterialAltEditDialog —— 添加替代料关系（04-03 Task 2a，UI-SPEC §7.6）。
// 消费 04-02 POST /materials/:id/alts（BFS 环检测拒收 ErrAltCycle code=10032）。
import { ref, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { addAlt, listMaterials, type AltType, type Material } from '@/api/material'

const props = defineProps<{
  visible: boolean
  sourceMaterialId: number
  sourceMaterialCode?: string
}>()
const emit = defineEmits<{ 'update:visible': [v: boolean]; added: [] }>()

const altMaterialId = ref<number | null>(null)
const altType = ref<AltType>('full')
const condition = ref('')
const options = ref<Material[]>([])
const searching = ref(false)

watch(
  () => props.visible,
  (v) => {
    if (v) {
      altMaterialId.value = null
      altType.value = 'full'
      condition.value = ''
    }
  }
)

async function searchMaterial(query: string) {
  if (!query) {
    options.value = []
    return
  }
  searching.value = true
  try {
    const env = await listMaterials({ expr: query, page: 1, page_size: 20 })
    options.value = env.data.items || []
  } catch {
    options.value = []
  } finally {
    searching.value = false
  }
}

async function onSubmit() {
  if (!altMaterialId.value) {
    ElMessage.warning('请选择替代物料')
    return
  }
  if (altMaterialId.value === props.sourceMaterialId) {
    ElMessage.warning('不能选择物料自身')
    return
  }
  if (altType.value === 'condition' && !condition.value.trim()) {
    ElMessage.warning('条件替代必须填写备注')
    return
  }
  try {
    await addAlt(props.sourceMaterialId, {
      alt_material_id: altMaterialId.value,
      alt_type: altType.value,
      condition: condition.value.trim() || undefined,
    })
    ElMessage.success('已添加替代料')
    emit('added')
    emit('update:visible', false)
  } catch (e) {
    const err = e as { response?: { data?: { code?: number } } }
    // ErrAltCycle code=10032 → 友好文案（axios 拦截器已弹原始 message，这里补语境）
    if (err?.response?.data?.code === 10032) {
      ElMessage.warning('替代关系会形成循环（A → B → A），已拒绝')
    }
  }
}
</script>

<template>
  <el-dialog
    :model-value="visible"
    title="添加替代料"
    width="480px"
    @update:model-value="emit('update:visible', $event)"
  >
    <el-form label-width="100px">
      <el-form-item label="源物料">
        <el-input :model-value="sourceMaterialCode || `#${sourceMaterialId}`" disabled />
      </el-form-item>
      <el-form-item label="替代物料">
        <el-select
          v-model="altMaterialId"
          filterable
          remote
          reserve-keyword
          clearable
          placeholder="搜索物料编码或名称"
          :remote-method="searchMaterial"
          :loading="searching"
          style="width: 100%"
        >
          <el-option
            v-for="m in options"
            :key="m.id"
            :value="m.id"
            :label="`${m.code} · ${m.name}`"
          />
        </el-select>
      </el-form-item>
      <el-form-item label="替代类型">
        <el-radio-group v-model="altType">
          <el-radio value="full">完全替代</el-radio>
          <el-radio value="condition">条件替代</el-radio>
          <el-radio value="one_way">单向替代</el-radio>
        </el-radio-group>
      </el-form-item>
      <el-form-item v-if="altType === 'condition'" label="条件备注">
        <el-input v-model="condition" type="textarea" :rows="3" placeholder="说明替代的条件/限制" />
      </el-form-item>
    </el-form>
    <template #footer>
      <el-button @click="emit('update:visible', false)">取消</el-button>
      <el-button type="primary" @click="onSubmit">添加</el-button>
    </template>
  </el-dialog>
</template>
