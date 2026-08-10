<script setup lang="ts">
// DStepFormD5Pca —— D5 PCA 永久对策（Phase 5 05-03 Task 1，CONTEXT §D-11 D5 必填 + §D-19 post_pca 可选）。
//
// 设计要点：
//   - Content + OwnerID + DueAt 三项必填（D-11 硬约束）
//   - 可选 section「PCA 后库存影响」(D-19, segment='post_pca')：1 段 + inlineForm（与 D3 共用 AddScope API）
//   - 保存 → PUT steps/D5 body {content, owner_id, due_at} + 如有 post_pca 行：addIcaScope(...{segment:'post_pca'})
//   - 用户列表来自 GET /api/v1/users（status=active），不再依赖硬编码 mock
//
// 依赖：Element Plus + ncrApi + ElMessage + usersApi
import { onMounted, reactive, ref } from 'vue'
import { ElMessage } from 'element-plus'
import * as ncrApi from '@/api/ncr'
import type { NcrStep, NcrIcaScope, NcrIcaAction } from '@/api/ncr'
import * as usersApi from '@/api/users'
import type { UserListItem } from '@/api/users'

const props = defineProps<{
  ncrId: number
}>()

const emit = defineEmits<{
  (e: 'saved'): void
}>()

const ACTION_OPTIONS: Array<{ value: NcrIcaAction; label: string }> = [
  { value: 'rework', label: '返工 rework' },
  { value: 'rework_select', label: '挑选返工 rework_select' },
  { value: 'use_as_is', label: '让步 use_as_is' },
  { value: 'scrap', label: '报废 scrap' },
  { value: 'return', label: '退货 return' },
]

const form = reactive({
  content: '',
  owner_id: 1,
  due_at: '',
})

const postPcaRows = ref<NcrIcaScope[]>([])
const postPcaForm = reactive({
  enabled: false,
  qty: 1,
  action: 'rework' as NcrIcaAction,
  effective_at: new Date().toISOString(),
  note: '',
})

const submitting = ref(false)
const loading = ref(false)

// 用户选项来自真实 /users 端点。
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
    // 已有 D5 step
    const env = await ncrApi.listSteps(props.ncrId)
    const d5 = (env.data || []).find((s: NcrStep) => s.step === 'D5')
    if (d5) {
      form.content = d5.content || ''
      // CR-05: reload the persisted 计划完成日 (RFC3339 → YYYY-MM-DD for the
      // el-date-picker value-format).
      form.due_at = d5.due_at ? d5.due_at.slice(0, 10) : ''
      form.owner_id = d5.owner_id ?? form.owner_id
    }
    // 已有 post_pca scopes
    const icaEnv = await ncrApi.listIcaScopes(props.ncrId)
    postPcaRows.value = (icaEnv.data || []).filter((s: NcrIcaScope) => s.segment === 'post_pca')
    if (postPcaRows.value.length > 0) {
      postPcaForm.enabled = true
    }
  } catch (e) {
    // 失败回退到空表单
  } finally {
    loading.value = false
  }
}

const canSubmit = () => form.content.trim().length > 0 && form.owner_id > 0 && !!form.due_at

async function onSubmit(): Promise<void> {
  if (!canSubmit()) {
    ElMessage.warning('请填写内容、负责人、计划完成日')
    return
  }
  submitting.value = true
  try {
    await ncrApi.updateStep(props.ncrId, 'D5', {
      content: form.content,
      owner_id: form.owner_id,
      // CR-05: actually persist the 计划完成日 (D-11 D5 required field).
      due_at: form.due_at,
      conclusion: '',
    })
    // 可选 post_pca 行（若启用且有数据）
    if (postPcaForm.enabled && postPcaForm.qty > 0) {
      await ncrApi.addIcaScope(props.ncrId, {
        segment: 'post_pca',
        qty: postPcaForm.qty,
        action: postPcaForm.action,
        effective_at: postPcaForm.effective_at,
        note: postPcaForm.note,
      })
    }
    ElMessage.success('D5 已保存')
    emit('saved')
  } catch (e) {
    // http interceptor 已弹
  } finally {
    submitting.value = false
  }
}

async function onDeletePostPca(scopeId: number): Promise<void> {
  try {
    await ncrApi.deleteIcaScope(props.ncrId, scopeId)
    ElMessage.success('已删除')
    emit('saved')
  } catch (e) {
    // http interceptor 已弹
  }
}

onMounted(() => {
  loadUsers()
  loadExisting()
})
</script>

<template>
  <div class="dstep-form-d5" v-loading="loading">
    <h3>D5 永久对策 PCA</h3>

    <el-form label-width="100px" style="max-width: 720px">
      <el-form-item label="对策内容" required>
        <el-input
          v-model="form.content"
          type="textarea"
          :rows="4"
          placeholder="如 新增 AOI 自动光学检测环节 / 修订焊接 SOP v2.3"
          maxlength="2000"
          show-word-limit
        />
      </el-form-item>
      <el-form-item label="责任人" required>
        <el-select v-model="form.owner_id" style="width: 240px" :loading="usersLoading">
          <el-option
            v-for="u in userOptions()"
            :key="u.id"
            :label="`${u.display_name}（${u.username}）`"
            :value="u.id"
          />
        </el-select>
      </el-form-item>
      <el-form-item label="计划完成日" required>
        <el-date-picker
          v-model="form.due_at"
          type="date"
          value-format="YYYY-MM-DD"
          placeholder="选择计划完成日"
          style="width: 240px"
        />
      </el-form-item>

      <el-divider />

      <!-- 可选 post_pca 段 -->
      <div class="post-pca-section">
        <div class="section-header">
          <h4>PCA 后库存影响（可选）</h4>
          <el-switch v-model="postPcaForm.enabled" />
          <span class="hint">勾选后下方表单可填，D-19 段 segment='post_pca'</span>
        </div>

        <div v-if="postPcaForm.enabled" class="post-pca-form">
          <el-form-item label="件数" required>
            <el-input-number v-model="postPcaForm.qty" :min="1" :max="999999" controls-position="right" />
          </el-form-item>
          <el-form-item label="处置动作" required>
            <el-select v-model="postPcaForm.action" style="width: 200px">
              <el-option v-for="o in ACTION_OPTIONS" :key="o.value" :label="o.label" :value="o.value" />
            </el-select>
          </el-form-item>
          <el-form-item label="生效时间" required>
            <el-date-picker
              v-model="postPcaForm.effective_at"
              type="datetime"
              value-format="YYYY-MM-DDTHH:mm:ss[Z]"
              placeholder="选择生效时间"
              style="width: 240px"
            />
          </el-form-item>
          <el-form-item label="备注">
            <el-input v-model="postPcaForm.note" type="textarea" :rows="2" maxlength="200" />
          </el-form-item>
        </div>

        <div v-if="postPcaForm.enabled && postPcaRows.length > 0" class="post-pca-rows">
          <el-table :data="postPcaRows" border size="small" style="width: 100%">
            <el-table-column label="件数" width="80" prop="qty" />
            <el-table-column label="处置" width="140" prop="action" />
            <el-table-column label="生效时间" width="160">
              <template #default="{ row }">{{ row.effective_at ? row.effective_at.slice(0, 16) : '-' }}</template>
            </el-table-column>
            <el-table-column label="备注" min-width="180" prop="note" />
            <el-table-column label="操作" width="80" fixed="right">
              <template #default="{ row }">
                <el-button v-perm="'ncr:write'" size="small" link type="danger" @click="onDeletePostPca(row.id)">
                  删除
                </el-button>
              </template>
            </el-table-column>
          </el-table>
        </div>
      </div>

      <div class="form-footer">
        <el-button type="primary" :disabled="!canSubmit()" :loading="submitting" @click="onSubmit">
          保存 D5
        </el-button>
      </div>
    </el-form>
  </div>
</template>

<style scoped>
.dstep-form-d5 {
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.dstep-form-d5 h3 {
  margin: 0 0 8px 0;
  font-size: 16px;
  font-weight: 600;
  color: var(--ink-900, #111827);
}
.post-pca-section {
  border: 1px solid var(--hairline, #e5e7eb);
  border-radius: 2px;
  padding: 12px;
  background: #fafafa;
}
.section-header {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 8px;
}
.section-header h4 {
  margin: 0;
  font-size: 14px;
  font-weight: 600;
}
.section-header .hint {
  font-size: 12px;
  color: var(--ansi-grey-500, #6B7280);
}
.post-pca-form {
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.post-pca-rows {
  margin-top: 12px;
}
.form-footer {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
  margin-top: 8px;
}
</style>