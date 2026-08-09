<script setup lang="ts">
// MaterialImportView —— 占位视图（Phase 6 06-01b Task 3 骨架）。
//
// 路由 /import/materials 已在 06-01b 注册；本视图由 06-03a 落地
// （Excel 上传 + 解析 + 字段映射 + SSE 进度流）。占位模式同 ReportTemplateListView，
// 与后端 internal/handler/import.go 的 501 stub handler 同款「骨架先行」模式。
</script>

<template>
  <div class="placeholder-view">
    <el-empty description="物料 Excel 导入 — 由 Plan 06-03a 落地">
      <template #image>
        <el-icon :size="48" color="var(--copper-500, #b87333)">
          <UploadFilled />
        </el-icon>
      </template>
    </el-empty>
  </div>
</template>

<script lang="ts">
import { UploadFilled } from '@element-plus/icons-vue'
</script>

<style scoped>
.placeholder-view {
  display: flex;
  align-items: center;
  justify-content: center;
  min-height: 400px;
}
</style>
