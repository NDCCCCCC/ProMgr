// Board Pinia store（02-02 Task 1）。
//
// 核心模式（D-10/D-11/D-12 + RESEARCH § Pattern 3 + PITFALLS #1）：
//   - 拖拽 drop 触发时深拷贝 boardSnapshot（用于失败回滚）
//   - 零延迟本地落位（直接改 reactive columns）
//   - 异步 PATCH；失败时仅当 myOp === opCounter 才用 snapshot 复位（避免抹掉较新成功 drop）
//   - 成功立即 GC snapshot
//
// opCounter 是模块作用域变量（不是 ref），在 setup store 闭包内共享。
// 这样多次 store 实例化（HMR / 多 tab）也各自维护独立计数器。
import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { ElMessage } from 'element-plus'
import * as boardApi from '@/api/board'
import type { Column, Task, BlockReason } from '@/api/board'

interface BoardSnapshot {
  columns: Column[]
}

// 模块作用域私有状态：opCounter 单调递增；snapshot 仅在 PATCH 飞行期内存活。
let opCounter = 0
let snapshot: BoardSnapshot | null = null

export const useBoardStore = defineStore('board', () => {
  const columns = ref<Column[]>([])
  const loading = ref(false)
  // 当前批次 ID（deleteColumnWithMigrate 等 action 完成后 fetchBoard 复位用）
  const currentBatchId = ref<number>(0)

  // —— 查询 ——

  async function fetchBoard(batchId: number): Promise<void> {
    currentBatchId.value = batchId
    loading.value = true
    try {
      const env = await boardApi.getBoard(batchId)
      columns.value = env.data.columns ?? []
    } finally {
      loading.value = false
    }
  }

  function findTaskById(id: number): Task | undefined {
    for (const col of columns.value) {
      const t = col.tasks.find((t) => t.id === id)
      if (t) return t
    }
    return undefined
  }

  function findColumnById(id: number): Column | undefined {
    return columns.value.find((c) => c.id === id)
  }

  /**
   * 拖拽开始时快照当前 board（D-10）。vuedraggable 的 :list 绑定会在拖拽过程中
   * 直接 mutate store 的 col.tasks 数组（提供零延迟视觉反馈），故快照必须在
   * 拖拽**开始**时拍下 pre-drag 状态，供 PATCH 失败回滚（D-11）。
   *
   * 调用时机：BoardView 的 inner draggable @start 事件。
   */
  function beginMove(): void {
    snapshot = { columns: JSON.parse(JSON.stringify(columns.value)) as Column[] }
  }

  /**
   * 提交一次 vuedraggable 已完成的卡片移动（D-10/D-11/D-12 核心）。
   *
   * 前置条件：vuedraggable 已经把 task 在源列/目标列的 tasks 数组间移动完毕
   * （DOM + reactive array 已反映新位置），但 task.column_id / task.sort_order
   * 字段仍为旧值。本函数：
   *   1) 修正 task.column_id + sort_order 字段
   *   2) 按字段重排目标列 tasks（保证后续渲染稳定）
   *   3) 异步 PATCH /tasks/:id/move
   *   4) 失败时：若 myOp === opCounter（无更新的 drop 在飞）用 pre-drag snapshot 复位
   *
   * snapshot 必须已在 beginMove() 时拍下；若缺失（异常路径）现拍一份（无法回滚到
   * pre-drag，但保证不崩）。
   */
  async function moveTask(
    taskId: number,
    targetColumnId: number,
    newSortOrder: number
  ): Promise<{ ok: boolean; error?: string }> {
    const task = findTaskById(taskId)
    if (!task) {
      snapshot = null
      return { ok: false, error: '工单不存在' }
    }
    // 若 snapshot 缺失（调用方漏调 beginMove），现拍一份（best-effort）
    if (!snapshot) {
      snapshot = { columns: JSON.parse(JSON.stringify(columns.value)) as Column[] }
    }

    // 同位不动 → 幂等直接返（后端 D-13 也会判）
    if (task.column_id === targetColumnId && task.sort_order === newSortOrder) {
      snapshot = null
      return { ok: true }
    }

    // 1) 修正字段（数组位置已由 vuedraggable 移好）
    task.column_id = targetColumnId
    task.sort_order = newSortOrder

    // 2) 重排目标列 tasks，保证 sort_order 升序（视觉稳定）
    const targetCol = columns.value.find((c) => c.id === targetColumnId)
    if (targetCol) {
      targetCol.tasks = [...targetCol.tasks].sort((a, b) => a.sort_order - b.sort_order)
    }

    // 3) 异步 PATCH；opCounter++ 拿 myOp 守卫（防两次 drop 串行竞态抹掉较新成功）
    opCounter++
    const myOp = opCounter
    try {
      await boardApi.moveTask(taskId, { column_id: targetColumnId, sort_order: newSortOrder })
      snapshot = null // 成功 → GC
      return { ok: true }
    } catch (e: unknown) {
      // 失败回滚 —— 但仅当 myOp 仍 current（没有更新的 drop 在飞）
      if (myOp === opCounter && snapshot) {
        columns.value = snapshot.columns
      }
      snapshot = null
      // http 拦截器已弹 ElMessage（信封 message / 403 / 500），此处不再重复弹
      const msg = e instanceof Error ? e.message : '更新失败，已恢复'
      return { ok: false, error: msg }
    }
  }

  // —— 阻塞 / 解除 ——

  async function blockTask(
    taskId: number,
    reason: BlockReason,
    note?: string
  ): Promise<{ ok: boolean; error?: string }> {
    try {
      await boardApi.blockTask(taskId, { reason, note })
      await fetchBoard(currentBatchId.value)
      return { ok: true }
    } catch (e: unknown) {
      const msg = e instanceof Error ? e.message : '阻塞失败'
      return { ok: false, error: msg }
    }
  }

  async function unblockTask(taskId: number): Promise<{ ok: boolean; error?: string }> {
    try {
      await boardApi.unblockTask(taskId)
      await fetchBoard(currentBatchId.value)
      return { ok: true }
    } catch (e: unknown) {
      const msg = e instanceof Error ? e.message : '解除阻塞失败'
      return { ok: false, error: msg }
    }
  }

  // —— 列 CRUD ——

  async function createColumn(
    batchId: number,
    payload: boardApi.CreateColumnPayload
  ): Promise<{ ok: boolean; error?: string }> {
    try {
      await boardApi.createColumn(batchId, payload)
      await fetchBoard(currentBatchId.value || batchId)
      return { ok: true }
    } catch (e: unknown) {
      const msg = e instanceof Error ? e.message : '创建列失败'
      return { ok: false, error: msg }
    }
  }

  async function updateColumn(
    columnId: number,
    payload: boardApi.UpdateColumnPayload
  ): Promise<{ ok: boolean; error?: string }> {
    try {
      const env = await boardApi.updateColumn(columnId, payload)
      // 局部更新（避免整板刷新打断拖拽）
      const col = columns.value.find((c) => c.id === columnId)
      if (col) {
        Object.assign(col, env.data)
        // tasks 不被 updateColumn 改；保留原数组
      }
      return { ok: true }
    } catch (e: unknown) {
      const msg = e instanceof Error ? e.message : '更新列失败'
      return { ok: false, error: msg }
    }
  }

  /**
   * 列头横拖开始时快照（与 beginMove 同模式）。vuedraggable 外层 draggable 通过
   * v-model 直接重排 columns.value 数组，故快照必须在拖拽**开始**时拍下。
   *
   * 调用时机：BoardView 的 outer draggable @start 事件。
   */
  function beginReorder(): void {
    snapshot = { columns: JSON.parse(JSON.stringify(columns.value)) as Column[] }
  }

  /**
   * 提交一次 vuedraggable 已完成的列重排（D-10/D-11/D-12 应用于列维度）。
   *
   * vuedraggable 已重排 columns.value 数组；本函数用当前顺序 PATCH 全量 array
   * （后端 handler 期望 {items: [{column_id, sort_order}]}）。失败时用 pre-drag
   * snapshot 复位列顺序。
   */
  async function commitReorder(): Promise<{ ok: boolean; error?: string }> {
    if (!snapshot) {
      snapshot = { columns: JSON.parse(JSON.stringify(columns.value)) as Column[] }
    }
    const payload: boardApi.ReorderEntry[] = columns.value.map((c, i) => ({
      column_id: c.id,
      sort_order: (i + 1) * 10
    }))
    opCounter++
    const myOp = opCounter
    try {
      await boardApi.reorderColumns(currentBatchId.value, payload)
      snapshot = null
      return { ok: true }
    } catch (e: unknown) {
      if (myOp === opCounter && snapshot) {
        columns.value = snapshot.columns
      }
      snapshot = null
      const msg = e instanceof Error ? e.message : '列顺序更新失败，已恢复'
      ElMessage.error(msg)
      return { ok: false, error: msg }
    }
  }

  /**
   * 删列（含事务迁移 + 空列快速路径）。
   *
   * migrateToColumnId === 0 → 删空列（service 走快速路径，HTTP 200，RESEARCH Open Q #4）。
   * migrateToColumnId > 0 → 非空列事务迁移（D-09）。
   */
  async function deleteColumnWithMigrate(
    columnId: number,
    migrateToColumnId: number
  ): Promise<{ ok: boolean; error?: string }> {
    try {
      await boardApi.deleteColumn(columnId, { migrate_to_column_id: migrateToColumnId })
      await fetchBoard(currentBatchId.value)
      return { ok: true }
    } catch (e: unknown) {
      const msg = e instanceof Error ? e.message : '删除列失败'
      return { ok: false, error: msg }
    }
  }

  // —— 工单 CRUD ——

  async function createTask(
    columnId: number,
    payload: boardApi.CreateTaskPayload
  ): Promise<{ ok: boolean; error?: string }> {
    try {
      await boardApi.createTask(columnId, payload)
      await fetchBoard(currentBatchId.value)
      return { ok: true }
    } catch (e: unknown) {
      const msg = e instanceof Error ? e.message : '创建工单失败'
      return { ok: false, error: msg }
    }
  }

  async function updateTask(
    taskId: number,
    payload: boardApi.UpdateTaskPayload
  ): Promise<{ ok: boolean; error?: string }> {
    try {
      const env = await boardApi.updateTask(taskId, payload)
      // 局部更新
      const col = columns.value.find((c) => c.id === env.data.column_id)
      if (col) {
        const idx = col.tasks.findIndex((t) => t.id === taskId)
        if (idx !== -1) {
          col.tasks[idx] = env.data
        }
      }
      return { ok: true }
    } catch (e: unknown) {
      const msg = e instanceof Error ? e.message : '更新工单失败'
      return { ok: false, error: msg }
    }
  }

  async function deleteTask(taskId: number): Promise<{ ok: boolean; error?: string }> {
    try {
      await boardApi.deleteTask(taskId)
      // 从 columns 中过滤掉
      for (const col of columns.value) {
        col.tasks = col.tasks.filter((t) => t.id !== taskId)
      }
      return { ok: true }
    } catch (e: unknown) {
      const msg = e instanceof Error ? e.message : '删除工单失败'
      return { ok: false, error: msg }
    }
  }

  // —— computed ——

  const totalTasks = computed(() => columns.value.reduce((s, c) => s + c.tasks.length, 0))
  const blockedCount = computed(
    () => columns.value.reduce((s, c) => s + c.tasks.filter((t) => t.is_blocked).length, 0)
  )

  return {
    columns,
    loading,
    currentBatchId,
    totalTasks,
    blockedCount,
    fetchBoard,
    findTaskById,
    findColumnById,
    beginMove,
    moveTask,
    beginReorder,
    commitReorder,
    blockTask,
    unblockTask,
    createColumn,
    updateColumn,
    deleteColumnWithMigrate,
    createTask,
    updateTask,
    deleteTask
  }
})
