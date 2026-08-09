<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { listProducts, deactivateProduct, activateProduct, type Product } from '@/api/product'
import { useAuthStore } from '@/stores/auth'

const router = useRouter()
const auth = useAuthStore()

const items = ref<Product[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(20)
const loading = ref(false)
const filterStatus = ref('')
const filterCategory = ref('')

async function fetchData() {
  loading.value = true
  try {
    const env = await listProducts({
      status: filterStatus.value || undefined,
      category: filterCategory.value || undefined,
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
  router.push('/products/new')
}

function onEdit(row: Product) {
  router.push(`/products/${row.id}/edit`)
}

// onDetail 跳产品详情（4-Tab：基本信息/检验项/供应商/替代料）。
// 检验项 Tab 是 admin 维护 TestParam 字典的唯一入口（INSP-01），早期版本列表
// 只有 编辑/停用，导致 ProductDetailView 孤立、检验项管理 UI 不可达（live-smoke ISSUE-A）。
function onDetail(row: Product) {
  router.push(`/products/${row.id}`)
}

async function onDeactivate(row: Product) {
  try {
    await ElMessageBox.confirm(`确定停用产品 ${row.code}?停用后不可在该产品下创建新批次。`, '停用确认', {
      confirmButtonText: '停用',
      cancelButtonText: '取消',
      type: 'warning'
    })
  } catch {
    return
  }
  await deactivateProduct(row.id)
  ElMessage.success('已停用')
  fetchData()
}

// onActivate 补齐 D-22 单向停用设计的反向路径：停用产品可重新启用。
// 复用 product:deactivate 权限码（启停同属产品生命周期管理，不扩 RBAC 矩阵）。
async function onActivate(row: Product) {
  try {
    await ElMessageBox.confirm(`确定启用产品 ${row.code}?启用后可重新在该产品下创建试制批次。`, '启用确认', {
      confirmButtonText: '启用',
      cancelButtonText: '取消',
      type: 'info'
    })
  } catch {
    return
  }
  await activateProduct(row.id)
  ElMessage.success('已启用')
  fetchData()
}

function statusTagType(s: string) {
  return s === 'active' ? 'success' : 'info'
}

onMounted(fetchData)
</script>

<template>
  <div>
    <div class="header-row">
      <h2>产品型号</h2>
      <el-button v-perm="'product:write'" type="primary" @click="onCreate">新增产品</el-button>
    </div>

    <el-form inline class="filter-row" @submit.prevent="onSearch">
      <el-form-item label="状态">
        <el-select v-model="filterStatus" placeholder="全部" clearable style="width: 140px">
          <el-option label="active" value="active" />
          <el-option label="inactive" value="inactive" />
        </el-select>
      </el-form-item>
      <el-form-item label="类别">
        <el-input v-model="filterCategory" placeholder="类别筛选" clearable style="width: 160px" />
      </el-form-item>
      <el-form-item>
        <el-button type="primary" @click="onSearch">查询</el-button>
      </el-form-item>
    </el-form>

    <el-table v-loading="loading" :data="items" stripe>
      <el-table-column prop="code" label="编码" width="160" />
      <el-table-column prop="name" label="名称" />
      <el-table-column prop="category" label="类别" width="100" />
      <el-table-column label="状态" width="100">
        <template #default="{ row }">
          <el-tag :type="statusTagType(row.status)">{{ row.status }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="created_at" label="创建时间" width="200">
        <template #default="{ row }">{{ new Date(row.created_at).toLocaleString() }}</template>
      </el-table-column>
      <el-table-column label="操作" width="240">
        <template #default="{ row }">
          <el-button size="small" @click="onDetail(row)">详情</el-button>
          <el-button v-perm="'product:write'" size="small" @click="onEdit(row)">编辑</el-button>
          <!-- 启停互斥：active 行显示「停用」(danger)；inactive 行显示「启用」(primary)。
               v-perm 双向均用 product:deactivate（启停复用同权，不扩 RBAC 矩阵）。 -->
          <el-button
            v-if="row.status === 'active'"
            v-perm="'product:deactivate'"
            size="small"
            type="danger"
            @click="onDeactivate(row)"
          >
            停用
          </el-button>
          <el-button
            v-else
            v-perm="'product:deactivate'"
            size="small"
            type="primary"
            @click="onActivate(row)"
          >
            启用
          </el-button>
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