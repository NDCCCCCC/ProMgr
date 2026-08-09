<script setup lang="ts">
// ReportTemplateListView —— 报告模板管理（Phase 6 06-02b Task 2，RPT-01）。
//
// Admin 视角：列出全部模板（含 disabled 旧版本，看完整版本链），支持：
//   - 跳转新建 / 编辑（router push 到 ReportTemplateFormView）
//   - 软删（DELETE → enabled=false，保留版本链）
//   - 启用态切换展示（el-tag green/grey）
//
// 表格用 el-table（非 el-table-v2）—— 模板行数永远 ≤ ~30（admin 自定义 + 内置），
// virtualization 无收益；对齐 DictTestCategoryView + ScheduleJobListView 的 admin CRUD 表格惯例。
//
// report:write = admin only（06-01b rbac 已落定 PermReportWrite 仅 admin 矩阵）；前端用 v-if 兜底隐藏写按钮。
// 复用 _tokens.css ANSI/copper 变量；不引新色族。
import { computed, onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { useReportTemplateStore } from '@/stores/reportTemplate'
import { useAuthStore } from '@/stores/auth'
import type { ReportType, ReportFormat } from '@/api/report'

const router = useRouter()
const store = useReportTemplateStore()
const auth = useAuthStore()

const canWrite = computed(() => auth.hasPerm('report:write'))

// —— 筛选 ——
const filters = reactive({
  type: '' as ReportType | '',
  include_disabled: true, // admin 视角默认看全部（含旧版本）
})

// —— 类型/格式中文标签 ——
const TYPE_LABEL: Record<ReportType, string> = {
  test: '测试报告',
  ncr: '异常报告',
  gate: '阶段门',
}
const FORMAT_LABEL: Record<ReportFormat, string> = {
  pdf: 'PDF',
  xlsx: 'Excel',
  html: 'HTML',
}

// —— 列表 ——
async function fetchList(): Promise<void> {
  const params: { type?: ReportType; include_disabled?: boolean } = {}
  if (filters.type) params.type = filters.type
  params.include_disabled = filters.include_disabled
  await store.fetchList(params)
}

function onSearch(): Promise<void> {
  return fetchList()
}

// —— 跳转 ——
function goNew(): void {
  router.push({ name: 'report-template-edit', params: { id: 'new' } })
}

function goEdit(id: number): void {
  router.push({ name: 'report-template-edit', params: { id } })
}

// —— 软删 ——
async function onDelete(id: number, code: string): Promise<void> {
  try {
    await ElMessageBox.confirm(
      `确认软删模板「${code}」？此操作会设置 enabled=false（保留版本链）。`,
      '软删模板',
      { type: 'warning', confirmButtonText: '删除', cancelButtonText: '取消' }
    )
  } catch {
    return // 用户取消
  }
  try {
    await store.deleteTemplate(id)
    ElMessage.success('模板已软删')
  } catch {
    // http interceptor 已弹错误；store.rollback() 已恢复 templates
  }
}

onMounted(() => {
  fetchList()
})
</script>

<template>
  <div class="report-template-list">
    <div class="toolbar">
      <h2 class="page-title">报告模板管理</h2>
      <div class="actions">
        <el-checkbox v-model="filters.include_disabled" @change="onSearch">显示禁用版本</el-checkbox>
        <el-select
          v-model="filters.type"
          placeholder="全部类型"
          clearable
          style="width: 140px"
          @change="onSearch"
        >
          <el-option label="测试报告" value="test" />
          <el-option label="异常报告" value="ncr" />
          <el-option label="阶段门" value="gate" />
        </el-select>
        <el-button :loading="store.loading" @click="onSearch">刷新</el-button>
        <el-button v-if="canWrite" v-perm="'report:write'" type="primary" @click="goNew">
          + 新建模板
        </el-button>
      </div>
    </div>

    <el-table
      :data="store.templates"
      v-loading="store.loading"
      empty-text="暂无报告模板"
      stripe
      size="default"
    >
      <el-table-column prop="code" label="编码" width="200" show-overflow-tooltip fixed="left" />
      <el-table-column prop="name" label="名称" min-width="200" show-overflow-tooltip />
      <el-table-column label="类型" width="110">
        <template #default="{ row }">
          {{ TYPE_LABEL[row.type as ReportType] || row.type }}
        </template>
      </el-table-column>
      <el-table-column label="格式" width="90">
        <template #default="{ row }">
          {{ FORMAT_LABEL[row.format as ReportFormat] || row.format }}
        </template>
      </el-table-column>
      <el-table-column label="版本" width="80" align="right">
        <template #default="{ row }">
          <span class="version-cell">v{{ row.version }}</span>
        </template>
      </el-table-column>
      <el-table-column label="启用" width="90">
        <template #default="{ row }">
          <span class="status-tag" :class="row.enabled ? 'tag-enabled' : 'tag-disabled'">
            {{ row.enabled ? '启用' : '禁用' }}
          </span>
        </template>
      </el-table-column>
      <el-table-column label="更新时间" width="160">
        <template #default="{ row }">
          {{ row.updated_at ? row.updated_at.slice(0, 16).replace('T', ' ') : '-' }}
        </template>
      </el-table-column>
      <el-table-column label="操作" width="180" fixed="right">
        <template #default="{ row }">
          <el-button size="small" link type="primary" @click="goEdit(row.id)">编辑</el-button>
          <el-button
            v-if="canWrite"
            size="small"
            link
            type="danger"
            :disabled="!row.enabled"
            @click="onDelete(row.id, row.code)"
          >
            软删
          </el-button>
        </template>
      </el-table-column>
    </el-table>

    <div class="footer-hint">
      <span class="total">共 {{ store.total }} 条</span>
      <span class="note">注：编辑模板内容会创建新版本（v+1），旧版本自动禁用（D-08 SHA-256 版本链）</span>
    </div>
  </div>
</template>

<style scoped>
.report-template-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.toolbar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
}
.page-title {
  margin: 0;
  font-size: 18px;
  font-weight: 600;
  color: var(--ansi-grey-900, #111827);
}
.actions {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}
.version-cell {
  font-family: var(--font-mono, 'IBM Plex Mono', Menlo, Consolas, monospace);
  font-size: 12px;
  color: var(--ansi-grey-700, #374151);
}
.status-tag {
  display: inline-block;
  padding: 1px 8px;
  border-radius: var(--border-radius, 2px);
  font-size: 12px;
  font-weight: 600;
  line-height: 18px;
  border: 1px solid var(--hairline, #e5e7eb);
}
.tag-enabled {
  color: var(--ansi-green-700, #316335);
  background: var(--ansi-green-300, #C5D8C6);
  border-color: var(--ansi-green-300, #C5D8C6);
}
.tag-disabled {
  color: var(--ansi-grey-700, #374151);
  background: var(--ansi-grey-100, #F3F4F6);
  border-color: var(--ansi-grey-300, #D1D5DB);
}
.footer-hint {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 4px 2px;
  font-size: 12px;
  color: var(--ansi-grey-500, #6B7280);
}
.total {
  font-weight: 600;
  color: var(--ansi-grey-700, #374151);
}
</style>
