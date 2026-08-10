<script setup lang="ts">
// DStepFormD7Prevent —— D7 预防措施（Phase 5 05-03 Task 2，CONTEXT §D-21 + RESEARCH §Pitfall #11）。
//
// 设计要点：
//   - el-table（type=sop/fmea/control_plan 三选 + name + owner + due）+ 增删行
//   - Content 序列化为 JSON 数组（serializePrevent 纯函数 + 严格 try-catch）
//   - Pitfall #11：JSON.stringify 失败 → toast「JSON 格式错误：${err.message}`」且不调 API
//   - 责任人 owner 以 username（字符串）存入 JSON，与既有默认 'tester1' 后向兼容；
//     选项来自 GET /api/v1/users（status=active），不再依赖硬编码 mock
//
// 依赖：Element Plus + ncrApi + ElMessage + serializePrevent helper + usersApi
import { onMounted, ref } from 'vue'
import { ElMessage } from 'element-plus'
import * as ncrApi from '@/api/ncr'
import {
  serializePrevent,
  parsePrevent,
  validatePreventRow,
  type D7PreventRow,
  type D7PreventType,
} from './_dstep-helpers'
import * as usersApi from '@/api/users'
import type { UserListItem } from '@/api/users'
import type { NcrStep } from '@/api/ncr'

const props = defineProps<{
  ncrId: number
}>()

const emit = defineEmits<{
  (e: 'saved'): void
}>()

const TYPE_OPTIONS: Array<{ value: D7PreventType; label: string }> = [
  { value: 'sop', label: 'SOP' },
  { value: 'fmea', label: 'FMEA' },
  { value: 'control_plan', label: '控制计划' },
]

const rows = ref<D7PreventRow[]>([])
const submitting = ref(false)
const loading = ref(false)

// 用户选项来自真实 /users 端点；D7 owner 存 username 字符串（与既有默认 'tester1' 后向兼容）。
const users = ref<UserListItem[]>([])
const usersLoading = ref(false)
const userOptions = () => users.value

async function loadUsers(): Promise<void> {
  usersLoading.value = true
  try {
    const env = await usersApi.listUsers({ status: 'active' })
    if (env.code === 0) {
      users.value = env.data.items
    }
  } catch (e) {
    users.value = []
  } finally {
    usersLoading.value = false
  }
}

async function loadExisting(): Promise<void> {
  loading.value = true
  try {
    const env = await ncrApi.listSteps(props.ncrId)
    const d7 = (env.data || []).find((s: NcrStep) => s.step === 'D7')
    if (d7?.content) {
      rows.value = parsePrevent(d7.content)
    }
  } catch (e) {
    // 失败回退
  } finally {
    loading.value = false
  }
}

function addRow(): void {
  rows.value.push({ type: 'sop', name: '', owner: 'tester1', due: '' })
}

function removeRow(idx: number): void {
  rows.value.splice(idx, 1)
}

async function onSubmit(): Promise<void> {
  if (rows.value.length === 0) {
    ElMessage.warning('至少添加 1 项措施')
    return
  }
  // 行级校验
  for (let i = 0; i < rows.value.length; i++) {
    const err = validatePreventRow(rows.value[i])
    if (err) {
      ElMessage.warning(`第 ${i + 1} 行 ${err} 字段不合法`)
      return
    }
  }
  submitting.value = true
  try {
    const json = serializePrevent(rows.value)
    await ncrApi.updateStep(props.ncrId, 'D7', { content: json, conclusion: '' })
    ElMessage.success('D7 已保存')
    emit('saved')
  } catch (e: unknown) {
    // 严格 try-catch（Pitfall #11）—— JSON 序列化失败时返回的 Error 包含 message
    const err = e as Error
    if (err?.message?.includes('JSON')) {
      ElMessage.error(`JSON 格式错误：${err.message}`)
    } else {
      // http interceptor 已弹通用 ElMessage
    }
  } finally {
    submitting.value = false
  }
}

onMounted(() => {
  loadUsers()
  loadExisting()
})
</script>

<template>
  <div class="dstep-form-d7" v-loading="loading">
    <h3>D7 预防再发措施</h3>
    <p class="hint">措施列表将序列化为 JSON 数组存到 Content 字段（D-21）。</p>

    <el-table :data="rows" border style="width: 100%">
      <el-table-column label="类型" width="160">
        <template #default="{ row }">
          <el-select v-model="row.type" style="width: 140px">
            <el-option v-for="o in TYPE_OPTIONS" :key="o.value" :label="o.label" :value="o.value" />
          </el-select>
        </template>
      </el-table-column>
      <el-table-column label="措施名" min-width="240">
        <template #default="{ row }">
          <el-input v-model="row.name" placeholder="如 焊点检验 SOP v2.3" maxlength="200" />
        </template>
      </el-table-column>
      <el-table-column label="责任人" width="180">
        <template #default="{ row }">
          <el-select v-model="row.owner" style="width: 160px" :loading="usersLoading">
            <el-option
              v-for="u in userOptions()"
              :key="u.username"
              :label="`${u.display_name}（${u.username}）`"
              :value="u.username"
            />
          </el-select>
        </template>
      </el-table-column>
      <el-table-column label="计划完成" width="180">
        <template #default="{ row }">
          <el-date-picker
            v-model="row.due"
            type="date"
            value-format="YYYY-MM-DD"
            placeholder="选择日期"
            style="width: 160px"
          />
        </template>
      </el-table-column>
      <el-table-column label="操作" width="80" fixed="right">
        <template #default="{ $index }">
          <el-button size="small" link type="danger" @click="removeRow($index)">删除</el-button>
        </template>
      </el-table-column>
      <template #empty>
        <el-empty description="暂无措施，点击下方按钮添加" />
      </template>
    </el-table>

    <div class="form-footer">
      <el-button @click="addRow">+ 添加措施</el-button>
      <el-button type="primary" :disabled="rows.length === 0" :loading="submitting" @click="onSubmit">
        保存 D7
      </el-button>
    </div>
  </div>
</template>

<style scoped>
.dstep-form-d7 {
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.dstep-form-d7 h3 {
  margin: 0;
  font-size: 16px;
  font-weight: 600;
  color: var(--ink-900, #111827);
}
.hint {
  margin: 0 0 8px 0;
  font-size: 12px;
  color: var(--ansi-grey-500, #6B7280);
}
.form-footer {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
}
</style>