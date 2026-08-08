// useDslFieldMeta —— 前端字段元数据表（镜像后端 internal/service/material/dsl/fields.go，04-03 Task 2a）。
//
// 提供：中文↔code 双 key 查找 + 列出全部字段（供 DslInput 错误提示）+ Levenshtein top-3 建议。
// 后端是真相源；本表是前端只读镜像（DslInput 错误提示需要，避免每次打 DB）。

export type FieldType = 'string' | 'enum' | 'number' | 'bool'

export interface FieldMeta {
  code: string
  display: string // 中文显示名
  type: FieldType
  enum?: string[]
  ops: string[]
  alias?: Record<string, string> // 中文别名 → enum code
}

// 全部可筛字段（与后端 dsl/fields.go fieldDefs 1:1 对齐）。
export const FIELD_META: FieldMeta[] = [
  { code: 'code', display: '编码', type: 'string', ops: ['=', '!=', 'contains'] },
  { code: 'name', display: '名称', type: 'string', ops: ['=', '!=', 'contains'] },
  { code: 'category', display: '类别', type: 'string', ops: ['=', '!=', 'contains'] },
  { code: 'manufacturer', display: '制造商', type: 'string', ops: ['=', '!=', 'contains'] },
  {
    code: 'package', display: '封装', type: 'enum',
    enum: ['0402', '0603', '0805', '1206', 'SOT-23', 'QFN-32'],
    ops: ['=', '!=', 'in', 'not in'],
  },
  { code: 'resistance', display: '阻值', type: 'number', ops: ['=', '!=', '<', '<=', '>', '>='] },
  { code: 'capacitance', display: '容值', type: 'number', ops: ['=', '!=', '<', '<=', '>', '>='] },
  { code: 'tolerance', display: '容差', type: 'string', ops: ['=', '!='] },
  { code: 'power_rating', display: '功率', type: 'number', ops: ['=', '!=', '<', '<=', '>', '>='] },
  { code: 'voltage_rating', display: '电压', type: 'number', ops: ['=', '!=', '<', '<=', '>', '>='] },
  {
    code: 'lifecycle', display: '生命周期', type: 'enum',
    enum: ['mass_production', 'nrnd', 'ltb', 'eol'],
    ops: ['=', '!=', 'in', 'not in'],
    alias: { 量产: 'mass_production', NRND: 'nrnd', LTB: 'ltb', EOL: 'eol' },
  },
  { code: 'is_avl', display: 'AVL', type: 'bool', ops: ['=', '!='] },
  { code: 'rohs_compliant', display: 'RoHS', type: 'bool', ops: ['=', '!='] },
]

// 双 key 索引：中文 display + 英文 code 均可查。
const FIELD_INDEX: Record<string, FieldMeta> = (() => {
  const idx: Record<string, FieldMeta> = {}
  for (const f of FIELD_META) {
    idx[f.display] = f
    idx[f.code] = f
  }
  return idx
})()

export function lookupField(name: string): FieldMeta | undefined {
  return FIELD_INDEX[name]
}

export function listAllFields(): FieldMeta[] {
  return FIELD_META
}

// levenshtein 编辑距离（与后端 dsl/fields.go 同算法）。
function levenshtein(a: string, b: string): number {
  const ra = Array.from(a)
  const rb = Array.from(b)
  const la = ra.length
  const lb = rb.length
  if (la === 0) return lb
  if (lb === 0) return la
  let prev = new Array(lb + 1)
  let curr = new Array(lb + 1)
  for (let j = 0; j <= lb; j++) prev[j] = j
  for (let i = 1; i <= la; i++) {
    curr[0] = i
    for (let j = 1; j <= lb; j++) {
      const cost = ra[i - 1] === rb[j - 1] ? 0 : 1
      curr[j] = Math.min(prev[j] + 1, curr[j - 1] + 1, prev[j - 1] + cost)
    }
    ;[prev, curr] = [curr, prev]
  }
  return prev[lb]
}

// suggestFields 返回与 wrong 最接近的 n 个字段名（中文 display 优先，附 code）。
export function suggestFields(wrong: string, n = 3): string[] {
  const seen = new Set<string>()
  const cands: { name: string; dist: number }[] = []
  for (const f of FIELD_META) {
    if (!seen.has(f.display)) {
      seen.add(f.display)
      cands.push({ name: f.display, dist: levenshtein(wrong, f.display) })
    }
    cands.push({ name: f.code, dist: levenshtein(wrong, f.code) })
  }
  cands.sort((a, b) => (a.dist - b.dist) || a.name.localeCompare(b.name))
  const out: string[] = []
  const outSeen = new Set<string>()
  for (const c of cands) {
    if (outSeen.has(c.name)) continue
    outSeen.add(c.name)
    out.push(c.name)
    if (out.length >= n) break
  }
  return out
}
