// NCR URL handoff 纯函数（Phase 5 05-02 Task 1，[Fix 2.2]）。
//
// 与 web/src/api/ncr.ts 的 parseHandoffFromQuery 共享同一实现。本文件**不引任何
// 依赖**（axios / vue / pinia / router 均不引入），可被 Node 内置 --test runner 直接加载：
//   cd web && npm run test:fishbone
//
// 复用规则：ncr.ts 也 re-export 该函数与类型，避免双源。
//
// 设计要点（[Fix 2.2]）：
//   - 纯函数，零 Vue / router / axios / Pinia 依赖
//   - 逐字段 Number()/String() 转换 + Number.isFinite 校验
//   - 非法 / 缺失字段一律返回 undefined（**绝不抛异常**，入口 B 必须可用）
//   - 返回对象上的 key 即使值为 undefined 也保留（便于 UI 用 `handoff.record_id != null` 判断）

/**
 * HandoffFields —— 从 URL query 解析出的 NCR 创建上下文片段。
 *
 * 与后端 GET /test-record-items/:id 的响应字段一一对应（Phase 3 落地后可由该端点补齐；
 * 本 plan v1 不依赖 Phase 3，纯函数解析 URL query 已能满足入口 A 需求）。
 */
export interface HandoffFields {
  product_id?: number
  batch_id?: number
  task_id?: number
  record_id?: number
  item_id?: number
  param_id?: number
  defect_code?: string
  measured_value?: number
  lsl?: number
  usl?: number
  sample_no?: string
}

function toFiniteNumber(v: unknown): number | undefined {
  if (v === undefined || v === null || v === '') return undefined
  // 用 Number() 而非 Number.parseFloat（兼容 '3.6' / '1e2' 等）
  const n = Number(v)
  if (!Number.isFinite(n)) return undefined
  return n
}

function toStringOrUndef(v: unknown): string | undefined {
  if (v === undefined || v === null) return undefined
  const s = String(v)
  return s.length > 0 ? s : undefined
}

/**
 * parseHandoffFromQuery —— 把 Vue Router 的 route.query 解析为 HandoffFields。
 *
 * URL query key 约定（CONTEXT §D-01 + §D-03）：
 *   - `record` / `item` → 短形式（URL 美观，对应 Phase 3 NCR handoff spec）
 *   - `batch_id` / `task_id` / `product_id` / `param_id` → 已带 _id 后缀
 *   - `defect_code` / `measured_value` / `lsl` / `usl` / `sample_no` → 同后端 TestRecordItem 字段名
 *
 * 入口 A（NG 一键）：URL `/ncrs/new?record=R&item=I[&batch_id=&task_id=&defect_code=&usl=&lsl=&...]`
 * → NcrNewView 在 onMounted 用本纯函数解析并预填表单；解析不到的字段留空由用户补。
 *
 * 入口 B（手动开单，v1 默认路径）：调用方传 `{}`，返回空对象 → 表单全字段可编辑。
 */
export function parseHandoffFromQuery(query: Record<string, unknown>): HandoffFields {
  const out: Record<string, unknown> = {}
  // 数字字段：key 别名（短形式 � _id 形式）双搜
  const numAliases: Array<{ key: keyof HandoffFields; aliases: string[] }> = [
    { key: 'product_id', aliases: ['product_id'] },
    { key: 'batch_id', aliases: ['batch_id'] },
    { key: 'task_id', aliases: ['task_id'] },
    { key: 'record_id', aliases: ['record_id', 'record'] },
    { key: 'item_id', aliases: ['item_id', 'item'] },
    { key: 'param_id', aliases: ['param_id'] },
    { key: 'measured_value', aliases: ['measured_value'] },
    { key: 'lsl', aliases: ['lsl'] },
    { key: 'usl', aliases: ['usl'] },
  ]
  for (const { key, aliases } of numAliases) {
    let resolved: number | undefined
    for (const alias of aliases) {
      const v = toFiniteNumber(query[alias])
      if (v !== undefined) {
        resolved = v
        break
      }
    }
    out[key] = resolved
  }
  out['defect_code'] = toStringOrUndef(query.defect_code)
  out['sample_no'] = toStringOrUndef(query.sample_no)
  return out as HandoffFields
}
