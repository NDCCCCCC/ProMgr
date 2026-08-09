// Package schedule — 调度引擎核心：robfig/cron @every 1m 唤醒 + 扫 schedule_jobs 表 +
// 有界 worker 池执行 + atomic next_run_at claim 防双触发 + 写 schedule_logs。
//
// 调度架构（与 internal/model/schedule.go 注释锁定一致）：
//   - robfig/cron 只做 @every 1m 的触发器，任务真相存 schedule_jobs 表
//   - dispatcher.tick 扫 status=enabled AND next_run_at<=now 的行
//   - dispatcher.dispatch 先 atomic UPDATE 推进 next_run_at（claim），再调 handler
//   - handler 同步执行（bounded sem cap=4），返回 Result，写 schedule_logs
//
// 安全缓解（threat model T-06-01a/b/c/d）：
//   - T-06-01a：ctx.Done() + bounded sem(4) + defer wg.Wait() —— shutdown 不漏 goroutine
//   - T-06-01b：atomic UPDATE WHERE next_run_at<=now → RowsAffected==0 表示被其它路径 claim，跳过
//   - T-06-01c：cron.ParseStandard 拒绝亚分钟粒度；UI 改 cron 走 ValidateCronSpec 守门
//   - T-06-01d：buildSystemActor 构造 UserID=0/Username=system/Role=admin + 全 Perms 集合
package schedule

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/robfig/cron/v3"
	"gorm.io/gorm"

	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service/actor"
	"github.com/CPIC/promgr/internal/service/schedule/jobs"
	attachmentsvc "github.com/CPIC/promgr/internal/service/attachment"
)

// MaxConcurrentJobs 是 dispatcher 同时执行的任务上限（T-06-01a mitigation）。
//
// 4 是经验值：单进程 + SQLite WAL 单 writer 的场景下，再多并发会撞 SQLite 串行写锁；
// 4 足以覆盖「3 个内置任务 + 几个用户自定义」的 MVP 规模，再多收益递减。
const MaxConcurrentJobs = 4

// ScanInterval 是 dispatcher.tick 的触发频率。
//
// 用 @every 1m 而非 1s：避免无任务时空转；任务 cron 最细到分钟，1m 扫描天然对齐。
const ScanInterval = "@every 1m"

// Dispatcher 是调度引擎的核心服务。
//
// 字段：
//   - DB：gorm.DB，读 schedule_jobs / 写 schedule_logs
//   - Cron：robfig/cron 实例，只跑一个 @every 1m 的 tick 触发器
//   - Handlers：HandlerRegistry（key=handler 字符串，val=JobHandler）
//   - autoReport：*jobs.AutoReportHandler，暴露出来是为了 SetReportGenerator 的 late binding
//   - cancel：context.CancelFunc，shutdown 时取消所有 in-flight handler
//   - wg：WaitGroup，跟踪 in-flight handler；Stop 时等到全部完成
type Dispatcher struct {
	DB         *gorm.DB
	Cron       *cron.Cron
	Handlers   HandlerRegistry
	autoReport *jobs.AutoReportHandler
	cancel     context.CancelFunc
	wg         sync.WaitGroup
}

// NewDispatcher 构造 Dispatcher。
//
// 入参：
//   - db：调度库
//   - reportGen：ReportGenerator（可为 nil —— 06-02a 落地前 dispatch 自动跳过 auto_report）
//
// 内部装配：
//   - attachment service：用 db 构造一个 GC-only 实例（RunGC 只用 db，UploadDir/TempTTL
//     仅 Upload 路径用，GC 路径不读）—— 避免 main.go 必须把 attachmentSvc 传给 dispatcher
//   - handler registry：调 NewHandlerRegistry(db, attSvc, reportGen)
//
// 用构造器而非裸 var 是为了让测试可以注入 mock ReportGenerator。
func NewDispatcher(db *gorm.DB, reportGen jobs.ReportGenerator) *Dispatcher {
	// attachment.NewService 的 UploadDir/TempTTL 仅 Upload 路径读；GC 路径只读 DB 字段
	// state/temp_until/stored_path。这里 GC-only 用空串/零值是安全的（D-26: 隔离的依赖构造）。
	attSvc := attachmentsvc.NewService(db, "", time.Hour)
	registry, autoReport := NewHandlerRegistry(db, attSvc, reportGen)
	return &Dispatcher{
		DB:         db,
		Cron:       cron.New(),
		Handlers:   registry,
		autoReport: autoReport,
	}
}

// SetReportGenerator 在 dispatcher 构造后注入 ReportGenerator（late binding）。
//
// 用例：06-02a 实装后，main.go 先 NewDispatcher(db, nil)，待 report.Service 装配完成后再
// dispatcher.SetReportGenerator(reportSvc) —— 让调度引擎与报告服务可以并行开发。
func (d *Dispatcher) SetReportGenerator(g jobs.ReportGenerator) {
	if d.autoReport == nil {
		slog.Warn("dispatcher: SetReportGenerator called but autoReport handler is nil (unexpected)")
		return
	}
	d.autoReport.SetReportGenerator(g)
}

// Start 启动 robfig/cron 触发器，注册 @every 1m tick。
//
// 返回 error 仅在 cron.AddFunc 失败（理论不会失败 —— @every 1m 是合法 spec）。
// 实际 tick 错误通过 slog.Error 记录，不向上传播（不让单次扫描失败拖垮服务启动）。
//
// ctx 的 cancel 函数会被 Dispatcher 持有，Stop() 时调用以取消所有 in-flight handler
// （T-06-01a mitigation）。
func (d *Dispatcher) Start(ctx context.Context) error {
	runCtx, cancel := context.WithCancel(ctx)
	d.cancel = cancel

	_, err := d.Cron.AddFunc(ScanInterval, func() {
		// cron 库的 job func 不接受 context，我们用 Start 时创建的 runCtx
		// 让所有 in-flight handler 共享取消信号。
		d.tick(runCtx)
	})
	if err != nil {
		return fmt.Errorf("schedule dispatcher: add tick func: %w", err)
	}
	d.Cron.Start()
	slog.Info("schedule dispatcher started", "scan_interval", ScanInterval, "handlers", len(d.Handlers))
	return nil
}

// Stop 优雅停机：取消 ctx → 等 in-flight handler → 停 cron。
//
// 必须先 cancel（让 handler 收到 ctx.Done()）→ 再 wg.Wait()（等 handler 退出）→ 最后 cron.Stop()。
// 顺序反了会让 cron 再触发一次 tick，但 ctx 已取消，新 tick 里的 handler 立即返回。
func (d *Dispatcher) Stop() {
	if d.cancel != nil {
		d.cancel()
	}
	d.wg.Wait()
	if d.Cron != nil {
		stopCtx := d.Cron.Stop()
		<-stopCtx.Done()
	}
}

// tick 是 @every 1m 触发器调用的扫描函数。
//
// 流程：
//  1. 查 status=enabled AND next_run_at<=now 的 schedule_jobs 行
//  2. 用 bounded sem (cap=MaxConcurrentJobs) 限制并发
//  3. 每个 due job 起 goroutine 跑 dispatch —— wg.Add/Wait 保证 Stop 时不漏 goroutine（T-06-01a）
//
// 扫描失败仅 log，不传播（不让一次 DB 抖动拖垮整个调度循环）。
func (d *Dispatcher) tick(ctx context.Context) {
	var due []model.ScheduleJob
	if err := d.DB.WithContext(ctx).
		Where("status = ? AND next_run_at <= ?", model.JobStatusEnabled, time.Now()).
		Find(&due).Error; err != nil {
		slog.Error("schedule dispatcher: scan due jobs failed", "err", err)
		return
	}
	if len(due) == 0 {
		return
	}
	sys := BuildSystemActor()
	sem := make(chan struct{}, MaxConcurrentJobs)
	for i := range due {
		// 提前响应取消：tick 启动后到 sem 释放之间，shutdown 信号来了应中断剩余任务派发。
		select {
		case <-ctx.Done():
			return
		case sem <- struct{}{}:
		}
		d.wg.Add(1)
		job := due[i]
		go func() {
			defer d.wg.Done()
			defer func() { <-sem }()
			d.dispatch(ctx, sys, job)
		}()
	}
	d.wg.Wait()
}

// dispatch 是单任务执行链：atomic claim → invoke handler → write log。
//
// atomic claim（T-06-01b mitigation）：
//
//	UPDATE schedule_jobs SET next_run_at=?, last_run_at=?
//	WHERE id=? AND status='enabled' AND next_run_at<=?
//
// next_run_at 字段同时推进到「下次该跑的时间」（computeNextRun）。
// RowsAffected==0 表示此任务刚被其它路径（manual-trigger 或上一轮 tick）claim，本次跳过。
//
// handler 返回 Result → 写 schedule_logs（成功/失败都写）→ 失败时 fail_count++。
// handler panic 通过 defer recover 兜底，转译成 Result.Status=failed。
func (d *Dispatcher) dispatch(ctx context.Context, a actor.Actor, job model.ScheduleJob) {
	// claim：推进 next_run_at，同时把 last_run_at 写成现在。WHERE 子句二次校验防双触发。
	nextRun, err := computeNextRun(job.CronSpec, time.Now())
	if err != nil {
		// cron_spec 损坏（不应发生 —— 入库时 ValidateCronSpec 应拦下）；记日志、跳过、不写 fail
		slog.Error("schedule dispatcher: parse cron_spec failed",
			"job_id", job.ID, "code", job.Code, "cron", job.CronSpec, "err", err)
		d.writeLog(job.ID, model.JobRunFailed, fmt.Sprintf("invalid cron_spec: %v", err), 0)
		return
	}
	now := time.Now()
	res := d.DB.WithContext(ctx).
		Model(&model.ScheduleJob{}).
		Where("id = ? AND status = ? AND next_run_at <= ?", job.ID, model.JobStatusEnabled, now).
		Updates(map[string]any{
			"next_run_at": nextRun,
			"last_run_at": now,
		})
	if err := res.Error; err != nil {
		slog.Error("schedule dispatcher: claim job failed",
			"job_id", job.ID, "code", job.Code, "err", err)
		return
	}
	if res.RowsAffected == 0 {
		// 已被其它路径 claim（manual-trigger 或并行 tick）—— 不算失败，记 skipped 日志
		slog.Info("schedule dispatcher: job already claimed, skip",
			"job_id", job.ID, "code", job.Code)
		return
	}

	handler, ok := d.Handlers[job.Handler]
	if !ok {
		msg := fmt.Sprintf("handler %q not registered", job.Handler)
		d.writeLog(job.ID, model.JobRunFailed, msg, 0)
		d.bumpFailCount(ctx, job.ID)
		return
	}

	start := time.Now()
	result := safeInvoke(ctx, handler, a, job)
	duration := time.Since(start)

	d.writeLog(job.ID, result.Status, result.Message, duration.Milliseconds())
	if result.Status == model.JobRunFailed {
		d.bumpFailCount(ctx, job.ID)
	} else {
		// 成功后清零 fail_count（让下次失败重新计数）
		if err := d.DB.WithContext(ctx).
			Model(&model.ScheduleJob{}).
			Where("id = ?", job.ID).
			Update("fail_count", 0).Error; err != nil {
			slog.Warn("schedule dispatcher: reset fail_count failed", "job_id", job.ID, "err", err)
		}
	}
}

// safeInvoke 调 handler 并 recover panic，永远返回 Result（不向上传播 panic）。
//
// 调度循环最怕一个 handler panic 把整个进程拖崩；defer recover 把 panic 转译成 failed Result，
// 让调度主流程继续跑下去。这是「fault isolation」模式 —— 每个任务独立故障域。
func safeInvoke(ctx context.Context, handler jobs.JobHandler, a actor.Actor, job model.ScheduleJob) (r jobs.Result) {
	defer func() {
		if rec := recover(); rec != nil {
			r = jobs.Result{
				Status:  model.JobRunFailed,
				Message: fmt.Sprintf("handler panic: %v", rec),
			}
			slog.Error("schedule dispatcher: handler panic recovered",
				"job_id", job.ID, "code", job.Code, "panic", rec)
		}
	}()
	return handler(ctx, a, job)
}

// writeLog 写一条 schedule_logs 行。失败仅 log，不向上传播（不让日志写失败阻塞调度）。
func (d *Dispatcher) writeLog(jobID uint, status model.JobRunResult, msg string, durationMs int64) {
	now := time.Now()
	log := model.ScheduleLog{
		JobID:      jobID,
		Result:     status,
		Message:    msg,
		StartedAt:  now.Add(-time.Duration(durationMs) * time.Millisecond),
		FinishedAt: &now,
		DurationMs: durationMs,
	}
	if err := d.DB.Create(&log).Error; err != nil {
		slog.Error("schedule dispatcher: write log failed", "job_id", jobID, "err", err)
	}
}

// bumpFailCount 把 schedule_jobs.fail_count++。
func (d *Dispatcher) bumpFailCount(ctx context.Context, jobID uint) {
	if err := d.DB.WithContext(ctx).
		Model(&model.ScheduleJob{}).
		Where("id = ?", jobID).
		UpdateColumn("fail_count", gorm.Expr("fail_count + 1")).Error; err != nil {
		slog.Warn("schedule dispatcher: bump fail_count failed", "job_id", jobID, "err", err)
	}
}

// computeNextRun 用 cron.ParseStandard 解析 spec，返回 from 之后下一次执行时间。
//
// 用 ParseStandard 而非自定义 Parser：默认 5-field cron（minute hour dom month dow），
// 支持 @every/@daily 等 descriptor；不支持秒级 —— 与威胁模型 T-06-01c「拒绝亚分钟粒度」对齐。
func computeNextRun(spec string, from time.Time) (time.Time, error) {
	sched, err := cron.ParseStandard(spec)
	if err != nil {
		return time.Time{}, fmt.Errorf("parse cron %q: %w", spec, err)
	}
	return sched.Next(from), nil
}

// ValidateCronSpec 是 service 层（instance.go）和 handler 层（06-01b）共用的 cron 守门函数。
//
// 守门规则：
//  1. cron.ParseStandard 能解析 → OK
//  2. 解析出的下次执行时间必须在未来（避免 cron 写 "0 9 1 1 *" 之类永不触发的死任务过检）
//  3. 拒绝 @every <60s（T-06-01c）—— 走 spec 字符串前缀检查（ParseStandard 接受 @every 30s）
//
// 返回 nil 表示合法；返回 ErrScheduleCronSpecInvalid 表示非法。
func ValidateCronSpec(spec string) error {
	if spec == "" {
		return ErrScheduleCronSpecInvalid
	}
	// T-06-01c：拒绝 @every <60s —— 字符串前缀检查
	// robfig/cron 接受 "@every 30s"，但调度引擎按设计只跑分钟级（架构不变量 #6 锁定）。
	if len(spec) >= len("@every ") && spec[:len("@every ")] == "@every " {
		dur, dErr := time.ParseDuration(spec[len("@every "):])
		if dErr != nil || dur < time.Minute {
			return ErrScheduleCronSpecInvalid
		}
	}
	sched, err := cron.ParseStandard(spec)
	if err != nil {
		return ErrScheduleCronSpecInvalid
	}
	next := sched.Next(time.Now())
	if next.IsZero() {
		// 调度库算不出下次执行时间（罕见，可能是某些 descriptor 边界 case）
		return ErrScheduleCronSpecInvalid
	}
	return nil
}

// BuildSystemActor 构造调度系统 actor（T-06-01d mitigation）。
//
// 用 actor.FromPerms 把 AllPermCodes 列表转成 set —— 让 system actor 拥有所有权限，
// 满足 attachment.RunGC（需 PermAttachmentGC）、auto_report.GenerateForBatch（需 PermReportGenerate）等
// 内置任务的 RBAC 校验。
//
// UserID=0 是约定（没有真实用户）；Username="system" 便于日志识别；Role=RoleAdmin 让 IsAdmin()=true
// （某些 service 层用 IsAdmin() 而非 HasPerm 判特权）。
//
// 不变量：本函数只在 dispatcher 内部用（不暴露给 handler/middleware），避免被滥用为后门。
func BuildSystemActor() actor.Actor {
	return actor.FromPerms(0, "system", model.RoleAdmin, model.AllPermCodes)
}
