<script setup lang="ts">
// ImportProgressBar —— el-progress 绑定 store.progress（Phase 6 06-03a Task 2，DATA-02）。
//
// 显示规则：
//   - percentage = total > 0 ? round(processed/total*100) : 0
//   - status: completed → success / failed → exception / cancelled → warning / running → undefined
//   - 失败行数 > 0 时在条下方显示 ⚠️ 黄色提示
//
// 复用 _tokens.css ANSI 颜色变量；不引新 token。--el-progress-bar-color 已在 _tokens.css
// 设置为 var(--copper-500)（Phase 2 02-03 锁定），无需 component 级覆盖。
import { computed } from 'vue'
import type { ImportProgress } from '@/stores/importJob'

const props = defineProps<{
  progress: ImportProgress
}>()

const percentage = computed(() => {
  if (props.progress.total <= 0) return 0
  return Math.min(100, Math.round((props.progress.processed / props.progress.total) * 100))
})

const status = computed<'success' | 'exception' | 'warning' | undefined>(() => {
  switch (props.progress.status) {
    case 'completed':
      return 'success'
    case 'failed':
      return 'exception'
    case 'cancelled':
      return 'warning'
    default:
      return undefined
  }
})

const statusLabel = computed(() => {
  switch (props.progress.status) {
    case 'idle':
      return '未开始'
    case 'subscribed':
      return '订阅中'
    case 'running':
      return '导入中'
    case 'completed':
      return '已完成'
    case 'failed':
      return '失败'
    case 'cancelled':
      return '已取消'
    default:
      return props.progress.status
  }
})
</script>

<template>
  <div class="import-progress-bar">
    <el-progress
      :percentage="percentage"
      :status="status"
      :stroke-width="20"
      :text-inside="true"
      :show-text="true"
    />
    <div class="meta">
      <span class="meta-item">状态：{{ statusLabel }}</span>
      <span class="meta-item">已处理：{{ progress.processed }} / {{ progress.total }}</span>
      <span v-if="progress.failed > 0" class="meta-item meta-failed">
        ⚠ 失败：{{ progress.failed }}
      </span>
    </div>
  </div>
</template>

<style scoped>
.import-progress-bar {
  padding: 0;
}
.meta {
  margin-top: 8px;
  display: flex;
  gap: 16px;
  font-size: 13px;
  color: var(--ansi-grey-700, #374151);
}
.meta-item {
  display: inline-flex;
  align-items: center;
}
.meta-failed {
  color: var(--ansi-amber-700, #8a5a00);
  font-weight: 600;
}
</style>
