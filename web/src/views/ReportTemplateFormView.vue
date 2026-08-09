<script setup lang="ts">
// ReportTemplateFormView —— 占位视图（Phase 6 06-01b Task 3 骨架）。
//
// 路由 /report-templates/:id/edit 已在 06-01b 注册；本视图由 06-02a/06-02b 落地
// （模板字段编辑器 + 预览）。占位模式同 ReportTemplateListView。
</script>

<template>
  <div class="placeholder-view">
    <el-empty description="报告模板编辑 — 由 Plan 06-02a/06-02b 落地">
      <template #image>
        <el-icon :size="48" color="var(--copper-500, #b87333)">
          <EditPen />
        </el-icon>
      </template>
    </el-empty>
  </div>
</template>

<script lang="ts">
import { EditPen } from '@element-plus/icons-vue'
</script>

<style scoped>
.placeholder-view {
  display: flex;
  align-items: center;
  justify-content: center;
  min-height: 400px;
}
</style>
