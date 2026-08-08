<script setup lang="ts">
// MaterialColumnSchemeSelector —— 列方案选择器 + 列拖拽调序（04-03 Task 2a，MAT-02 硬验收）。
//
// 两区：
//   (a) el-select 方案下拉（Default + 已保存 + 「+ 新建方案」）；dirty 时 label 显「● {name}」+ 「保存为方案」按钮
//   (b) el-popover 列配置区：vuedraggable@next 包裹可见列条目拖拽调序 + 显隐 checkbox
//       onEnd → store.markDirty(新顺序) → MaterialListView 的 ElTableV2 columns computed 重算
//
// vuedraggable@next（v4.1.0，CLAUDE.md §Frontend Stack 锁）默认导出 draggable 组件。
import { computed, ref } from 'vue'
import draggable from 'vuedraggable'
import { useColumnSchemeStore } from '@/stores/columnScheme'

export interface ColumnDef {
  key: string
  label: string
}

const props = defineProps<{
  allColumns: ColumnDef[]
}>()

const emit = defineEmits<{
  'request-save': [name: string]
}>()

const store = useColumnSchemeStore()

// 当前激活的方案 id（双向：select 改 → store.applyScheme；store 变 → select 跟随）。
const selectedId = computed({
  get: () => store.currentSchemeId ?? 0, // 0 = 虚拟 Default
  set: (v: number) => store.applyScheme(v === 0 ? null : v),
})

// 当前有序可见列（store 派生；拖拽直接 mutate 此数组 → onEnd 写回 store）。
const orderedVisible = computed(() => store.orderedVisibleKeys(props.allColumns.map((c) => c.key)))

// 拖拽用的本地数组（v-model 需可写，故用 ref 镜像 orderedVisible，onEnd 同步回 store）。
const dragList = ref<string[]>([...orderedVisible.value])
function syncDragList() {
  dragList.value = [...orderedVisible.value]
}
// 每次方案切换 / dirty 变化时重同步
import { watch } from 'vue'
watch([() => store.currentSchemeId, () => store.localColumns], syncDragList, { immediate: true })

// MAT-02 核心：拖拽结束 → 写回新顺序 → markDirty。
function onDragEnd() {
  store.markDirty(dragList.value)
}

// 显隐 checkbox：toggle 某列。
function toggleColumn(key: string, checked: boolean) {
  const all = props.allColumns.map((c) => c.key)
  let cur = [...dragList.value]
  if (checked) {
    if (!cur.includes(key)) cur.push(key)
  } else {
    cur = cur.filter((k) => k !== key)
  }
  dragList.value = cur
  store.markDirty(cur)
  // all 用于校验 key 合法性（保留以防 lint）
  void all
}

const saveDialogOpen = ref(false)
const newSchemeName = ref('')
function openSaveDialog() {
  newSchemeName.value = store.currentScheme.name === 'Default' ? '' : store.currentScheme.name
  saveDialogOpen.value = true
}
async function confirmSave() {
  if (!newSchemeName.value.trim()) return
  emit('request-save', newSchemeName.value.trim())
  saveDialogOpen.value = false
}

const labelOf = (key: string) => props.allColumns.find((c) => c.key === key)?.label || key
</script>

<template>
  <div class="scheme-selector">
    <el-select v-model="selectedId" placeholder="选择列方案" size="default" style="width: 220px">
      <el-option :value="0" label="Default（全列）" />
      <el-option v-for="s in store.schemes" :key="s.id" :value="s.id" :label="s.name" />
    </el-select>

    <el-popover placement="bottom" :width="320" trigger="click">
      <template #reference>
        <el-button :icon="'Setting'" title="配置列">配置列</el-button>
      </template>
      <div class="col-config">
        <div class="col-config-title">显示列（拖拽调序）</div>
        <!-- MAT-02 列拖拽调序：vuedraggable 包裹可见列条目 -->
        <draggable
          v-model="dragList"
          item-key="key"
          :animation="150"
          handle=".drag-handle"
          @end="onDragEnd"
        >
          <template #item="{ element }">
            <div class="col-row">
              <span class="drag-handle" title="拖拽调序">⠿</span>
              <el-checkbox
                :model-value="dragList.includes(element)"
                @change="(v: boolean) => toggleColumn(element, v)"
              >
                {{ labelOf(element) }}
              </el-checkbox>
            </div>
          </template>
        </draggable>
        <!-- 隐藏列区：不在 dragList 中的列可重新勾选显示 -->
        <div v-if="allColumns.some((c) => !dragList.includes(c.key))" class="hidden-cols">
          <div class="col-config-title">隐藏列</div>
          <div v-for="c in allColumns" :key="c.key">
            <el-checkbox
              v-if="!dragList.includes(c.key)"
              :model-value="false"
              @change="(v: boolean) => toggleColumn(c.key, v)"
            >
              {{ c.label }}
            </el-checkbox>
          </div>
        </div>
      </div>
    </el-popover>

    <el-button v-if="store.isDirty" type="primary" plain @click="openSaveDialog">保存为方案</el-button>
    <span v-if="store.isDirty" class="dirty-flag">● {{ store.currentScheme.name }}（未保存）</span>

    <el-dialog v-model="saveDialogOpen" title="保存列方案" width="360px">
      <el-form label-width="80px">
        <el-form-item label="方案名">
          <el-input v-model="newSchemeName" placeholder="如：采购视角" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="saveDialogOpen = false">取消</el-button>
        <el-button type="primary" @click="confirmSave">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<style scoped>
.scheme-selector {
  display: flex;
  align-items: center;
  gap: 8px;
}
.dirty-flag {
  color: var(--copper-700);
  font-size: 12px;
  font-weight: 600;
}
.col-config {
  font-size: 13px;
}
.col-config-title {
  font-weight: 600;
  color: var(--ansi-grey-700);
  margin: 4px 0;
  padding-bottom: 4px;
  border-bottom: 1px solid var(--hairline);
}
.col-row {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 2px 0;
}
.drag-handle {
  cursor: grab;
  color: var(--ansi-grey-500);
  font-size: 16px;
  line-height: 1;
  user-select: none;
}
.drag-handle:active {
  cursor: grabbing;
  color: var(--copper-500);
}
.hidden-cols {
  margin-top: 8px;
  border-top: 1px dashed var(--hairline);
  padding-top: 4px;
}
</style>
