// Package schedule — handler 注册表：把字符串 handler key 映射到具体 JobHandler。
//
// 注册表由 NewHandlerRegistry 构造，dispatcher.NewDispatcher 调一次。新增内置任务：
//  1. 在 jobs 子包加 handler 文件（导出 NewXxx 构造器）
//  2. 在本文件 NewHandlerRegistry 里登记 "key": newXxx(deps...)
//
// dispatcher 持有 HandlerRegistry 不变，运行时只按 schedule_jobs.Handler 字符串查表。
// 这种「字符串 key + 注册表」模式让任务的 DB 行可以独立于 Go 类型系统增删改 ——
// 用户在 UI 上加一个任务只需填 handler='attachment_gc'，无需重启二进制。
package schedule

import (
	"gorm.io/gorm"

	"github.com/CPIC/promgr/internal/service/schedule/jobs"
	attachmentsvc "github.com/CPIC/promgr/internal/service/attachment"
)

// HandlerKey 是内置 handler 的字符串 key（与 seed.go 的 schedule_jobs.Handler 列对齐）。
//
// 集中定义避免在 dispatcher / seed / tests 多处复制粘贴字符串字面量。
const (
	HandlerKeyAttachmentGC          = "attachment_gc"
	HandlerKeyOverdueTaskReminder   = "overdue_task_reminder"
	HandlerKeyAutoReportCompletedBatch = "auto_report_completed_batch"
)

// HandlerRegistry 是 handler key → JobHandler 的不可变映射（构造后只读）。
//
// dispatcher.dispatch 通过 registry[job.Handler] 查表；找不到时记 skipped 日志（避免 DB
// 里有 handler='foo' 但代码里没注册 → dispatcher 一报错就 fail_count++ 的级联故障）。
type HandlerRegistry = map[string]jobs.JobHandler

// NewHandlerRegistry 装配 06-01a 锁定的 3 个内置 handler。
//
// 入参：
//   - db：调度库（也供 overdue_task_reminder / auto_report 内部查询用）
//   - attSvc：attachment.Service（attachment_gc 包装的 RunGC 方法所属实例）
//   - reportGen：ReportGenerator（auto_report 委托；可 nil，表示 06-02a 未落地）
//
// 出参：
//   - HandlerRegistry：3 条记录（key 见 HandlerKey* 常量）
//   - *jobs.AutoReportHandler：auto_report handler 的实例引用 —— 让 dispatcher 能调
//     SetReportGenerator 做 late binding（06-02a 落地时 main.go 注入 report.Service）
//
// 测试可直接调本函数拿到 (registry, autoReport)，不必走完整 NewDispatcher。
func NewHandlerRegistry(db *gorm.DB, attSvc *attachmentsvc.Service, reportGen jobs.ReportGenerator) (HandlerRegistry, *jobs.AutoReportHandler) {
	auto := jobs.NewAutoReportHandler(db, reportGen)
	registry := HandlerRegistry{
		HandlerKeyAttachmentGC:              jobs.NewAttachmentGC(attSvc),
		HandlerKeyOverdueTaskReminder:       jobs.NewOverdueTaskReminder(db),
		HandlerKeyAutoReportCompletedBatch:  auto.Handle,
	}
	return registry, auto
}

