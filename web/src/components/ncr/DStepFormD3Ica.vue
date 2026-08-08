<script setup lang="ts">
// DStepFormD3Ica —— D3 ICA 三段影响（Phase 5 05-03 Task 1，CONTEXT §D-18 + §D-11 D3 必填三段 + qty>0）。
//
// 设计要点：
//   - 3 个 el-card（stock「库存」/ wip「在制」/ shipped「已出货」），每卡内 el-table 行 + 「+ 添加」按钮
//   - inlineForm：qty (el-input-number :min=1) / action (el-select 5 选 1) / effective_at (el-date-picker) / note
//   - 删除行调 ncrApi.deleteIcaScope
//   - 添加行调 ncrApi.addIcaScope
//   - qty ≤ 0 提交按钮 disabled（前端兜底 + 后端 ErrValidation 兜底）
//   - 段内行显示 segment 隐藏（每卡自定段）
//
// 依赖：Element Plus + ncrApi + ElMessage
import { computed, onMounted, reactive, ref } from 'vue'
import { ElMessage } from 'element-plus'
import * as ncrApi from '@/api/ncr'
import type { NcrIcaScope, NcrIcaSegment, NcrIcaAction } from '@/api/ncr'

const props = defineProps<{
  ncrId: number
  scopes?: NcrIcaScope[]
}>()

const emit = defineEmits<{
  (e: 'saved'): void
}>()

interface SegmentDef {
  segment: NcrIcaSegment
  label: string
  desc: string
}

const SEGMENTS: SegmentDef[] = [
  { segment: 'stock', label: '库存', desc: '仓库已入库未出货' },
  { segment: 'wip', label: '在制', desc: '生产线上正在加工' },
  { segment: 'shipped', label: '已出货', desc: '已发客户' },
]

const ACTION_OPTIONS: Array<{ value: NcrIcaAction; label: string }> = [
  { value: 'rework', label: '返工 rework' },
  { value: 'rework_select', label: '挑选返工 rework_select' },
  { value: 'use_as_is', label: '让步 use_as_is' },
  { value: 'scrap', label: '报废 scrap' },
  { value: 'return', label: '退货 return' },
]

const scopes = ref<NcrIcaScope[]>(props.scopes || [])
const loading = ref(false)
const submitting = ref(false)
const dialogVisible = ref(false)
const activeSegment = ref<NcrIcaSegment>('stock')

const inlineForm = reactive({
  qty: 1,
  action: 'rework' as NcrIcaAction,
  effective_at: new Date().toISOString(),
  note: '',
})

// 按 segment 分组的 scope
const scopesBySegment = computed(() => {
  const map: Record<string, NcrIcaScope[]> = { stock: [], wip: [], shipped: [], post_pca: [] }
  for (const s of scopes.value) {
    if (!map[s.segment]) map[s.segment] = []
    map[s.segment].push(s)
  }
  return map
})

async function loadScopes(): Promise<void> {
  loading.value = true
  try {
    const env = await ncrApi.listIcaScopes(props.ncrId)
    scopes.value = (env.data || []).filter((s: NcrIcaScope) => s.segment !== 'post_pca')
  } catch (e) {
    scopes.value = []
  } finally {
    loading.value = false
  }
}

function openAddDialog(seg: NcrIcaSegment): void {
  activeSegment.value = seg
  inlineForm.qty = 1
  inlineForm.action = 'rework'
  inlineForm.effective_at = new Date().toISOString()
  inlineForm.note = ''
  dialogVisible.value = true
}

const canSubmitAdd = computed(() => inlineForm.qty > 0)

async function onAddScope(): Promise<void> {
  if (!canSubmitAdd.value) {
    ElMessage.warning('件数必须大于 0')
    return
  }
  submitting.value = true
  try {
    await ncrApi.addIcaScope(props.ncrId, {
      segment: activeSegment.value,
      qty: inlineForm.qty,
      action: inlineForm.action,
      effective_at: inlineForm.effective_at,
      note: inlineForm.note,
    })
    ElMessage.success('已添加')
    dialogVisible.value = false
    emit('saved')
  } catch (e) {
    // http interceptor 已弹
  } finally {
    submitting.value = false
  }
}

async function onDelete(scopeId: number): Promise<void> {
  try {
    await ncrApi.deleteIcaScope(props.ncrId, scopeId)
    ElMessage.success('已删除')
    emit('saved')
  } catch (e) {
    // http interceptor 已弹
  }
}

// 同步 props.scopes 变化（来自父组件 reload 后）
import { watch } from 'vue'
watch(
  () => props.scopes,
  (v) => {
    if (v) scopes.value = v.filter((s) => s.segment !== 'post_pca')
  },
  { deep: true }
)

onMounted(() => {
  if (!props.scopes) loadScopes()
})
</script>

<template>
  <div class="dstep-form-d3" v-loading="loading">
    <h3>D3 临时对策 ICA（三段影响）</h3>

    <div class="segments">
      <el-card v-for="seg in SEGMENTS" :key="seg.segment" class="segment-card" shadow="never">
        <template #header>
          <div class="card-header">
            <span class="title">{{ seg.label }}</span>
            <span class="desc">{{ seg.desc }}</span>
            <el-button
              v-perm="'ncr:write'"
              size="small"
              type="primary"
              plain
              class="add-btn"
              @click="openAddDialog(seg.segment)"
            >
              + 添加行
            </el-button>
          </div>
        </template>

        <el-table :data="scopesBySegment[seg.segment]" border size="small" style="width: 100%">
          <el-table-column label="件数" width="80" prop="qty" />
          <el-table-column label="处置动作" width="160" prop="action">
            <template #default="{ row }">
              {{ ACTION_OPTIONS.find((o) => o.value === row.action)?.label || row.action }}
            </template>
          </el-table-column>
          <el-table-column label="生效时间" width="160">
            <template #default="{ row }">{{ row.effective_at ? row.effective_at.slice(0, 16) : '-' }}</template>
          </el-table-column>
          <el-table-column label="备注" min-width="180" prop="note" show-overflow-tooltip />
          <el-table-column label="操作" width="80" fixed="right">
            <template #default="{ row }">
              <el-button v-perm="'ncr:write'" size="small" link type="danger" @click="onDelete(row.id)">
                删除
              </el-button>
            </template>
          </el-table-column>
          <template #empty>
            <span class="empty-hint">本段暂无数据</span>
          </template>
        </el-table>
      </el-card>
    </div>

    <!-- 添加行 dialog -->
    <el-dialog
      v-model="dialogVisible"
      :title="`添加 ICA 行 · ${SEGMENTS.find(s => s.segment === activeSegment)?.label}`"
      width="480px"
      :close-on-click-modal="false"
    >
      <el-form label-width="80px">
        <el-form-item label="件数" required>
          <el-input-number v-model="inlineForm.qty" :min="1" :max="999999" controls-position="right" />
        </el-form-item>
        <el-form-item label="处置动作" required>
          <el-select v-model="inlineForm.action" style="width: 100%">
            <el-option v-for="o in ACTION_OPTIONS" :key="o.value" :label="o.label" :value="o.value" />
          </el-select>
        </el-form-item>
        <el-form-item label="生效时间" required>
          <el-date-picker
            v-model="inlineForm.effective_at"
            type="datetime"
            value-format="YYYY-MM-DDTHH:mm:ss[Z]"
            placeholder="选择生效时间"
            style="width: 100%"
          />
        </el-form-item>
        <el-form-item label="备注">
          <el-input v-model="inlineForm.note" type="textarea" :rows="2" placeholder="可选" maxlength="200" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" :disabled="!canSubmitAdd" :loading="submitting" @click="onAddScope">
          提交
        </el-button>
      </template>
    </el-dialog>
  </div>
</template>

<style scoped>
.dstep-form-d3 {
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.dstep-form-d3 h3 {
  margin: 0;
  font-size: 16px;
  font-weight: 600;
  color: var(--ink-900, #111827);
}
.segments {
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.segment-card {
  border: 1px solid var(--hairline, #e5e7eb);
}
.card-header {
  display: flex;
  align-items: center;
  gap: 8px;
}
.card-header .title {
  font-weight: 600;
  color: var(--ink-900, #111827);
}
.card-header .desc {
  font-size: 12px;
  color: var(--ansi-grey-500, #6B7280);
}
.add-btn {
  margin-left: auto;
}
.empty-hint {
  font-size: 12px;
  color: var(--ansi-grey-500, #6B7280);
}
</style>