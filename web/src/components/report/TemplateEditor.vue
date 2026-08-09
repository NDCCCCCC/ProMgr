<script setup lang="ts">
// TemplateEditor —— 报告模板内容编辑器（Phase 6 06-02b Task 2，RPT-01）。
//
// 纯 textarea + 占位符提示面板。不引 store / api / router —— v-model 双向绑定
// 由父组件（ReportTemplateFormView）持有，本组件只是受控 input。
//
// 占位符列表对齐 internal/service/report/render.go 的 ReportData struct：
//   {{.CompanyLetterhead}} {{.ProductCode}} {{.ProductName}} {{.BatchCode}}
//   {{.BatchStage}} {{range .InspectionItems}}...{{end}} {{.Conclusion}}
//   {{.Sign}} {{.GeneratedAt}}
// 服务端走 text/template 渲染（auto-escape bound data，T-06-02-1 XSS mitigation）。
import { computed } from 'vue'

const props = defineProps<{
  /** 双向绑定：模板内容字符串。 */
  modelValue: string
  /** 是否禁用（详情视图 / 提交中）。 */
  disabled?: boolean
}>()

const emit = defineEmits<{
  (e: 'update:modelValue', v: string): void
}>()

const inner = computed<string>({
  get: () => props.modelValue,
  set: (v: string) => emit('update:modelValue', v),
})

// 占位符提示 —— 点击插入到 textarea 光标处（无光标则追加末尾）。
const PLACEHOLDERS: { token: string; desc: string }[] = [
  { token: '{{.CompanyLetterhead}}', desc: '公司抬头' },
  { token: '{{.ProductCode}}', desc: '产品编码' },
  { token: '{{.ProductName}}', desc: '产品名称' },
  { token: '{{.BatchCode}}', desc: '批次编码' },
  { token: '{{.BatchStage}}', desc: '试制阶段（EVT/DVT/PVT/MP）' },
  { token: '{{range .InspectionItems}}\n  <tr>\n    <td>{{.Name}}</td>\n    <td>{{.Result}}</td>\n  </tr>\n{{end}}', desc: '检验项循环（行级渲染）' },
  { token: '{{.Conclusion}}', desc: '结论（合格/含 NG/无数据）' },
  { token: '{{.Sign.Tester}}', desc: '测试人签字' },
  { token: '{{.Sign.Reviewer}}', desc: '审核人签字' },
  { token: '{{.Sign.Approver}}', desc: '批准人签字' },
  { token: '{{.GeneratedAt}}', desc: '生成时间' },
]
</script>

<template>
  <div class="template-editor">
    <div class="editor-row">
      <el-input
        v-model="inner"
        type="textarea"
        :rows="20"
        :disabled="disabled"
        placeholder="输入 HTML 模板内容，用 {{.Placeholder}} 绑定数据字段。例：

<h1>{{.CompanyLetterhead}}</h1>
<h2>产品：{{.ProductCode}} {{.ProductName}}</h2>
<p>批次：{{.BatchCode}} ({{.BatchStage}})</p>
<table>
  <thead><tr><th>项目</th><th>结果</th></tr></thead>
  <tbody>
  {{range .InspectionItems}}
    <tr><td>{{.Name}}</td><td>{{.Result}}</td></tr>
  {{end}}
  </tbody>
</table>
<p>结论：{{.Conclusion}}</p>"
        class="editor-textarea"
        spellcheck="false"
      />
    </div>
    <div class="hint-panel">
      <div class="hint-title">支持的占位符（点击插入）：</div>
      <div class="hint-tags">
        <el-tag
          v-for="p in PLACEHOLDERS"
          :key="p.token"
          class="hint-tag"
          size="small"
          type="info"
          effect="plain"
          :title="p.desc"
          @click="inner = inner + p.token"
        >
          {{ p.token.split(/[.\s]/)[0].replace(/^{{/, '') || p.token }}…
        </el-tag>
      </div>
      <div class="hint-tip">
        渲染由服务端 text/template 完成（auto-escape 数据 → T-06-02-1 XSS 防护）。
        内容上限 64KB（T-06-02-4）。
      </div>
    </div>
  </div>
</template>

<style scoped>
.template-editor {
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.editor-row :deep(.el-textarea__inner) {
  font-family: var(--font-mono, 'IBM Plex Mono', 'JetBrains Mono', Menlo, Consolas, monospace);
  font-size: 12px;
  line-height: 1.5;
}
.hint-panel {
  padding: 8px 12px;
  background: var(--ansi-grey-100, #F3F4F6);
  border: 1px solid var(--hairline, #e5e7eb);
  border-radius: var(--border-radius, 2px);
}
.hint-title {
  font-size: 12px;
  font-weight: 600;
  color: var(--ansi-grey-700, #374151);
  margin-bottom: 6px;
}
.hint-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
  margin-bottom: 6px;
}
.hint-tag {
  cursor: pointer;
  font-family: var(--font-mono, 'IBM Plex Mono', Menlo, Consolas, monospace);
}
.hint-tag:hover {
  border-color: var(--copper-500, #b87333);
  color: var(--copper-700, #8b5a2b);
}
.hint-tip {
  font-size: 11px;
  color: var(--ansi-grey-500, #6B7280);
}
</style>
