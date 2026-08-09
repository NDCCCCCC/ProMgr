<script setup lang="ts">
// SyncLogListView —— Mock ERP/MES 同步日志列表 + 重试（Phase 6 06-03b Task 3，DATA-04/05）。
//
// 视角：admin（sync:read 全员可读，sync:write admin 才能重试）。
// 功能：
//   - 列出全部 sync_logs（ newest-first ）
//   - 按 config_id / result 过滤
//   - 失败日志行（result==='failed'）显示 Retry 按钮 → POST /sync/logs/:id/retry
//   - 点行展开 mock payload JSON（演示真实集成感）
//
// 表格用 el-table（非 el-table-v2）—— 同步日志 demo 体量小（演示 ~10-50 行）。
// 复用 _tokens.css ANSI/copper 变量；不引新色族。
import { computed, onMounted, reactive, ref } from 'vue' // eslint-disable-line no-unused-vars
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { useSyncConfigStore } from '@/stores/syncConfig'
import { useSyncLogStore } from '@/stores/syncConfig'
import { useAuthStore } from '@/stores/auth'
import { parseMockPayload, type SyncLog, type SyncResult } from '@/api/sync'

const route = useRoute()
const router = useRouter()
const configStore = useSyncConfigStore()
const logStore = useSyncLogStore()
const auth = useAuthStore()

const canWrite = computed(() => auth.hasPerm('sync:write'))

// —— 筛选 ——
const filters = reactive({
  config_id: '' as string | number,
  result: '' as SyncResult | '',
})
const configFilterOptions = computed(() => {
  return configStore.configs.map((c) => ({ value: String(c.id), label: `${c.code} — ${c.name}` }))
})

function configNameOf(id: number): string {
  const c = configStore.configs.find((x) => x.id === id)
  return c ? c.code : `#${id}`
}

// —— 列表加载 ——
async function fetchLogs(): Promise<void> {
  const params: { config_id?: number; result?: SyncResult } = {}
  if (filters.config_id !== '') {
    params.config_id = Number(filters.config_id)
  }
  if (filters.result) {
    params.result = filters.result
  }
  await logStore.fetchList(params)
}

function onSearch(): Promise<void> {
  return fetchLogs()
}

onMounted(async () => {
  // 路由 query ?config_id=X 自动预填筛选
  const qid = route.query.config_id
  if (typeof qid === 'string' && qid) {
    filters.config_id = qid
  }
  // 并行加载 configs（用于行内 config_id → name 解析 + 筛选下拉）+ logs
  await Promise.all([configStore.fetchList(), fetchLogs()])
})

// —— 重试 ——
async function onRetry(row: SyncLog): Promise<void> {
  try {
    const newLog = await logStore.retryLog(row.id)
    if (newLog) {
      ElMessage.success(`已重试；新日志 ID=${newLog.id}`)
    }
    await fetchLogs() // reload
  } catch {
    // http interceptor 已弹错误
  }
}

// —— 展开行：mock payload JSON ——
const expandedRowKeys = ref<number[]>([])

function toggleExpand(row: SyncLog): void {
  const idx = expandedRowKeys.value.indexOf(row.id)
  if (idx >= 0) {
    expandedRowKeys.value.splice(idx, 1)
  } else {
    expandedRowKeys.value.push(row.id)
  }
}

function isExpanded(row: SyncLog): boolean {
  return expandedRowKeys.value.includes(row.id)
}

function prettyPayload(message: string): string {
  const payload = parseMockPayload(message)
  if (!payload) return message
  return JSON.stringify(payload, null, 2)
}

// —— 时间格式化 ——
function formatTime(s: string | null): string {
  if (!s) return '—'
  const d = new Date(s)
  if (Number.isNaN(d.getTime())) return s
  const pad = (n: number): string => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}`
}

function resultTagClass(result: string): string {
  switch (result) {
    case 'success': return 'tag-success'
    case 'partial': return 'tag-partial'
    case 'failed': return 'tag-failed'
    default: return 'tag-unknown'
  }
}
function resultLabel(result: string): string {
  switch (result) {
    case 'success': return '成功'
    case 'partial': return '部分'
    case 'failed': return '失败'
    default: return result
  }
}

// —— 路由跳回配置页 ——
function goConfigs(): void {
  router.push('/sync/configs')
}
</script>

<template>
  <div class="sync-log-list">
    <div class="toolbar">
      <h2 class="page-title">同步执行日志</h2>
      <div class="actions">
        <el-button @click="goConfigs">← 返回配置</el-button>
        <el-button :loading="logStore.loading" @click="onSearch">刷新</el-button>
      </div>
    </div>

    <div class="filters">
      <el-select
        v-model="filters.config_id"
        placeholder="全部配置"
        clearable
        style="width: 280px"
        @change="onSearch"
      >
        <el-option
          v-for="opt in configFilterOptions"
          :key="opt.value"
          :label="opt.label"
          :value="opt.value"
        />
      </el-select>
      <el-select
        v-model="filters.result"
        placeholder="全部结果"
        clearable
        style="width: 140px"
        @change="onSearch"
      >
        <el-option label="成功" value="success" />
        <el-option label="部分" value="partial" />
        <el-option label="失败" value="failed" />
      </el-select>
    </div>

    <el-table
      :data="logStore.logs"
      v-loading="logStore.loading"
      empty-text="暂无同步日志"
      stripe
      size="default"
    >
      <el-table-column label="ID" width="70" prop="id" />
      <el-table-column label="配置" min-width="180">
        <template #default="{ row }">
          {{ configNameOf(row.config_id) }}
        </template>
      </el-table-column>
      <el-table-column label="结果" width="90">
        <template #default="{ row }">
          <span class="status-tag" :class="resultTagClass(row.result)">
            {{ resultLabel(row.result) }}
          </span>
        </template>
      </el-table-column>
      <el-table-column prop="records_in" label="入站记录" width="100" align="right" />
      <el-table-column prop="records_out" label="出站记录" width="100" align="right" />
      <el-table-column label="Payload" min-width="280">
        <template #default="{ row }">
          <div class="payload-cell">
            <span class="payload-summary">
              {{ parseMockPayload(row.message)?.summary || row.message.slice(0, 60) }}
            </span>
            <el-button
              size="small"
              link
              type="primary"
              @click="toggleExpand(row)"
            >
              {{ isExpanded(row) ? '收起' : '展开 JSON' }}
            </el-button>
          </div>
          <pre v-if="isExpanded(row)" class="payload-json">{{ prettyPayload(row.message) }}</pre>
        </template>
      </el-table-column>
      <el-table-column label="开始时间" min-width="160">
        <template #default="{ row }">
          {{ formatTime(row.started_at) }}
        </template>
      </el-table-column>
      <el-table-column label="结束时间" min-width="160">
        <template #default="{ row }">
          {{ formatTime(row.finished_at) }}
        </template>
      </el-table-column>
      <el-table-column label="操作" width="100" fixed="right">
        <template #default="{ row }">
          <el-button
            v-if="row.result === 'failed' && canWrite"
            size="small"
            type="warning"
            @click="onRetry(row)"
          >
            重试
          </el-button>
          <span v-else class="muted">—</span>
        </template>
      </el-table-column>
    </el-table>
  </div>
</template>

<style scoped>
.sync-log-list {
  padding: 0;
}
.toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 12px;
}
.toolbar .actions {
  display: flex;
  gap: 8px;
}
.page-title {
  margin: 0;
  font-size: 18px;
  font-weight: 600;
  color: var(--ansi-grey-900, #111827);
}
.filters {
  display: flex;
  gap: 12px;
  margin-bottom: 12px;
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
.tag-success {
  color: var(--ansi-green-700, #316335);
  background: var(--ansi-green-300, #C5D8C6);
  border-color: var(--ansi-green-300, #C5D8C6);
}
.tag-partial {
  color: var(--ansi-yellow--700, #8a5b00);
  background: var(--ansi-yellow-300, #F2D795);
  border-color: var(--ansi-yellow-300, #F2D795);
}
.tag-failed {
  color: var(--ansi-red-700, #8b2323);
  background: var(--ansi-red-300, #F4C7C7);
  border-color: var(--ansi-red-300, #F4C7C7);
}
.tag-unknown {
  color: var(--ansi-grey-700, #374151);
  background: var(--ansi-grey-100, #F3F4F6);
  border-color: var(--ansi-grey-300, #D1D5DB);
}
.payload-cell {
  display: flex;
  align-items: center;
  gap: 8px;
}
.payload-summary {
  font-family: var(--font-mono, monospace);
  font-size: 12px;
  color: var(--ansi-grey-700, #374151);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.payload-json {
  margin: 8px 0 0 0;
  padding: 8px;
  background: var(--ansi-grey-100, #F3F4F6);
  border: 1px solid var(--hairline, #e5e7eb);
  border-radius: var(--border-radius, 2px);
  font-family: var(--font-mono, monospace);
  font-size: 11px;
  color: var(--ansi-grey-900, #111827);
  max-height: 240px;
  overflow: auto;
  white-space: pre-wrap;
  word-break: break-all;
}
.muted {
  color: var(--ansi-grey-500, #6b7280);
}
</style>
