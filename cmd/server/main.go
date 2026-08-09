// ProMgr API server —— 演示级 MVP 入口。
//
// 启动顺序（故意写成线性，方便 01-02+ 阶段按位置插入）：
//
//  1. 配置加载（env）
//  2. 日志初始化（log/slog）
//  3. 打开 DB + AutoMigrate + Seed
//  4. 装配 Gin 路由（嵌入前端 dist）
//  5. 启动 HTTP 服务
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/CPIC/promgr"
	"github.com/CPIC/promgr/internal/config"
	"github.com/CPIC/promgr/internal/db"
	"github.com/CPIC/promgr/internal/handler"
	"github.com/CPIC/promgr/internal/middleware"
	"github.com/CPIC/promgr/internal/service/analytics"
	"github.com/CPIC/promgr/internal/service/attachment"
	"github.com/CPIC/promgr/internal/service/auth"
	"github.com/CPIC/promgr/internal/service/batch"
	"github.com/CPIC/promgr/internal/service/board"
	"github.com/CPIC/promgr/internal/service/columnscheme"
	"github.com/CPIC/promgr/internal/service/dict"
	importSvc "github.com/CPIC/promgr/internal/service/import"
	"github.com/CPIC/promgr/internal/service/material"
	"github.com/CPIC/promgr/internal/service/ncr"
	"github.com/CPIC/promgr/internal/service/product"
	"github.com/CPIC/promgr/internal/service/report"
	"github.com/CPIC/promgr/internal/service/schedule"
	"github.com/CPIC/promgr/internal/service/sync"
	"github.com/CPIC/promgr/internal/service/testparam"
	"github.com/CPIC/promgr/internal/service/testrecord"
)

// @title       ProMgr API
// @version     0.1.0
// @description 制造业试制测试管理平台后端 API。
// @BasePath    /api/v1
func main() {
	cfg := config.Load()
	gin.SetMode(cfg.GinMode)
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})))

	if err := run(cfg); err != nil {
		slog.Error("server exit", "err", err)
		os.Exit(1)
	}
}

func run(cfg config.Config) error {
	// —— 1. 打开 DB ——
	gdb, err := db.Open(cfg.DSN)
	if err != nil {
		return fmt.Errorf("open db :%w", err)
	}
	sqlDB, err := gdb.DB()
	if err != nil {
		return err
	}
	defer func() { _ = sqlDB.Close() }()

	// —— 2. AutoMigrate + Seed ——
	if err := db.Migrate(gdb); err != nil {
		return fmt.Errorf("migrate: %w", err)
	}
	seedStats, err := db.SeedIfEmpty(gdb)
	if err != nil {
		return fmt.Errorf("seed: %w", err)
	}
	bizStats, err := db.SeedBusinessIfEmpty(gdb, seedStats)
	if err != nil {
		return fmt.Errorf("seed business: %w", err)
	}
	slog.Info("bootstrap done",
		"auth_inserted", seedStats.Inserted, "auth_skipped", seedStats.Skipped,
		"biz_inserted", bizStats.Inserted-seedStats.Inserted, "biz_skipped", bizStats.Skipped-seedStats.Skipped)

	// —— 3. 装配 service（含 Actor 缓存预热）——
	authSvc := auth.NewService(gdb, []byte(cfg.JWTSecret))
	productSvc := product.NewService(gdb)
	batchSvc := batch.NewService(gdb)
	boardAgg := &handler.BoardAggregate{
		Board:  board.NewBoardService(gdb),
		Column: board.NewColumnService(gdb),
		Task:   board.NewTaskService(gdb),
	}
	// Phase 4 append（D-27：仅 append，不改 Phase 1/2 装配顺序）
	materialSvc := material.NewService(gdb)
	columnSchemeSvc := columnscheme.NewService(gdb)
	attachmentSvc := attachment.NewService(gdb, cfg.UploadDir, time.Duration(cfg.AttachmentTempTTLHours)*time.Hour)
	// Phase 3 append（D-27：仅 append，不改 Phase 1/2/4 装配顺序）
	testParamSvc := testparam.NewService(gdb)
	dictSvc := dict.NewService(gdb)
	// Phase 3 03-02 append（D-27：仅 append，不改 Phase 1/2/3 装配顺序）
	testRecordSvc := testrecord.NewService(gdb, attachmentSvc)
	// Phase 5 append: NCR/8D service (D-27 不动既有装配顺序)
	ncrSvc := ncr.NewService(gdb)
	if err := middleware.LoadActorCache(gdb); err != nil {
		return fmt.Errorf("load actor cache: %w", err)
	}
	// —— Phase 6 06-01b append（D-27：仅末尾追加，不动 Phase 1/2/3/4/5 装配顺序）——
	// report/import/sync 是占位 service（06-02a / 06-03a / 06-03b 实装业务方法时不变更 main.go 装配）
	reportTemplateSvc := report.NewService(gdb)
	reportInstanceSvc := report.NewService(gdb)
	// dispatcher 必须先于 scheduleSvc 装配：schedule.NewService(db, dispatcher) 需要 dispatcher 引用
	// 用于 TriggerManual → dispatcher.invokeForManual 路径。ReportGenerator 传 nil —— 06-02a 落地
	// 后由 dispatcher.SetReportGenerator(reportAdapter) late-binding 注入具体实现。
	dispatcher := schedule.NewDispatcher(gdb, nil)
	// 06-02a 落地：注入具体 ReportGenerator —— 用 ReportServiceAdapter 包装 reportInstanceSvc，
	// 让 auto_report_completed_batch 调度任务委托到真实 report.Service.GenerateForBatch。
	// 选 reportInstanceSvc 而非 reportTemplateSvc 的原因：instance 服务有 GenerateForBatch 方法
	// （模板服务只有 CRUD，没有生成）；两者底层都是同一种 *report.Service 类型，区别仅在
	// 调用方语义。注：T-06-02-6 mitigation —— SetReportGenerator 在 main.go 启动装配期调一次，
	// 之后 dispatcher 持有 adapter 引用直到进程退出，无并发写。
	dispatcher.SetReportGenerator(report.NewReportServiceAdapter(reportInstanceSvc))
	scheduleSvc := schedule.NewService(gdb, dispatcher)
	// 06-03a 落地：importSvc 注入 SSE hub + attachment 服务 + 行数上限（Rule 3 blocking fix：
	// 06-01b 阶段 NewService(db) 只接 db；本 plan 扩展构造器签名以注入 SSE hub 与附件服务，
	// 让 StreamMaterials 能 publish 进度事件 + BuildFailureReport 能上传 XLSX）。
	// importHub 先于 importSvc 构造，因 NewService 需引用 hub。
	importHub := importSvc.NewHub()
	importSvcSvc := importSvc.NewService(gdb, importHub, attachmentSvc, 10000)
	syncSvc := sync.NewService(gdb)
	// Phase 7 07-02 append（D-27：仅末尾追加，不动 Phase 1-6 装配顺序）
	analyticsSvc := analytics.NewService(gdb)
	api := handler.NewAPI(
		authSvc, productSvc, batchSvc, boardAgg,
		materialSvc, columnSchemeSvc, attachmentSvc,
		testParamSvc, dictSvc, testRecordSvc, ncrSvc,
		reportTemplateSvc, reportInstanceSvc, scheduleSvc,
		importSvcSvc, syncSvc, importHub, dispatcher,
		analyticsSvc,
	)

	// —— 4. 前端 dist ——
	dist, err := promgr.Dist()
	if err != nil {
		return fmt.Errorf("embed dist: %w", err)
	}

	// —— 5. 路由 ——
	r := handler.NewRouter(dist, authSvc, api, cfg.UploadDir)

	// —— 5b. 启动调度引擎（Phase 6 06-01b append）——
	// 必须在 ListenAndServe 之前 Start：让 @every 1m 的扫描循环开始跑。
	// BuildSystemActor() 已在 06-01a 实装，构造 UserID=0 + Username="system" + 全 Perms 集合；
	// dispatcher.tick 内部用它执行 built-in handler（attachment_gc / overdue_task_reminder / auto_report）。
	// dispatcher 持有 ctx 的 cancel 函数；优雅停机由 srv.Shutdown 配合单独处理（dispatcher.Stop 在
	// 06-01a 测试覆盖；本 main 不显式调 Stop —— 进程 SIGINT 后 SQLite 关闭 + 进程退出即可）。
	if err := dispatcher.Start(context.Background()); err != nil {
		return fmt.Errorf("start dispatcher: %w", err)
	}

	// —— 6. HTTP 服务 + 优雅停机 ——
	srv := &http.Server{
		Addr:              fmt.Sprintf(":%d", cfg.Port),
		Handler:           r,
		ReadHeaderTimeout: 10 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	errCh := make(chan error, 1)
	go func() {
		slog.Info("http listening", "addr", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		slog.Info("shutdown signal received")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shutdown: %w", err)
	}
	slog.Info("http server stopped")
	return nil
}