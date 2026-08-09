<script setup lang="ts">
// DStepFormD1Team —— D1 小组组建（Phase 5 05-03 Task 1，CONTEXT §D-11 D1 + §D-16 + §D-17）。
//
// 设计要点（Fix 3.4 [users API 撤销]）：
//   - 4 seed 用户硬编码 dropdown（admin / tester1 / tester2 / viewer）
//   - 用户选 + 角色单选（研发/品质/工艺/生产）+ is_leader switch
//   - 同一 NCR 同用户不可重复（catch 409 ErrNcrTeamMemberExists 显示「该用户已在小组中」）
//   - 删除行调 ncrApi.deleteTeamMember
//   - 提交后 emit('saved') → NcrDetailView 触发 store.loadDetail
//
// 依赖：Element Plus + ncrApi + ElMessage
import { onMounted, ref } from 'vue'
import { ElMessage } from 'element-plus'
import * as ncrApi from '@/api/ncr'
import { NCR_CODES, type NcrTeamMember } from '@/api/ncr'

const props = defineProps<{
  ncrId: number
  team?: NcrTeamMember[]
}>()

const emit = defineEmits<{
  (e: 'saved'): void
}>()

// 4 seed 用户（Phase 1 seed；Fix 3.4 撤销 web/src/api/users.ts）
const SEED_USERS = [
  { id: 1, label: '系统管理员 admin' },
  { id: 2, label: '测试工程师一 tester1' },
  { id: 3, label: '测试工程师二 tester2' },
  { id: 4, label: '只读观察者 viewer' },
]

const ROLE_OPTIONS = ['研发', '品质', '工艺', '生产'] as const

const team = ref<NcrTeamMember[]>(props.team || [])
const dialogVisible = ref(false)
const form = ref<{ user_id: number; role_in_d8: string; is_leader: boolean }>({
  user_id: 0,
  role_in_d8: '研发',
  is_leader: false,
})
const submitting = ref(false)
const loading = ref(false)

async function loadTeam(): Promise<void> {
  loading.value = true
  try {
    const env = await ncrApi.listTeam(props.ncrId)
    team.value = env.data || []
  } catch (e) {
    team.value = []
  } finally {
    loading.value = false
  }
}

async function onSubmit(): Promise<void> {
  if (!form.value.user_id) {
    ElMessage.warning('请选择用户')
    return
  }
  submitting.value = true
  try {
    await ncrApi.addTeamMember(props.ncrId, {
      user_id: form.value.user_id,
      role_in_d8: form.value.role_in_d8,
      is_leader: form.value.is_leader,
    })
    ElMessage.success('已添加小组成员')
    dialogVisible.value = false
    form.value = { user_id: 0, role_in_d8: '研发', is_leader: false }
    emit('saved')
  } catch (e: unknown) {
    const err = e as { code?: number; message?: string }
    // CR-04: ErrNcrTeamMemberExists maps to ErrConflict = 10005 (was 10061 =
    // NoVerificationRecord). Server message is '该用户已在小组中'.
    if (err.code === NCR_CODES.Conflict || /已在小组中|exist|重复/i.test(err.message || '')) {
      ElMessage.error('该用户已在小组中')
    } else {
      // http interceptor 已弹通用 ElMessage
    }
  } finally {
    submitting.value = false
  }
}

async function onDelete(memberId: number): Promise<void> {
  try {
    await ncrApi.deleteTeamMember(props.ncrId, memberId)
    ElMessage.success('已删除小组成员')
    emit('saved')
  } catch (e) {
    // http interceptor 已弹
  }
}

function userLabel(userId: number): string {
  return SEED_USERS.find((u) => u.id === userId)?.label || `用户 #${userId}`
}

onMounted(() => {
  if (!props.team) loadTeam()
})

// 同步 props.team 变化（来自父组件 reload 后）
import { watch } from 'vue'
watch(
  () => props.team,
  (v) => {
    if (v) team.value = v
  },
  { deep: true }
)
</script>

<template>
  <div class="dstep-form-d1" v-loading="loading">
    <div class="form-header">
      <h3>D1 成立小组</h3>
      <el-button v-perm="'ncr:team:write'" type="primary" plain @click="dialogVisible = true">
        + 添加成员
      </el-button>
    </div>

    <el-table :data="team" border stripe style="width: 100%">
      <el-table-column label="用户" min-width="180">
        <template #default="{ row }">{{ row.user_display_name || userLabel(row.user_id) }}</template>
      </el-table-column>
      <el-table-column label="角色" width="120" prop="role_in_d8" />
      <el-table-column label="leader" width="100">
        <template #default="{ row }">
          <el-tag v-if="row.is_leader" type="warning" size="small">leader</el-tag>
          <span v-else>-</span>
        </template>
      </el-table-column>
      <el-table-column label="操作" width="100" fixed="right">
        <template #default="{ row }">
          <el-button v-perm="'ncr:team:write'" size="small" link type="danger" @click="onDelete(row.id)">
            删除
          </el-button>
        </template>
      </el-table-column>
      <template #empty>
        <el-empty description="暂无小组成员，请添加" />
      </template>
    </el-table>

    <!-- 添加成员 dialog -->
    <el-dialog
      v-model="dialogVisible"
      title="添加小组成员"
      width="480px"
      :close-on-click-modal="false"
    >
      <el-form label-width="80px">
        <el-form-item label="用户" required>
          <el-select v-model="form.user_id" placeholder="选择用户" style="width: 100%">
            <el-option
              v-for="u in SEED_USERS"
              :key="u.id"
              :label="u.label"
              :value="u.id"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="角色" required>
          <el-radio-group v-model="form.role_in_d8">
            <el-radio v-for="r in ROLE_OPTIONS" :key="r" :label="r">{{ r }}</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="leader">
          <el-switch v-model="form.is_leader" />
          <span class="hint" style="margin-left: 8px">勾选后该成员为小组 leader（每小组至少 1 人）</span>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="submitting" @click="onSubmit">提交</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<style scoped>
.dstep-form-d1 {
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.form-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
.form-header h3 {
  margin: 0;
  font-size: 16px;
  font-weight: 600;
  color: var(--ink-900, #111827);
}
.hint {
  font-size: 12px;
  color: var(--ansi-grey-500, #6B7280);
}
</style>