// Package report — autoreport.go 是 06-01a jobs.ReportGenerator 接口的具体适配器。
//
// 设计（D-T-DI 依赖反转，06-01a 已落定）：
//   - 06-01a 的 internal/service/schedule/jobs/auto_report.go 定义 ReportGenerator 接口
//     （jobs 子包），不 import internal/service/report（避免循环依赖）
//   - 本文件在本包（report）实现一个 Adapter，把 *Service 包装成 jobs.ReportGenerator
//   - main.go 在 dispatcher 装配后调 dispatcher.SetReportGenerator(adapter) late-bind
//
// 适配器 vs 直接让 *Service 满足接口的选择：
//   - 直接让 *Service 实现 interface：可行（duck typing），但 main.go 调用方要写
//     cast `dispatcher.SetReportGenerator((*report.Service)(reportSvc))` 不直观
//   - 显式 Adapter：让 main.go 写 `report.NewReportServiceAdapter(reportSvc)` 自文档化
//   - Adapter 还可以做 cross-cutting（metrics / retry），未来扩展更顺手
package report

import (
	"context"

	"github.com/CPIC/promgr/internal/service/actor"
	"github.com/CPIC/promgr/internal/service/schedule/jobs"
)

// ReportServiceAdapter 把 *Service 适配为 jobs.ReportGenerator 接口。
//
// 字段 Svc *Service 是被代理的具体实现；构造后即可投给 dispatcher.SetReportGenerator。
type ReportServiceAdapter struct {
	Svc *Service
}

// NewReportServiceAdapter 构造 adapter。返回 jobs.ReportGenerator 接口类型而非具体
// struct 指针，让 main.go 直接传给 dispatcher.SetReportGenerator(jobs.ReportGenerator)。
func NewReportServiceAdapter(svc *Service) jobs.ReportGenerator {
	return &ReportServiceAdapter{Svc: svc}
}

// GenerateForBatch 委托给 Svc.GenerateForBatch。
//
// 这是 jobs.ReportGenerator 接口的唯一方法，签名与 Service.GenerateForBatch 完全对齐。
// 不引入额外逻辑（错误转换 / retry / metrics）—— MVP 阶段调度路径已经在 dispatcher.safeInvoke
// 层有 panic-safe + fail_count 处理，adapter 再做转换反而是 leaky abstraction。
//
// 06-02a RED 阶段：本方法已实装（委托到 Service.GenerateForBatch stub）。
// 当 Service.GenerateForBatch 是 stub 时，本方法返回 stub 的错误，让 GenerateForBatch
// 测试 RED。GREEN 阶段 Service.GenerateForBatch 实装后，本方法自动获得真实行为。
func (a *ReportServiceAdapter) GenerateForBatch(ctx context.Context, act actor.Actor, batchID uint, templateID uint) (uint, error) {
	return a.Svc.GenerateForBatch(ctx, act, batchID, templateID)
}
