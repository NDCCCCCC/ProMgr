// TestRecord Pinia store（03-03 Task 1）。
//
// 独立 store（D-19）—— 不复用 board/material store：record / items / dirty / loading 状态
// 与 board 无关；同 attachment store 解耦（附件 ID 走 store.done 取得，本 store 不缓存）。
//
// 关键不变：
//   - 不持有 board / material 域
//   - record / items / attachmentIds / submitting / error 是互不相干的 state
//   - 提交后用 setRecordReset 清空，避免下个 record 串味
import { defineStore } from 'pinia'
import { ref } from 'vue'
import * as testRecordApi from '@/api/testrecord'
import type {
  TestRecord,
  TestRecordItem,
  SubmitRecordResult,
  NcrHandoffFields
} from '@/api/testrecord'

export const useTestRecordStore = defineStore('testRecord', () => {
  // 当前编辑中的 record（详情页加载；新建时为 null）
  const currentRecord = ref<TestRecord | null>(null)
  // 当前 record 的 items（详情用）
  const currentItems = ref<TestRecordItem[]>([])
  // 已上传的临时附件 ID（提交 body 用；来自 attachmentStore.done）
  const attachmentIds = ref<number[]>([])
  // form 是否有未保存改动（提交后置 false）
  const dirty = ref(false)
  // submit loading（按钮 disabled + 防双击）
  const submitting = ref(false)
  // 最近一次 submit 的响应（详情跳转带 record_id 用）
  const lastSubmitResult = ref<SubmitRecordResult | null>(null)

  function setDirty(v: boolean) {
    dirty.value = v
  }

  function setAttachmentIds(ids: number[]) {
    attachmentIds.value = [...ids]
    dirty.value = true
  }

  function setCurrentRecord(rec: TestRecord | null) {
    currentRecord.value = rec
  }

  function setCurrentItems(items: TestRecordItem[]) {
    currentItems.value = items
  }

  function setLastSubmitResult(r: SubmitRecordResult | null) {
    lastSubmitResult.value = r
  }

  /**
   * submitRecord —— 提交 record + items + attachments（单事务）。
   * 成功 → 写入 lastSubmitResult；失败 → 上抛，由视图 catch + 留 row 渲染。
   */
  async function submitRecord(
    taskId: number,
    payload: testRecordApi.SubmitRecordPayload
  ): Promise<SubmitRecordResult> {
    submitting.value = true
    try {
      const env = await testRecordApi.submitTestRecord(taskId, payload)
      lastSubmitResult.value = env.data
      dirty.value = false
      return env.data
    } finally {
      submitting.value = false
    }
  }

  /**
   * loadDetail —— 拉取详情（record + items + attachments 一次拿）。
   */
  async function loadDetail(id: number): Promise<void> {
    const env = await testRecordApi.getTestRecordDetail(id)
    currentRecord.value = env.data.record
    currentItems.value = env.data.items
  }

  /**
   * fetchHandoff —— 拉取 NCR handoff 12 字段 query。
   * 调用方消费返回值后 router.push；本 store 不解析为 HandoffFields（Phase 5 NCR 详情页消费）。
   */
  async function fetchHandoff(itemId: number): Promise<NcrHandoffFields> {
    const env = await testRecordApi.getNcrHandoffURL(itemId)
    return env.data
  }

  function reset() {
    currentRecord.value = null
    currentItems.value = []
    attachmentIds.value = []
    dirty.value = false
    submitting.value = false
    lastSubmitResult.value = null
  }

  return {
    currentRecord,
    currentItems,
    attachmentIds,
    dirty,
    submitting,
    lastSubmitResult,
    setDirty,
    setAttachmentIds,
    setCurrentRecord,
    setCurrentItems,
    setLastSubmitResult,
    submitRecord,
    loadDetail,
    fetchHandoff,
    reset
  }
})