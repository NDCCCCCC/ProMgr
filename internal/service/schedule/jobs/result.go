// Package jobs 承载调度引擎的内置任务处理器（Phase 6 06-01a）。
//
// 设计目的：把「具体业务」（附件清理 / 停滞扫描 / 自动出报告）与「调度框架」（dispatcher）
// 解耦。dispatcher 通过字符串键（schedule_jobs.Handler 列）查注册表，调对应 JobHandler。
//
// 注册表是 map[string]JobHandler，由 schedule.NewHandlerRegistry 构造；新增内置任务只要：
//  1. 在本包加一个 handler 文件，导出一个 func(ctx, actor, ScheduleJob) Result
//  2. 在 schedule/jobs.go 的 NewHandlerRegistry 里登记键 → handler
//
// Result 与 JobHandler 定义在本文件（独立于具体 handler，所有 handler 共享同一份类型）。
// 这是 06-01a plan 没有显式列出的辅助文件 —— Rule 3（blocking fix）：Result/JobHandler
// 类型需要一个 home，放 dispatcher.go 会与 schedule→jobs 反向依赖；放任意单一 handler 文件
// 会让该 handler 文件「类型驻点」语义不清。独立 result.go 是最干净的解。
package jobs

import (
	"context"

	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service/actor"
)

// Result 是 JobHandler 执行完后的统一返回值。
//
// dispatcher 会把 Result.Status / Result.Message 写入 schedule_logs 表（SCHED-03）：
//   - success → 计入 schedule_logs.result='success'
//   - failed  → schedule_logs.result='failed'，且 schedule_jobs.fail_count++
//   - skipped → schedule_logs.result='skipped'（如 manual-trigger 命中已运行任务）
type Result struct {
	Status  model.JobRunResult
	Message string
}

// JobHandler 是所有内置任务共享的处理器签名。
//
// 传入：
//   - ctx：携带取消信号（shutdown 时 ctx.Done() 触发，handler 应及时退出）
//   - a：调度系统 actor（dispatcher 构建，UserID=0, Username='system', Role=admin, Perms=AllPermCodes）
//   - job：schedule_jobs 行的快照（含 Payload / Code 等元信息）
//
// 返回 Result（不是 error）：handler 内部的 error 应转译成 Result.Status=failed + Message，
// 让 dispatcher 统一写日志、统一 fail_count++ —— 不让单个任务的 panic/error 中断其它任务。
type JobHandler func(ctx context.Context, a actor.Actor, job model.ScheduleJob) Result

// Success 是构造 success Result 的便捷工厂。
func Success(msg string) Result { return Result{Status: model.JobRunSuccess, Message: msg} }

// Failed 是构造 failed Result 的便捷工厂。
func Failed(msg string) Result { return Result{Status: model.JobRunFailed, Message: msg} }

// Skipped 是构造 skipped Result 的便捷工厂（manual-trigger race 的常见结果）。
func Skipped(msg string) Result { return Result{Status: model.JobRunSkipped, Message: msg} }
