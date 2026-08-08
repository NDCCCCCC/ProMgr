<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { createProduct, getProduct, updateProduct, type Product } from '@/api/product'

const route = useRoute()
const router = useRouter()

const isEdit = ref(false)
const productId = ref<number | null>(null)

const form = ref({
  code: '',
  name: '',
  category: '',
  description: ''
})

async function loadIfEdit() {
  const id = route.params.id as string | undefined
  if (!id || id === 'new') {
    isEdit.value = false
    return
  }
  isEdit.value = true
  productId.value = Number(id)
  const env = await getProduct(productId.value)
  const p: Product = env.data as Product
  form.value = {
    code: p.code,
    name: p.name,
    category: p.category || '',
    description: p.description || ''
  }
}

async function onSubmit() {
  if (!form.value.code || !form.value.name) {
    ElMessage.warning('编码与名称必填')
    return
  }
  if (isEdit.value && productId.value !== null) {
    await updateProduct(productId.value, {
      name: form.value.name,
      category: form.value.category,
      description: form.value.description
    })
    ElMessage.success('已更新')
  } else {
    await createProduct({
      code: form.value.code,
      name: form.value.name,
      category: form.value.category,
      description: form.value.description
    })
    ElMessage.success('已创建')
  }
  router.push('/products')
}

onMounted(loadIfEdit)
</script>

<template>
  <div>
    <h2>{{ isEdit ? '编辑产品' : '新增产品' }}</h2>
    <el-card>
      <el-form label-width="100px" style="max-width: 600px" @submit.prevent="onSubmit">
        <el-form-item label="编码" required>
          <el-input v-model="form.code" :disabled="isEdit" placeholder="如 PRJ001" />
        </el-form-item>
        <el-form-item label="名称" required>
          <el-input v-model="form.name" placeholder="产品名称" />
        </el-form-item>
        <el-form-item label="类别">
          <el-input v-model="form.category" placeholder="如 A/B/C" />
        </el-form-item>
        <el-form-item label="描述">
          <el-input v-model="form.description" type="textarea" :rows="3" />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="onSubmit">提交</el-button>
          <el-button @click="router.push('/products')">取消</el-button>
        </el-form-item>
      </el-form>
    </el-card>
  </div>
</template>