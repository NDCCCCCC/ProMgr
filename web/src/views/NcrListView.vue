<script setup lang="ts">
// NcrListView —— NCR 列表（Phase 5 05-02 Task 2，CONTEXT §D-02 + D-25 + RESEARCH §Pattern）。
//
// 多维筛选（status / severity / defect_code / owner_id / batch_id）+ 分页 + 「新建 NCR」按钮。
// 复用 http.ts 的 axios envelope + 已有 element-plus el-table + el-pagination 模式。
//
// **不引** `@/api/testrecord` —— Phase 3 资产，本 plan v1 不依赖（[Fix 2.2]）。
import { onMounted, reactive, ref, watch } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { ElMessage } from 'element-plus'
import * as ncrApi from '@/api/ncr'
import type { Ncr, NcrStatus, NcrSeverity } from '@/api/ncr'

const router = useRouter()
const route = useRoute()

// —— 筛选条件 ——
const filters = reactive({
  status: '' as NcrStatus | '',
  severity: '' as NcrSeverity | '',
  defect_code: '',
  owner_id: '' as string | '',
  batch_id: '' as string | '',
  page: 1,
  page_size: 20,
})

// —— 数据 ——
const items = ref<Ncr[]>([])
const total = ref(0)
const loading = ref(false)

// —— 列表 ——
async function fetchList(): Promise<void> {
  loading.value = true
  try {
    const params: ncrApi.ListNcrsParams = {
      page: filters.page,
      page_size: filters.page_size,
    }
    if (filters.status) params.status = filters.status
    if (filters.severity) params.severity = filters.severity
    if (filters.defect_code) params.defect_code = filters.defect_code
    if (filters.owner_id) params.owner_id = Number(filters.owner_id)
    if (filters.batch_id) params.batch_id = Number(filters.batch_id)
    const env = await ncrApi.listNcrs(params)
    items.value = env.data.items || []
    total.value = env.data.total
  } catch (e) {
    // http interceptor 已弹 ElMessage
    items.value = []
    total.value = 0
  } finally {
    loading.value = false
  }
}

function onSearch(): void {
  filters.page = 1
  fetchList()
}

function onClearFilter(): void {
  filters.status = ''
  filters.severity = ''
  filters.defect_code = ''
  filters.owner_id = ''
  filters.batch_id = ''
  filters.page = 1
  fetchList()
}

function onPageChange(p: number): void {
  filters.page = p
  fetchList()
}

function goDetail(id: number): void {
  router.push(`/ncrs/${id}`)
}

function goNew(): void {
  router.push('/ncrs/new')
}

// —— 状态标签颜色映射（6 态）——
function statusTagType(status: NcrStatus): 'success' | 'warning' | 'danger' | 'info' | 'primary' {
  switch (status) {
    case 'open':
      return 'info'
    case 'containment':
    case 'investigation':
      return 'warning'
    case 'pending_disposition':
      return 'danger'
    case 'corrective':
      return 'primary'
    case 'closed':
      return 'success'
  }
}

const STATUS_LABEL: Record<NcrStatus, string> = {
  open: '待处理',
  containment: '围堵中',
  investigation: '调查分析',
  pending_disposition: '待会签',
  corrective: '执行 PCA',
  closed: '已结案',
}

const SEVERITY_LABEL: Record<NcrSeverity, string> = {
  critical: '严重',
  major: '主要',
  minor: '次要',
}

// Phase 7 07-REVIEW CR-04 fix：帕累托下钻（/ncrs?defect=X&from=analytics）必须把
// route.query.defect 真正写进 filters.defect_code 并触发首次拉取，否则 banner 显示
// 「筛选：不良分类 = X」但列表实查全集。同时 watch query.defect 以支持已在 NCR 列表页时
// 再点另一根 Pareto 柱（同路由不同 query 的导航）。
function syncDefectFromQuery(): void {
  const q = route.query.defect
  if (typeof q === 'string' && q) {
    filters.defect_code = q
  } else if (route.query.from !== 'analytics') {
    // 非下钻入口（用户直接走菜单进 NCR 列表）清空 defect_code，避免上次下钻残留。
    if (filters.defect_code !== '') {
      filters.defect_code = ''
    }
  }
}

onMounted(() => {
  syncDefectFromQuery()
  fetchList()
})

watch(
  () => route.query.defect,
  () => {
    syncDefectFromQuery()
    filters.page = 1
    fetchList()
  }
)
</script>

<template>
  <div class="ncr-list-view">
    <div class="toolbar">
      <h2 class="title">异常管理</h2>
      <el-button v-perm="'ncr:write'" type="primary" @click="goNew">+ 新建 NCR</el-button>
    </div>

    <!-- Phase 7 dashboard append (D-04)：帕累托下钻来源横幅 —— from=analytics 时显示 -->
    <el-alert
      v-if="$route.query.from === 'analytics'"
      type="info"
      :closable="false"
      show-icon
      class="from-banner"
    >
      <template #title>
        来源：质量仪表盘 / 筛选：不良分类 = <b>{{ $route.query.defect }}</b>
        <el-button text type="primary" @click="router.push('/analytics')">[← 返回仪表盘]</el-button>
      </template>
    </el-alert>

    <!-- 多维筛选条 -->
    <div class="filters">
      <el-select v-model="filters.status" placeholder="状态" clearable style="width: 140px" @change="onSearch">
        <el-option label="待处理" value="open" />
        <el-option label="围堵中" value="containment" />
        <el-option label="调查分析" value="investigation" />
        <el-option label="待会签" value="pending_disposition" />
        <el-option label="执行 PCA" value="corrective" />
        <el-option label="已结案" value="closed" />
      </el-select>
      <el-select v-model="filters.severity" placeholder="严重度" clearable style="width: 120px" @change="onSearch">
        <el-option label="严重" value="critical" />
        <el-option label="主要" value="major" />
        <el-option label="次要" value="minor" />
      </el-select>
      <el-input v-model="filters.defect_code" placeholder="不良分类代码" clearable style="width: 180px" />
      <el-input v-model="filters.owner_id" placeholder="负责人 ID" clearable style="width: 140px" />
      <el-input v-model="filters.batch_id" placeholder="批次 ID" clearable style="width: 140px" />
      <el-button type="primary" @click="onSearch">查询</el-button>
      <el-button @click="onClearFilter">清空筛选</el-button>
    </div>

    <!-- 列表 -->
    <div class="table-wrap" v-loading="loading">
      <el-table :data="items" border stripe style="width: 100%">
        <el-table-column prop="code" label="编码" width="200" fixed="left" />
        <el-table-column prop="title" label="标题" min-width="240" show-overflow-tooltip />
        <el-table-column label="状态" width="120">
          <template #default="{ row }">
            <el-tag :type="statusTagType(row.status)" size="small">{{ STATUS_LABEL[row.status as NcrStatus] || row.status }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="严重度" width="100">
          <template #default="{ row }">
            <el-tag
              :type="row.severity === 'critical' ? 'danger' : row.severity === 'major' ? 'warning' : 'info'"
              size="small"
            >
              {{ SEVERITY_LABEL[row.severity as NcrSeverity] || row.severity }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="defect_code" label="不良分类" width="160" />
        <el-table-column label="创建时间" width="160">
          <template #default="{ row }">{{ row.created_at ? row.created_at.slice(0, 16) : '-' }}</template>
        </el-table-column>
        <el-table-column label="操作" width="100" fixed="right">
          <template #default="{ row }">
            <el-button size="small" link type="primary" @click="goDetail(row.id)">查看</el-button>
          </template>
        </el-table-column>
      </el-table>
      <el-pagination
        v-model:current-page="filters.page"
        :total="total"
        :page-size="filters.page_size"
        layout="total, prev, pager, next"
        @current-change="onPageChange"
        style="margin-top: 12px; justify-content: flex-end"
      />
      <el-empty v-if="!loading && items.length === 0" description="暂无 NCR" />
    </div>
  </div>
</template>

<style scoped>
.ncr-list-view {
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.toolbar {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
.title {
  margin: 0;
  font-size: 18px;
  font-weight: 600;
  color: var(--ink-900, #111827);
}
.filters {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
  padding: 8px 12px;
  border: 1px solid var(--hairline, #e5e7eb);
  border-radius: var(--border-radius, 2px);
  background: #fafafa;
}
.table-wrap {
  border: 1px solid var(--hairline, #e5e7eb);
  border-radius: var(--border-radius, 2px);
  background: #fff;
  padding: 12px;
}
/* Phase 7 dashboard append (D-04)：帕累托下钻来源横幅 */
.from-banner {
  margin: 0 0 12px 0;
}
</style>
