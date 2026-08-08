<script setup lang="ts">
// ColumnSchemeSaveDialog —— 保存列方案（04-03 Task 2a，UI-SPEC §7.7）。
// 列顺序由 columnSchemeStore.localColumns 持有；本 dialog 只收集 name + is_default。
import { ref, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { useColumnSchemeStore } from '@/stores/columnScheme'

const props = defineProps<{ visible: boolean; defaultName?: string }>()
const emit = defineEmits<{ 'update:visible': [v: boolean]; saved: [] }>()

const store = useColumnSchemeStore()
const name = ref('')
const isDefault = ref(false)

watch(
  () => props.visible,
  (v) => {
    if (v) {
      name.value = props.defaultName || ''
      isDefault.value = false
    }
  }
)

async function onSubmit() {
  if (!name.value.trim()) {
    ElMessage.warning('请输入方案名')
    return
  }
  try {
    await store.save(name.value.trim(), isDefault.value)
    ElMessage.success('列方案已保存')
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
    title="保存列方案"
    width="380px"
    @update:model-value="emit('update:visible', $event)"
  >
    <el-form label-width="90px">
      <el-form-item label="方案名">
        <el-input v-model="name" placeholder="如：采购视角" />
      </el-form-item>
      <el-form-item label="设为默认">
        <el-switch v-model="isDefault" />
      </el-form-item>
    </el-form>
    <template #footer>
      <el-button @click="emit('update:visible', false)">取消</el-button>
      <el-button type="primary" @click="onSubmit">保存</el-button>
    </template>
  </el-dialog>
</template>
