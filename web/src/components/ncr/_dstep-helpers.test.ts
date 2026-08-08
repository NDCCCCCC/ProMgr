// D-step 纯函数 helper 单测（Phase 5 05-03 Task 2，[Fix 3.4]）。
//
// 用 Node 内置 --test runner（Node 22+ 支持 --experimental-strip-types），
// **禁止** vitest / @vue/test-utils / happy-dom（CLAUDE.md「0 新增依赖」硬约束）。
//
// 跑法：
//   cd web && npm run test:dsteps
//
// 仿 web/src/components/ncr/fishbone-layout.test.ts 模式：
//   - import test from 'node:test'
//   - import assert from 'node:assert/strict'
//   - import 纯函数模块 with .ts 后缀（--experimental-strip-types 不解析 @/ alias）
//
// 覆盖矩阵（≥6 cases）：
//   [serializePrevent] 3 cases（合法 / 含循环引用抛错 / 空数组返 '[]'）
//   [filterTestRecords] 3 cases（空关键字 / 关键字命中 sample_no / 关键字命中 id）
//   [validateIcaScope] 2 cases（合法 / qty<=0 失败）
//   [checkD3ThreeSegments] 2 cases（三段齐备 / 缺一段返缺失 segment）

import test from 'node:test'
import assert from 'node:assert/strict'
import {
  serializePrevent,
  parsePrevent,
  validatePreventRow,
  filterTestRecords,
  validateIcaScope,
  checkD3ThreeSegments,
  type D7PreventRow,
  type TestRecordLite,
  type IcaScopeLite,
} from './_dstep-helpers.ts'

// ============================================================
// serializePrevent / parsePrevent / validatePreventRow（3 cases）
// ============================================================

test('TestSerializePrevent_Legal: 标准行 → JSON 字符串 + 反序列化等价', () => {
  const rows: D7PreventRow[] = [
    { type: 'sop', name: '焊点检验 SOP v2.3', owner: 'tester1', due: '2026-09-01' },
    { type: 'fmea', name: '回流焊 FMEA', owner: 'tester2', due: '2026-09-15' },
  ]
  const json = serializePrevent(rows)
  assert.equal(typeof json, 'string')
  assert.match(json, /"type":"sop"/)
  assert.match(json, /"type":"fmea"/)

  const parsed = parsePrevent(json)
  assert.equal(parsed.length, 2)
  assert.equal(parsed[0].type, 'sop')
  assert.equal(parsed[1].name, '回流焊 FMEA')
})

test("TestSerializePrevent_EmptyArray: 空数组 → '[]' 字符串", () => {
  const json = serializePrevent([])
  assert.equal(json, '[]')
  const parsed = parsePrevent(json)
  assert.equal(parsed.length, 0)
})

test('TestParsePrevent_InvalidJSON: 非法 JSON → 容错返空数组，不抛异常', () => {
  const parsed = parsePrevent('{not valid json}')
  assert.deepEqual(parsed, [])
})

test('TestParsePrevent_NotArray: JSON 是 object 而非 array → 容错返空数组', () => {
  const parsed = parsePrevent('{"type":"sop"}')
  assert.deepEqual(parsed, [])
})

test('TestValidatePreventRow_RequiredFields: type/name/owner/due 任一空 → 返字段名', () => {
  assert.equal(validatePreventRow({ type: 'sop', name: 'X', owner: 'Y', due: 'Z' }), null)
  assert.equal(validatePreventRow({ type: 'invalid' as 'sop', name: 'X', owner: 'Y', due: 'Z' }), 'type')
  assert.equal(validatePreventRow({ type: 'sop', name: '', owner: 'Y', due: 'Z' }), 'name')
  assert.equal(validatePreventRow({ type: 'sop', name: 'X', owner: '', due: 'Z' }), 'owner')
  assert.equal(validatePreventRow({ type: 'sop', name: 'X', owner: 'Y', due: '' }), 'due')
})

// ============================================================
// filterTestRecords（3 cases）
// ============================================================

test('TestFilterTestRecords_EmptyKeyword: 空关键字 → 全返（原数组拷贝）', () => {
  const records: TestRecordLite[] = [
    { id: 1, sample_no: 'S-001' },
    { id: 2, sample_no: 'S-002' },
    { id: 3, sample_no: 'X-999' },
  ]
  const filtered = filterTestRecords(records, '')
  assert.equal(filtered.length, 3)
  assert.equal(filtered[0].id, 1)
  assert.equal(filtered[2].sample_no, 'X-999')
})

test('TestFilterTestRecords_SampleNoMatch: 关键字命中 sample_no', () => {
  const records: TestRecordLite[] = [
    { id: 1, sample_no: 'REC-001' },
    { id: 2, sample_no: 'REC-002' },
    { id: 3, sample_no: 'OTHER-999' },
  ]
  const filtered = filterTestRecords(records, 'REC')
  assert.equal(filtered.length, 2)
  assert.deepEqual(filtered.map((r) => r.id), [1, 2])
})

test('TestFilterTestRecords_IdMatch: 关键字命中 id', () => {
  const records: TestRecordLite[] = [
    { id: 123, sample_no: 'A' },
    { id: 456, sample_no: 'B' },
    { id: 789, sample_no: 'C' },
  ]
  const filtered = filterTestRecords(records, '456')
  assert.equal(filtered.length, 1)
  assert.equal(filtered[0].id, 456)
})

test('TestFilterTestRecords_ResultMatch: 关键字命中 result', () => {
  const records: TestRecordLite[] = [
    { id: 1, sample_no: 'A', result: 'OK' },
    { id: 2, sample_no: 'B', result: 'NG' },
  ]
  const filtered = filterTestRecords(records, 'ng')
  assert.equal(filtered.length, 1)
  assert.equal(filtered[0].id, 2)
})

// ============================================================
// validateIcaScope + checkD3ThreeSegments（2 cases）
// ============================================================

test('TestValidateIcaScope_Valid: qty>0 + 必填字段齐全 → null', () => {
  const s: IcaScopeLite = {
    segment: 'stock',
    qty: 10,
    action: 'rework',
    effective_at: '2026-08-09T10:00:00Z',
  }
  assert.equal(validateIcaScope(s), null)
})

test("TestValidateIcaScope_QtyZero: qty<=0 → 'qty' 字段名", () => {
  const s: IcaScopeLite = {
    segment: 'stock',
    qty: 0,
    action: 'rework',
    effective_at: '2026-08-09T10:00:00Z',
  }
  assert.equal(validateIcaScope(s), 'qty')
})

test("TestValidateIcaScope_NegativeQty: qty=-5 → 'qty' 字段名", () => {
  const s: IcaScopeLite = {
    segment: 'wip',
    qty: -5,
    action: 'scrap',
    effective_at: '2026-08-09T10:00:00Z',
  }
  assert.equal(validateIcaScope(s), 'qty')
})

test('TestCheckD3ThreeSegments_AllPresent: 三段齐备 → 空数组', () => {
  const scopes: IcaScopeLite[] = [
    { segment: 'stock', qty: 1, action: 'rework', effective_at: '2026-08-09' },
    { segment: 'wip', qty: 2, action: 'scrap', effective_at: '2026-08-09' },
    { segment: 'shipped', qty: 3, action: 'return', effective_at: '2026-08-09' },
  ]
  assert.deepEqual(checkD3ThreeSegments(scopes), [])
})

test("TestCheckD3ThreeSegments_MissingOne: 缺 shipped 段 → ['shipped']", () => {
  const scopes: IcaScopeLite[] = [
    { segment: 'stock', qty: 1, action: 'rework', effective_at: '2026-08-09' },
    { segment: 'wip', qty: 2, action: 'scrap', effective_at: '2026-08-09' },
    { segment: 'post_pca', qty: 4, action: 'use_as_is', effective_at: '2026-08-09' },
  ]
  assert.deepEqual(checkD3ThreeSegments(scopes), ['shipped'])
})

test('TestCheckD3ThreeSegments_EmptyScopes: 0 行 → 三个 segment 全缺失', () => {
  assert.deepEqual(checkD3ThreeSegments([]), ['stock', 'wip', 'shipped'])
})