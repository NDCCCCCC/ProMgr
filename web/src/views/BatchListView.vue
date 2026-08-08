<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { listBatches, type Batch } from '@/api/batch'
import { listProducts, type Product } from '@/api/product'

const router = useRouter()

const items = ref<Batch[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(20)
const loading = ref(false)

const productOptions = ref<Product[]>([])
const filterProductID = ref<number | null>(null)
const filterStage = ref<string[]>([])
const filterStatus = ref<string>('')

async function fetchProducts() {
  const env = await listProducts({ page: 1, page_size: 100 })
  productOptions.value = env.data?.items || []
}

async function fetchData() {
  loading.value = true
  try {
    const env = await listBatches({
      product_id: filterProductID.value || undefined,
      stage: filterStage.value[0] || undefined,
      status: filterStatus.value || undefined,
      page: page.value,
      page_size: pageSize.value
    })
    items.value = env.data?.items || []
    total.value = env.data?.total || 0
  } catch (e) {
    // 拦截器已弹错
  } finally {
    loading.value = false
  }
}

function onSearch() {
  page.value = 1
  fetchData()
}

function onCreate() {
  router.push('/batches/new')
}

function onDetail(row: Batch) {
  router.push(`/batches/${row.id}/detail`)
}

function onEdit(row: Batch) {
  ElMessage.info('批次编辑入口 Phase 2 实现，先用详情查看')
  onDetail(row)
}

function stageColor(s: string) {
  return s === 'EVT' ? 'primary' : s === 'DVT' ? 'success' : s === 'PVT' ? 'warning' : 'info'
}

function statusTagType(s: string) {
  switch (s) {
    case 'planned': return 'info'
    case 'running': return 'primary'
    case 'completed': return 'success'
    case 'cancelled': return 'danger'
    default: return ''
  }
}

onMounted(async () => {
  await fetchProducts()
  await fetchData()
})
</script>

<template>
  <div>
    <div class="header-row">
      <h2>试制批次</h2>
      <el-button v-perm="'batch:write'" type="primary" @click="onCreate">新增批次</el-button>
    </div>

    <el-form inline class="filter-row" @submit.prevent="onSearch">
      <el-form-item label="产品">
        <el-select v-model="filterProductID" placeholder="全部" clearable style="width: 180px">
          <el-option
            v-for="p in productOptions"
            :key="p.id"
            :label="`${p.code} · ${p.name}`"
            :value="p.id"
          />
        </el-select>
      </el-form-item>
      <el-form-item label="阶段">
        <el-select v-model="filterStage" placeholder="全部" clearable style="width: 160px">
          <el-option label="EVT" value="EVT" />
          <el-option label="DVT" value="DVT" />
          <el-option label="PVT" value="PVT" />
          <el-option label="MP" value="MP" />
        </el-select>
      </el-form-item>
      <el-form-item label="状态">
        <el-select v-model="filterStatus" placeholder="全部" clearable style="width: 140px">
          <el-option label="planned" value="planned" />
          <el-option label="running" value="running" />
          <el-option label="completed" value="completed" />
          <el-option label="cancelled" value="cancelled" />
        </el-select>
      </el-form-item>
      <el-form-item>
        <el-button type="primary" @click="onSearch">查询</el-button>
      </el-form-item>
    </el-form>

    <el-table v-loading="loading" :data="items" stripe @row-click="onDetail">
      <el-table-column prop="code" label="编码" width="200" />
      <el-table-column prop="name" label="名称" />
      <el-table-column prop="product_code" label="产品" width="120" />
      <el-table-column label="阶段" width="80">
        <template #default="{ row }">
          <el-tag :type="stageColor(row.stage)">{{ row.stage }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column label="计划起" width="180">
        <template #default="{ row }">
          {{ row.planned_start ? new Date(row.planned_start).toLocaleDateString() : '—' }}
        </template>
      </el-table-column>
      <el-table-column label="计划止" width="180">
        <template #default="{ row }">
          {{ row.planned_end ? new Date(row.planned_end).toLocaleDateString() : '—' }}
        </template>
      </el-table-column>
      <el-table-column label="状态" width="100">
        <template #default="{ row }">
          <el-tag :type="statusTagType(row.status)">{{ row.status }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column label="操作" width="140">
        <template #default="{ row }">
          <el-button size="small" @click.stop="onDetail(row)">详情</el-button>
          <el-button v-perm="'batch:write'" size="small" @click.stop="onEdit(row)">编辑</el-button>
        </template>
      </el-table-column>
    </el-table>

    <el-pagination
      v-model:current-page="page"
      v-model:page-size="pageSize"
      :total="total"
      :page-sizes="[10, 20, 50, 100]"
      layout="total, sizes, prev, pager, next"
      style="margin-top: 16px"
      @current-change="fetchData"
      @size-change="fetchData"
    />
  </div>
</template>

<style scoped>
.header-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 12px;
}
.filter-row {
  margin-bottom: 12px;
}
</style>