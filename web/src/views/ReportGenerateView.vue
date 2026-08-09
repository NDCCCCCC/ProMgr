<script setup lang="ts">
// ReportGenerateView —— 占位视图（Phase 6 06-01b Task 3 骨架）。
//
// 路由 /reports/generate 已在 06-01b 注册；本视图由 06-02a/06-02b 落地
// （选模板 + 选批次 → 生成 PDF/Excel 报告）。占位模式同 ReportTemplateListView。
</script>

<template>
  <div class="placeholder-view">
    <el-empty description="生成测试报告 — 由 Plan 06-02a/06-02b 落地">
      <template #image>
        <el-icon :size="48" color="var(--copper-500, #b87333)">
          <Histogram />
        </el-icon>
      </template>
    </el-empty>
  </div>
</template>

<script lang="ts">
import { Histogram } from '@element-plus/icons-vue'
</script>

<style scoped>
.placeholder-view {
  display: flex;
  align-items: center;
  justify-content: center;
  min-height: 400px;
}
</style>
