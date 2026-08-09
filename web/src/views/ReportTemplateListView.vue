<script setup lang="ts">
// ReportTemplateListView —— 占位视图（Phase 6 06-01b Task 3 骨架）。
//
// 路由 /report-templates 已在 06-01b 注册；本视图由 06-02a/06-02b 落地真实实现
// （报告模板 CRUD + 字段配置）。与后端 internal/handler/report.go 的 501 stub
// handler 同款「骨架先行」模式 —— 路由可达，视图待填。
//
// 对齐 plan acceptance：reportTemplate/reportInstance stores NOT YET created (lands in 06-02b)。
</script>

<template>
  <div class="placeholder-view">
    <el-empty description="报告模板管理 — 由 Plan 06-02a/06-02b 落地">
      <template #image>
        <el-icon :size="48" color="var(--copper-500, #b87333)">
          <Document />
        </el-icon>
      </template>
    </el-empty>
  </div>
</template>

<script lang="ts">
import { Document } from '@element-plus/icons-vue'
</script>

<style scoped>
.placeholder-view {
  display: flex;
  align-items: center;
  justify-content: center;
  min-height: 400px;
}
</style>
