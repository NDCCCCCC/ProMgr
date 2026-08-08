// MaterialFormView.rollback 决策函数单测（WR-02 回归测试）。
//
// 用 node:test 跑（Node 20+ 内置，无需新增依赖），命令：
//   cd web && npx tsx src/views/MaterialFormView.rollback.test.ts
// 或经 vitest / node --test 直接执行。
//
// 覆盖矩阵：
//   1) confirm 成功（无论 create/edit）→ no-error，success 文案，navigate
//   2) create + confirm 失败 + delete 成功 → rolled-back，error 文案，navigate
//   3) create + confirm 失败 + delete 失败 → rollback-failed，error 文案，禁止 navigate
//   4) edit + confirm 失败 → no-rollback，warning 文案，navigate
//
// 关键回归断言：「delete 失败时 must NOT navigate」—— 这是 WR-02 修复的核心，
// 防止用户被带到不存在的详情页 / 或主单被误以为已清理。

import test from 'node:test'
import assert from 'node:assert/strict'
import { classifyRollback, type RollbackInput } from './MaterialFormView.rollback.ts'

function makeInput(overrides: Partial<RollbackInput> = {}): RollbackInput {
  return {
    isCreate: true,
    materialId: 42,
    confirmError: null,
    deleteError: null,
    ...overrides,
  }
}

test('no error → no-error outcome + success message + navigate', () => {
  const d = classifyRollback(makeInput({ isCreate: true, confirmError: null }))
  assert.equal(d.outcome, 'no-error')
  assert.equal(d.message, '已创建物料')
  assert.equal(d.shouldNavigate, true)
  assert.equal(d.isError, false)
})

test('no error in edit mode → message is "已更新物料"', () => {
  const d = classifyRollback(makeInput({ isCreate: false, confirmError: null }))
  assert.equal(d.outcome, 'no-error')
  assert.equal(d.message, '已更新物料')
  assert.equal(d.shouldNavigate, true)
})

test('create + confirm fail + delete success → rolled-back + navigate', () => {
  const d = classifyRollback(makeInput({
    isCreate: true,
    confirmError: new Error('confirm 5xx'),
    deleteError: null,
  }))
  assert.equal(d.outcome, 'rolled-back')
  assert.equal(d.message, '附件关联失败，已撤销物料创建')
  assert.equal(d.shouldNavigate, true, 'rolled-back 仍可跳详情（主单已删）')
  assert.equal(d.isError, true)
})

test('WR-02 critical: create + confirm fail + delete fail → rollback-failed + NO navigate', () => {
  // 关键回归：必须禁止 router.push。修复前的 .catch(() => {}) 会落入「success toast +
  // router.push(/materials/42)」，让用户以为主单已删但其实仍在 DB（FK 约束）。
  const d = classifyRollback(makeInput({
    isCreate: true,
    confirmError: new Error('confirm 5xx'),
    deleteError: new Error('FOREIGN KEY constraint failed'),
  }))
  assert.equal(d.outcome, 'rollback-failed')
  assert.equal(d.shouldNavigate, false, 'WR-02 修复核心：delete 失败时禁止 navigate')
  assert.equal(d.isError, true, 'rollback-failed 必须是 error 级别（不是 warning）')
  assert.match(d.message, /FOREIGN KEY constraint failed/, 'message 应含 delete 错误细节')
  assert.match(d.message, /物料 ID 42/, 'message 应含 materialId 便于人工清理')
  assert.match(d.message, /请联系管理员/, 'message 应指引用户联系管理员')
})

test('edit + confirm fail → no-rollback + warning + still navigate (preserve prior behavior)', () => {
  const d = classifyRollback(makeInput({
    isCreate: false,
    confirmError: new Error('confirm 5xx'),
  }))
  assert.equal(d.outcome, 'no-rollback')
  assert.equal(d.message, '物料已保存，但部分附件确认失败，请稍后在物料详情重试')
  assert.equal(d.shouldNavigate, true, 'edit 模式主单保留，跳详情合理')
  assert.equal(d.isError, false, 'edit 模式仅 warning 不是 error')
})

test('rollback-failed with non-Error deleteError → extractErrorMessage falls back', () => {
  // http.ts 在 HTTP 200 + 非 0 code 时会 throw `new Error(env.message)`，
  // 但我们也要防御性地处理原始 axios error / string 错误形态。
  const dStr = classifyRollback(makeInput({
    isCreate: true,
    confirmError: 'confirm failed',
    deleteError: 'plain string error',
  }))
  assert.equal(dStr.outcome, 'rollback-failed')
  assert.match(dStr.message, /plain string error/)

  const dObj = classifyRollback(makeInput({
    isCreate: true,
    confirmError: 'confirm failed',
    deleteError: { message: 'object with message' },
  }))
  assert.equal(dObj.outcome, 'rollback-failed')
  assert.match(dObj.message, /object with message/)

  const dEmpty = classifyRollback(makeInput({
    isCreate: true,
    confirmError: 'confirm failed',
    deleteError: {},
  }))
  assert.equal(dEmpty.outcome, 'rollback-failed')
  assert.match(dEmpty.message, /未知错误/, '无 message 字段时回退到「未知错误」')

  const dNull = classifyRollback(makeInput({
    isCreate: true,
    confirmError: 'confirm failed',
    deleteError: null,
  }))
  assert.equal(dNull.outcome, 'rolled-back', 'deleteError === null 应视为 delete 成功')
})

test('rollback-failed carries materialId through to message', () => {
  const d = classifyRollback(makeInput({
    isCreate: true,
    materialId: 12345,
    confirmError: new Error('c'),
    deleteError: new Error('d'),
  }))
  assert.equal(d.materialId, 12345)
  assert.match(d.message, /物料 ID 12345/)
})
