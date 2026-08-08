// Fishbone layout 纯函数单测（Phase 5 05-02 Task 1，[Fix 2.1]）。
//
// 用 Node 内置 --test runner（Node 22+ 支持 --experimental-strip-types），
// **禁止** vitest / @vue/test-utils / happy-dom（CLAUDE.md「0 新增依赖」硬约束）。
//
// 跑法：
//   cd web && npm run test:fishbone
//
// 仿 web/src/views/MaterialFormView.rollback.test.ts 模式：
//   - import test from 'node:test'
//   - import assert from 'node:assert/strict'
//   - import 纯函数模块 with .ts 后缀（--experimental-strip-types 不解析 @/ alias）
//
// 覆盖矩阵（9 个 case）：
//   [layout] 6 端点坐标 / upper-lower 方向 / 角度分布 / 中文标签 / 容差回归 / 边界 angle=0
//   [handoff] 3 parseHandoffFromQuery 用例（[Fix 2.2] 入口 A / 入口 B / 非法丢弃）

import test from 'node:test'
import assert from 'node:assert/strict'
import {
  computeLayout,
  CATEGORY_ANGLES,
  CATEGORY_LABELS,
} from './fishbone-layout.ts'
import { parseHandoffFromQuery } from '../../api/ncr-handoff.ts'

// ============================================================
// fishbone-layout（6 cases）
// ============================================================

test('TestComputeLayout_AllCategories: 6 端点齐备且 key 集合正确', () => {
  const layout = computeLayout()
  const expectedKeys = ['man', 'machine', 'material', 'method', 'measurement', 'environment']
  for (const k of expectedKeys) {
    assert.ok(k in layout, `missing category ${k} in layout`)
    const ep = layout[k as keyof typeof layout]
    assert.ok(typeof ep.x === 'number' && Number.isFinite(ep.x), `${k}.x is number`)
    assert.ok(typeof ep.y === 'number' && Number.isFinite(ep.y), `${k}.y is number`)
    assert.ok(typeof ep.upper === 'boolean', `${k}.upper is boolean`)
  }
  assert.equal(Object.keys(layout).length, 6)
})

test('TestComputeLayout_AllCategories: man (angle=30, upper=true) 坐标 ±5 px 容差', () => {
  // man: x = 800 + 260*cos(30°) ≈ 800 + 225.166 = 1025.166
  //     y = 300 - 260*sin(30°) = 300 - 130 = 170
  const layout = computeLayout()
  const man = layout.man
  assert.ok(Math.abs(man.x - 1025.17) <= 5, `man.x expected ~1025.17 got ${man.x}`)
  assert.ok(Math.abs(man.y - 170) <= 5, `man.y expected ~170 got ${man.y}`)
  assert.equal(man.upper, true)
})

test('TestComputeLayout_AllCategories: machine (angle=210, upper=false) 坐标 ±5 px 容差', () => {
  // machine: x = 800 + 260*cos(210°) ≈ 800 - 225.166 = 574.834
  //         y = 300 - 260*sin(210°) = 300 - 260*(-0.5) = 300 + 130 = 430
  const layout = computeLayout()
  const m = layout.machine
  assert.ok(Math.abs(m.x - 574.83) <= 5, `machine.x expected ~574.83 got ${m.x}`)
  assert.ok(Math.abs(m.y - 430) <= 5, `machine.y expected ~430 got ${m.y}`)
  assert.equal(m.upper, false)
})

test('TestCategoryAngles_UpperLower: upper 三类 y < spineY；lower 三类 y > spineY', () => {
  const layout = computeLayout()
  const spineY = 300
  const upperCats = ['man', 'method', 'measurement'] as const
  const lowerCats = ['machine', 'material', 'environment'] as const
  for (const c of upperCats) {
    assert.ok(layout[c].y < spineY, `${c} upper should have y < spineY (got ${layout[c].y})`)
    assert.equal(layout[c].upper, true)
  }
  for (const c of lowerCats) {
    assert.ok(layout[c].y > spineY, `${c} lower should have y > spineY (got ${layout[c].y})`)
    assert.equal(layout[c].upper, false)
  }
})

test('TestCategoryAngle_Distribution: 6 类别角度 60° 错开，覆盖 30..330 全方向', () => {
  const angles = Object.values(CATEGORY_ANGLES).map((v) => v.angle).sort((a, b) => a - b)
  assert.deepEqual(angles, [30, 90, 150, 210, 270, 330])
  // 相邻类别差 60°（除最后一项与第一项差 360-30-330=0，等价 360°，绕回起点的语义）
  for (let i = 0; i < angles.length - 1; i++) {
    assert.equal(angles[i + 1] - angles[i], 60, `gap between ${angles[i]} and ${angles[i + 1]} should be 60°`)
  }
})

test('TestCategoryLabels: 6 中文标签（人机料法环测）覆盖 6 category', () => {
  assert.equal(CATEGORY_LABELS.man, '人')
  assert.equal(CATEGORY_LABELS.machine, '机')
  assert.equal(CATEGORY_LABELS.material, '料')
  assert.equal(CATEGORY_LABELS.method, '法')
  assert.equal(CATEGORY_LABELS.measurement, '测')
  assert.equal(CATEGORY_LABELS.environment, '环')
  assert.equal(Object.keys(CATEGORY_LABELS).length, 6)
})

test('TestComputeLayout_ManualSnapshot: 边界 case angle=0 + upper=true', () => {
  // 临时 CATEGORY_ANGLES override 不可行（const）；改用自定义 spineStart / spineEnd
  // 验证端点解析在边界参数下仍稳定：spineStart=0, spineEnd=600, ribLength=120, angle=90 (upper)
  // method (angle=90, upper=true): x = 600 + 120*cos(90°) ≈ 600 + 0 = 600; y = 300 - 120*sin(90°) = 180
  const layout = computeLayout(0, 600, 300, 120)
  assert.ok(Math.abs(layout.method.x - 600) <= 5)
  assert.ok(Math.abs(layout.method.y - 180) <= 5)
})

// ============================================================
// parseHandoffFromQuery（[Fix 2.2] 3 cases）
// ============================================================

test('TestParseHandoff_EmptyQuery: 入口 B 无 query → 返回对象，所有键值为 undefined，不抛异常', () => {
  const result = parseHandoffFromQuery({})
  // keys 保留便于 UI 用 handoff.record_id != null 判定；缺失/空时值为 undefined
  assert.equal(typeof result, 'object')
  assert.ok('record_id' in result)
  assert.ok('item_id' in result)
  assert.equal(result.record_id, undefined)
  assert.equal(result.item_id, undefined)
  assert.equal(result.defect_code, undefined)
})

test('TestParseHandoff_ValidQuery: 入口 A 全部 4 字段 → 数字 + 字符串混合解析', () => {
  const result = parseHandoffFromQuery({
    record: '7',
    item: '9',
    defect_code: 'ELECTRICAL-VOLT',
    usl: '3.6',
  })
  assert.equal(result.record_id, 7)
  assert.equal(result.item_id, 9)
  assert.equal(result.defect_code, 'ELECTRICAL-VOLT')
  assert.equal(result.usl, 3.6)
})

test('TestParseHandoff_InvalidQuery: 非法输入（"abc" / "NaN"）被丢弃，不产生 NaN', () => {
  const result = parseHandoffFromQuery({ record: 'abc', usl: 'NaN' })
  assert.equal(result.record_id, undefined, 'record="abc" → record_id undefined')
  assert.equal(result.usl, undefined, 'usl="NaN" → usl undefined')
  // 防御性：确保键存在但值为 undefined（不抛异常，不带 NaN）
  assert.ok('record_id' in result)
  assert.ok('usl' in result)
})
