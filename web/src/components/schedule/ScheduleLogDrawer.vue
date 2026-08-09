<script setup lang="ts">
// ScheduleLogDrawer —— 调度日志抽屉（Phase 6 06-01b Task 3，SCHED-03）。
//
// el-drawer + el-table 展示某任务的 schedule_logs（执行历史）：
//   - started_at / finished_at / duration_ms / result / message
//   - result 用 ANSI 语义色 tag（success=绿 / failed=红 / skipped=灰）
//
// 父组件控制可见性（v-model:visible）；打开时父组件调 store.fetchLogs(jobId)。
// 复用 _tokens.css ANSI 色，不引新色族。
import { computed } from 'vue'
import type { ScheduleLog, ScheduleLogResult } from '@/api/schedule'

const props = defineProps<{
  visible: boolean
  jobName: string
  logs: ScheduleLog[]
  loading: boolean
}>()

const emit = defineEmits<{
  (e: 'update:visible', v: boolean): void
}>()

const innerVisible = computed({
  get: () => props.visible,
  set: (v: boolean) => emit('update:visible', v),
})

// result → tag type + 中文标签
const RESULT_META: Record<ScheduleLogResult, { tagClass: string; label: string }> = {
  success: { tagClass: 'tag-success', label: '成功' },
  failed: { tagClass: 'tag-failed', label: '失败' },
  skipped: { tagClass: 'tag-skipped', label: '跳过' },
}

function formatTime(s: string | null): string {
  if (!s) return '—'
  // 后端给 RFC3339；前端按本地时区展示 YYYY-MM-DD HH:MM:SS
  const d = new Date(s)
  if (Number.isNaN(d.getTime())) return s
  const pad = (n: number): string => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}`
}

function formatDuration(ms: number): string {
  if (ms < 1) return '—'
  if (ms < 1000) return `${ms}ms`
  if (ms < 60000) return `${(ms / 1000).toFixed(2)}s`
  return `${(ms / 60000).toFixed(2)}min`
}
</script>

<template>
  <el-drawer
    v-model="innerVisible"
    :title="`执行日志 — ${props.jobName}`"
    direction="rtl"
    size="640px"
    :destroy-on-close="true"
  >
    <el-table
      :data="props.logs"
      v-loading="props.loading"
      empty-text="暂无执行记录"
      stripe
      size="small"
    >
      <el-table-column prop="started_at" label="开始时间" min-width="160">
        <template #default="{ row }">
          {{ formatTime(row.started_at) }}
        </template>
      </el-table-column>
      <el-table-column prop="finished_at" label="结束时间" min-width="160">
        <template #default="{ row }">
          {{ formatTime(row.finished_at) }}
        </template>
      </el-table-column>
      <el-table-column prop="duration_ms" label="耗时" width="90">
        <template #default="{ row }">
          {{ formatDuration(row.duration_ms) }}
        </template>
      </el-table-column>
      <el-table-column prop="result" label="结果" width="80">
        <template #default="{ row }">
          <span class="result-tag" :class="RESULT_META[row.result as ScheduleLogResult]?.tagClass">
            {{ RESULT_META[row.result as ScheduleLogResult]?.label ?? row.result }}
          </span>
        </template>
      </el-table-column>
      <el-table-column prop="message" label="消息" min-width="200" show-overflow-tooltip />
    </el-table>
  </el-drawer>
</template>

<style scoped>
/* result tag —— 复用 _tokens.css ANSI 语义色（success=green / failed=red / skipped=grey） */
.result-tag {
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
.tag-failed {
  color: var(--ansi-red-700, #A02B22);
  background: var(--ansi-red-300, #EEC3BF);
  border-color: var(--ansi-red-300, #EEC3BF);
}
.tag-skipped {
  color: var(--ansi-grey-700, #374151);
  background: var(--ansi-grey-100, #F3F4F6);
  border-color: var(--ansi-grey-300, #D1D5DB);
}
</style>
