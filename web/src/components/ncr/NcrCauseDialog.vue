<script setup lang="ts">
// NcrCauseDialog —— 鱼骨图三级下钻 dialog（Phase 5 05-03 Task 1，CONTEXT §D-12 + §D-13 + §D-15）。
//
// 用途：鱼骨图大骨端点 click → 弹 dialog 录入大骨（category 固定 + level=1 + content 必填）
//      + 中骨列表（level=2，parent_id=大骨）+ 小骨列表（level=3+）
//
// 实现：
//   - 提交时调 ncrApi.addCause 三次（一次性串行；level=1 大骨 → level=2 中骨 → level=3 小骨）
//   - 5Why 警告：level ≥4 时 tooltip「5Why 通常不超过 5 层」
//   - ROOT 勾选：is_root switch，提交时若勾选则调 toggleCauseRoot
//   - WR-08：链式 addCause 没有事务，中途失败会留下「大骨已建、子骨半拉」的脏状态；
//     catch 块里 reload store 的 causes 同步服务端真值，避免 UI 仍显示干净的空白表单。
//
// 依赖：Element Plus + ncrApi + ElMessage + ncrStore（仅 catch 块 reload 用）。
import { ref, watch } from 'vue'
import { ElMessage } from 'element-plus'
import * as ncrApi from '@/api/ncr'
import type { NcrCauseCategory } from '@/api/ncr'
import { useNcrStore } from '@/stores/ncr'

const causeStore = useNcrStore()

const props = defineProps<{
  modelValue: boolean
  category: NcrCauseCategory
  ncrId: number
}>()

const emit = defineEmits<{
  (e: 'update:modelValue', v: boolean): void
  (e: 'submitted'): void
}>()

// —— 大骨表单（level=1）——
const form = ref({ content: '', is_root: false })
// —— 子原因（中骨+小骨，level=2/3）——
const children = ref<Array<{ content: string; is_root: boolean; level: number }>>([])

const CATEGORY_LABELS: Record<NcrCauseCategory, string> = {
  man: '人',
  machine: '机',
  material: '料',
  method: '法',
  measurement: '测',
  environment: '环',
}

// 打开 dialog 时重置表单
watch(
  () => props.modelValue,
  (v) => {
    if (v) {
      form.value = { content: '', is_root: false }
      children.value = []
    }
  }
)

function addChild(level: number): void {
  if (level >= 4) {
    ElMessage.warning('5Why 通常不超过 5 层')
    return
  }
  children.value.push({ content: '', is_root: false, level })
}

function removeChild(idx: number): void {
  children.value.splice(idx, 1)
}

const submitting = ref(false)

async function onSubmit(): Promise<void> {
  if (!form.value.content.trim()) {
    ElMessage.warning('请填写大骨内容')
    return
  }
  submitting.value = true
  try {
    // 1) 大骨 level=1
    const env = await ncrApi.addCause(props.ncrId, {
      category: props.category,
      content: form.value.content.trim(),
    })
    const parentId = env.data.id

    // 2) 大骨 ROOT 勾选
    if (form.value.is_root) {
      await ncrApi.toggleCauseRoot(props.ncrId, parentId)
    }

    // 3) 中骨 + 小骨（level=2 / level=3+）按顺序递归添加
    let lastParentId = parentId
    for (const child of children.value) {
      if (!child.content.trim()) continue
      const childEnv = await ncrApi.addCause(props.ncrId, {
        category: props.category,
        content: child.content.trim(),
        parent_id: lastParentId,
      })
      if (child.is_root) {
        await ncrApi.toggleCauseRoot(props.ncrId, childEnv.data.id)
      }
      lastParentId = childEnv.data.id
    }

    ElMessage.success('已添加原因链')
    emit('submitted')
    emit('update:modelValue', false)
  } catch (e) {
    // WR-08：链式 addCause 非事务，中途失败会留下「大骨已建、子骨半拉」的脏状态。
    // 重新拉一次 causes 同步服务端真值，避免对话框表单看着干净、鱼骨图却已落了半条。
    try {
      await causeStore.reloadLight()
    } catch {
      // reload 自身失败由 http interceptor 弹，忽略以保留原始错误上下文
    }
    ElMessage.warning('部分原因保存失败，已同步服务端最新状态，请检查鱼骨图后重试')
  } finally {
    submitting.value = false
  }
}

function onCancel(): void {
  emit('update:modelValue', false)
}
</script>

<template>
  <el-dialog
    :model-value="modelValue"
    :title="`录入根因 · ${CATEGORY_LABELS[category]}（${category}）`"
    width="640px"
    :close-on-click-modal="false"
    @update:model-value="emit('update:modelValue', $event)"
  >
    <div class="cause-dialog">
      <!-- 大骨录入 -->
      <div class="section major-bone">
        <div class="section-title">
          <span class="badge">大骨</span>
          <span class="hint">level=1 · 必填</span>
        </div>
        <el-input
          v-model="form.content"
          type="textarea"
          :rows="3"
          placeholder="如 操作员未佩戴防静电手环"
          maxlength="200"
          show-word-limit
        />
        <div class="root-toggle">
          <el-switch v-model="form.is_root" />
          <span class="label">勾选为根本原因（ROOT CAUSE）</span>
        </div>
      </div>

      <el-divider />

      <!-- 中骨 + 小骨 -->
      <div class="section children">
        <div class="section-title">
          <span class="badge">子原因（5Why）</span>
          <span class="hint">level≥2 · 可选</span>
          <el-button size="small" type="primary" plain @click="addChild(children.length + 2)">
            + 添加子原因
          </el-button>
        </div>

        <div v-if="children.length === 0" class="empty-hint">
          暂无子原因。如需追问根因（Why? Why? Why?），点上方按钮添加。
        </div>

        <div v-for="(child, idx) in children" :key="idx" class="child-row">
          <div class="child-meta">
            <span class="level-badge">level={{ child.level }}</span>
            <el-tooltip
              v-if="child.level >= 4"
              content="5Why 通常不超过 5 层"
              placement="top"
            >
              <el-tag size="small" type="warning">≥4 层警告</el-tag>
            </el-tooltip>
            <div class="child-actions">
              <el-switch v-model="child.is_root" size="small" />
              <span class="label">ROOT</span>
              <el-button size="small" link type="danger" @click="removeChild(idx)">删除</el-button>
            </div>
          </div>
          <el-input
            v-model="child.content"
            type="textarea"
            :rows="2"
            placeholder="追问原因内容"
            maxlength="200"
            show-word-limit
          />
        </div>
      </div>
    </div>

    <template #footer>
      <el-button @click="onCancel">取消</el-button>
      <el-button type="primary" :loading="submitting" @click="onSubmit">提交</el-button>
    </template>
  </el-dialog>
</template>

<style scoped>
.cause-dialog {
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.section {
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.section-title {
  display: flex;
  align-items: center;
  gap: 8px;
}
.badge {
  display: inline-block;
  padding: 2px 8px;
  background: var(--copper-500);
  color: #fff;
  border-radius: 2px;
  font-size: 12px;
  font-weight: 600;
}
.hint {
  font-size: 12px;
  color: var(--ansi-grey-500, #6B7280);
  margin-right: auto;
}
.root-toggle {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-top: 8px;
}
.root-toggle .label {
  font-size: 13px;
  color: var(--ink-900, #111827);
}
.empty-hint {
  font-size: 12px;
  color: var(--ansi-grey-500, #6B7280);
  padding: 8px 12px;
  background: var(--ansi-grey-100, #F3F4F6);
  border-radius: 2px;
}
.child-row {
  display: flex;
  flex-direction: column;
  gap: 4px;
  padding: 8px;
  border: 1px solid var(--hairline, #e5e7eb);
  border-radius: 2px;
  background: #fafafa;
}
.child-meta {
  display: flex;
  align-items: center;
  gap: 8px;
}
.level-badge {
  display: inline-block;
  padding: 2px 6px;
  background: var(--steel-400, #94a3b8);
  color: #fff;
  border-radius: 2px;
  font-size: 11px;
  font-weight: 600;
}
.child-actions {
  margin-left: auto;
  display: flex;
  align-items: center;
  gap: 4px;
}
.child-actions .label {
  font-size: 11px;
  color: var(--ansi-red-700, #B91C1C);
  font-weight: 600;
}
</style>