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
   * 零延迟本地落位 + snapshot + async PATCH（D-10/D-11/D-12 核心）。
   *
   * 失败时：若 opID 仍 current（没有更新的 drop 在飞），用 snapshot 整列复位 +
   * ElMessage.error。成功立即 GC snapshot。
   *
   * 返回 {ok, error?} 供调用方决定是否需要额外处理。
   */
  async function moveTask(
    taskId: number,
    targetColumnId: number,
    newSortOrder: number
  ): Promise<{ ok: boolean; error?: string }> {
    const task = findTaskById(taskId)
    if (!task) {
      return { ok: false, error: '工单不存在' }
    }
    const oldColumnId = task.column_id
    // 同位不动 → 幂等直接返（后端 D-13 也会判）
    if (oldColumnId === targetColumnId && task.sort_order === newSortOrder) {
      return { ok: true }
    }

    // 1) snapshot —— 深拷当前 columns（仅用于本次 PATCH 失败回滚）
    snapshot = { columns: JSON.parse(JSON.stringify(columns.value)) as Column[] }

    // 2) 零延迟本地落位：从旧列移除 → 插入目标列 + 改 column_id/sort_order
    const oldCol = columns.value.find((c) => c.id === oldColumnId)
    const newCol = columns.value.find((c) => c.id === targetColumnId)
    if (!oldCol || !newCol) {
      snapshot = null
      return { ok: false, error: '列不存在' }
    }

    if (oldColumnId !== targetColumnId) {
      // 跨列：从旧列移除
      oldCol.tasks = oldCol.tasks.filter((t) => t.id !== taskId)
      task.column_id = targetColumnId
      task.sort_order = newSortOrder
      // 插入目标列（按 sort_order 保持升序）
      const insertIdx = newCol.tasks.findIndex((t) => t.sort_order > newSortOrder)
      if (insertIdx === -1) {
        newCol.tasks.push(task)
      } else {
        newCol.tasks.splice(insertIdx, 0, task)
      }
    } else {
      // 同列重排：仅改 sort_order（task 引用已在数组里）
      task.sort_order = newSortOrder
      newCol.tasks = [...newCol.tasks].sort((a, b) => a.sort_order - b.sort_order)
    }

    // 3) 异步 PATCH；opCounter++ 拿 myOp 守卫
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

  // 列头横拖后用全部 columns 当前顺序调 reorderColumns；失败 fetchBoard 复位。
  async function reorderColumns(): Promise<{ ok: boolean; error?: string }> {
    const payload: boardApi.ReorderEntry[] = columns.value.map((c, i) => ({
      column_id: c.id,
      sort_order: (i + 1) * 10
    }))
    // 乐观：columns 已是最新顺序；snapshot 失败时复位
    const snap: Column[] = JSON.parse(JSON.stringify(columns.value)) as Column[]
    try {
      await boardApi.reorderColumns(currentBatchId.value, payload)
      return { ok: true }
    } catch (e: unknown) {
      // 失败复位
      columns.value = snap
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
    moveTask,
    blockTask,
    unblockTask,
    createColumn,
    updateColumn,
    reorderColumns,
    deleteColumnWithMigrate,
    createTask,
    updateTask,
    deleteTask
  }
})
