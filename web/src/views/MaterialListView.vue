<script setup lang="ts">
// MaterialListView —— 物料列表（04-03 Task 2a，UI-SPEC §5.1 + RESEARCH §Pattern 2）。
//
// D-19 不变量：ElTableV2 所有列 width:number 显式，**禁弹性增长列**（否则虚拟滚动采样错位）。
// 列顺序/可见性由 columnSchemeStore.currentScheme + localColumns 派生（拖拽调序见 MaterialColumnSchemeSelector）。
import { computed, h, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { ElTableV2, ElButton, ElEmpty, type Column } from 'element-plus'
import { useMaterialStore } from '@/stores/material'
import { useColumnSchemeStore } from '@/stores/columnScheme'
import DslInput from '@/components/material/DslInput.vue'
import MaterialKpiStrip from '@/components/material/MaterialKpiStrip.vue'
import MaterialColumnSchemeSelector, { type ColumnDef } from '@/components/material/MaterialColumnSchemeSelector.vue'
import ColumnSchemeSaveDialog from '@/views/material/ColumnSchemeSaveDialog.vue'
import MaterialLifecycleChip from '@/components/material/MaterialLifecycleChip.vue'
import type { Material } from '@/api/material'

const router = useRouter()
const store = useMaterialStore()
const schemeStore = useColumnSchemeStore()

// —— 主列定义（全部 width:number 显式，D-19；禁弹性列宽）—— fixed code 列在左、actions 列在右。
interface ColDef extends ColumnDef {
  width: number
  fixed?: 'left' | 'right'
}
const ALL_COLUMNS: ColDef[] = [
  { key: 'code', label: '编码', width: 160, fixed: 'left' },
  { key: 'name', label: '名称', width: 160 },
  { key: 'category', label: '类别', width: 100 },
  { key: 'spec', label: '规格', width: 160 },
  { key: 'unit', label: '单位', width: 70 },
  { key: 'manufacturer', label: '制造商', width: 130 },
  { key: 'lifecycle', label: '生命周期', width: 120 },
  { key: 'rohs_compliant', label: 'RoHS', width: 80 },
  { key: 'ltb_deadline', label: 'LTB 截止', width: 130 },
  { key: 'eol_date', label: 'EOL 日期', width: 130 },
  { key: 'remark', label: '备注', width: 160 },
  { key: 'created_at', label: '创建时间', width: 150 },
  { key: 'updated_at', label: '更新时间', width: 150 },
  { key: 'actions', label: '操作', width: 120, fixed: 'right' },
]

// 当前应显示的有序列定义（store 派生：localColumns 优先，否则 currentScheme.columns_json，空则全列）。
const visibleColumnDefs = computed<ColDef[]>(() => {
  const orderedKeys = schemeStore.orderedVisibleKeys(ALL_COLUMNS.map((c) => c.key))
  const result: ColDef[] = []
  for (const k of orderedKeys) {
    const def = ALL_COLUMNS.find((c) => c.key === k)
    if (def) result.push(def)
  }
  // actions 列始终保留（若被隐藏也强制末尾）
  if (!result.some((c) => c.key === 'actions')) {
    result.push(ALL_COLUMNS.find((c) => c.key === 'actions')!)
  }
  return result
})

function goDetail(id: number) {
  router.push(`/materials/${id}`)
}

const DATE_KEYS = new Set(['ltb_deadline', 'eol_date', 'created_at', 'updated_at'])

// ElTableV2 columns（width:number 显式，D-19；cellRenderer 用 h() 构造 VNode）。
const tableColumns = computed<Column<Material>[]>(() =>
  visibleColumnDefs.value.map((c) => {
    const col: Column<Material> = {
      key: c.key,
      dataKey: c.key,
      title: c.label,
      width: c.width, // number，非 string —— D-19
    }
    // ElTableV2 Column.fixed 接受 'left'/'right' 运行时值（FixedDir 枚举字面量）；
    // TS 类型对枚举严格，这里用赋值兼容 cast 绕过（运行时正确）。
    if (c.fixed === 'left') (col as Column<Material>).fixed = 'left' as never
    else if (c.fixed === 'right') (col as Column<Material>).fixed = 'right' as never
    if (c.key === 'lifecycle') {
      col.cellRenderer = ({ rowData }: { rowData: Material }) =>
        rowData.lifecycle
          ? h(MaterialLifecycleChip, { lifecycle: rowData.lifecycle })
          : h('span', '-')
    } else if (c.key === 'rohs_compliant') {
      col.cellRenderer = ({ rowData }: { rowData: Material }) =>
        h('span', rowData.rohs_compliant ? '✓' : '✗')
    } else if (c.key === 'actions') {
      col.cellRenderer = ({ rowData }: { rowData: Material }) =>
        h(
          ElButton,
          { size: 'small', link: true, type: 'primary', onClick: () => goDetail(rowData.id) },
          () => '详情'
        )
    } else if (DATE_KEYS.has(c.key)) {
      col.cellRenderer = ({ rowData }: { rowData: Material }) => {
        const v = (rowData as unknown as Record<string, string>)[c.key]
        return h('span', v ? v.slice(0, 10) : '-')
      }
    }
    return col
  })
)

const tableMinWidth = computed(() => visibleColumnDefs.value.reduce((s, c) => s + c.width, 0))
const tableHeight = 520

function onSearch() {
  store.page = 1
  store.fetchList()
}

function onClearFilter() {
  store.clearFilter()
  store.fetchList()
}

// 列方案保存 dialog
const saveDialogVisible = ref(false)
const saveDefaultName = ref('')
function onRequestSave(name: string) {
  saveDefaultName.value = name
  saveDialogVisible.value = true
}

onMounted(async () => {
  await schemeStore.fetchAll('material')
  await store.fetchList()
})
</script>

<template>
  <div class="material-list-view">
    <div class="toolbar">
      <div class="toolbar-left">
        <DslInput
          :model-value="store.expr"
          :error="store.parseError"
          @update:model-value="store.setExpr($event)"
          @submit="onSearch"
        />
        <el-button v-if="store.expr" @click="onClearFilter">清空筛选</el-button>
      </div>
      <div class="toolbar-right">
        <MaterialColumnSchemeSelector :all-columns="ALL_COLUMNS" @request-save="onRequestSave" />
        <el-button v-perm="'material:write'" type="primary" @click="router.push('/materials/new')">
          + 新建物料
        </el-button>
      </div>
    </div>

    <MaterialKpiStrip :counts="store.lifecycleCounts" :total="store.total" />

    <div class="table-wrap" v-loading="store.loading">
      <el-auto-resizer>
        <template #default="{ width }">
          <ElTableV2
            :columns="tableColumns"
            :data="store.items"
            :width="Math.max(width, tableMinWidth)"
            :height="tableHeight"
            :estimated-row-height="44"
            :row-height="44"
            fixed
          >
            <template #empty>
              <ElEmpty description="DSL 命中 0 条物料，请调整表达式或清空筛选" />
            </template>
          </ElTableV2>
        </template>
      </el-auto-resizer>
    </div>

    <ColumnSchemeSaveDialog
      :visible="saveDialogVisible"
      :default-name="saveDefaultName"
      @update:visible="saveDialogVisible = $event"
    />
  </div>
</template>

<style scoped>
.material-list-view {
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.toolbar {
  display: flex;
  justify-content: space-between;
  align-items: flex-end;
  gap: 12px;
  flex-wrap: wrap;
}
.toolbar-left {
  display: flex;
  align-items: flex-end;
  gap: 8px;
  flex: 1;
  min-width: 360px;
}
.toolbar-right {
  display: flex;
  align-items: center;
  gap: 8px;
}
.table-wrap {
  border: 1px solid var(--hairline);
  border-radius: var(--border-radius);
  background: #fff;
}
</style>
