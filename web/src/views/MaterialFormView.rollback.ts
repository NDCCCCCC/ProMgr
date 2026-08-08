// MaterialFormView 提交链的回滚决策纯函数（WR-02 修复点）。
//
// 场景：create 模式下 POST /materials 成功 → 调 confirmBatch 失败 →
// 试图 DELETE /materials/:id 撤销主单。问题：原代码用
// `deleteMaterial(id).catch(() => {})` 吞掉错误，告诉用户「已撤销物料创建」
// 即便 delete 本身失败（FK / 约束），让 UI 文案说谎。
//
// 本模块提供 classifyRollback，根据「create 模式」、「confirm 失败」、「delete 失败」
// 三个输入返回 { outcome, message } 决策，UI 据此弹 toast + 决定是否 router.push。
// 纯函数（不引 axios / vue / element-plus），可用 node:test 跑。

export type RollbackOutcome =
  | 'rolled-back'   // confirm 失败 + delete 成功 → 安全，文案说撤销成功
  | 'rollback-failed' // confirm 失败 + delete 也失败 → UI 必须说清主单仍存在
  | 'no-rollback'   // edit 模式（不应回滚）或 confirm 路径未触发
  | 'no-error'      // confirm 成功 → 走正常成功路径

export interface RollbackDecision {
  outcome: RollbackOutcome
  message: string
  /** true = UI 应 router.push 到详情页（仅 rolled-back / no-error 走） */
  shouldNavigate: boolean
  /** true = UI 应 ElMessage.error（不是 warning） */
  isError: boolean
  /** 主单 ID（rollback-failed 时 UI 应展示给用户便于人工清理） */
  materialId: number
}

export interface RollbackInput {
  isCreate: boolean
  materialId: number
  confirmError: unknown  // 来自 attachmentStore.confirmBatch
  deleteError: unknown   // 来自 deleteMaterial（create 模式回滚时）
}

/**
 * classifyRollback —— 决策函数（WR-02 核心）。
 *
 * 规则：
 *   - confirm 路径未触发（confirmError 为 null/undefined）→ no-error，正常路径
 *   - edit 模式 → no-rollback，仅 warning「部分附件确认失败」（与既有行为一致）
 *   - create 模式 + confirm 失败 + delete 成功 → rolled-back，文案说撤销成功，可跳转
 *   - create 模式 + confirm 失败 + delete 失败 → rollback-failed，必须告知用户主单
 *     仍存在，禁止 router.push（跳走了用户找不到清理入口）
 */
export function classifyRollback(input: RollbackInput): RollbackDecision {
  const { isCreate, materialId, confirmError, deleteError } = input
  const hasConfirmError = confirmError != null

  if (!hasConfirmError) {
    return {
      outcome: 'no-error',
      message: isCreate ? '已创建物料' : '已更新物料',
      shouldNavigate: true,
      isError: false,
      materialId,
    }
  }

  if (!isCreate) {
    // edit 模式：保留主单，仅 warning
    return {
      outcome: 'no-rollback',
      message: '物料已保存，但部分附件确认失败，请稍后在物料详情重试',
      shouldNavigate: true,
      isError: false,
      materialId,
    }
  }

  if (deleteError == null) {
    // create 模式 + confirm 失败 + delete 成功 → 回滚成功
    return {
      outcome: 'rolled-back',
      message: '附件关联失败，已撤销物料创建',
      shouldNavigate: true,
      isError: true,
      materialId,
    }
  }

  // create 模式 + confirm 失败 + delete 也失败 → 重大问题
  const errMsg = extractErrorMessage(deleteError)
  return {
    outcome: 'rollback-failed',
    message:
      `附件关联失败且撤销主单也失败：${errMsg}。` +
      `物料 ID ${materialId} 仍存在，请联系管理员手动删除。`,
    shouldNavigate: false, // 关键：禁止 router.push，留在页面便于用户重试 / 联系管理员
    isError: true,
    materialId,
  }
}

function extractErrorMessage(err: unknown): string {
  if (err == null) return '未知错误'
  if (err instanceof Error) return err.message || err.name || '未知错误'
  if (typeof err === 'string') return err
  if (typeof err === 'object' && 'message' in err) {
    const m = (err as { message?: unknown }).message
    if (typeof m === 'string' && m.length > 0) return m
  }
  return '未知错误'
}
