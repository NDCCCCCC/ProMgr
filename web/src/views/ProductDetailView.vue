<script setup lang="ts">
// ProductDetailView —— 产品详情 4-Tab（03-04 Task 2，UI-SPEC §5.4 + D-03/D-04/D-17/D-18）。
//
// Tab 锁定顺序：基本信息 / 检验项 / 供应商 / 替代料。
// - 基本信息：eager（初始 GET /products/:id）
// - 检验项：lazy（首次切 Tab 时 useTestParamStore.loadMerged(productId)）；admin CRUD
// - 供应商 / 替代料：产品无直接物料关系（物料挂在自身 entity 上），故渲染空态说明，
//   不发明 product→supplier 关系（plan 明确「leave empty rather than invent relations」）
import { computed, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Box, Connection, Plus } from '@element-plus/icons-vue'
import { getProduct, type Product } from '@/api/product'
import { useTestParamStore } from '@/stores/testParam'
import type { TestParam } from '@/api/testparam'
import TestParamEditorDialog from '@/views/test/TestParamEditorDialog.vue'

const route = useRoute()
const router = useRouter()
const testParamStore = useTestParamStore()

const productId = computed(() => Number(route.params.id))
const product = ref<Product | null>(null)
const loading = ref(false)

const activeTab = ref<'basic' | 'insp' | 'suppliers' | 'alts'>('basic')
const loadedTabs = ref<Set<string>>(new Set(['basic']))

async function loadProduct() {
  loading.value = true
  try {
    const env = await getProduct(productId.value)
    product.value = env.data
  } finally {
    loading.value = false
  }
}

function onTabSwitch(name: string) {
  if (loadedTabs.value.has(name)) return
  loadedTabs.value.add(name)
  if (name === 'insp') {
    testParamStore.loadMerged(productId.value)
  }
}

loadProduct()

// —— 检验项 CRUD ——
const dialogVisible = ref(false)
const editingParam = ref<TestParam | null>(null)

function onAddParam() {
  editingParam.value = null
  dialogVisible.value = true
}
function onEditParam(p: TestParam) {
  editingParam.value = p
  dialogVisible.value = true
}
function onParamSaved() {
  testParamStore.loadMerged(productId.value)
}

async function onDeleteParam(p: TestParam) {
  try {
    await ElMessageBox.confirm(
      '该检验项将从字典中移除。已使用此检验项的检验记录不受影响（仍按快照规格判定）。',
      `删除检验项「${p.code}」？`,
      {
        confirmButtonText: '删除检验项',
        cancelButtonText: '放弃删除',
        type: 'warning',
        confirmButtonClass: 'el-button--danger'
      }
    )
  } catch {
    return
  }
  try {
    await testParamStore.remove(p.id)
    ElMessage.success(`检验项「${p.code}」已删除`)
    testParamStore.loadMerged(productId.value)
  } catch {
    /* axios 拦截器已弹 toast */
  }
}

function isGlobal(p: TestParam): boolean {
  return p.product_id === null || p.product_id === undefined
}

const inspCount = computed(() => testParamStore.items.length)
</script>

<template>
  <div class="product-detail-view" v-loading="loading">
    <div class="detail-header">
      <div class="header-left">
        <el-button link @click="router.push('/products')">← 返回列表</el-button>
      </div>
      <el-button
        v-perm="'product:write'"
        type="primary"
        plain
        @click="router.push(`/products/${productId}/edit`)"
      >编辑产品</el-button>
    </div>

    <el-descriptions v-if="product" :column="2" border title="基本信息" size="small">
      <el-descriptions-item label="编码">{{ product.code }}</el-descriptions-item>
      <el-descriptions-item label="名称">{{ product.name }}</el-descriptions-item>
      <el-descriptions-item label="类别">{{ product.category || '-' }}</el-descriptions-item>
      <el-descriptions-item label="状态">
        <el-tag size="small" :type="product.status === 'active' ? 'success' : 'info'">
          {{ product.status === 'active' ? '量产' : '停用' }}
        </el-tag>
      </el-descriptions-item>
      <el-descriptions-item label="描述" :span="2">{{ product.description || '-' }}</el-descriptions-item>
    </el-descriptions>

    <el-tabs v-model="activeTab" @tab-change="(name: string) => onTabSwitch(name)" class="detail-tabs">
      <el-tab-pane label="基本信息" name="basic">
        <el-descriptions v-if="product" :column="2" border size="small">
          <el-descriptions-item label="创建时间">{{ product.created_at }}</el-descriptions-item>
          <el-descriptions-item label="更新时间">{{ product.updated_at }}</el-descriptions-item>
        </el-descriptions>
      </el-tab-pane>

      <el-tab-pane :label="`检验项(${inspCount})`" name="insp">
        <div class="tab-toolbar">
          <span class="tab-section-title">检验项 · 共 {{ inspCount }} 条</span>
          <el-button v-perm="'testparam:write'" type="primary" :icon="Plus" @click="onAddParam">
            + 添加检验项
          </el-button>
        </div>

        <div v-loading="testParamStore.loading" class="insp-card">
          <el-empty
            v-if="testParamStore.items.length === 0 && !testParamStore.error"
            description="该产品暂无检验项"
          >
            <template #description>
              <p>该产品暂无检验项</p>
              <p class="empty-hint">点击「+ 添加检验项」维护字典；新增检验项会出现在工单录入表单的下拉列表中。</p>
            </template>
          </el-empty>

          <div v-else-if="testParamStore.error" class="error-row">
            <span>加载检验项失败，请刷新重试</span>
            <el-button size="small" @click="testParamStore.loadMerged(productId)">重试</el-button>
          </div>

          <el-table v-else :data="testParamStore.items" size="small" row-key="id">
            <el-table-column label="类型" width="110">
              <template #default="{ row }">
                <span v-if="isGlobal(row)" class="scope-badge scope-badge--global">
                  <el-icon><Connection /></el-icon> 全局
                </span>
                <span v-else class="scope-badge scope-badge--product">
                  <el-icon><Box /></el-icon> 产品级
                </span>
              </template>
            </el-table-column>
            <el-table-column label="编码" width="150">
              <template #default="{ row }"><span class="mono">{{ row.code }}</span></template>
            </el-table-column>
            <el-table-column label="名称" min-width="140" prop="name" />
            <el-table-column label="数据类型" width="100">
              <template #default="{ row }"><span class="muted">{{ row.param_type }}</span></template>
            </el-table-column>
            <el-table-column label="单位" width="80">
              <template #default="{ row }">{{ row.unit || '—' }}</template>
            </el-table-column>
            <el-table-column label="LSL" width="80">
              <template #default="{ row }"><span class="mono">{{ row.lsl ?? '—' }}</span></template>
            </el-table-column>
            <el-table-column label="USL" width="80">
              <template #default="{ row }"><span class="mono">{{ row.usl ?? '—' }}</span></template>
            </el-table-column>
            <el-table-column label="必填" width="70">
              <template #default="{ row }">
                <span :class="row.required ? 'req-yes' : 'muted'">{{ row.required ? '是' : '否' }}</span>
              </template>
            </el-table-column>
            <el-table-column label="操作" width="180">
              <template #default="{ row }">
                <el-button v-perm="'testparam:write'" text size="small" @click="onEditParam(row)">编辑检验项</el-button>
                <el-button v-perm="'testparam:write'" text size="small" class="danger-link" @click="onDeleteParam(row)">删除检验项</el-button>
              </template>
            </el-table-column>
          </el-table>
        </div>
      </el-tab-pane>

      <el-tab-pane label="供应商(0)" name="suppliers">
        <el-empty description="供应商关系由物料维护（见「物料优选库」详情页的供应商 Tab）" />
      </el-tab-pane>

      <el-tab-pane label="替代料(0)" name="alts">
        <el-empty description="替代料关系由物料维护（见「物料优选库」详情页的替代料 Tab）" />
      </el-tab-pane>
    </el-tabs>

    <TestParamEditorDialog
      :visible="dialogVisible"
      :product-id="productId"
      :param="editingParam"
      @update:visible="dialogVisible = $event"
      @saved="onParamSaved"
    />
  </div>
</template>

<style scoped>
.product-detail-view {
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.detail-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
.header-left {
  display: flex;
  align-items: center;
  gap: 12px;
}
.detail-tabs {
  margin-top: 8px;
}
.tab-toolbar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 8px;
}
.tab-section-title {
  font-family: var(--font-sans);
  font-size: 14px;
  font-weight: 600;
  color: var(--ansi-grey-900);
}
.insp-card {
  border: 1px solid var(--hairline);
  border-radius: var(--border-radius);
  background: var(--ansi-grey-100);
  min-height: 120px;
}
.empty-hint {
  font-size: 12px;
  color: var(--ansi-grey-500);
  margin-top: 4px;
}
.error-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 16px;
  color: var(--ansi-red-700);
  font-size: 13px;
}
.mono {
  font-family: var(--font-mono);
  font-size: 12px;
  font-weight: 600;
  color: var(--ansi-grey-700);
}
.muted {
  color: var(--ansi-grey-500);
  font-size: 12px;
}
.req-yes {
  color: var(--ansi-green-700);
  font-size: 12px;
  font-weight: 600;
}
.scope-badge {
  display: inline-flex;
  align-items: center;
  gap: 3px;
  font-size: 12px;
  font-weight: 600;
  font-family: var(--font-sans);
  padding: 1px 6px;
  border-radius: var(--border-radius);
}
.scope-badge--global {
  color: var(--ansi-blue-700);
  background: var(--ansi-blue-300);
  border: 1px dashed var(--ansi-blue-300);
}
.scope-badge--product {
  color: var(--copper-700);
  background: var(--ansi-grey-100);
  border: 1px solid var(--copper-500);
}
.danger-link {
  color: var(--ansi-red-700);
}
</style>
