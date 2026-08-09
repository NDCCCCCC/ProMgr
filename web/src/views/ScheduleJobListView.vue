<script setup lang="ts">
// ScheduleJobListView —— 定时任务管理（Phase 6 06-01b Task 3，SCHED-01..04）。
//
// Admin 视角：列出所有 schedule_jobs（built-in 3 + admin 自定义），支持：
//   - 启停切换（el-switch → PATCH status=enabled/disabled）
//   - 手动触发（POST /:id/trigger → 写一条 ScheduleLog，刷新列表 last_run_at）
//   - 查看日志（el-drawer 展示 schedule_logs）
//
// 表格用 el-table（非 el-table-v2）—— 任务行数永远 ≤ ~20（built-in 3 + admin 罕加），
// virtualization 无收益；对齐 DictTestCategoryView 的 admin CRUD 表格惯例。
//
// 复用 _tokens.css ANSI/copper 变量；不引新色族。
import { computed, onMounted, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { useScheduleJobStore } from '@/stores/scheduleJob'
import { useAuthStore } from '@/stores/auth'
import CronExpressionLabel from '@/components/schedule/CronExpressionLabel.vue'
import ScheduleLogDrawer from '@/components/schedule/ScheduleLogDrawer.vue'
import type { ScheduleJob } from '@/api/schedule'

const store = useScheduleJobStore()
const auth = useAuthStore()

// schedule:write = admin only（06-01a rbac.go 已落定）；前端用 v-if 兜底隐藏写按钮。
const canWrite = computed(() => auth.hasPerm('schedule:write'))

// —— 日志 drawer ——
const logDrawerVisible = ref(false)
const logDrawerJobName = ref('')
const logDrawerJobId = ref<number | null>(null)

async function openLogs(job: ScheduleJob): Promise<void> {
  logDrawerJobName.value = job.name
  logDrawerJobId.value = job.id
  logDrawerVisible.value = true
  await store.fetchLogs(job.id)
}

function closeLogs(): void {
  logDrawerVisible.value = false
  store.clearLogs()
}

// —— 启停切换 ——
async function onToggle(job: ScheduleJob, next: boolean): Promise<void> {
  // el-switch 切换；失败时 store.fetchJobs() 会把 status 回滚到服务端真值。
  try {
    await store.toggleJob(job.id, next ? 'enabled' : 'disabled')
    ElMessage.success(next ? '已启用' : '已禁用')
  } catch {
    // http interceptor 已弹错误；store 已 reload 回真值
  }
}

// —— 手动触发 ——
async function onTrigger(job: ScheduleJob): Promise<void> {
  try {
    const log = await store.triggerJob(job.id)
    if (log) {
      ElMessage.success(`已触发；本次结果：${log.result}`)
    } else {
      ElMessage.success('已触发')
    }
  } catch {
    // http interceptor 已弹错误
  }
}

// —— 时间格式化 ——
function formatTime(s: string | null): string {
  if (!s) return '—'
  const d = new Date(s)
  if (Number.isNaN(d.getTime())) return s
  const pad = (n: number): string => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}`
}

function statusTagClass(status: string): string {
  return status === 'enabled' ? 'tag-enabled' : 'tag-disabled'
}
function statusLabel(status: string): string {
  return status === 'enabled' ? '启用' : '禁用'
}

onMounted(() => {
  store.fetchJobs()
})
</script>

<template>
  <div class="schedule-job-list">
    <div class="toolbar">
      <h2 class="page-title">定时任务管理</h2>
      <el-button :loading="store.loading" @click="store.fetchJobs()">刷新</el-button>
    </div>

    <el-table
      :data="store.jobs"
      v-loading="store.loading"
      empty-text="暂无定时任务"
      stripe
      size="default"
    >
      <el-table-column prop="code" label="任务代码" min-width="180" show-overflow-tooltip />
      <el-table-column prop="name" label="名称" min-width="160" show-overflow-tooltip />
      <el-table-column label="调度周期" min-width="140">
        <template #default="{ row }">
          <CronExpressionLabel :spec="row.cron_spec" />
        </template>
      </el-table-column>
      <el-table-column prop="handler" label="处理器" min-width="200" show-overflow-tooltip />
      <el-table-column label="状态" width="90">
        <template #default="{ row }">
          <span class="status-tag" :class="statusTagClass(row.status)">
            {{ statusLabel(row.status) }}
          </span>
        </template>
      </el-table-column>
      <el-table-column label="启停" width="80">
        <template #default="{ row }">
          <el-switch
            :model-value="row.status === 'enabled'"
            :disabled="!canWrite"
            @change="(v: boolean) => onToggle(row, v)"
          />
        </template>
      </el-table-column>
      <el-table-column label="上次执行" min-width="150">
        <template #default="{ row }">
          {{ formatTime(row.last_run_at) }}
        </template>
      </el-table-column>
      <el-table-column label="下次执行" min-width="150">
        <template #default="{ row }">
          {{ formatTime(row.next_run_at) }}
        </template>
      </el-table-column>
      <el-table-column prop="fail_count" label="连续失败" width="90" align="right" />
      <el-table-column label="操作" width="180" fixed="right">
        <template #default="{ row }">
          <el-button
            size="small"
            type="primary"
            :disabled="!canWrite || row.status !== 'enabled'"
            @click="onTrigger(row)"
          >
            手动触发
          </el-button>
          <el-button size="small" @click="openLogs(row)">日志</el-button>
        </template>
      </el-table-column>
    </el-table>

    <ScheduleLogDrawer
      v-model:visible="logDrawerVisible"
      :job-name="logDrawerJobName"
      :logs="store.logs"
      :loading="store.logsLoading"
    />
  </div>
</template>

<style scoped>
.schedule-job-list {
  padding: 0;
}
.toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 16px;
}
.page-title {
  margin: 0;
  font-size: 18px;
  font-weight: 600;
  color: var(--ansi-grey-900, #111827);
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
</style>
