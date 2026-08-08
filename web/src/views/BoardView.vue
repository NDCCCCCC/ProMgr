<!--
  BoardView — 看板主舞台（02-02 Task 2）。

  双层 vuedraggable（D-21）：
    - 外层 <draggable group="columns" direction="horizontal" handle=".col-drag-handle">
      列头横拖（admin only，board:column:write）→ store.beginReorder + commitReorder
    - 内层 <draggable :list="col.tasks" group="cards"> 每列一张，纵拖 + 跨列拖
      → store.beginMove + moveTask

  乐观更新（D-10/D-11/D-12）：
    - vuedraggable 的 :list/v-model 绑定在拖拽过程中直接 mutate store 数组（零延迟视觉）
    - snapshot 在 @start 时拍下（store.beginMove/beginReorder）；PATCH 失败时 store 复位

  阻塞卡双重防御（PITFALLS #5 + UI-SPEC §5.5）：
    - SortableJS: :filter="'.card--blocked'" + :prevent-on-filter="true"（拒绝 drag 起手）
    - 模板: @mousedown/@touchstart 上对 t.is_blocked 调 stop+prevent（兜底，防 ghost）

  拖拽 gate（D-17/D-18）：
    - canDragTask: !is_blocked && role!=viewer && (admin || assignee===me)
    - canDragColumn: hasPerm('board:column:write')

  02-02 阶段用最小化 scoped CSS（grayscale(0.6) opacity(0.85) for blocked）；
  02-03 用 _tokens.css 替换为 ANSI 颜色变量 + IBM Plex 字体 + KPI sub-row 像素级。
-->
<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import draggable from 'vuedraggable'
import { ElMessage } from 'element-plus'
import { Lock, Warning, Rank, Plus, MoreFilled, Edit, Delete, EditPen } from '@element-plus/icons-vue'
import { useBoardStore } from '@/stores/board'
import { useAuthStore } from '@/stores/auth'
import { BlockReasonLabels, type Column, type Task } from '@/api/board'
import BoardColumnEditDialog from './BoardColumnEditDialog.vue'
import BoardColumnDeleteDialog from './BoardColumnDeleteDialog.vue'
import BoardTaskEditDialog from './BoardTaskEditDialog.vue'
import BoardTaskBlockDialog from './BoardTaskBlockDialog.vue'

const props = defineProps<{ batchId: number }>()

const board = useBoardStore()
const auth = useAuthStore()

onMounted(() => board.fetchBoard(props.batchId))

// —— 拖拽 gate ——

function canDragTask(t: Task): boolean {
  if (t.is_blocked) return false // D-15 阻塞禁拖
  if (auth.role === 'viewer') return false // D-17 viewer 全禁
  if (auth.role === 'tester') {
    return t.assignee_id != null && t.assignee_id === auth.me?.user_id // D-18 ownership
  }
  return true // admin 全可拖
}

function canDragColumn(): boolean {
  return auth.hasPerm('board:column:write')
}

// viewer 不能拖任何卡（SortableJS 层面禁用整组）
const cardsDisabled = computed(() => auth.role === 'viewer')

// —— 列头横拖（外层）——

// v-model 绑定 board.columns；vuedraggable 直接重排数组（乐观）。
// setter 留空：实际持久化由 @start/@change 驱动 store。
const colList = computed({
  get: () => board.columns,
  set: (_v: Column[]) => {
    /* noop — commitReorder 在 @change 时调用，读取当前 board.columns */
  }
})

function onColumnStart() {
  if (!canDragColumn()) return
  board.beginReorder()
}

async function onColumnChange(evt: { added?: unknown; moved?: unknown; removed?: unknown }) {
  // 仅在 add/move（实际顺序变化）时持久化；removed 不触发（同组）
  if (!evt.added && !evt.moved) return
  if (!canDragColumn()) return
  await board.commitReorder()
}

// —— 卡片拖拽（内层）——

function onTaskStart() {
  board.beginMove()
}

// evt.to 是内层 draggable 渲染的列表根（带 data-column-id）；
// evt.item 是被拖的卡片（带 data-task-id）；evt.newIndex 是目标列内的新位置。
function onTaskDrop(evt: { item: HTMLElement; to: HTMLElement; newIndex: number }) {
  const taskId = Number(evt.item.dataset.taskId)
  const fallbackEl = evt.to.closest('[data-column-id]') as HTMLElement | null
  const targetColId = Number(evt.to.dataset.columnId ?? fallbackEl?.dataset.columnId ?? '0')
  if (!taskId || !targetColId) return
  const newSort = (evt.newIndex + 1) * 10 // 10-based gap (D-23)
  void board.moveTask(taskId, targetColId, newSort)
}

// —— 列菜单（编辑/删除）——

const editColumnDialogVisible = ref(false)
const editColumnTarget = ref<Column | null>(null)
const deleteColumnDialogVisible = ref(false)
const deleteColumnTarget = ref<Column | null>(null)

function openEditColumn(col: Column) {
  editColumnTarget.value = col
  editColumnDialogVisible.value = true
}
function openCreateColumn() {
  editColumnTarget.value = null
  editColumnDialogVisible.value = true
}
function openDeleteColumn(col: Column) {
  deleteColumnTarget.value = col
  deleteColumnDialogVisible.value = true
}

// —— 工单菜单（创建/编辑/阻塞/删除）——

const editTaskDialogVisible = ref(false)
const editTaskTarget = ref<Task | null>(null)
const editTaskColumnId = ref<number>(0)
const blockDialogVisible = ref(false)
const blockTarget = ref<Task | null>(null)

function openCreateTask(colId: number) {
  editTaskTarget.value = null
  editTaskColumnId.value = colId
  editTaskDialogVisible.value = true
}
function openEditTask(t: Task) {
  editTaskTarget.value = t
  editTaskColumnId.value = t.column_id
  editTaskDialogVisible.value = true
}
function openBlockTask(t: Task) {
  blockTarget.value = t
  blockDialogVisible.value = true
}

async function unblock(t: Task) {
  const r = await board.unblockTask(t.id)
  if (r.ok) ElMessage.success('已解除阻塞')
}

async function removeTask(t: Task) {
  const r = await board.deleteTask(t.id)
  if (r.ok) ElMessage.success('已删除工单')
}

// 阻塞卡的 mousedown/touchstop 兜底（PITFALLS #5：SortableJS filter 之外的第二层防御，
// 防止 mousedown 触发半透明 ghost）
function onCardMousedown(t: Task, e: MouseEvent) {
  if (t.is_blocked) {
    e.stopPropagation()
    e.preventDefault()
  }
}
function onCardTouchstart(t: Task, e: TouchEvent) {
  if (t.is_blocked) {
    e.stopPropagation()
    e.preventDefault()
  }
}

// WIP 超限判定（D-14 软警告）
function isWipOverflow(col: Column): boolean {
  return col.wip_limit > 0 && col.tasks.length > col.wip_limit
}

// KPI 填充条宽度（02-02 简化版；02-03 用 ANSI 颜色）
function fillWidth(col: Column): string {
  if (col.wip_limit <= 0) return '100%'
  return Math.min(100, (col.tasks.length / col.wip_limit) * 100) + '%'
}

// 优先级 chip 颜色
function priorityType(p: Task['priority']): 'danger' | 'warning' | 'info' | '' {
  if (p === 'urgent') return 'danger'
  if (p === 'high') return 'warning'
  if (p === 'normal') return 'info'
  return ''
}
function priorityLabel(p: Task['priority']): string {
  if (p === 'urgent') return 'P1'
  if (p === 'high') return 'P2'
  if (p === 'normal') return 'P3'
  return 'P4'
}

// 阻塞 tooltip 文案
function blockTooltip(t: Task): string {
  const reason = t.block_reason ? BlockReasonLabels[t.block_reason as keyof typeof BlockReasonLabels] ?? t.block_reason : ''
  const note = t.block_note ? ' · ' + t.block_note : ''
  return `阻塞：${reason}${note}`
}
</script>

<template>
  <div class="board-view" v-loading="board.loading">
    <!-- Shift bar：批次 ID + 总工单 + 阻塞数 + 顶部新建按钮 -->
    <div class="board-shift-bar">
      <span class="shift-label">批次：<span class="mono">{{ batchId }}</span></span>
      <span class="shift-label">总工单：<span class="mono">{{ board.totalTasks }}</span></span>
      <span v-if="board.blockedCount > 0" class="shift-label blocked">
        阻塞：<span class="mono">{{ board.blockedCount }}</span>
      </span>
      <span class="shift-spacer" />
      <el-button v-perm="'board:column:write'" :icon="Plus" size="small" @click="openCreateColumn">
        新建列
      </el-button>
    </div>

    <!-- 双层 vuedraggable：外层列横拖 -->
    <draggable
      v-model="colList"
      group="columns"
      item-key="id"
      handle=".col-drag-handle"
      :animation="150"
      class="board-row"
      @start="onColumnStart"
      @change="onColumnChange"
    >
      <template #item="{ element: col }">
        <div class="board-col" :class="{ 'col-terminal': col.is_terminal, 'col-wip-overflow': isWipOverflow(col) }">
          <!-- 列头 -->
          <div class="col-header">
            <span class="col-drag-handle" :class="{ 'handle-disabled': !canDragColumn() }">
              <el-icon><Rank /></el-icon>
            </span>
            <span class="col-name">{{ col.name }}</span>
            <el-tooltip
              v-if="isWipOverflow(col)"
              content="WIP 超限（建议优先处理，但允许拖入）"
              placement="top"
            >
              <el-icon class="wip-icon"><Warning /></el-icon>
            </el-tooltip>
            <span class="col-spacer" />
            <el-dropdown v-if="auth.hasPerm('board:column:write') || auth.hasPerm('board:column:delete')" trigger="click" @command="(cmd: string) => cmd === 'edit' ? openEditColumn(col) : openDeleteColumn(col)">
              <el-icon class="col-menu"><MoreFilled /></el-icon>
              <template #dropdown>
                <el-dropdown-menu>
                  <el-dropdown-item v-if="auth.hasPerm('board:column:write')" command="edit" :icon="Edit">编辑列</el-dropdown-item>
                  <el-dropdown-item v-if="auth.hasPerm('board:column:delete')" command="delete" :icon="Delete">删除列</el-dropdown-item>
                </el-dropdown-menu>
              </template>
            </el-dropdown>
          </div>

          <!-- KPI sub-row（02-02 简化版） -->
          <div class="kpi-row">
            <span class="kpi-count mono">{{ col.tasks.length }}{{ col.wip_limit > 0 ? '/' + col.wip_limit : '' }}</span>
            <div class="kpi-fill-track">
              <div class="kpi-fill-bar" :style="{ width: fillWidth(col) }" />
            </div>
          </div>

          <!-- 内层卡片拖拽（纵拖 + 跨列） -->
          <draggable
            :list="col.tasks"
            group="cards"
            item-key="id"
            :animation="150"
            :sort="true"
            :filter="'.card--blocked'"
            :prevent-on-filter="true"
            :disabled="cardsDisabled"
            :data-column-id="col.id"
            class="col-cards"
            ghost-class="card-ghost"
            @start="onTaskStart"
            @end="onTaskDrop"
          >
            <template #item="{ element: t }">
              <div
                class="task-card"
                :class="{ 'card--blocked': t.is_blocked, 'card--nodrag': !canDragTask(t) }"
                :data-task-id="t.id"
                @mousedown="onCardMousedown(t, $event)"
                @touchstart="onCardTouchstart(t, $event)"
              >
                <div class="card-title-row">
                  <el-tooltip v-if="t.is_blocked" :content="blockTooltip(t)" placement="top">
                    <el-icon class="lock-icon"><Lock /></el-icon>
                  </el-tooltip>
                  <span class="card-title">{{ t.title }}</span>
                  <el-tag v-if="t.is_blocked && t.block_reason && t.block_reason !== 'other'" size="small" type="danger" class="block-chip">
                    {{ BlockReasonLabels[t.block_reason as keyof typeof BlockReasonLabels] ?? '阻塞' }}
                  </el-tag>
                </div>
                <div v-if="t.product_model || t.description" class="card-sub mono">
                  <span v-if="t.product_model">{{ t.product_model }}</span>
                </div>
                <div class="card-meta">
                  <el-tag size="small" :type="priorityType(t.priority)">{{ priorityLabel(t.priority) }}</el-tag>
                  <span class="assignee mono">{{ t.assignee_id != null ? '#' + t.assignee_id : '—' }}</span>
                  <span class="card-actions" v-if="auth.role === 'admin' || auth.role === 'tester'">
                    <el-icon v-if="!t.is_blocked" class="action-icon" title="阻塞" @click.stop="openBlockTask(t)"><Lock /></el-icon>
                    <el-icon v-else class="action-icon" title="解除阻塞" @click.stop="unblock(t)"><Lock /></el-icon>
                    <el-icon class="action-icon" title="编辑" @click.stop="openEditTask(t)"><EditPen /></el-icon>
                    <el-icon v-if="auth.role === 'admin'" class="action-icon" title="删除" @click.stop="removeTask(t)"><Delete /></el-icon>
                  </span>
                </div>
              </div>
            </template>
          </draggable>

          <!-- 列底新建工单 -->
          <div v-if="auth.role === 'admin' || auth.role === 'tester'" class="col-footer">
            <el-button text size="small" :icon="Plus" v-perm="'board:task:write'" @click="openCreateTask(col.id)">
              新建工单
            </el-button>
          </div>
        </div>
      </template>
    </draggable>

    <!-- 空态 -->
    <el-empty v-if="!board.loading && board.columns.length === 0" description="这个批次还没有看板列" />

    <!-- 4 dialog -->
    <BoardColumnEditDialog
      v-model="editColumnDialogVisible"
      :column="editColumnTarget"
      :batch-id="batchId"
      @saved="board.fetchBoard(batchId)"
    />
    <BoardColumnDeleteDialog
      v-model="deleteColumnDialogVisible"
      :column="deleteColumnTarget"
      @deleted="board.fetchBoard(batchId)"
    />
    <BoardTaskEditDialog
      v-model="editTaskDialogVisible"
      :task="editTaskTarget"
      :column-id="editTaskColumnId"
      @saved="board.fetchBoard(batchId)"
    />
    <BoardTaskBlockDialog
      v-model="blockDialogVisible"
      :task="blockTarget"
      @blocked="board.fetchBoard(batchId)"
    />
  </div>
</template>

<style scoped>
.board-view {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

/* Shift bar */
.board-shift-bar {
  display: flex;
  align-items: center;
  gap: 16px;
  padding: 8px 12px;
  background: #f5f7fa;
  border-radius: 4px;
  font-size: 13px;
}
.shift-label {
  color: #606266;
}
.shift-label.blocked {
  color: #f56c6c;
  font-weight: 600;
}
.shift-spacer {
  flex: 1;
}
.mono {
  font-family: 'JetBrains Mono', 'Menlo', 'Consolas', monospace;
  font-weight: 600;
}

/* Column row（横拖容器） */
.board-row {
  display: flex;
  gap: 16px;
  overflow-x: auto;
  padding-bottom: 8px;
  min-height: 200px;
}
.board-col {
  display: flex;
  flex-direction: column;
  min-width: 240px;
  width: 240px;
  background: #f5f7fa;
  border-radius: 4px;
  border-left: 3px solid #909399;
}
.board-col.col-terminal {
  border-left-color: #67c23a;
}
.board-col.col-wip-overflow {
  border-left-color: #e6a23c;
}

/* 列头 */
.col-header {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 8px 10px 4px;
}
.col-drag-handle {
  cursor: grab;
  color: #909399;
  display: inline-flex;
  align-items: center;
  padding: 2px;
}
.col-drag-handle.handle-disabled {
  cursor: default;
  opacity: 0.3;
}
.col-drag-handle:active {
  cursor: grabbing;
}
.col-name {
  font-weight: 600;
  font-size: 14px;
  color: #303133;
}
.wip-icon {
  color: #e6a23c;
}
.col-spacer {
  flex: 1;
}
.col-menu {
  cursor: pointer;
  color: #909399;
}
.col-menu:hover {
  color: #409eff;
}

/* KPI sub-row（02-02 简化版；02-03 ANSI 收敛） */
.kpi-row {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 0 10px 8px;
}
.kpi-count {
  font-size: 12px;
  color: #606266;
}
.kpi-fill-track {
  flex: 1;
  height: 4px;
  background: #e4e7ed;
  border-radius: 2px;
  overflow: hidden;
}
.kpi-fill-bar {
  height: 100%;
  background: #67c23a;
  transition: width 0.2s;
}
.col-wip-overflow .kpi-fill-bar {
  background: #e6a23c;
}

/* 卡片列表 */
.col-cards {
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding: 4px 10px;
  min-height: 60px;
}

/* 卡片 */
.task-card {
  background: #fff;
  border: 1px solid #e4e7ed;
  border-radius: 4px;
  padding: 8px 10px;
  box-shadow: 0 1px 0 rgba(0, 0, 0, 0.04);
  cursor: grab;
}
.task-card:active {
  cursor: grabbing;
}
.task-card.card--blocked {
  filter: grayscale(0.6) opacity(0.85);
  cursor: not-allowed;
}
.task-card.card--nodrag {
  cursor: default;
}
.task-card.card-ghost {
  opacity: 0.5;
  background: #ecf5ff;
}
.card-title-row {
  display: flex;
  align-items: center;
  gap: 4px;
}
.lock-icon {
  color: #f56c6c;
  flex-shrink: 0;
}
.card-title {
  font-size: 13px;
  font-weight: 600;
  color: #303133;
  flex: 1;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.block-chip {
  flex-shrink: 0;
}
.card-sub {
  font-size: 12px;
  color: #909399;
  margin-top: 4px;
}
.card-meta {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-top: 6px;
  font-size: 12px;
}
.assignee {
  color: #909399;
}
.card-actions {
  margin-left: auto;
  display: inline-flex;
  align-items: center;
  gap: 6px;
}
.action-icon {
  cursor: pointer;
  color: #909399;
}
.action-icon:hover {
  color: #409eff;
}

/* 列底 */
.col-footer {
  padding: 4px 10px 8px;
}
</style>
