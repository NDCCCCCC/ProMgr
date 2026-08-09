package materialimport_test

// 06-03a 导入服务测试 helper（同款 04-03 attachment/helpers_test.go + 05-01 ncr 模式）。
//
// 隔离 DB（in-memory SQLite + Seed）+ 构造 actor + 构造 import Service + Hub。
// helper 不调被测方法（避免 setup 依赖 RED stub 引入误判 GREEN）。

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/CPIC/promgr/internal/db"
	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service/actor"
	"github.com/CPIC/promgr/internal/service/attachment"
	importSvc "github.com/CPIC/promgr/internal/service/import"
)

// newImportSvcDB 打开内存 SQLite + Migrate + Seed（含 attachments 表 + 用户表 + 角色权限）。
//
// 返回 (Service, Hub, DB) —— 三者共享同一 DB 句柄；Hub 与 Service.Hub 是同一引用。
// uploadDir 走 t.TempDir()（attachment.Upload 需要）。MaxRows 用默认 10000。
func newImportSvcDB(t *testing.T) (*importSvc.Service, *importSvc.Hub, *gorm.DB) {
	t.Helper()
	dsn := fmt.Sprintf("file:%s?mode=memory&cache=private&_pragma=foreign_keys(on)", t.Name())
	gdb, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	require.NoError(t, err)
	require.NoError(t, db.Migrate(gdb))
	_, err = db.SeedIfEmpty(gdb)
	require.NoError(t, err)
	_, err = db.SeedBusinessIfEmpty(gdb, db.SeedStats{})
	require.NoError(t, err)

	// 构造 attachment service（uploadDir 用 t.TempDir；TTL 1h）
	uploadDir := t.TempDir()
	attSvc := attachment.NewService(gdb, uploadDir, time.Hour)

	hub := importSvc.NewHub()
	svc := importSvc.NewService(gdb, hub, attSvc, 10000)
	return svc, hub, gdb
}

// closeDB 关闭 DB 句柄（defer 用）。
func closeDB(t *testing.T, gdb *gorm.DB) {
	t.Helper()
	sqlDB, err := gdb.DB()
	require.NoError(t, err)
	_ = sqlDB.Close()
}

// adminActor 从 seed 用户构造 admin actor（带 admin role 全量 perms）。
func adminActor(t *testing.T, gdb *gorm.DB) actor.Actor {
	t.Helper()
	var u model.User
	require.NoError(t, gdb.Where("username = ?", "admin").First(&u).Error)
	perms := model.RolePermissionMatrix[model.RoleAdmin]
	return actor.FromPerms(u.ID, u.Username, model.RoleAdmin, perms)
}

// ============================================================
// RED-phase 测试桩（GREEN 阶段会被替换或删除）
// ============================================================

// importRowErrorForTest 是 RED 阶段的失败行 fixture 占位类型。
// GREEN 实装后用 importSvc.RowError 直接构造，本类型可删。
type importRowErrorForTest struct {
	rowNum int
	column string
	value  string
	reason string
}

// toRowErrors 把 fixture 转 importSvc.RowError 切片。
func toRowErrors(items []struct {
	rowNum int
	column string
	value  string
	reason string
}) []importSvc.RowError {
	out := make([]importSvc.RowError, 0, len(items))
	for _, it := range items {
		out = append(out, importSvc.RowError{
			RowNum: it.rowNum,
			Column: it.column,
			Value:  it.value,
			Reason: it.reason,
		})
	}
	return out
}

// newProgressEventForTest 构造测试用 ProgressEvent（通过包外公开字段直接初始化）。
func newProgressEventForTest(jobID uint, status string, total, processed, failed int) importSvc.ProgressEvent {
	return importSvc.ProgressEvent{
		JobID:         jobID,
		Status:        status,
		TotalRows:     total,
		ProcessedRows: processed,
		FailedRows:    failed,
	}
}

// ctx 是测试用 background context（与 material_test.go 同款声明为包级 var，
// 避免重复声明；本 helper 文件不重复声明，使用 material_test.go 的 ctx）。
//
// 注：Go 包级 var 在同包内可见；本文件不重新声明 ctx，由 material_test.go 提供。
var _ = context.Background
