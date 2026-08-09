// Package jobs — auto_report_completed_batch 内置任务：完工批次自动套模板出报告。
//
// 依赖反转（D-T-DI / 06-01a must_haves truths）：
//   - 本 handler 需要调「报告生成」业务，但 06-02a 才落 report.Service
//   - 解法：本包只定义 ReportGenerator 接口（消费方），06-02a 的 report.Service 实现它（提供方）
//   - dispatcher 通过 NewDispatcher(db, reportGen) 在构造期注入；若未注入（nil），
//     handler 返回 skipped 而非 failed —— 让调度主流程在 06-02a 落地前先跑起来
//
// 重要不变量：本文件 imports NOTHING from internal/service/report —— 否则形成
// schedule→report→schedule 的潜在依赖环（且 06-02a 未实现时编译就崩）。
// handler 只依赖 ReportGenerator 接口（本文件定义），具体实现由调用方注入。
package jobs

import (
	"context"
	"fmt"
	"log/slog"
	"sync"

	"gorm.io/gorm"

	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service/actor"
)

// ReportGenerator 是「生成报告」业务的抽象契约。
//
// 06-02a 的 report.Service 通过自己的 GenerateForBatch 方法满足本接口（duck typing）。
// 接口方法签名约定：
//   - ctx：取消信号（shutdown 时及时退出）
//   - a：调度系统 actor（admin 全权），report.Service 内部 RBAC 校验必过
//   - batchID：目标完工批次
//   - templateID：套用的报告模板（06-01a 默认用第一条 enabled 模板；06-02a 接管具体选择策略）
//
// 返回 (report_instance_id, error)：成功返实例 ID，失败返 sentinel error。
type ReportGenerator interface {
	GenerateForBatch(ctx context.Context, a actor.Actor, batchID uint, templateID uint) (uint, error)
}

// AutoReportHandler 是绑定到 ReportGenerator 的 JobHandler。
//
// 用 struct 而非闭包，因为 SetReportGenerator(g) 需要在 dispatcher 装配后替换 gen 字段
// （06-02a 的 report.Service 在 main.go 装配链中晚于 dispatcher 构造，需要 late binding）。
//
// 字段 gen 可被并发读（tick + manual trigger 同时进行），用 atomic.Pointer[ReportGenerator]
// 是更严格的做法；但 v1 MVP 单进程 + robfig/cron 串行 tick + 手动触发走 service 层加锁，
// 简单的 mutex 足够。此处用 RWMutex 保护 gen 字段（IN-06：早期实现用 buf=1 chan 手搓 mutex，
// 注释自承「avoid import sync」，但 sync 是标准库、transitively always available，且 chan
// 模式对新人不可读；改回标准 sync.RWMutex，对齐 Go idiom 与本注释原意）。
type AutoReportHandler struct {
	mu  sync.RWMutex // protects gen
	gen ReportGenerator
	db  *gorm.DB
}

// NewAutoReportHandler 构造 auto_report handler。gen 可为 nil（在 SetReportGenerator 注入前，
// handler 返回 skipped）。
func NewAutoReportHandler(db *gorm.DB, gen ReportGenerator) *AutoReportHandler {
	return &AutoReportHandler{db: db, gen: gen}
}

// SetReportGenerator 是 late-binding setter（dispatcher.SetReportGenerator 委托到此处）。
// 06-02a 落地后，main.go 在 dispatcher 构造后用此方法注入 report.Service。
func (h *AutoReportHandler) SetReportGenerator(g ReportGenerator) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.gen = g
}

// currentGen 是 gen 字段的 thread-safe 读。
func (h *AutoReportHandler) currentGen() ReportGenerator {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return h.gen
}

// Handle 实现 JobHandler 签名 —— 通过 NewAutoReportHandler 装配后，
// dispatcher.HandlerRegistry["auto_report_completed_batch"] = h.Handle。
func (h *AutoReportHandler) Handle(ctx context.Context, a actor.Actor, job model.ScheduleJob) Result {
	gen := h.currentGen()
	if gen == nil {
		// 06-02a 落地前的合理状态：handler 已注册但实现未注入。返 skipped 而非 failed ——
		// 不让调度引擎因前置依赖未就绪而 fail_count++ 触发告警。
		slog.Warn("auto_report: ReportGenerator not wired yet (06-02a pending); skipping",
			"job_code", job.Code)
		return Skipped("auto_report: ReportGenerator not wired (06-02a pending)")
	}

	// 找完工批次（status=completed）
	var batches []model.Batch
	if err := h.db.WithContext(ctx).
		Where("status = ?", model.BatchStatusCompleted).
		Find(&batches).Error; err != nil {
		return Failed(fmt.Sprintf("auto_report: list completed batches failed: %v", err))
	}
	if len(batches) == 0 {
		return Success("auto_report: no completed batches pending")
	}

	// templateID 默认 0：06-02a 的 report.GenerateForBatch 内部按 0 = "用默认模板" 解析。
	// 06-01a 不在调度层硬选模板 —— 选模板策略是 report 包的职责（D-T-DI）。
	// templateID 默认 0：06-02a 的 report.GenerateForBatch 内部按 0 = "用默认模板" 解析。
	// 06-01a 不在调度层硬选模板 —— 选模板策略是 report 包的职责（D-T-DI）。
	const defaultTemplateID uint = 0
	succeeded := 0
	var lastErr error
	for i := range batches {
		// WR-04: 幂等守卫。本任务每日 09:00 触发，若不加存在性检查，同一个完工批次
		// 会被每天重复生成一份 ReportInstance（30 天后单批次累积 30 份重复报告，
		// 表无限增长）。完工 → 出报告是一次性动作，已有 ReportInstance 的批次跳过。
		var existing int64
		if err := h.db.WithContext(ctx).Model(&model.ReportInstance{}).
			Where("batch_id = ?", batches[i].ID).Count(&existing).Error; err != nil {
			lastErr = err
			slog.Warn("auto_report: idempotency check failed",
				"batch_id", batches[i].ID, "code", batches[i].Code, "err", err)
			continue
		}
		if existing > 0 {
			// 该批次已生成过报告，跳过（不计数 succeeded，也不算失败）
			continue
		}
		_, err := gen.GenerateForBatch(ctx, a, batches[i].ID, defaultTemplateID)
		if err != nil {
			lastErr = err
			slog.Warn("auto_report: generate for batch failed",
				"batch_id", batches[i].ID, "code", batches[i].Code, "err", err)
			continue
		}
		succeeded++
	}
	if succeeded == 0 && lastErr != nil {
		return Failed(fmt.Sprintf("auto_report: all %d batches failed; last error: %v", len(batches), lastErr))
	}
	return Success(fmt.Sprintf("auto_report: generated %d/%d reports", succeeded, len(batches)))
}
