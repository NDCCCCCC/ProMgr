<script setup lang="ts">
// ReportPreviewPane —— 报告 HTML 预览 iframe（Phase 6 06-02b Task 2，RPT-02/03）。
//
// T-06-02b-1 mitigation: iframe sandbox attribute EXCLUDING allow-scripts。
// 预览 HTML 由服务端 text/template 渲染（06-02a，auto-escape bound data）；
// admin-authored 模板 HTML 直通（admin 是 RBAC-gated 信任边界），但即便模板
// 含 <script>，sandbox="" 默认拒绝脚本执行 + allow-same-origin 让样式仍能加载。
//
// 设计：
//   - v-if html else el-empty —— 无内容时显示「暂无预览」
//   - iframe :srcdoc="html" —— 直接消费服务端 HTML 字符串
//   - sandbox="allow-same-origin" —— 允许同源（CSS 资源加载）但禁脚本（无 allow-scripts）
//   - 加载中显示 loading mask（loadPreview 期间）
import { computed } from 'vue'

const props = defineProps<{
  /** 服务端渲染的 HTML 字符串（来自 reportInstance.previewHtml）。 */
  html: string
  /** 是否正在加载预览（显示 mask）。 */
  loading?: boolean
}>()

const hasContent = computed<boolean>(() => !!props.html && props.html.trim().length > 0)
</script>

<template>
  <div class="preview-pane" v-loading="loading">
    <iframe
      v-if="hasContent"
      :srcdoc="html"
      class="preview-frame"
      sandbox="allow-same-origin"
      referrerpolicy="no-referrer"
      title="报告预览"
    />
    <el-empty v-else description="暂无预览 — 请选择模板与批次后点击「生成预览」" />
  </div>
</template>

<style scoped>
.preview-pane {
  width: 100%;
  min-height: 600px;
  display: flex;
  flex-direction: column;
  background: #fff;
  border: 1px solid var(--hairline, #e5e7eb);
  border-radius: var(--border-radius, 2px);
  overflow: hidden;
}
.preview-frame {
  width: 100%;
  min-height: 600px;
  border: 0;
  flex: 1 1 auto;
  background: #fff;
}
.preview-pane :deep(.el-empty) {
  flex: 1 1 auto;
  display: flex;
  flex-direction: column;
  justify-content: center;
}
</style>
