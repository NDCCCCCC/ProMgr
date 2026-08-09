<script setup lang="ts">
// SyncConfigListView —— 占位视图（Phase 6 06-01b Task 3 骨架）。
//
// 路由 /sync/configs 已在 06-01b 注册；本视图由 06-03b 落地
// （Mock ERP/MES 同步配置 CRUD + 手动触发）。占位模式同 ReportTemplateListView，
// 与后端 internal/handler/sync.go 的 501 stub handler 同款「骨架先行」模式。
</script>

<template>
  <div class="placeholder-view">
    <el-empty description="ERP/MES 同步配置 — 由 Plan 06-03b 落地">
      <template #image>
        <el-icon :size="48" color="var(--copper-500, #b87333)">
          <Connection />
        </el-icon>
      </template>
    </el-empty>
  </div>
</template>

<script lang="ts">
import { Connection } from '@element-plus/icons-vue'
</script>

<style scoped>
.placeholder-view {
  display: flex;
  align-items: center;
  justify-content: center;
  min-height: 400px;
}
</style>
