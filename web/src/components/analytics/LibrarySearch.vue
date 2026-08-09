<script setup lang="ts">
// LibrarySearch —— Phase 7 07-03 Task 2，问题库 LIKE 检索栏（ANLY-05）。
//
// 输入框 + 检索按钮 + el-table 结果列表（NCR 编码 / 不良分类 / 严重度 / PCA 摘要 / 创建时间）。
// 复用 NcrListView 的 el-table + el-tag + el-empty 模式。
import { ref } from 'vue'
import type { LibraryEntry } from '@/types/analytics'

const props = defineProps<{ results: LibraryEntry[]; loading?: boolean }>()
const emit = defineEmits<{ search: [kw: string] }>()

const kw = ref('')

function onSearch(): void {
  emit('search', kw.value.trim())
}

/** severity → el-tag type 映射（critical→danger / major→warning / minor→info）。 */
function severityTagType(severity: string): 'danger' | 'warning' | 'info' {
  if (severity === 'critical') return 'danger'
  if (severity === 'major') return 'warning'
  return 'info'
}

function severityLabel(severity: string): string {
  if (severity === 'critical') return '严重'
  if (severity === 'major') return '主要'
  if (severity === 'minor') return '次要'
  return severity
}
</script>

<template>
  <div class="library-search">
    <h3 class="section-title">问题库检索</h3>
    <div class="search-row">
      <el-input
        v-model="kw"
        placeholder="输入关键字（如 焊点 / 虚焊）"
        clearable
        style="width: 360px"
        @keyup.enter="onSearch"
      />
      <el-button type="primary" @click="onSearch">检索</el-button>
    </div>

    <div class="table-wrap" v-loading="props.loading">
      <el-table :data="props.results" border stripe style="width: 100%">
        <el-table-column prop="ncr_code" label="NCR 编码" width="200" />
        <el-table-column prop="defect_code" label="不良分类" width="160" />
        <el-table-column label="严重度" width="100">
          <template #default="{ row }">
            <el-tag :type="severityTagType(row.severity)" size="small">
              {{ severityLabel(row.severity) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="pca_summary" label="PCA 摘要" min-width="360" show-overflow-tooltip />
        <el-table-column label="创建时间" width="160">
          <template #default="{ row }">
            {{ row.created_at ? row.created_at.slice(0, 16) : '-' }}
          </template>
        </el-table-column>
      </el-table>
      <el-empty v-if="!props.loading && props.results.length === 0" description="无匹配记录" />
    </div>
  </div>
</template>

<style scoped>
.library-search {
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.section-title {
  margin: 0;
  font-size: 16px;
  font-weight: 600;
  color: var(--ink-900, #111827);
}
.search-row {
  display: flex;
  align-items: center;
  gap: 8px;
}
.table-wrap {
  border: 1px solid var(--hairline, #e5e7eb);
  border-radius: var(--border-radius, 2px);
  background: #fff;
  padding: 12px;
}
</style>
