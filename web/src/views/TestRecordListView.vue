<script setup lang="ts">
// TestRecordListView —— 批次检验记录列表（03-04 Task 2，UI-SPEC §5.3 + §7.3 + D-17/D-21）。
//
// 嵌入 BatchDetailView「检验」tab；按 tested_at 倒序（后端已排）。
// + 新建检验：批次只有 batch_id，但表单需要 task_id —— 故先弹 task 选择器
// （复用 getBoard 拉取批次全部 task，扁平化后列出标题），选定后带 task_id+batch_id 跳表单。
import { computed, onMounted, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { CircleCheckFilled, CircleCloseFilled, Plus, QuestionFilled } from '@element-plus/icons-vue'
import { listTestRecordsByBatch, type TestRecord, type Judgement } from '@/api/testrecord'
import { getBoard, type Task } from '@/api/board'

const props = defineProps<{ batchId: number | string }>()

const router = useRouter()
const loading = ref(false)
const records = ref<TestRecord[]>([])
const total = ref(0)
const errorMsg = ref<string | null>(null)

const batchIdNum = computed(() => Number(props.batchId))

async function load() {
  if (!batchIdNum.value) return
  loading.value = true
  errorMsg.value = null
  try {
    const env = await listTestRecordsByBatch(batchIdNum.value)
    records.value = env.data.items ?? []
    total.value = env.data.total ?? records.value.length
  } catch (e) {
    errorMsg.value = e instanceof Error ? e.message : '加载检验记录失败'
    records.value = []
    total.value = 0
  } finally {
    loading.value = false
  }
}

watch(
  () => props.batchId,
  () => load()
)
onMounted(load)

// —— 新建检验：task 选择器 ——
const taskPickerVisible = ref(false)
const tasks = ref<Task[]>([])
const taskPickerLoading = ref(false)

async function openTaskPicker() {
  taskPickerVisible.value = true
  taskPickerLoading.value = true
  try {
    const env = await getBoard(batchIdNum.value)
    const cols = env.data.columns ?? []
    tasks.value = cols.flatMap((c) => c.tasks ?? [])
  } catch {
    tasks.value = []
  } finally {
    taskPickerLoading.value = false
  }
}

function pickTask(t: Task) {
  taskPickerVisible.value = false
  router.push({
    name: 'test-record-new',
    query: { task_id: String(t.id), batch_id: String(batchIdNum.value) }
  })
}

// —— 结果 badge ——
function resultClass(j: Judgement): string {
  return `result-badge result-badge--${j.toLowerCase()}`
}
const ResultIcons: Record<Judgement, typeof CircleCheckFilled> = {
  OK: CircleCheckFilled,
  NG: CircleCloseFilled,
  TBD: QuestionFilled,
  NA: QuestionFilled
}

function formatTime(s: string): string {
  if (!s) return '—'
  const d = new Date(s)
  return Number.isNaN(d.getTime()) ? s : d.toLocaleString()
}
</script>

<template>
  <div class="test-record-list-view">
    <div class="tab-header">
      <span class="tab-title">检验记录 · 共 {{ total }} 条</span>
      <el-button v-perm="'testrecord:submit'" type="primary" :icon="Plus" @click="openTaskPicker">
        + 新建检验
      </el-button>
    </div>

    <div v-loading="loading" class="list-card">
      <div v-if="errorMsg" class="error-row">
        <span>加载检验记录失败，请刷新重试</span>
        <el-button size="small" @click="load">重试</el-button>
      </div>

      <el-empty v-else-if="records.length === 0" description="该批次暂无检验记录" />

      <el-table v-else :data="records" size="small" row-key="id">
        <el-table-column label="记录编号" width="170">
          <template #default="{ row }">
            <span class="mono">REC-{{ row.id }}</span>
          </template>
        </el-table-column>
        <el-table-column label="工单" width="120">
          <template #default="{ row }">
            <span class="muted">#{{ row.task_id }}</span>
          </template>
        </el-table-column>
        <el-table-column label="样品" width="90">
          <template #default="{ row }">
            <span class="mono">{{ row.sample_no || '—' }}</span>
          </template>
        </el-table-column>
        <el-table-column label="结果" width="100">
          <template #default="{ row }">
            <span :class="resultClass(row.result)">
              <el-icon><component :is="ResultIcons[row.result as Judgement] || QuestionFilled" /></el-icon>
              {{ row.result }}
            </span>
          </template>
        </el-table-column>
        <el-table-column label="检验员" width="100">
          <template #default="{ row }">
            <span class="muted">#{{ row.tested_by_id ?? '—' }}</span>
          </template>
        </el-table-column>
        <el-table-column label="时间" min-width="160">
          <template #default="{ row }">{{ formatTime(row.tested_at) }}</template>
        </el-table-column>
        <el-table-column label="操作" width="100">
          <template #default="{ row }">
            <el-button text size="small" @click="router.push(`/test-records/${row.id}`)">查看</el-button>
          </template>
        </el-table-column>
      </el-table>
    </div>

    <!-- task 选择器：批次内多工单时让用户选 -->
    <el-dialog
      v-model="taskPickerVisible"
      title="选择工单 · 新建检验记录"
      width="520px"
    >
      <div v-loading="taskPickerLoading">
        <el-empty
          v-if="tasks.length === 0"
          description="该批次暂无工单，请先在看板创建工单"
        />
        <el-table v-else :data="tasks" size="small" max-height="360">
          <el-table-column label="工单" min-width="180">
            <template #default="{ row }">
              <span class="mono">#{{ row.id }}</span>
              <span style="margin-left: 8px">{{ row.title }}</span>
            </template>
          </el-table-column>
          <el-table-column label="优先级" width="100">
            <template #default="{ row }">
              <span class="muted">{{ row.priority }}</span>
            </template>
          </el-table-column>
          <el-table-column label="操作" width="100">
            <template #default="{ row }">
              <el-button type="primary" size="small" @click="pickTask(row)">选择</el-button>
            </template>
          </el-table-column>
        </el-table>
      </div>
    </el-dialog>
  </div>
</template>

<style scoped>
.test-record-list-view {
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.tab-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
.tab-title {
  font-family: var(--font-sans);
  font-size: 14px;
  font-weight: 600;
  color: var(--ansi-grey-900);
}
.list-card {
  border: 1px solid var(--hairline);
  border-radius: var(--border-radius);
  background: var(--ansi-grey-100);
  min-height: 120px;
}
.error-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 16px;
  color: var(--ansi-red-700);
  font-size: 13px;
}
.mono {
  font-family: var(--font-mono);
  font-size: 12px;
  font-weight: 600;
  color: var(--ansi-grey-700);
}
.muted {
  color: var(--ansi-grey-500);
  font-size: 12px;
}
.result-badge {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  font-size: 12px;
  font-weight: 600;
  font-family: var(--font-sans);
  padding: 1px 6px;
  border-radius: var(--border-radius);
  min-width: 48px;
  justify-content: center;
}
.result-badge--ok {
  color: var(--ansi-green-700);
  background: var(--ansi-green-300);
  border: 1px solid var(--ansi-green-300);
}
.result-badge--ng {
  color: var(--ansi-red-700);
  background: var(--ansi-red-300);
  border: 1px solid var(--ansi-red-300);
}
.result-badge--tbd {
  color: var(--ansi-grey-500);
  background: transparent;
  border: 1px dashed var(--ansi-grey-500);
}
.result-badge--na {
  color: var(--ansi-blue-700);
  background: var(--ansi-blue-300);
  border: 1px solid var(--ansi-blue-300);
}
</style>
