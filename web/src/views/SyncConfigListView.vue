<script setup lang="ts">
// SyncConfigListView —— Mock ERP/MES 同步配置管理（Phase 6 06-03b Task 3，DATA-04/05）。
//
// Admin 视角：列出全部 sync_configs（含内置 2 + admin 自定义），支持：
//   - 启停切换（el-switch → PATCH enabled=true/false）
//   - 触发同步（POST /:id/run → 返 SyncLog；show payload drawer）
//   - 新建 / 编辑 / 删除（el-dialog 表单）
//   - 跳转日志页（router-link → /sync/logs?config_id=X）
//
// 表格用 el-table（非 el-table-v2）—— 同步行数永远 ≤ ~10（admin 自定义 + 2 内置），
// virtualization 无收益；对齐 DictTestCategoryView / ScheduleJobListView /
// ReportTemplateListView 的 admin CRUD 表格惯例（Rule 3 alignment）。
//
// sync:write = admin only（06-01b rbac 已落定 PermSyncWrite 仅 admin 矩阵）；
// 前端用 v-if 兜底隐藏写按钮。复用 _tokens.css ANSI/copper 变量；不引新色族。
import { computed, onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { useSyncConfigStore } from '@/stores/syncConfig'
import { useAuthStore } from '@/stores/auth'
import { SYNC_CODES, parseMockPayload, type SyncConfig, type SyncDirection, type SyncSystem } from '@/api/sync'

const router = useRouter()
const store = useSyncConfigStore()
const auth = useAuthStore()

const canWrite = computed(() => auth.hasPerm('sync:write'))

// —— 内置配置 code（不允许删除；与 seed 一致）——
const SEED_CODES = new Set(['erp_mock_inbound', 'mes_mock_inbound'])

// —— 列表 ——
onMounted(() => {
  store.fetchList()
})

// —— 创建 / 编辑 对话框 ——
const dialogVisible = ref(false)
const dialogMode = ref<'create' | 'edit'>('create')
const form = reactive({
  id: 0,
  code: '',
  name: '',
  system: 'erp' as SyncSystem,
  direction: 'inbound' as SyncDirection,
  endpoint: '',
  auth_type: 'api_key',
  enabled: false,
  remark: '',
})

function resetForm(): void {
  form.id = 0
  form.code = ''
  form.name = ''
  form.system = 'erp'
  form.direction = 'inbound'
  form.endpoint = ''
  form.auth_type = 'api_key'
  form.enabled = false
  form.remark = ''
}

function openCreate(): void {
  resetForm()
  dialogMode.value = 'create'
  dialogVisible.value = true
}

function openEdit(row: SyncConfig): void {
  form.id = row.id
  form.code = row.code
  form.name = row.name
  form.system = row.system
  form.direction = row.direction
  form.endpoint = row.endpoint
  form.auth_type = row.auth_type
  form.enabled = row.enabled
  form.remark = row.remark
  dialogMode.value = 'edit'
  dialogVisible.value = true
}

async function onSubmit(): Promise<void> {
  try {
    if (dialogMode.value === 'create') {
      await store.createConfig({
        code: form.code,
        name: form.name,
        system: form.system,
        direction: form.direction,
        endpoint: form.endpoint,
        auth_type: form.auth_type,
        enabled: form.enabled,
        remark: form.remark,
      })
      ElMessage.success('同步配置已创建')
    } else {
      await store.updateConfig(form.id, {
        name: form.name,
        endpoint: form.endpoint,
        auth_type: form.auth_type,
        enabled: form.enabled,
        remark: form.remark,
      })
      ElMessage.success('同步配置已更新')
    }
    dialogVisible.value = false
  } catch {
    // http interceptor 已弹错误；store.rollback() 已恢复 configs
  }
}

// —— 删除 ——
async function onDelete(row: SyncConfig): Promise<void> {
  if (SEED_CODES.has(row.code)) {
    ElMessage.warning('内置配置不允许删除（建议改用 enabled=false 禁用）')
    return
  }
  try {
    await ElMessageBox.confirm(
      `确认删除同步配置「${row.code}」？该操作不可撤销。`,
      '删除配置',
      { type: 'warning', confirmButtonText: '删除', cancelButtonText: '取消' }
    )
  } catch {
    return // 用户取消
  }
  try {
    await store.deleteConfig(row.id)
    ElMessage.success('已删除')
  } catch {
    // http interceptor 已弹错误
  }
}

// —— 启停切换 ——
async function onToggle(row: SyncConfig, next: boolean): Promise<void> {
  try {
    await store.toggleEnabled(row.id, next)
    ElMessage.success(next ? '已启用' : '已禁用')
  } catch {
    // http interceptor 已弹错误；store 已 reload 回真值
  }
}

// —— 触发同步 ——
async function onRun(row: SyncConfig): Promise<void> {
  try {
    const log = await store.runConfig(row.id)
    if (log) {
      const payload = parseMockPayload(log.message)
      const summary = payload?.summary || `records_in=${log.records_in}, records_out=${log.records_out}`
      ElMessage.success(`同步完成：${summary}`)
    } else {
      ElMessage.success('同步已触发')
    }
  } catch {
    // http interceptor 已弹错误（含 SYNC_CODES.ConfigDisabled=10087 业务码映射）
  }
}

// —— 跳转日志页 ——
function goLogs(row: SyncConfig): void {
  router.push({ path: '/sync/logs', query: { config_id: String(row.id) } })
}

// —— 时间格式化 ——
function formatTime(s: string | null): string {
  if (!s) return '—'
  const d = new Date(s)
  if (Number.isNaN(d.getTime())) return s
  const pad = (n: number): string => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}`
}

function systemLabel(s: string): string {
  switch (s) {
    case 'erp': return 'ERP'
    case 'mes': return 'MES'
    case 'plm': return 'PLM'
    default: return s.toUpperCase()
  }
}

// 暴露给模板的 SYNC_CODES（便于 v-if 显隐禁用提示等）
void SYNC_CODES
</script>

<template>
  <div class="sync-config-list">
    <div class="toolbar">
      <h2 class="page-title">外部集成同步（Mock ERP/MES）</h2>
      <div class="actions">
        <el-button :loading="store.loading" @click="store.fetchList()">刷新</el-button>
        <el-button v-if="canWrite" v-perm="'sync:write'" type="primary" @click="openCreate">
          + 新建配置
        </el-button>
      </div>
    </div>

    <el-alert
      type="info"
      :closable="false"
      show-icon
      style="margin-bottom: 12px"
    >
      <template #title>
        Mock ERP/MES 同步切片：触发同步会从 ncrs + batches 表派生 ERP 响应 JSON 负载，<b>不会发出真实 HTTP 请求</b>（演示用）。
      </template>
    </el-alert>

    <el-table
      :data="store.configs"
      v-loading="store.loading"
      empty-text="暂无同步配置"
      stripe
      size="default"
    >
      <el-table-column prop="code" label="配置编码" min-width="180" show-overflow-tooltip />
      <el-table-column prop="name" label="名称" min-width="180" show-overflow-tooltip />
      <el-table-column label="系统" width="90">
        <template #default="{ row }">
          <el-tag size="small" effect="plain">{{ systemLabel(row.system) }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column label="方向" width="90">
        <template #default="{ row }">
          <span>{{ row.direction === 'inbound' ? '拉取' : '推送' }}</span>
        </template>
      </el-table-column>
      <el-table-column prop="endpoint" label="Endpoint" min-width="220" show-overflow-tooltip />
      <el-table-column label="启用" width="80">
        <template #default="{ row }">
          <el-switch
            :model-value="row.enabled"
            :disabled="!canWrite"
            @change="(v: boolean) => onToggle(row, v)"
          />
        </template>
      </el-table-column>
      <el-table-column label="上次同步" min-width="150">
        <template #default="{ row }">
          {{ formatTime(row.last_sync_at) }}
        </template>
      </el-table-column>
      <el-table-column label="操作" width="280" fixed="right">
        <template #default="{ row }">
          <el-button
            size="small"
            type="primary"
            :disabled="!canWrite || !row.enabled"
            @click="onRun(row)"
          >
            触发同步
          </el-button>
          <el-button size="small" :disabled="!canWrite" @click="openEdit(row)">编辑</el-button>
          <el-button size="small" @click="goLogs(row)">日志</el-button>
          <el-button
            size="small"
            type="danger"
            :disabled="!canWrite || SEED_CODES.has(row.code)"
            @click="onDelete(row)"
          >
            删除
          </el-button>
        </template>
      </el-table-column>
    </el-table>

    <!-- 创建 / 编辑 对话框 -->
    <el-dialog
      v-model="dialogVisible"
      :title="dialogMode === 'create' ? '新建同步配置' : '编辑同步配置'"
      width="540px"
    >
      <el-form :model="form" label-width="100px" size="default">
        <el-form-item label="配置编码" required>
          <el-input
            v-model="form.code"
            :disabled="dialogMode === 'edit'"
            placeholder="如 erp_mock_inbound"
          />
        </el-form-item>
        <el-form-item label="名称" required>
          <el-input v-model="form.name" placeholder="如 Mock ERP 同步" />
        </el-form-item>
        <el-form-item label="系统" required>
          <el-select v-model="form.system" style="width: 100%">
            <el-option label="ERP" value="erp" />
            <el-option label="MES" value="mes" />
            <el-option label="PLM" value="plm" />
          </el-select>
        </el-form-item>
        <el-form-item label="方向">
          <el-select v-model="form.direction" style="width: 100%">
            <el-option label="拉取（inbound）" value="inbound" />
            <el-option label="推送（outbound）" value="outbound" />
          </el-select>
        </el-form-item>
        <el-form-item label="Endpoint">
          <el-input v-model="form.endpoint" placeholder="mock://erp.local/api/v1" />
        </el-form-item>
        <el-form-item label="认证方式">
          <el-input v-model="form.auth_type" placeholder="api_key / basic / oauth2" />
        </el-form-item>
        <el-form-item label="启用">
          <el-switch v-model="form.enabled" />
        </el-form-item>
        <el-form-item label="备注">
          <el-input v-model="form.remark" type="textarea" :rows="2" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="onSubmit">
          {{ dialogMode === 'create' ? '创建' : '保存' }}
        </el-button>
      </template>
    </el-dialog>
  </div>
</template>

<style scoped>
.sync-config-list {
  padding: 0;
}
.toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 16px;
}
.toolbar .actions {
  display: flex;
  gap: 8px;
}
.page-title {
  margin: 0;
  font-size: 18px;
  font-weight: 600;
  color: var(--ansi-grey-900, #111827);
}
</style>
