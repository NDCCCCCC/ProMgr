<script setup lang="ts">
// SyncLogListView —— 占位视图（Phase 6 06-01b Task 3 骨架）。
//
// 路由 /sync/logs 已在 06-01b 注册；本视图由 06-03b 落地
// （同步执行日志列表 + 失败重试）。占位模式同 SyncConfigListView。
</script>

<template>
  <div class="placeholder-view">
    <el-empty description="同步执行日志 — 由 Plan 06-03b 落地">
      <template #image>
        <el-icon :size="48" color="var(--copper-500, #b87333)">
          <List />
        </el-icon>
      </template>
    </el-empty>
  </div>
</template>

<script lang="ts">
import { List } from '@element-plus/icons-vue'
</script>

<style scoped>
.placeholder-view {
  display: flex;
  align-items: center;
  justify-content: center;
  min-height: 400px;
}
</style>
