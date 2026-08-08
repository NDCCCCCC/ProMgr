// D-step 纯函数 helper 模块（Phase 5 05-03 Task 2，[Fix 3.4]）。
//
// 用途：把 D7 JSON 序列化 / D6 远程搜索过滤 / D3 校验这三类**能跑自动化的关键交互**
// 收口为纯函数，用 Node --test 跑（仿 05-02 fishbone-layout.test.ts 模式，**零新增依赖**）。
//
// 不能跑自动化的部分（D7 行 el-table 增删 UX、D6 el-select 远程搜索事件、D3 三段 el-card 渲染）
// 靠 vue-tsc --noEmit && npm run build 必须 0 err 兜底；UX 验证靠 05-04 E2E。
//
// 该模块是**纯函数模块**，零 Vue 依赖，可被 Node 内置 --test runner 直接加载。
// 禁止在这里 import Vue / Pinia / axios。

// ============================================================
// D7 预防措施 JSON 序列化（CONTEXT §D-21 + RESEARCH §Pitfall #11）
// ============================================================

export type D7PreventType = 'sop' | 'fmea' | 'control_plan'

export interface D7PreventRow {
  type: D7PreventType
  name: string
  owner: string
  due: string
}

/**
 * serializePrevent —— D7 措施 rows → JSON 字符串（service 层 encoding/json Unmarshal 入口）。
 *
 * 严格 try-catch 守卫（Pitfall #11）：
 *   - 行数据含 NaN / undefined / Date 等非 JSON-safe 字段时，序列化失败 → throw
 *   - 业务层必须在 catch 块阻止 API 调用 + 提示用户
 *
 * @param rows 措施行数组
 * @returns JSON 字符串（合法）
 * @throws 当 rows 包含不可序列化字段时
 */
export function serializePrevent(rows: D7PreventRow[]): string {
  // JSON.stringify 内部对循环引用 / BigInt / Date.toJSON 之外的不可序列化字段抛 TypeError
  return JSON.stringify(rows)
}

/**
 * parsePrevent —— 服务端回传的 JSON 字符串 → 措施行数组。
 *
 * 严格 try-catch：Content 字段如果被人工编辑成非法 JSON，需容错返回空数组而非崩溃。
 *
 * @param json 服务端存的 JSON 字符串
 * @returns rows（解析失败 → []）
 */
export function parsePrevent(json: string | null | undefined): D7PreventRow[] {
  if (!json) return []
  try {
    const parsed = JSON.parse(json)
    if (!Array.isArray(parsed)) return []
    return parsed.filter((r): r is D7PreventRow =>
      r && typeof r === 'object'
      && typeof r.type === 'string'
      && ['sop', 'fmea', 'control_plan'].includes(r.type)
      && typeof r.name === 'string'
      && typeof r.owner === 'string'
      && typeof r.due === 'string'
    )
  } catch (e) {
    return []
  }
}

/**
 * validatePreventRow —— 单行字段校验（service 层 10053 ErrValidation 兜底前的 UX 提示）。
 *
 * @param row 单行
 * @returns null 表示合法；否则返错误字段名
 */
export function validatePreventRow(row: D7PreventRow): string | null {
  if (!row.type || !['sop', 'fmea', 'control_plan'].includes(row.type)) return 'type'
  if (!row.name || !row.name.trim()) return 'name'
  if (!row.owner || !row.owner.trim()) return 'owner'
  if (!row.due || !row.due.trim()) return 'due'
  return null
}

// ============================================================
// D6 远程搜索 TestRecord 过滤（CONTEXT §D-20 + RESEARCH §Pitfall #9）
// ============================================================

export interface TestRecordLite {
  id: number
  sample_no: string
  result?: string
  batch_id?: number
}

/**
 * filterTestRecords —— 远程搜索关键字过滤（同 batch 已由 service 层强校验；前端只做 UI 体验过滤）。
 *
 * @param records TestRecord 列表（已限定同 batch）
 * @param keyword 搜索关键字（空 → 全返）
 * @returns 过滤后的列表
 */
export function filterTestRecords(records: TestRecordLite[], keyword: string | null | undefined): TestRecordLite[] {
  const kw = (keyword || '').trim().toLowerCase()
  if (!kw) return records.slice()
  return records.filter((r) => {
    const sampleMatch = (r.sample_no || '').toLowerCase().includes(kw)
    const idMatch = String(r.id).includes(kw)
    const resultMatch = (r.result || '').toLowerCase().includes(kw)
    return sampleMatch || idMatch || resultMatch
  })
}

// ============================================================
// D3 ICA 三段影响校验（CONTEXT §D-18 + §D-11 D3 必填三段）
// ============================================================

export type IcaSegment = 'stock' | 'wip' | 'shipped' | 'post_pca'

export interface IcaScopeLite {
  segment: IcaSegment
  qty: number
  action: string
  effective_at: string
  note?: string
}

/**
 * validateIcaScope —— 单行 ICA 字段校验（前端兜底 + 后端 ErrValidation 10007 兜底）。
 *
 * @param s 单行 scope
 * @returns null 表示合法；否则返错误字段名
 */
export function validateIcaScope(s: IcaScopeLite): string | null {
  if (!s.segment || !['stock', 'wip', 'shipped', 'post_pca'].includes(s.segment)) return 'segment'
  if (typeof s.qty !== 'number' || s.qty <= 0) return 'qty'
  if (!s.action) return 'action'
  if (!s.effective_at || !s.effective_at.trim()) return 'effective_at'
  return null
}

/**
 * checkD3ThreeSegments —— D3 必填校验（CONTEXT §D-11）：三段（stock/wip/shipped）每段至少 1 行。
 *
 * @param scopes 全部 scope（含 post_pca 会被忽略）
 * @returns 缺失的 segment 数组（空数组 = 全部覆盖）
 */
export function checkD3ThreeSegments(scopes: IcaScopeLite[]): IcaSegment[] {
  const required: IcaSegment[] = ['stock', 'wip', 'shipped']
  const missing: IcaSegment[] = []
  for (const seg of required) {
    if (!scopes.some((s) => s.segment === seg)) {
      missing.push(seg)
    }
  }
  return missing
}