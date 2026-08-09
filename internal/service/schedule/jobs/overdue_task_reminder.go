// Package jobs — overdue_task_reminder 内置任务：扫描停滞工单。
//
// 业务语义（Q：TestTask 没有 due_at 字段，怎么定义「停滞」）：
//   - TestTask 无 due_at 列（见 internal/model/board.go）—— 不能直接按截止日扫描
//   - 改用「updated_at 陈旧度」作代理：停留在非终态列 + updated_at < now - threshold 的工单视为停滞
//   - threshold 默认 7 天（StaleThreshold），与试制周期对齐（一个工单超过 7 天不动 = 异常）
//
// 输出：仅写日志（schedule_logs.message = "found N stale tasks (non-terminal, 7d idle)"）。
// Phase 6 MVP 不接入通知系统（无 SMTP / 站内信）；RESEARCH C-12 选了「只写日志」的简化路径。
//
// 实现：Joins board_columns 判 is_terminal=false（D-19 解耦语义与列名，改名不影响统计）。
package jobs

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"

	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service/actor"
)

// StaleThreshold 是「工单停滞」的默认阈值（7 天）。
//
// 选 7 天的依据：试制周期通常以「周」为单位，单工单超过一周无更新基本意味着卡住；
// 选太短（如 1 天）会产生大量误报噪声，选太长（如 30 天）则失去预警价值。
// 后续若需要按工单 priority 区分（urgent 1d / normal 7d / low 30d），可改为按 priority 配阈值。
const StaleThreshold = 7 * 24 * time.Hour

// NewOverdueTaskReminder 构造 overdue_task_reminder handler。
//
// 入参 db 是 gorm.DB（直接持有，不需要 board.Service —— 避免引入新的 service 依赖）。
// 扫描逻辑：JOIN board_columns ON column_id，筛 is_terminal=false AND updated_at < now - 7d。
func NewOverdueTaskReminder(db *gorm.DB) JobHandler {
	return func(ctx context.Context, _ actor.Actor, job model.ScheduleJob) Result {
		cutoff := time.Now().Add(-StaleThreshold)
		// IN-04: 不再硬编码 "board_columns" / "test_tasks" 字面量。改用 model 的 TableName()，
		// 若未来任一模型覆写 TableName() 或 GORM naming strategy 调整，本 JOIN 与 WHERE 子句
		// 会自动跟随，不会出现「JOIN 到不存在的表」的运行时 scan 失败。
		// 标识符（表名）通过 fmt.Sprintf 注入；值（is_terminal、cutoff）仍走 ? 绑定，避免 SQL 注入。
		boardColumns := model.BoardColumn{}.TableName()
		testTasks := model.TestTask{}.TableName()
		var count int64
		err := db.WithContext(ctx).
			Model(&model.TestTask{}).
			Joins(fmt.Sprintf("JOIN %s ON %s.id = %s.column_id",
				boardColumns, boardColumns, testTasks)).
			Where(fmt.Sprintf("%s.is_terminal = ? AND %s.updated_at < ?", boardColumns, testTasks), false, cutoff).
			Count(&count).Error
		if err != nil {
			return Failed(fmt.Sprintf("overdue_task_reminder scan failed: %v", err))
		}
		return Success(fmt.Sprintf("overdue_task_reminder: found %d stale tasks (non-terminal, >%s idle)",
			count, StaleThreshold))
	}
}
