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
	"github.com/CPIC/promgr/internal/service/attachment"
	"github.com/CPIC/promgr/internal/service/auth"
	"github.com/CPIC/promgr/internal/service/batch"
	"github.com/CPIC/promgr/internal/service/board"
	"github.com/CPIC/promgr/internal/service/columnscheme"
	"github.com/CPIC/promgr/internal/service/dict"
	"github.com/CPIC/promgr/internal/service/material"
	"github.com/CPIC/promgr/internal/service/ncr"
	"github.com/CPIC/promgr/internal/service/product"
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
	api := handler.NewAPI(authSvc, productSvc, batchSvc, boardAgg, materialSvc, columnSchemeSvc, attachmentSvc, testParamSvc, dictSvc, testRecordSvc, ncrSvc)

	// —— 4. 前端 dist ——
	dist, err := promgr.Dist()
	if err != nil {
		return fmt.Errorf("embed dist: %w", err)
	}

	// —— 5. 路由 ——
	r := handler.NewRouter(dist, authSvc, api, cfg.UploadDir)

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