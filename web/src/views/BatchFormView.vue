<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { createBatch } from '@/api/batch'
import { listProducts, type Product } from '@/api/product'

const router = useRouter()

const products = ref<Product[]>([])
const form = ref({
  product_id: null as number | null,
  code: '',
  name: '',
  stage: 'EVT',
  status: 'planned',
  planned_start: '',
  planned_end: '',
  plan_qty: 10,
  remark: ''
})

async function fetchProducts() {
  const env = await listProducts({ page: 1, page_size: 100 })
  products.value = env.data?.items || []
  if (!form.value.product_id && products.value.length > 0) {
    form.value.product_id = products.value[0].id
  }
}

async function onSubmit() {
  if (!form.value.product_id || !form.value.name) {
    ElMessage.warning('请选择产品并填写批次名称')
    return
  }
  await createBatch({
    product_id: form.value.product_id,
    code: form.value.code || undefined,
    name: form.value.name,
    stage: form.value.stage,
    status: form.value.status,
    planned_start: form.value.planned_start || undefined,
    planned_end: form.value.planned_end || undefined,
    plan_qty: form.value.plan_qty
  })
  ElMessage.success('已创建')
  router.push('/batches')
}

onMounted(fetchProducts)
</script>

<template>
  <div>
    <h2>新增批次</h2>
    <el-card>
      <el-form label-width="100px" style="max-width: 600px" @submit.prevent="onSubmit">
        <el-form-item label="产品" required>
          <el-select v-model="form.product_id" placeholder="选择产品" style="width: 100%">
            <el-option
              v-for="p in products"
              :key="p.id"
              :label="`${p.code} · ${p.name}`"
              :value="p.id"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="批次编码">
          <el-input v-model="form.code" placeholder="留空自动生成（PRJ001-EVT-01）" />
        </el-form-item>
        <el-form-item label="名称" required>
          <el-input v-model="form.name" placeholder="批次名称" />
        </el-form-item>
        <el-form-item label="阶段" required>
          <el-radio-group v-model="form.stage">
            <el-radio-button value="EVT">EVT</el-radio-button>
            <el-radio-button value="DVT">DVT</el-radio-button>
            <el-radio-button value="PVT">PVT</el-radio-button>
            <el-radio-button value="MP">MP</el-radio-button>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="状态">
          <el-select v-model="form.status" style="width: 200px">
            <el-option label="planned" value="planned" />
            <el-option label="running" value="running" />
            <el-option label="completed" value="completed" />
          </el-select>
        </el-form-item>
        <el-form-item label="计划起">
          <el-date-picker v-model="form.planned_start" type="date" value-format="YYYY-MM-DD" />
        </el-form-item>
        <el-form-item label="计划止">
          <el-date-picker v-model="form.planned_end" type="date" value-format="YYYY-MM-DD" />
        </el-form-item>
        <el-form-item label="计划数量">
          <el-input-number v-model="form.plan_qty" :min="0" :max="100000" />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="onSubmit">提交</el-button>
          <el-button @click="router.push('/batches')">取消</el-button>
        </el-form-item>
      </el-form>
    </el-card>
  </div>
</template>