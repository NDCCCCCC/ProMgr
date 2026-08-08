<script setup lang="ts">
// DictTestCategoryView —— 检验分类管理（03-04 Task 1，UI-SPEC §5.9 + D-02/D-24）。
//
// 树形渲染：父类在前、子类在后；每级缩进 16px（md）。
// 启用/禁用 badge 使用 ANSI 语义 + 精确文本「启用」「禁用」（§0.3 ≥3 通道冗余）。
// admin-only 增/改/删；删除走硬删除 DELETE，但提示「已使用此分类的 NG 检验项不受影响」
// （后端靠历史快照保证历史记录有效性 —— D-12 类语义）。
import { computed, onMounted, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { CircleCheckFilled, CircleCloseFilled, Plus } from '@element-plus/icons-vue'
import {
  listDictTestCategories,
  deleteDictTestCategory,
  type DictTestCategoryNode
} from '@/api/dict'
import DictTestCategoryEditDialog from './DictTestCategoryEditDialog.vue'

const loading = ref(false)
const tree = ref<DictTestCategoryNode[]>([])
const errorMsg = ref<string | null>(null)

// 扁平化成行（父在前、子在后；记录 depth 供缩进）。
interface FlatRow {
  node: DictTestCategoryNode
  depth: number
}

function flatten(nodes: DictTestCategoryNode[], depth: number, acc: FlatRow[]): FlatRow[] {
  for (const n of nodes) {
    acc.push({ node: n, depth })
    if (n.children && n.children.length > 0) {
      flatten(n.children, depth + 1, acc)
    }
  }
  return acc
}

const rows = computed<FlatRow[]>(() => flatten(tree.value, 0, []))

async function load() {
  loading.value = true
  errorMsg.value = null
  try {
    const env = await listDictTestCategories()
    tree.value = env.data ?? []
  } catch (e) {
    errorMsg.value = e instanceof Error ? e.message : '加载检验分类失败'
    tree.value = []
  } finally {
    loading.value = false
  }
}

// —— 增/改弹窗 ——
const dialogVisible = ref(false)
const editingNode = ref<DictTestCategoryNode | null>(null)

function onAdd() {
  editingNode.value = null
  dialogVisible.value = true
}
function onEdit(node: DictTestCategoryNode) {
  editingNode.value = node
  dialogVisible.value = true
}
function onSaved() {
  load()
}

// —— 删除（硬删除，二次确认）——
async function onDelete(node: DictTestCategoryNode) {
  try {
    await ElMessageBox.confirm(
      '该分类将从字典移除。已使用此分类的 NG 检验项不受影响。',
      `删除分类「${node.code}」？`,
      {
        confirmButtonText: '删除分类',
        cancelButtonText: '放弃删除',
        type: 'warning',
        confirmButtonClass: 'el-button--danger'
      }
    )
  } catch {
    return // 放弃删除
  }
  try {
    await deleteDictTestCategory(node.id)
    ElMessage.success(`分类「${node.code}」已删除`)
    load()
  } catch {
    /* axios 拦截器已弹 toast */
  }
}

onMounted(load)
</script>

<template>
  <div class="dict-test-category-view">
    <div class="page-header">
      <div>
        <h2>检验分类管理</h2>
        <div class="subline">独立于 NCR 不良分类字典；维护检验项的分类体系（6 大类 + 子类）</div>
      </div>
      <el-button v-perm="'testparam:write'" type="primary" :icon="Plus" @click="onAdd">
        添加分类
      </el-button>
    </div>

    <div v-loading="loading" class="tree-card">
      <div v-if="errorMsg" class="error-row">
        <span>加载检验分类失败，请刷新重试</span>
        <el-button size="small" @click="load">重试</el-button>
      </div>

      <el-empty v-else-if="rows.length === 0" description="检验分类字典为空" />

      <el-table v-else :data="rows" row-key="node.id" :show-header="true" size="small">
        <el-table-column label="编码" width="200">
          <template #default="{ row }">
            <span
              class="code-cell"
              :style="{ paddingLeft: row.depth * 16 + 'px' }"
              :class="{ 'row--disabled': !row.node.enabled }"
            >
              <span class="code-mono">{{ row.node.code }}</span>
            </span>
          </template>
        </el-table-column>
        <el-table-column label="名称" min-width="160">
          <template #default="{ row }">
            <span :class="{ 'row--disabled': !row.node.enabled }">{{ row.node.name }}</span>
          </template>
        </el-table-column>
        <el-table-column label="父类" width="140">
          <template #default="{ row }">
            <span class="muted">{{ row.node.parent_code || '—' }}</span>
          </template>
        </el-table-column>
        <el-table-column label="排序" width="90">
          <template #default="{ row }">
            <span class="mono-num">{{ row.node.sort_order }}</span>
          </template>
        </el-table-column>
        <el-table-column label="启用" width="110">
          <template #default="{ row }">
            <span v-if="row.node.enabled" class="badge badge--enabled">
              <el-icon><CircleCheckFilled /></el-icon> 启用
            </span>
            <span v-else class="badge badge--disabled">
              <el-icon><CircleCloseFilled /></el-icon> 禁用
            </span>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="180">
          <template #default="{ row }">
            <el-button
              v-perm="'testparam:write'"
              text
              size="small"
              @click="onEdit(row.node)"
            >编辑分类</el-button>
            <el-button
              v-perm="'testparam:write'"
              text
              size="small"
              class="danger-link"
              @click="onDelete(row.node)"
            >删除分类</el-button>
          </template>
        </el-table-column>
      </el-table>
    </div>

    <DictTestCategoryEditDialog
      :visible="dialogVisible"
      :node="editingNode"
      :top-level-options="tree"
      :exclude-code="editingNode?.code"
      @update:visible="dialogVisible = $event"
      @saved="onSaved"
    />
  </div>
</template>

<style scoped>
.dict-test-category-view {
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.page-header {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
}
.page-header h2 {
  margin: 0 0 4px 0;
  font-family: var(--font-sans);
}
.subline {
  font-size: 12px;
  color: var(--ansi-grey-500);
}
.tree-card {
  border: 1px solid var(--hairline);
  border-radius: var(--border-radius);
  background: var(--ansi-grey-100);
  min-height: 120px;
}
.error-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 16px;
  color: var(--ansi-red-700);
  font-size: 13px;
}
.code-cell {
  display: inline-flex;
  align-items: center;
}
.code-mono {
  font-family: var(--font-mono);
  font-size: 12px;
  font-weight: 600;
  color: var(--ansi-grey-700);
}
.mono-num {
  font-family: var(--font-mono);
  font-size: 12px;
  color: var(--ansi-grey-500);
}
.muted {
  color: var(--ansi-grey-500);
  font-size: 12px;
}
.row--disabled {
  opacity: 0.5;
}
.badge {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  font-size: 12px;
  font-weight: 600;
  font-family: var(--font-sans);
  padding: 1px 6px;
  border-radius: var(--border-radius);
  min-width: 48px;
  justify-content: center;
}
.badge--enabled {
  color: var(--ansi-green-700);
  background: var(--ansi-green-300);
  border: 1px solid var(--ansi-green-300);
}
.badge--disabled {
  color: var(--ansi-grey-500);
  background: transparent;
}
.danger-link {
  color: var(--ansi-red-700);
}
</style>
