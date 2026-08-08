// ColumnScheme store（04-03 Task 2a，Pinia setup syntax）。
//
// 管理列方案下拉 + 当前激活方案 + 本地拖拽/勾选 dirty 态。
// Default fallback（RESEARCH §Q5 决议）：用户无任何方案时 currentScheme 设为虚拟「Default」
// （columns_json='[]' = 全列可见），不写 DB，仅前端态 —— 新用户首次进入 /materials 看到 20+ 全列不白屏。
import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { listSchemes, saveScheme, deleteScheme, type ColumnScheme } from '@/api/columnScheme'

// 虚拟 Default 方案（用户无任何保存方案时的兜底，全列可见，不写 DB）。
const VIRTUAL_DEFAULT: ColumnScheme = {
  id: 0,
  user_id: 0,
  scope: 'material',
  name: 'Default',
  columns_json: '[]', // '[]' 约定为全列可见
  is_default: true,
  created_at: '',
  updated_at: '',
}

export const useColumnSchemeStore = defineStore('columnScheme', () => {
  const schemes = ref<ColumnScheme[]>([])
  const currentSchemeId = ref<number | null>(null) // null = 虚拟 Default
  const loading = ref(false)

  // 本地编辑态：用户拖拽/勾选后的有序列 key 数组。
  // null = 未改 → 用 currentScheme.columns_json；非 null = dirty（待保存）。
  const localColumns = ref<string[] | null>(null)

  const currentScheme = computed<ColumnScheme>(() => {
    if (currentSchemeId.value === null) return VIRTUAL_DEFAULT
    return schemes.value.find((s) => s.id === currentSchemeId.value) ?? VIRTUAL_DEFAULT
  })

  // isDirty：本地顺序与 currentScheme.columns_json 有差异。
  const isDirty = computed(() => localColumns.value !== null)

  // orderedVisibleKeys 返回当前应显示的列 key 有序数组（allKeys 兜底全列）。
  // columns_json='[]' 约定为全列可见（Default）。
  function orderedVisibleKeys(allKeys: string[]): string[] {
    let src: string[]
    if (localColumns.value !== null) {
      src = localColumns.value
    } else {
      try {
        src = JSON.parse(currentScheme.value.columns_json || '[]') as string[]
      } catch {
        src = []
      }
    }
    if (!src || src.length === 0) return allKeys // 全列可见
    // 过滤掉 schema 不再存在的 key，保留顺序
    return src.filter((k) => allKeys.includes(k))
  }

  async function fetchAll(scope = 'material') {
    loading.value = true
    try {
      const env = await listSchemes(scope)
      schemes.value = env.data || []
      // Default fallback（Q5）：无任何方案 → 虚拟 Default（全列可见）
      if (schemes.value.length === 0) {
        currentSchemeId.value = null
      } else {
        // 优先选 is_default 的，否则第一个
        const def = schemes.value.find((s) => s.is_default)
        currentSchemeId.value = def ? def.id : schemes.value[0].id
      }
      localColumns.value = null
    } finally {
      loading.value = false
    }
  }

  function applyScheme(id: number | null) {
    currentSchemeId.value = id
    localColumns.value = null // 切换方案时丢弃本地改动
  }

  // markDirty 由拖拽 onEnd / 勾选触发：写入新的有序列数组。
  function markDirty(newOrder: string[]) {
    localColumns.value = [...newOrder]
  }

  function resetDirty() {
    localColumns.value = null
  }

  async function save(name: string, isDefault: boolean) {
    const cols = localColumns.value ?? []
    const env = await saveScheme({
      scope: 'material',
      name,
      columns_json: JSON.stringify(cols),
      is_default: isDefault,
    })
    // 重新拉取以同步 schemes 列表 + is_default 互斥清位
    await fetchAll('material')
    // 选中新保存的方案（按 name 匹配，刚保存的应在列表里）
    const saved = schemes.value.find((s) => s.name === name)
    if (saved) currentSchemeId.value = saved.id
    localColumns.value = null
    return env
  }

  async function removeScheme(id: number) {
    await deleteScheme(id)
    schemes.value = schemes.value.filter((s) => s.id !== id)
    if (currentSchemeId.value === id) {
      currentSchemeId.value = schemes.value.length ? schemes.value[0].id : null
    }
  }

  return {
    schemes,
    currentSchemeId,
    currentScheme,
    isDirty,
    loading,
    localColumns,
    orderedVisibleKeys,
    fetchAll,
    applyScheme,
    markDirty,
    resetDirty,
    save,
    removeScheme,
  }
})
