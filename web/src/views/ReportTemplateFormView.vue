<script setup lang="ts">
// ReportTemplateFormView —— 报告模板新增/编辑（Phase 6 06-02b Task 2，RPT-01）。
//
// 表单字段：code (创建后不可改) + name + type + format + content (TemplateEditor)。
//
// 提交链：
//   - 新增：POST /report-templates（code + name + type + format + content）
//   - 编辑：PUT /report-templates/:id（指针字段 partial update；改 content 触发 D-08 版本链）
//   - 成功 → 返回 /report-templates 列表（store.fetchList 由列表 onMounted 触发刷新）
//   - 失败 → store.rollback() 已恢复列表（防止 UI 与服务端真值分歧），表单保留输入供用户重试
//
// 路由 :id = 'new' → 新建；数字 → 编辑（onMounted 拉 detail）。
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { useReportTemplateStore } from '@/stores/reportTemplate'
import TemplateEditor from '@/components/report/TemplateEditor.vue'
import type { ReportType, ReportFormat } from '@/api/report'

const route = useRoute()
const router = useRouter()
const store = useReportTemplateStore()

const isEdit = ref(false)
const templateId = ref<number | null>(null)
const submitting = ref(false)

const form = ref({
  code: '',
  name: '',
  type: 'test' as ReportType,
  format: 'pdf' as ReportFormat,
  content: '',
})

const typeOptions = [
  { value: 'test', label: '测试报告' },
  { value: 'ncr', label: '异常报告' },
  { value: 'gate', label: '阶段门' },
]
const formatOptions = [
  { value: 'pdf', label: 'PDF' },
  { value: 'xlsx', label: 'Excel' },
  { value: 'html', label: 'HTML' },
]

const title = computed(() => (isEdit.value ? '编辑报告模板' : '新建报告模板'))

async function loadIfEdit(): Promise<void> {
  const id = route.params.id as string | undefined
  if (!id || id === 'new') {
    isEdit.value = false
    return
  }
  isEdit.value = true
  templateId.value = Number(id)
  await store.fetchOne(templateId.value)
  if (store.currentTemplate) {
    form.value = {
      code: store.currentTemplate.code,
      name: store.currentTemplate.name,
      type: store.currentTemplate.type,
      format: store.currentTemplate.format,
      content: store.currentTemplate.content,
    }
  }
}

async function onSubmit(): Promise<void> {
  // 客户端预校验（服务端会再校验一次）
  if (!form.value.code.trim()) {
    ElMessage.warning('模板编码必填')
    return
  }
  if (!form.value.name.trim()) {
    ElMessage.warning('模板名称必填')
    return
  }
  if (!form.value.content.trim()) {
    ElMessage.warning('模板内容不能为空')
    return
  }
  // 64KB 软上限（对齐服务端 T-06-02-4）
  if (form.value.content.length > 64 * 1024) {
    ElMessage.error('模板内容超过 64KB 上限')
    return
  }

  submitting.value = true
  try {
    if (isEdit.value && templateId.value !== null) {
      // PUT partial update —— name/type/format 始终发；content 改了发（后端 hash 检测是否真改）
      await store.updateTemplate(templateId.value, {
        name: form.value.name,
        type: form.value.type,
        format: form.value.format,
        content: form.value.content,
      })
      ElMessage.success('模板已更新（若内容变更会生成新版本 v+1）')
    } else {
      await store.createTemplate({
        code: form.value.code,
        name: form.value.name,
        type: form.value.type,
        format: form.value.format,
        content: form.value.content,
      })
      ElMessage.success('模板已创建')
    }
    router.push({ name: 'report-templates' })
  } catch {
    // http interceptor 已弹错误；store 已 rollback
  } finally {
    submitting.value = false
  }
}

function onCancel(): void {
  router.push({ name: 'report-templates' })
}

onMounted(loadIfEdit)
</script>

<template>
  <div class="report-template-form">
    <div class="toolbar">
      <h2 class="page-title">{{ title }}</h2>
      <el-button @click="onCancel">← 返回列表</el-button>
    </div>

    <el-form label-width="100px" class="basic-form">
      <el-form-item label="编码" required>
        <el-input
          v-model="form.code"
          :disabled="isEdit"
          placeholder="如 RPT-TEST-DEFAULT"
        />
        <div class="field-hint">创建后不可修改；与产品/批次编码同样作为业务标识</div>
      </el-form-item>
      <el-form-item label="名称" required>
        <el-input v-model="form.name" placeholder="如 默认测试报告模板" />
      </el-form-item>
      <el-form-item label="类型">
        <el-select v-model="form.type" placeholder="选择类型">
          <el-option v-for="o in typeOptions" :key="o.value" :value="o.value" :label="o.label" />
        </el-select>
      </el-form-item>
      <el-form-item label="默认格式">
        <el-select v-model="form.format" placeholder="选择默认导出格式">
          <el-option v-for="o in formatOptions" :key="o.value" :value="o.value" :label="o.label" />
        </el-select>
        <div class="field-hint">用户在生成报告时可覆盖该默认值</div>
      </el-form-item>
    </el-form>

    <div class="content-section">
      <div class="section-title">模板内容（HTML + text/template 占位符）</div>
      <TemplateEditor v-model="form.content" :disabled="submitting" />
    </div>

    <div class="form-footer">
      <el-button @click="onCancel">取消</el-button>
      <el-button type="primary" :loading="submitting" @click="onSubmit">
        {{ isEdit ? '保存修改' : '创建模板' }}
      </el-button>
    </div>
  </div>
</template>

<style scoped>
.report-template-form {
  display: flex;
  flex-direction: column;
  gap: 16px;
}
.toolbar {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
.page-title {
  margin: 0;
  font-size: 18px;
  font-weight: 600;
  color: var(--ansi-grey-900, #111827);
}
.basic-form {
  max-width: 720px;
}
.field-hint {
  font-size: 11px;
  color: var(--ansi-grey-500, #6B7280);
  margin-top: 2px;
}
.content-section {
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.section-title {
  font-size: 13px;
  font-weight: 600;
  color: var(--ansi-grey-700, #374151);
}
.form-footer {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
  padding-top: 8px;
  border-top: 1px solid var(--hairline, #e5e7eb);
}
</style>
