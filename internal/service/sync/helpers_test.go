package sync_test

// 06-03b 同步服务测试 helper（同款 06-03a helpers_test.go + 04-03 attachment 模式）。
//
// 隔离 DB（in-memory SQLite + Seed）+ 构造 actor + 构造 sync Service。
// helper 不调被测方法（避免 setup 依赖 RED stub 引入误判 GREEN）。

import (
	"context"
	"fmt"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/CPIC/promgr/internal/db"
	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service/actor"
	"github.com/CPIC/promgr/internal/service/sync"
)

// newSyncSvcDB 打开内存 SQLite + Migrate + Seed（含 NCRs + Batches + sync_configs 表 + 用户表）。
//
// 返回 (Service, DB) —— Service 持同一 DB 句柄。
func newSyncSvcDB(t *testing.T) (*sync.Service, *gorm.DB) {
	t.Helper()
	dsn := fmt.Sprintf("file:%s?mode=memory&cache=private&_pragma=foreign_keys(on)", t.Name())
	gdb, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	require.NoError(t, err)
	require.NoError(t, db.Migrate(gdb))
	_, err = db.SeedIfEmpty(gdb)
	require.NoError(t, err)
	_, err = db.SeedBusinessIfEmpty(gdb, db.SeedStats{})
	require.NoError(t, err)

	svc := sync.NewService(gdb)
	return svc, gdb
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

// createTestConfig 直接走 DB 插入一条 sync_config 行用于测试（绕过 RED stub）。
// 返回新建的配置（含 ID）。
func createTestConfig(t *testing.T, gdb *gorm.DB, code string, enabled bool) model.SyncConfig {
	t.Helper()
	cfg := model.SyncConfig{
		Code:      code,
		Name:      "测试同步配置 " + code,
		System:    "erp",
		Direction: model.SyncDirectionInbound,
		Endpoint:  "mock://test.local/api",
		AuthType:  "api_key",
		Enabled:   enabled,
		Remark:    "test fixture",
	}
	require.NoError(t, gdb.Create(&cfg).Error)
	return cfg
}

// ctx 是测试用 background context。
var ctx = context.Background()
